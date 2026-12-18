package httpapi

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// RunNotificationJobs generates time-based reminders. It is safe to run often:
// every notification uses a dedupe key so a member is not reminded twice for
// the same event/day.
func (s *Server) RunNotificationJobs(ctx context.Context) (map[string]int, error) {
	s.jobMu.Lock()
	defer s.jobMu.Unlock()
	counts := map[string]int{"freeze_reactivated": 0, "membership_expired": 0, "expiry_reminders": 0, "payment_reminders": 0, "birthdays": 0, "inactive_clients": 0, "workout_reminders": 0, "activity_reminders": 0}
	now := time.Now()
	today := now.Format("2006-01-02")

	// 1. Reactivate memberships whose freeze period has ended.
	rows, err := s.db.Admin.Query(ctx, `UPDATE fitness.client_memberships SET status='active', updated_at=now()
		WHERE status='frozen' AND freeze_end IS NOT NULL AND freeze_end < CURRENT_DATE RETURNING client_id`)
	if err != nil {
		return counts, err
	}
	var reactivated []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			reactivated = append(reactivated, id)
			counts["freeze_reactivated"]++
		}
	}
	rows.Close()
	for _, cid := range reactivated {
		_, _ = s.db.Admin.Exec(ctx, `UPDATE fitness.clients c SET status='active', updated_at=now()
			WHERE c.id=$1 AND c.status='frozen' AND NOT EXISTS (SELECT 1 FROM fitness.client_memberships cm WHERE cm.client_id=c.id AND cm.status='frozen')`, cid)
	}

	// 2. Expire ended memberships and notify the member.
	type expiryRow struct {
		mid, cid, uid, slug, gym, plan string
	}
	expired := []expiryRow{}
	rows, err = s.db.Admin.Query(ctx, `UPDATE fitness.client_memberships cm SET status='expired', updated_at=now()
		FROM fitness.clients c, platform.tenants t, fitness.membership_plans mp
		WHERE cm.client_id=c.id AND c.tenant_id=t.id AND cm.plan_id=mp.id
		  AND cm.status='active' AND cm.end_date < CURRENT_DATE
		RETURNING cm.id, c.id, c.user_id, t.slug, t.name, mp.name`)
	if err == nil {
		for rows.Next() {
			var r expiryRow
			if rows.Scan(&r.mid, &r.cid, &r.uid, &r.slug, &r.gym, &r.plan) == nil {
				expired = append(expired, r)
				counts["membership_expired"]++
			}
		}
		rows.Close()
	}
	for _, r := range expired {
		_, _ = s.db.Admin.Exec(ctx, `UPDATE fitness.clients c SET status='inactive', updated_at=now()
			WHERE c.id=$1 AND c.status='active' AND NOT EXISTS (SELECT 1 FROM fitness.client_memberships cm WHERE cm.client_id=c.id AND cm.status IN ('active','pending','frozen'))`, r.cid)
		tid := s.tenantIDBySlug(ctx, r.slug)
		uid := uuid.MustParse(r.uid)
		_ = s.notify(ctx, NotifyInput{UserID: uid, TenantID: tid, Type: "membership_expired", Title: "Your membership has expired", Body: fmt.Sprintf("Your %s membership at %s expired today. Renew to keep your access and streak going.", r.plan, r.gym), Link: "/app/membership?gym=" + r.slug, DedupeKey: "expired:" + r.mid})
	}

	// 3. Membership expiry reminders at 7, 3 and 1 days.
	reminderDays := []int{7, 3, 1}
	for _, d := range reminderDays {
		rows, err := s.db.Admin.Query(ctx, `SELECT cm.id, cm.client_id, c.user_id, c.tenant_id, t.slug, t.name, mp.name, to_char(cm.end_date,'YYYY-MM-DD')
			FROM fitness.client_memberships cm JOIN fitness.clients c ON c.id=cm.client_id JOIN platform.tenants t ON t.id=c.tenant_id
			JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
			WHERE cm.status='active' AND cm.end_date = CURRENT_DATE + $1::int AND c.deleted_at IS NULL`, d)
		if err != nil {
			continue
		}
		type er struct {
			mid, cid, uid, tid uuid.UUID
			slug, gym, plan, end string
		}
		var list []er
		for rows.Next() {
			var r er
			if rows.Scan(&r.mid, &r.cid, &r.uid, &r.tid, &r.slug, &r.gym, &r.plan, &r.end) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			title := fmt.Sprintf("Membership expires in %d day(s)", d)
			body := fmt.Sprintf("Your %s plan at %s ends on %s. Renew now to avoid losing access.", r.plan, r.gym, r.end)
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: &r.tid, Type: "membership_expiry", Title: title, Body: body, Link: "/app/membership?gym=" + r.slug, DedupeKey: fmt.Sprintf("expiry:%s:%s:%d", r.mid, r.end, d)}); err == nil {
				counts["expiry_reminders"]++
			}
			// Notify assigned trainer one week before expiry.
			if d == 7 {
				var tuid uuid.UUID
				if err := s.db.Admin.QueryRow(ctx, `SELECT t.user_id FROM fitness.clients c JOIN fitness.trainers t ON t.id=c.trainer_id WHERE c.id=$1`, r.cid).Scan(&tuid); err == nil {
					_ = s.notify(ctx, NotifyInput{UserID: tuid, TenantID: &r.tid, Type: "membership_expiry", Title: "Client membership expiring", Body: fmt.Sprintf("A client's %s membership at %s ends on %s. Encourage them to renew.", r.plan, r.gym, r.end), Link: "/gym/" + r.slug + "/trainer/clients/" + r.cid.String(), DedupeKey: fmt.Sprintf("expiry_trainer:%s:%s", r.mid, r.end)})
				}
			}
		}
	}

	// 4. Payment reminders for pending/failed invoices.
	rows, err = s.db.Admin.Query(ctx, `SELECT i.id, i.number, i.user_id, i.tenant_id, i.total::float8, i.description, t.slug
		FROM platform.invoices i LEFT JOIN platform.tenants t ON t.id=i.tenant_id
		WHERE i.status IN ('pending','failed') AND i.user_id IS NOT NULL AND i.due_date <= CURRENT_DATE AND i.created_at < now() - interval '1 hour' LIMIT 300`)
	if err == nil {
		type pr struct {
			id, number, desc, slug string
			uid                    uuid.UUID
			tid                    *uuid.UUID
			total                  float64
		}
		var list []pr
		for rows.Next() {
			var r pr
			if rows.Scan(&r.id, &r.number, &r.uid, &r.tid, &r.total, &r.desc, &r.slug) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			link := "/app/membership"
			if r.slug != "" {
				link += "?gym=" + r.slug
			}
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: r.tid, Type: "payment_due", Title: "Payment reminder", Body: fmt.Sprintf("Invoice %s for ₹%.0f is still unpaid. Pay now to keep your membership active.", r.number, r.total), Link: link, DedupeKey: "payment_reminder:" + r.id + ":" + today}); err == nil {
				counts["payment_reminders"]++
			}
		}
	}

	// 5. Birthday wishes.
	rows, err = s.db.Admin.Query(ctx, `SELECT u.id, u.full_name, c.tenant_id FROM platform.users u JOIN fitness.profiles p ON p.user_id=u.id
		LEFT JOIN fitness.clients c ON c.user_id=u.id AND c.deleted_at IS NULL
		WHERE u.status='active' AND p.date_of_birth IS NOT NULL AND to_char(p.date_of_birth,'MM-DD') = to_char(CURRENT_DATE,'MM-DD')`)
	if err == nil {
		type br struct {
			uid  uuid.UUID
			name string
			tid  *uuid.UUID
		}
		var list []br
		for rows.Next() {
			var r br
			if rows.Scan(&r.uid, &r.name, &r.tid) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: r.tid, Type: "birthday", Title: "Happy birthday, " + r.name + "! 🎉", Body: "Everyone at JourneyFitDaily wishes you a strong, healthy and happy year ahead.", Link: "/app", DedupeKey: "birthday:" + now.Format("2006")}); err == nil {
				counts["birthdays"]++
			}
			if r.tid != nil {
				// Let the gym team know so they can send wishes.
				rows2, qerr := s.db.Admin.Query(ctx, `SELECT user_id FROM fitness.trainers WHERE tenant_id=$1 AND status='active' AND deleted_at IS NULL`, *r.tid)
				if qerr == nil {
					var tuids []uuid.UUID
					for rows2.Next() {
						var id uuid.UUID
						if rows2.Scan(&id) == nil {
							tuids = append(tuids, id)
						}
					}
					rows2.Close()
					slug := s.tenantSlug(ctx, *r.tid)
					for _, id := range tuids {
						_ = s.notify(ctx, NotifyInput{UserID: id, TenantID: r.tid, Type: "birthday", Title: "Client birthday today", Body: r.name + " has a birthday today. Send a quick wish!", Link: "/gym/" + slug + "/trainer/clients", DedupeKey: "birthday_staff:" + r.uid.String() + ":" + now.Format("2006")})
					}
				}
			}
		}
	}

	// 6. Inactive clients (no check-in and no workout in 14 days).
	year, week := now.ISOWeek()
	weekKey := fmt.Sprintf("%d-W%02d", year, week)
	rows, err = s.db.Admin.Query(ctx, `SELECT c.id, c.user_id, c.tenant_id, t.slug, t.name, u.full_name,
			(SELECT user_id FROM fitness.trainers tr WHERE tr.id=c.trainer_id)
		FROM fitness.clients c JOIN platform.tenants t ON t.id=c.tenant_id JOIN platform.users u ON u.id=c.user_id
		WHERE c.deleted_at IS NULL AND c.status='active'
		  AND EXISTS (SELECT 1 FROM fitness.client_memberships cm WHERE cm.client_id=c.id AND cm.status='active' AND cm.end_date >= CURRENT_DATE)
		  AND NOT EXISTS (SELECT 1 FROM fitness.attendance a WHERE a.client_id=c.id AND a.check_in_at >= now() - interval '14 days')
		  AND NOT EXISTS (SELECT 1 FROM fitness.workout_logs wl WHERE wl.client_id=c.id AND wl.completed_at >= now() - interval '14 days')
		LIMIT 500`)
	if err == nil {
		type ir struct {
			cid, uid, tid uuid.UUID
			slug, gym, name string
			trainer        *uuid.UUID
		}
		var list []ir
		for rows.Next() {
			var r ir
			if rows.Scan(&r.cid, &r.uid, &r.tid, &r.slug, &r.gym, &r.name, &r.trainer) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: &r.tid, Type: "inactive_client", Title: "We miss you at " + r.gym + "!", Body: "It has been two weeks since your last check-in or workout. A short session today can restart your momentum.", Link: "/app?gym=" + r.slug, DedupeKey: "inactive:" + r.cid.String() + ":" + weekKey}); err == nil {
				counts["inactive_clients"]++
			}
			if r.trainer != nil {
				_ = s.notify(ctx, NotifyInput{UserID: *r.trainer, TenantID: &r.tid, Type: "inactive_client", Title: "Inactive client follow-up", Body: r.name + " has not checked in or logged a workout for 14 days. Send a message to check in.", Link: "/gym/" + r.slug + "/trainer/messages", DedupeKey: "inactive_trainer:" + r.cid.String() + ":" + weekKey})
			}
		}
	}

	// 7. Daily workout reminders for app users who have not trained today.
	rows, err = s.db.Admin.Query(ctx, `SELECT DISTINCT u.id, COALESCE(c.tenant_id, NULL::uuid), COALESCE(t.slug,'')
		FROM platform.users u
		JOIN platform.user_roles ur ON ur.user_id=u.id
		JOIN platform.roles r ON r.id=ur.role_id AND r.code IN ('gym_client','independent_user')
		JOIN fitness.user_preferences p ON p.user_id=u.id AND p.workout_reminders=true
		LEFT JOIN fitness.clients c ON c.user_id=u.id AND c.deleted_at IS NULL
		LEFT JOIN platform.tenants t ON t.id=c.tenant_id
		WHERE u.status='active'
		  AND NOT EXISTS (SELECT 1 FROM fitness.workout_logs wl WHERE wl.user_id=u.id AND wl.completed_at::date = CURRENT_DATE)
		LIMIT 500`)
	if err == nil {
		type wr struct {
			uid  uuid.UUID
			tid  *uuid.UUID
			slug string
		}
		var list []wr
		for rows.Next() {
			var r wr
			if rows.Scan(&r.uid, &r.tid, &r.slug) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			link := "/app/workouts"
			if r.slug != "" {
				link += "?gym=" + r.slug
			}
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: r.tid, Type: "workout_reminder", Title: "Time to move today", Body: "You have not logged a workout yet today. Even 20 minutes counts — open your plan and start strong.", Link: link, DedupeKey: "workout_reminder:" + today}); err == nil {
				counts["workout_reminders"]++
			}
		}
	}

	// 8. Daily activity reminders for app users with no activity log today.
	rows, err = s.db.Admin.Query(ctx, `SELECT DISTINCT u.id, COALESCE(c.tenant_id, NULL::uuid), COALESCE(t.slug,'')
		FROM platform.users u
		JOIN platform.user_roles ur ON ur.user_id=u.id
		JOIN platform.roles r ON r.id=ur.role_id AND r.code IN ('gym_client','independent_user')
		LEFT JOIN fitness.clients c ON c.user_id=u.id AND c.deleted_at IS NULL
		LEFT JOIN platform.tenants t ON t.id=c.tenant_id
		WHERE u.status='active'
		  AND NOT EXISTS (SELECT 1 FROM fitness.activity_logs al WHERE al.user_id=u.id AND al.log_date = CURRENT_DATE)
		LIMIT 500`)
	if err == nil {
		type ar struct {
			uid  uuid.UUID
			tid  *uuid.UUID
			slug string
		}
		var list []ar
		for rows.Next() {
			var r ar
			if rows.Scan(&r.uid, &r.tid, &r.slug) == nil {
				list = append(list, r)
			}
		}
		rows.Close()
		for _, r := range list {
			link := "/app/progress"
			if r.slug != "" {
				link += "?gym=" + r.slug
			}
			if err := s.notify(ctx, NotifyInput{UserID: r.uid, TenantID: r.tid, Type: "daily_activity", Title: "Log today's activity", Body: "Add your steps, water and meals to keep your weekly report accurate.", Link: link, DedupeKey: "activity_reminder:" + today}); err == nil {
				counts["activity_reminders"]++
			}
		}
	}

	s.processDeliveries(ctx)
	log.Printf("notification jobs complete: %v", counts)
	return counts, nil
}

func (s *Server) tenantIDBySlug(ctx context.Context, slug string) *uuid.UUID {
	var id uuid.UUID
	if err := s.db.Admin.QueryRow(ctx, `SELECT id FROM platform.tenants WHERE slug=$1`, slug).Scan(&id); err != nil {
		return nil
	}
	return &id
}
