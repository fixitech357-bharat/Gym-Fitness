package httpapi

import (
	"context"
	"crypto/tls"
	"database/sql"
	"log"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

type NotifyInput struct {
	UserID    uuid.UUID
	TenantID  *uuid.UUID
	Type      string
	Title     string
	Body      string
	Link      string
	DedupeKey string
}

// notify creates an in-app notification and queues channel deliveries.
// It is idempotent when DedupeKey is provided (same user + dedupe key is skipped).
func (s *Server) notify(ctx context.Context, in NotifyInput) error {
	var dedupe *string
	if in.DedupeKey != "" {
		dedupe = &in.DedupeKey
	}
	var nid uuid.UUID
	err := s.db.Admin.QueryRow(ctx, `INSERT INTO platform.notifications
		(user_id, tenant_id, type, title, body, link, dedupe_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (user_id, dedupe_key) WHERE dedupe_key IS NOT NULL DO NOTHING
		RETURNING id`, in.UserID, in.TenantID, in.Type, in.Title, in.Body, nullStr(in.Link), dedupe).Scan(&nid)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	// In-app delivery is immediate.
	_, _ = s.db.Admin.Exec(ctx, `INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, sent_at)
		VALUES ($1,'in_app','sent','internal',$2,now())`, nid, in.UserID.String())

	var email, sms, push bool
	var userEmail, phone sql.NullString
	_ = s.db.Admin.QueryRow(ctx, `SELECT email, phone FROM platform.users WHERE id=$1`, in.UserID).Scan(&userEmail, &phone)
	_ = s.db.Admin.QueryRow(ctx, `SELECT email_notifications, sms_notifications, push_notifications FROM fitness.user_preferences WHERE user_id=$1`, in.UserID).Scan(&email, &sms, &push)
	if !email && !sms && !push {
		email, sms, push = true, false, true // defaults when no preference row exists
	}
	// Email
	if email && userEmail.Valid && s.cfg.SMTPConfigured() {
		_, _ = s.db.Admin.Exec(ctx, `INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient)
			VALUES ($1,'email','queued','smtp',$2)`, nid, userEmail.String)
	} else {
		_, _ = s.db.Admin.Exec(ctx, `INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, error)
			VALUES ($1,'email','skipped','smtp',$2,$3)`, nid, userEmail.String, skipReason(email, s.cfg.SMTPConfigured()))
	}
	// SMS gateway is not configured in this deployment; the outbox records the intent.
	smsRecipient := ""
	if phone.Valid {
		smsRecipient = phone.String
	}
	smsStatus, smsErr := "skipped", "provider_not_configured"
	if !sms {
		smsErr = "user_disabled"
	}
	_, _ = s.db.Admin.Exec(ctx, `INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, error)
		VALUES ($1,'sms',$2,'sms_gateway',$3,$4)`, nid, smsStatus, smsRecipient, smsErr)
	// Push (FCM) is queued for a future mobile build; no device tokens yet.
	pushStatus, pushErr := "skipped", "provider_not_configured"
	if !push {
		pushErr = "user_disabled"
	}
	_, _ = s.db.Admin.Exec(ctx, `INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, error)
		VALUES ($1,'push',$2,'fcm',$3,$4)`, nid, pushStatus, in.UserID.String(), pushErr)
	return nil
}

func skipReason(enabled, configured bool) string {
	if !enabled {
		return "user_disabled"
	}
	if !configured {
		return "provider_not_configured"
	}
	return ""
}

// processDeliveries sends queued email notifications through SMTP when configured.
func (s *Server) processDeliveries(ctx context.Context) {
	if !s.cfg.SMTPConfigured() {
		return
	}
	s.jobMu.Lock()
	defer s.jobMu.Unlock()
	rows, err := s.db.Admin.Query(ctx, `SELECT d.id, u.email, u.full_name, n.title, n.body
		FROM platform.notification_deliveries d
		JOIN platform.notifications n ON n.id=d.notification_id
		JOIN platform.users u ON u.id=n.user_id
		WHERE d.channel='email' AND d.status='queued' ORDER BY d.created_at LIMIT 20`)
	if err != nil {
		log.Printf("delivery query: %v", err)
		return
	}
	type job struct {
		id          uuid.UUID
		email, name string
		title, body string
	}
	var jobs []job
	for rows.Next() {
		var j job
		if err := rows.Scan(&j.id, &j.email, &j.name, &j.title, &j.body); err == nil {
			jobs = append(jobs, j)
		}
	}
	rows.Close()
	for _, j := range jobs {
		if err := s.sendSMTP(j.email, j.name, j.title, j.body); err != nil {
			_, _ = s.db.Admin.Exec(ctx, `UPDATE platform.notification_deliveries SET status='failed', error=$2 WHERE id=$1`, j.id, err.Error())
			continue
		}
		_, _ = s.db.Admin.Exec(ctx, `UPDATE platform.notification_deliveries SET status='sent', sent_at=now(), error=NULL WHERE id=$1`, j.id)
	}
}

func (s *Server) sendSMTP(to, name, subject, body string) error {
	addr := s.cfg.SMTPHost + ":" + s.cfg.SMTPPort
	auth := smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPass, s.cfg.SMTPHost)
	msg := "From: " + s.cfg.SMTPFrom + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" +
		"Hi " + name + ",\r\n\r\n" + body + "\r\n\r\n- JourneyFitDaily\r\n"
	c, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.cfg.SMTPHost}); err != nil {
			return err
		}
	}
	if ok, _ := c.Extension("AUTH"); ok {
		if err := c.Auth(auth); err != nil {
			return err
		}
	}
	if err := c.Mail(s.cfg.SMTPFrom); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write([]byte(msg)); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// ---------- shared notification endpoints ----------

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var items []map[string]any
	unread := 0
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, COALESCE(tenant_id::text,''), type, title, body, COALESCE(link,''), is_read, created_at
			FROM platform.notifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT 60`, u.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, tid, typ, title, body, link string
			var read bool
			var created time.Time
			if err := rows.Scan(&id, &tid, &typ, &title, &body, &link, &read, &created); err != nil {
				return err
			}
			if !read {
				unread++
			}
			items = append(items, map[string]any{"id": id, "tenant_id": tid, "type": typ, "title": title, "body": body, "link": link, "is_read": read, "created_at": created})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []map[string]any{}
	}
	writeJSON(w, 200, map[string]any{"notifications": items, "unread": unread})
}

func (s *Server) handleReadNotification(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE platform.notifications SET is_read=true, read_at=now() WHERE id=$1 AND user_id=$2`, id, u.ID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleReadAllNotifications(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID}, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE platform.notifications SET is_read=true, read_at=now() WHERE user_id=$1 AND is_read=false`, u.ID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func notifLinkForType(typ string) string {
	switch typ {
	case "membership_expiry", "membership_frozen", "membership_cancelled", "payment_due", "payment_receipt":
		return "/app/membership"
	case "workout_reminder", "workout_feedback", "workout_assigned":
		return "/app/workouts"
	case "diet_assigned", "nutrition_reminder":
		return "/app/nutrition"
	case "message":
		return "/app/messages"
	default:
		return "/app"
	}
}

func (s *Server) notifyAllStaff(ctx context.Context, tenantID uuid.UUID, typ, title, body, link, dedupeSuffix string) {
	rows, err := s.db.Admin.Query(ctx, `SELECT DISTINCT ur.user_id FROM platform.user_roles ur WHERE ur.tenant_id=$1`, tenantID)
	if err != nil {
		return
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		_ = s.notify(ctx, NotifyInput{UserID: id, TenantID: &tenantID, Type: typ, Title: title, Body: body, Link: link, DedupeKey: dedupeSuffix + ":" + id.String()})
	}
}

func channelSummary(ctx context.Context, s *Server) map[string]int {
	out := map[string]int{}
	rows, err := s.db.Admin.Query(ctx, `SELECT channel, COUNT(*) FROM platform.notification_deliveries GROUP BY channel`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var ch string
		var n int
		if rows.Scan(&ch, &n) == nil {
			out[ch] = n
		}
	}
	return out
}

var _ = strings.TrimSpace
