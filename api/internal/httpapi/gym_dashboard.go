package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

func (s *Server) scopedClientsTx(ctx context.Context, tx pgx.Tx, tc *TenantContext) ([]uuid.UUID, *staffScope, error) {
	sc, err := s.buildStaffScope(ctx, tx, tc)
	if err != nil {
		return nil, nil, err
	}
	q := `SELECT c.id FROM fitness.clients c WHERE c.tenant_id=$1 AND c.deleted_at IS NULL`
	args := []any{tc.TenantID}
	if sc.ViewBranch {
		q += ` AND c.branch_id=$2`
		args = append(args, *sc.BranchID)
	} else if sc.ViewAssigned {
		col := "c.trainer_id"
		if sc.Kind == "nutritionist" {
			col = "c.nutritionist_id"
		}
		q += ` AND ` + col + `=$2`
		args = append(args, *sc.TrainerID)
	}
	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	ids := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
	}
	return ids, sc, rows.Err()
}

func monthKey(t time.Time) string { return t.Format("2006-01") }

func monthLabel(t time.Time) string { return t.Format("Jan") }

func (s *Server) handleGymDashboard(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var resp map[string]any
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		ids, sc, err := s.scopedClientsTx(r.Context(), tx, tc)
		if err != nil {
			return err
		}
		now := time.Now()
		monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		prevStart := monthStart.AddDate(0, -1, 0)

		var totalMembers, activeMembers, newThisMonth int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND id = ANY($2)`, tc.TenantID, ids).Scan(&totalMembers)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active' AND id = ANY($2)`, tc.TenantID, ids).Scan(&activeMembers)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND joining_date >= $3 AND id = ANY($2)`, tc.TenantID, ids, dateOnly(monthStart)).Scan(&newThisMonth)

		var totalTrainers, branchCount, activePlans int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.trainers WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active' AND kind='trainer'`, tc.TenantID).Scan(&totalTrainers)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.branches WHERE tenant_id=$1 AND deleted_at IS NULL AND is_active=true`, tc.TenantID).Scan(&branchCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.membership_plans WHERE tenant_id=$1 AND is_active=true`, tc.TenantID).Scan(&activePlans)

		revenueJoin := `FROM platform.invoices i JOIN fitness.client_memberships cm ON cm.id=i.reference_id
			WHERE i.tenant_id=$1 AND i.reference_type='membership' AND i.status='paid' AND cm.client_id = ANY($2)`
		var allRevenue, monthRevenue, prevRevenue float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin, tc.TenantID, ids).Scan(&allRevenue)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.paid_at >= $3`, tc.TenantID, ids, monthStart).Scan(&monthRevenue)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.paid_at >= $3 AND i.paid_at < $4`, tc.TenantID, ids, prevStart, monthStart).Scan(&prevRevenue)
		growth := 0.0
		if prevRevenue > 0 {
			growth = round2((monthRevenue - prevRevenue) / prevRevenue * 100)
		} else if monthRevenue > 0 {
			growth = 100
		}

		// Attendance engagement: active members with at least one check-in in last 30 days.
		var attended int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(DISTINCT a.client_id) FROM fitness.attendance a WHERE a.tenant_id=$1 AND a.client_id = ANY($2) AND a.check_in_at >= now() - interval '30 days'`, tc.TenantID, ids).Scan(&attended)
		attendanceRate := 0.0
		if activeMembers > 0 {
			attendanceRate = round2(float64(attended) / float64(activeMembers) * 100)
		}
		var checkinsToday int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.attendance a WHERE a.tenant_id=$1 AND a.client_id = ANY($2) AND a.check_in_at::date = CURRENT_DATE`, tc.TenantID, ids).Scan(&checkinsToday)

		// Monthly series (last 6 months)
		revByMonth := map[string]float64{}
		rows, err := tx.Query(r.Context(), `SELECT to_char(i.paid_at,'YYYY-MM'), COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.paid_at >= $3 GROUP BY 1`, tc.TenantID, ids, monthStart.AddDate(0, -5, 0))
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var v float64
			if err := rows.Scan(&k, &v); err != nil {
				rows.Close()
				return err
			}
			revByMonth[k] = v
		}
		rows.Close()
		newByMonth := map[string]int{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(joining_date,'YYYY-MM'), COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND id = ANY($2) AND joining_date >= $3 GROUP BY 1`, tc.TenantID, ids, dateOnly(monthStart.AddDate(0, -5, 0)))
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var v int
			if err := rows.Scan(&k, &v); err != nil {
				rows.Close()
				return err
			}
			newByMonth[k] = v
		}
		rows.Close()
		monthly := []map[string]any{}
		for i := 5; i >= 0; i-- {
			m := monthStart.AddDate(0, -i, 0)
			k := monthKey(m)
			monthly = append(monthly, map[string]any{"month": monthLabel(m), "key": k, "revenue": round2(revByMonth[k]), "new_members": newByMonth[k]})
		}

		// Plan distribution
		dist := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT mp.name, COUNT(*), COALESCE(SUM(cm.total),0)::float8
			FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
			WHERE cm.tenant_id=$1 AND cm.client_id = ANY($2) AND cm.status IN ('active','pending','frozen') GROUP BY mp.name ORDER BY 2 DESC`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var name string
			var cnt int
			var rev float64
			if err := rows.Scan(&name, &cnt, &rev); err != nil {
				rows.Close()
				return err
			}
			dist = append(dist, map[string]any{"name": name, "count": cnt, "revenue": round2(rev)})
		}
		rows.Close()

		// Recent payments
		recentPayments := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT i.id, i.number, COALESCE(u.full_name,''), COALESCE(cm.client_id::text,''), i.description, i.total::float8, i.paid_at, COALESCE(i.payment_method,'')
			FROM platform.invoices i LEFT JOIN platform.users u ON u.id=i.user_id LEFT JOIN fitness.client_memberships cm ON cm.id=i.reference_id
			WHERE i.tenant_id=$1 AND i.reference_type='membership' AND i.status='paid' AND cm.client_id = ANY($2) ORDER BY i.paid_at DESC LIMIT 6`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, number, pname, cid, desc, method string
			var total float64
			var paidAt *time.Time
			if err := rows.Scan(&id, &number, &pname, &cid, &desc, &total, &paidAt, &method); err != nil {
				rows.Close()
				return err
			}
			recentPayments = append(recentPayments, map[string]any{"id": id, "number": number, "payer": pname, "client_id": cid, "description": desc, "total": total, "paid_at": paidAt, "method": method})
		}
		rows.Close()

		// Recent check-ins
		recentCheckins := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT a.id, a.client_id, u.full_name, a.check_in_at, COALESCE(b.name,'')
			FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id JOIN platform.users u ON u.id=c.user_id LEFT JOIN fitness.branches b ON b.id=a.branch_id
			WHERE a.tenant_id=$1 AND a.client_id = ANY($2) ORDER BY a.check_in_at DESC LIMIT 6`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, cid, name, branch string
			var at time.Time
			if err := rows.Scan(&id, &cid, &name, &at, &branch); err != nil {
				rows.Close()
				return err
			}
			recentCheckins = append(recentCheckins, map[string]any{"id": id, "client_id": cid, "name": name, "check_in_at": at, "branch": branch})
		}
		rows.Close()

		// Expiring soon (next 10 days)
		renewals := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT cm.id, cm.client_id, u.full_name, mp.name, to_char(cm.end_date,'YYYY-MM-DD'), cm.end_date - CURRENT_DATE
			FROM fitness.client_memberships cm JOIN fitness.clients c ON c.id=cm.client_id JOIN platform.users u ON u.id=c.user_id JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
			WHERE cm.tenant_id=$1 AND cm.client_id = ANY($2) AND cm.status='active' AND cm.end_date BETWEEN CURRENT_DATE AND CURRENT_DATE + 10 ORDER BY cm.end_date LIMIT 8`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, cid, name, plan, endDate string
			var daysLeft int
			if err := rows.Scan(&id, &cid, &name, &plan, &endDate, &daysLeft); err != nil {
				rows.Close()
				return err
			}
			renewals = append(renewals, map[string]any{"membership_id": id, "client_id": cid, "name": name, "plan": plan, "end_date": endDate, "days_left": daysLeft})
		}
		rows.Close()

		plansCards := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT id, name, description, duration_months, price::float8, features FROM fitness.membership_plans WHERE tenant_id=$1 AND is_active=true ORDER BY sort_order, price LIMIT 6`, tc.TenantID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, name, desc string
			var months int
			var price float64
			var feat []byte
			if err := rows.Scan(&id, &name, &desc, &months, &price, &feat); err != nil {
				rows.Close()
				return err
			}
			plansCards = append(plansCards, map[string]any{"id": id, "name": name, "description": desc, "duration_months": months, "price": price, "features": parseFeatures(feat)})
		}
		rows.Close()

		resp = map[string]any{
			"stats": map[string]any{"total_members": totalMembers, "active_members": activeMembers, "new_members_this_month": newThisMonth, "total_trainers": totalTrainers, "branches": branchCount,
				"active_plans": activePlans, "month_revenue": monthRevenue, "total_revenue": allRevenue, "revenue_growth_pct": growth, "attendance_rate": attendanceRate, "checkins_today": checkinsToday, "scope": map[bool]string{true: "all", false: "restricted"}[sc.ViewAll]},
			"monthly": monthly, "plan_distribution": dist, "recent_payments": recentPayments, "recent_checkins": recentCheckins,
			"upcoming_renewals": renewals, "membership_plans": plansCards, "gym": map[string]any{"name": tc.Name, "slug": tc.Slug}, "generated_at": time.Now(),
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleTrainerDashboard(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var resp map[string]any
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var trainerID uuid.UUID
		var kind, spec, bio, cert, status string
		var exp int
		var rate float64
		err := tx.QueryRow(r.Context(), `SELECT id, kind, COALESCE(specialization,''), COALESCE(bio,''), experience_years, COALESCE(certification,''), hourly_rate::float8, status
			FROM fitness.trainers WHERE tenant_id=$1 AND user_id=$2 AND deleted_at IS NULL`, tc.TenantID, u.ID).Scan(&trainerID, &kind, &spec, &bio, &exp, &cert, &rate, &status)
		if err != nil {
			return fail(403, "A trainer profile is required for this dashboard.")
		}
		col := "c.trainer_id"
		if kind == "nutritionist" {
			col = "c.nutritionist_id"
		}
		var activeClients, totalClients, checkinsToday, checkinsMonth int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FILTER (WHERE c.status='active'), COUNT(*) FROM fitness.clients c WHERE c.tenant_id=$1 AND c.deleted_at IS NULL AND `+col+`=$2`, tc.TenantID, trainerID).Scan(&activeClients, &totalClients)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id WHERE c.tenant_id=$1 AND `+col+`=$2 AND a.check_in_at::date=CURRENT_DATE`, tc.TenantID, trainerID).Scan(&checkinsToday)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id WHERE c.tenant_id=$1 AND `+col+`=$2 AND a.check_in_at >= date_trunc('month', now())`, tc.TenantID, trainerID).Scan(&checkinsMonth)
		var workoutsWeek int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.workout_logs wl JOIN fitness.clients c ON c.id=wl.client_id WHERE c.tenant_id=$1 AND `+col+`=$2 AND wl.completed_at >= now() - interval '7 days'`, tc.TenantID, trainerID).Scan(&workoutsWeek)
		var avgProgress float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(AVG(p),0)::float8 FROM (
			SELECT c.id, COALESCE((SELECT ROUND(AVG(CASE WHEN g.target_value>0 THEN LEAST(g.current_value/g.target_value,1)*100 ELSE 0 END))::float8 FROM fitness.goals g WHERE g.client_id=c.id AND g.status='active'),0) AS p
			FROM fitness.clients c WHERE c.tenant_id=$1 AND c.deleted_at IS NULL AND `+col+`=$2) x`, tc.TenantID, trainerID).Scan(&avgProgress)
		clients := []map[string]any{}
		rows, err := tx.Query(r.Context(), `SELECT c.id, u.full_name, COALESCE(c.goal,''), c.status,
			COALESCE((SELECT ROUND(AVG(CASE WHEN g.target_value>0 THEN LEAST(g.current_value/g.target_value,1)*100 ELSE 0 END))::float8 FROM fitness.goals g WHERE g.client_id=c.id AND g.status='active'),0),
			(SELECT weight_kg::float8 FROM fitness.measurements ms WHERE ms.client_id=c.id AND weight_kg IS NOT NULL ORDER BY recorded_at DESC LIMIT 1),
			(SELECT MAX(check_in_at) FROM fitness.attendance a WHERE a.client_id=c.id),
			(SELECT COUNT(*) FROM fitness.workout_logs wl WHERE wl.client_id=c.id AND wl.completed_at >= now() - interval '7 days')
			FROM fitness.clients c JOIN platform.users u ON u.id=c.user_id WHERE c.tenant_id=$1 AND c.deleted_at IS NULL AND `+col+`=$2 ORDER BY u.full_name LIMIT 30`, tc.TenantID, trainerID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, name, goal, st string
			var progress float64
			var weight *float64
			var lastCheck *time.Time
			var wk int
			if err := rows.Scan(&id, &name, &goal, &st, &progress, &weight, &lastCheck, &wk); err != nil {
				rows.Close()
				return err
			}
			clients = append(clients, map[string]any{"id": id, "full_name": name, "goal": goal, "status": st, "progress": round2(progress), "latest_weight": weight, "last_checkin": lastCheck, "workouts_week": wk})
		}
		rows.Close()
		logs, err := queryWorkoutLogs(r.Context(), tx, `JOIN fitness.clients c ON c.id=wl.client_id WHERE c.tenant_id=$1 AND c.deleted_at IS NULL AND `+col+`=$2 ORDER BY wl.completed_at DESC LIMIT 8`, tc.TenantID, trainerID)
		if err != nil {
			return err
		}
		var unread int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.messages WHERE tenant_id=$1 AND to_user_id=$2 AND read_at IS NULL`, tc.TenantID, u.ID).Scan(&unread)
		resp = map[string]any{
			"trainer": map[string]any{"id": trainerID, "full_name": u.FullName, "email": u.Email, "kind": kind, "specialization": spec, "bio": bio, "experience_years": exp, "certification": cert, "hourly_rate": rate, "status": status, "online": true},
			"stats": map[string]any{"active_clients": activeClients, "total_clients": totalClients, "checkins_today": checkinsToday, "checkins_month": checkinsMonth, "workouts_week": workoutsWeek, "avg_progress": round2(avgProgress), "unread_messages": unread},
			"clients": clients, "recent_logs": logs,
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleReports(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	// Optional branch filter (only honoured when it is within the caller's scope).
	var branchFilter *uuid.UUID
	if b := strings.TrimSpace(r.URL.Query().Get("branch_id")); b != "" {
		if id, err := uuid.Parse(b); err == nil {
			branchFilter = &id
		}
	}
	var resp map[string]any
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		ids, sc, err := s.scopedClientsTx(r.Context(), tx, tc)
		if err != nil {
			return err
		}
		if branchFilter != nil {
			if !sc.ViewAll || (sc.ViewBranch && *branchFilter != *sc.BranchID) {
				return fail(403, "You cannot view reports for another branch.")
			}
			filtered := []uuid.UUID{}
			rows, err := tx.Query(r.Context(), `SELECT id FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND branch_id=$2`, tc.TenantID, *branchFilter)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				if rows.Scan(&id) == nil {
					filtered = append(filtered, id)
				}
			}
			rows.Close()
			ids = filtered
		}
		now := time.Now()
		monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

		// Revenue + outstanding
		revenueJoin := `FROM platform.invoices i WHERE i.tenant_id=$1 AND i.reference_type='membership'`
		var totalRevenue, monthRevenue float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.status='paid' AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))`, tc.TenantID, ids).Scan(&totalRevenue)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.status='paid' AND i.paid_at >= $3 AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))`, tc.TenantID, ids, monthStart).Scan(&monthRevenue)
		var outstanding float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.status IN ('pending','failed') AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))`, tc.TenantID, ids).Scan(&outstanding)
		var outstandingCount int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) `+revenueJoin+` AND i.status IN ('pending','failed') AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))`, tc.TenantID, ids).Scan(&outstandingCount)
		var failedPayments int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM platform.payments p JOIN platform.invoices i ON i.id=p.invoice_id WHERE i.tenant_id=$1 AND p.status='failed' AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))`, tc.TenantID, ids).Scan(&failedPayments)

		// Monthly series for 12 months
		revByMonth := map[string]float64{}
		rows, err := tx.Query(r.Context(), `SELECT to_char(i.paid_at,'YYYY-MM'), COALESCE(SUM(i.total),0)::float8 `+revenueJoin+` AND i.status='paid' AND i.paid_at >= $3 AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2)) GROUP BY 1`, tc.TenantID, ids, monthStart.AddDate(0, -11, 0))
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var v float64
			if rows.Scan(&k, &v) == nil {
				revByMonth[k] = v
			}
		}
		rows.Close()
		newByMonth := map[string]int{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(joining_date,'YYYY-MM'), COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND id = ANY($2) AND joining_date >= $3 GROUP BY 1`, tc.TenantID, ids, dateOnly(monthStart.AddDate(0, -11, 0)))
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				newByMonth[k] = v
			}
		}
		rows.Close()
		attributesByMonth := map[string]int{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(check_in_at,'YYYY-MM'), COUNT(*) FROM fitness.attendance WHERE tenant_id=$1 AND client_id = ANY($2) AND check_in_at >= date_trunc('month', now()) - interval '5 months' GROUP BY 1`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				attributesByMonth[k] = v
			}
		}
		rows.Close()
		monthly := []map[string]any{}
		attendanceMonthly := []map[string]any{}
		for i := 11; i >= 0; i-- {
			m := monthStart.AddDate(0, -i, 0)
			k := monthKey(m)
			monthly = append(monthly, map[string]any{"month": monthLabel(m), "key": k, "revenue": round2(revByMonth[k]), "new_members": newByMonth[k]})
		}
		for i := 5; i >= 0; i-- {
			m := monthStart.AddDate(0, -i, 0)
			k := monthKey(m)
			attendanceMonthly = append(attendanceMonthly, map[string]any{"month": monthLabel(m), "key": k, "checkins": attributesByMonth[k]})
		}

		// Membership status counts
		memStatus := map[string]int{"active": 0, "pending": 0, "frozen": 0, "expired": 0, "cancelled": 0}
		rows, err = tx.Query(r.Context(), `SELECT status, COUNT(*) FROM fitness.client_memberships WHERE tenant_id=$1 AND client_id = ANY($2) GROUP BY status`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var st string
			var n int
			if rows.Scan(&st, &n) == nil {
				memStatus[st] = n
			}
		}
		rows.Close()
		var activeMemberships, renewalsDue int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FILTER (WHERE status='active'), COUNT(*) FILTER (WHERE status='active' AND end_date BETWEEN CURRENT_DATE AND CURRENT_DATE + 30)
			FROM fitness.client_memberships WHERE tenant_id=$1 AND client_id = ANY($2)`, tc.TenantID, ids).Scan(&activeMemberships, &renewalsDue)

		// Revenue by plan
		byPlan := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT mp.name, COUNT(*), COALESCE(SUM(cm.amount_paid),0)::float8
			FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
			WHERE cm.tenant_id=$1 AND cm.client_id = ANY($2) GROUP BY mp.name ORDER BY 3 DESC`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var name string
			var cnt int
			var rev float64
			if rows.Scan(&name, &cnt, &rev) == nil {
				byPlan = append(byPlan, map[string]any{"plan": name, "memberships": cnt, "revenue": round2(rev)})
			}
		}
		rows.Close()

		// Outstanding invoices list
		outstandingList := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT i.id, i.number, i.reference_id::text, COALESCE(cm.client_id::text,''), COALESCE(u.full_name,''), COALESCE(u.phone,''), i.description, i.total::float8,
			COALESCE(i.discount,0)::float8, i.status, to_char(i.due_date,'YYYY-MM-DD'), i.issued_at
			FROM platform.invoices i LEFT JOIN platform.users u ON u.id=i.user_id LEFT JOIN fitness.client_memberships cm ON cm.id=i.reference_id
			WHERE i.tenant_id=$1 AND i.reference_type='membership' AND i.status IN ('pending','failed') AND i.user_id IN (SELECT user_id FROM fitness.clients WHERE id = ANY($2))
			ORDER BY i.due_date ASC LIMIT 100`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, number, refID, clientID, name, phone, desc, status, due string
			var total, discount float64
			var issued time.Time
			if err := rows.Scan(&id, &number, &refID, &clientID, &name, &phone, &desc, &total, &discount, &status, &due, &issued); err != nil {
				rows.Close()
				return err
			}
			outstandingList = append(outstandingList, map[string]any{"id": id, "number": number, "membership_id": refID, "client_id": clientID, "member_name": name, "phone": phone, "description": desc, "total": total, "discount": discount, "status": status, "due_date": due, "issued_at": issued})
		}
		rows.Close()

		// Trainer performance
		trainerPerf := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT t.id, u.full_name, t.kind, COALESCE(t.specialization,''), COALESCE(b.name,''),
			(SELECT COUNT(*) FROM fitness.clients c WHERE c.deleted_at IS NULL AND c.tenant_id=t.tenant_id AND (CASE WHEN t.kind='nutritionist' THEN c.nutritionist_id ELSE c.trainer_id END)=t.id),
			(SELECT COUNT(*) FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id WHERE c.deleted_at IS NULL AND (CASE WHEN t.kind='nutritionist' THEN c.nutritionist_id ELSE c.trainer_id END)=t.id AND a.check_in_at >= now() - interval '30 days'),
			(SELECT COUNT(*) FROM fitness.workout_logs wl JOIN fitness.clients c ON c.id=wl.client_id WHERE c.deleted_at IS NULL AND (CASE WHEN t.kind='nutritionist' THEN c.nutritionist_id ELSE c.trainer_id END)=t.id AND wl.completed_at >= now() - interval '30 days')
			FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id LEFT JOIN fitness.branches b ON b.id=t.branch_id
			WHERE t.tenant_id=$1 AND t.deleted_at IS NULL ORDER BY 6 DESC, 5`, tc.TenantID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, name, kind, spec, branch string
			var clients, checkins, workouts int
			if err := rows.Scan(&id, &name, &kind, &spec, &branch, &clients, &checkins, &workouts); err != nil {
				rows.Close()
				return err
			}
			trainerPerf = append(trainerPerf, map[string]any{"id": id, "name": name, "kind": kind, "specialization": spec, "branch": branch, "clients": clients, "checkins_30d": checkins, "workouts_30d": workouts})
		}
		rows.Close()

		// Top members by attendance (30d)
		topMembers := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT c.id, u.full_name, COUNT(*), MAX(a.check_in_at)
			FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id JOIN platform.users u ON u.id=c.user_id
			WHERE a.tenant_id=$1 AND a.client_id = ANY($2) AND a.check_in_at >= now() - interval '30 days' GROUP BY c.id, u.full_name ORDER BY 3 DESC LIMIT 8`, tc.TenantID, ids)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, name string
			var cnt int
			var last time.Time
			if rows.Scan(&id, &name, &cnt, &last) == nil {
				topMembers = append(topMembers, map[string]any{"id": id, "name": name, "checkins_30d": cnt, "last_checkin": last})
			}
		}
		rows.Close()

		sort.SliceStable(monthly, func(i, j int) bool { return false })
		resp = map[string]any{
			"summary": map[string]any{"total_revenue": round2(totalRevenue), "month_revenue": round2(monthRevenue), "outstanding_amount": round2(outstanding), "outstanding_count": outstandingCount,
				"failed_payments": failedPayments, "active_memberships": activeMemberships, "renewals_due_30d": renewalsDue, "total_members": len(ids)},
			"monthly": monthly, "attendance_monthly": attendanceMonthly, "membership_status": memStatus, "revenue_by_plan": byPlan,
			"outstanding_invoices": outstandingList, "trainer_performance": trainerPerf, "top_members": topMembers, "scope": map[bool]string{true: "all", false: "restricted"}[sc.ViewAll],
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

// ---------- staff message threads + announcements ----------

func (s *Server) handleStaffThreads(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		ids, _, err := s.scopedClientsTx(r.Context(), tx, tc)
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT c.id::text, u.full_name, COALESCE(c.goal,''), COALESCE(m.body,''), m.created_at, COALESCE(su.full_name,''),
			(SELECT COUNT(*) FROM fitness.messages mm WHERE mm.client_id=c.id AND mm.to_user_id=$3 AND mm.read_at IS NULL)
			FROM fitness.clients c JOIN platform.users u ON u.id=c.user_id
			LEFT JOIN LATERAL (SELECT body, created_at, from_user_id FROM fitness.messages WHERE client_id=c.id ORDER BY created_at DESC LIMIT 1) m ON true
			LEFT JOIN platform.users su ON su.id=m.from_user_id
			WHERE c.tenant_id=$1 AND c.deleted_at IS NULL AND c.id = ANY($2)
			ORDER BY m.created_at DESC NULLS LAST, u.full_name LIMIT 100`, tc.TenantID, ids, u.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid, name, goal, lastBody, lastSender string
			var lastAt *time.Time
			var unread int
			if err := rows.Scan(&cid, &name, &goal, &lastBody, &lastAt, &lastSender, &unread); err != nil {
				return err
			}
			list = append(list, map[string]any{"client_id": cid, "name": name, "goal": goal, "last_message": lastBody, "last_message_at": lastAt, "last_sender": lastSender, "unread": unread})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"threads": list})
}

func (s *Server) handleCreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		Audience string `json:"audience"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)
	audience := valOr(req.Audience, "clients")
	if len(title) < 2 || len(body) < 2 {
		writeErr(w, fail(400, "Title and message are required."))
		return
	}
	if len(title) > 120 || len(body) > 2000 {
		writeErr(w, fail(400, "Title must be under 120 characters and message under 2000 characters."))
		return
	}
	if audience != "clients" && audience != "trainers" && audience != "all" {
		writeErr(w, fail(400, "Audience must be clients, trainers or all."))
		return
	}
	var annID uuid.UUID
	var recipients []uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.announcements (tenant_id, sender_id, title, body, audience) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			tc.TenantID, u.ID, title, body, audience).Scan(&annID); err != nil {
			return err
		}
		if audience == "clients" || audience == "all" {
			ids, _, err := s.scopedClientsTx(r.Context(), tx, tc)
			if err != nil {
				return err
			}
			rows, err := tx.Query(r.Context(), `SELECT user_id FROM fitness.clients WHERE tenant_id=$1 AND id = ANY($2)`, tc.TenantID, ids)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				if rows.Scan(&id) == nil {
					recipients = append(recipients, id)
				}
			}
			rows.Close()
		}
		if audience == "trainers" || audience == "all" {
			rows, err := tx.Query(r.Context(), `SELECT user_id FROM fitness.trainers WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active'`, tc.TenantID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				if rows.Scan(&id) == nil {
					recipients = append(recipients, id)
				}
			}
			rows.Close()
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	seen := map[uuid.UUID]bool{}
	for _, uid := range recipients {
		if seen[uid] {
			continue
		}
		seen[uid] = true
		_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "announcement", Title: title, Body: body, Link: "/app?gym=" + tc.Slug, DedupeKey: "announcement:" + annID.String()})
	}
	s.auditReq(r, &tc.TenantID, "announcement.sent", "announcement", annID.String(), map[string]any{"audience": audience, "recipients": len(seen)})
	writeJSON(w, 201, map[string]any{"id": annID.String(), "recipients": len(seen)})
}

var _ = fmt.Sprint
var _ = chi.URLParam
