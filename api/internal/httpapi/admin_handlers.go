package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	resp := map[string]any{}

	var totalProducts, activeProducts, totalTenants, activeTenants, pendingTenants, suspendedTenants int
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_active) FROM platform.products`).Scan(&totalProducts, &activeProducts)
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='active'), COUNT(*) FILTER (WHERE status='pending'), COUNT(*) FILTER (WHERE status='suspended') FROM platform.tenants WHERE deleted_at IS NULL`).
		Scan(&totalTenants, &activeTenants, &pendingTenants, &suspendedTenants)
	var totalUsers, activeUsers, newUsers int
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='active'), COUNT(*) FILTER (WHERE created_at >= $1)
		FROM platform.users WHERE deleted_at IS NULL`, monthStart).Scan(&totalUsers, &activeUsers, &newUsers)
	var gymSubs, individualSubs, subscriptions int
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE audience='gym'), COUNT(*) FILTER (WHERE audience='individual')
		FROM platform.subscriptions WHERE status IN ('active','trialing')`).Scan(&subscriptions, &gymSubs, &individualSubs)
	var mrrGym, mrrInd, mrr float64
	_ = s.db.Admin.QueryRow(ctx, `SELECT
		COALESCE(SUM(CASE WHEN audience='gym' THEN amount / CASE billing_cycle WHEN 'yearly' THEN 12 WHEN 'quarterly' THEN 3 ELSE 1 END ELSE 0 END),0)::float8,
		COALESCE(SUM(CASE WHEN audience='individual' THEN amount / CASE billing_cycle WHEN 'yearly' THEN 12 WHEN 'quarterly' THEN 3 ELSE 1 END ELSE 0 END),0)::float8
		FROM platform.subscriptions WHERE status IN ('active','trialing')`).Scan(&mrrGym, &mrrInd)
	mrr = round2(mrrGym + mrrInd)
	var revSaas, revMemberships, revIndividual, revTotal, revMonth float64
	_ = s.db.Admin.QueryRow(ctx, `SELECT
		COALESCE(SUM(CASE WHEN reference_type='subscription' AND tenant_id IS NOT NULL THEN total ELSE 0 END),0)::float8,
		COALESCE(SUM(CASE WHEN reference_type='membership' THEN total ELSE 0 END),0)::float8,
		COALESCE(SUM(CASE WHEN reference_type='subscription' AND tenant_id IS NULL THEN total ELSE 0 END),0)::float8,
		COALESCE(SUM(total),0)::float8
		FROM platform.invoices WHERE status='paid'`).Scan(&revSaas, &revMemberships, &revIndividual, &revTotal)
	_ = s.db.Admin.QueryRow(ctx, `SELECT COALESCE(SUM(total),0)::float8 FROM platform.invoices WHERE status='paid' AND paid_at >= $1`, monthStart).Scan(&revMonth)
	var outstanding float64
	var outstandingCount, failedPayments int
	var failedAmount float64
	_ = s.db.Admin.QueryRow(ctx, `SELECT COALESCE(SUM(total),0)::float8, COUNT(*) FROM platform.invoices WHERE status IN ('pending','failed')`).Scan(&outstanding, &outstandingCount)
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(amount),0)::float8 FROM platform.payments WHERE status='failed' AND created_at >= now() - interval '30 days'`).Scan(&failedPayments, &failedAmount)

	// Monthly series (last 12 months)
	revByMonth, newUsersByMonth, newTenantsByMonth := map[string]float64{}, map[string]int{}, map[string]int{}
	collectMonth := func(q string, dest map[string]float64) {
		rows, err := s.db.Admin.Query(ctx, q, monthStart.AddDate(0, -11, 0))
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var v float64
			if rows.Scan(&k, &v) == nil {
				dest[k] = v
			}
		}
	}
	collectMonth(`SELECT to_char(paid_at,'YYYY-MM'), COALESCE(SUM(total),0)::float8 FROM platform.invoices WHERE status='paid' AND paid_at >= $1 GROUP BY 1`, revByMonth)
	collectInt := func(q string, dest map[string]int) {
		rows, err := s.db.Admin.Query(ctx, q, monthStart.AddDate(0, -11, 0))
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if rows.Scan(&k, &v) == nil {
				dest[k] = v
			}
		}
	}
	collectInt(`SELECT to_char(created_at,'YYYY-MM'), COUNT(*) FROM platform.users WHERE deleted_at IS NULL AND created_at >= $1 GROUP BY 1`, newUsersByMonth)
	collectInt(`SELECT to_char(created_at,'YYYY-MM'), COUNT(*) FROM platform.tenants WHERE deleted_at IS NULL AND created_at >= $1 GROUP BY 1`, newTenantsByMonth)
	monthly := []map[string]any{}
	for i := 11; i >= 0; i-- {
		m := monthStart.AddDate(0, -i, 0)
		k := monthKey(m)
		monthly = append(monthly, map[string]any{"month": monthLabel(m), "key": k, "revenue": round2(revByMonth[k]), "new_users": newUsersByMonth[k], "new_tenants": newTenantsByMonth[k]})
	}

	// Revenue by gym / tenant performance
	tenantPerf := []map[string]any{}
	rows, err := s.db.Admin.Query(ctx, `SELECT t.id, t.name, t.slug, t.status, COALESCE(s.plan_name,''), COALESCE(s.status,''), COALESCE(s.mrr,0)::float8, COALESCE(rev.total,0)::float8, COALESCE(mc.cnt,0), COALESCE(t.city,'')
		FROM platform.tenants t
		LEFT JOIN LATERAL (SELECT p.name AS plan_name, s.status, s.amount / CASE s.billing_cycle WHEN 'yearly' THEN 12 WHEN 'quarterly' THEN 3 ELSE 1 END AS mrr
			FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id WHERE s.tenant_id=t.id AND s.audience='gym' ORDER BY s.created_at DESC LIMIT 1) s ON true
		LEFT JOIN LATERAL (SELECT SUM(i.total) AS total FROM platform.invoices i WHERE i.tenant_id=t.id AND i.status='paid') rev ON true
		LEFT JOIN LATERAL (SELECT COUNT(*) AS cnt FROM fitness.clients c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL) mc ON true
		WHERE t.deleted_at IS NULL ORDER BY 8 DESC NULLS LAST, 9 DESC LIMIT 20`)
	if err == nil {
		for rows.Next() {
			var id, name, slug, status, planName, subStatus, city string
			var mrrVal, rev float64
			var members int
			if rows.Scan(&id, &name, &slug, &status, &planName, &subStatus, &mrrVal, &rev, &members, &city) == nil {
				tenantPerf = append(tenantPerf, map[string]any{"id": id, "name": name, "slug": slug, "status": status, "plan_name": planName, "subscription_status": subStatus, "mrr": round2(mrrVal), "revenue": round2(rev), "members": members, "city": city})
			}
		}
		rows.Close()
	}

	// Upcoming renewals
	renewals := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT s.id, COALESCE(t.name,''), p.name, s.billing_cycle, s.amount::float8, s.current_period_end, s.status
		FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id LEFT JOIN platform.tenants t ON t.id=s.tenant_id
		WHERE s.status IN ('active','trialing') AND s.current_period_end BETWEEN now() AND now() + interval '30 days' ORDER BY s.current_period_end LIMIT 10`)
	if err == nil {
		for rows.Next() {
			var id, tenantName, planName, cycle, status string
			var amount float64
			var end time.Time
			if rows.Scan(&id, &tenantName, &planName, &cycle, &amount, &end, &status) == nil {
				renewals = append(renewals, map[string]any{"id": id, "tenant_name": tenantName, "plan_name": planName, "billing_cycle": cycle, "amount": amount, "current_period_end": end, "status": status})
			}
		}
		rows.Close()
	}

	// Recent pending tenants
	pendingList := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT id, name, slug, status, COALESCE(city,''), COALESCE(email,''), created_at FROM platform.tenants WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 6`)
	if err == nil {
		for rows.Next() {
			var id, name, slug, status, city, email string
			var created time.Time
			if rows.Scan(&id, &name, &slug, &status, &city, &email, &created) == nil {
				pendingList = append(pendingList, map[string]any{"id": id, "name": name, "slug": slug, "status": status, "city": city, "email": email, "created_at": created})
			}
		}
		rows.Close()
	}

	// Recent failed payments
	failedList := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT p.id, i.number, COALESCE(i.description,''), p.amount::float8, p.provider, COALESCE(p.failure_reason,''), p.created_at, COALESCE(t.name,''), COALESCE(u.full_name,'')
		FROM platform.payments p JOIN platform.invoices i ON i.id=p.invoice_id LEFT JOIN platform.tenants t ON t.id=p.tenant_id LEFT JOIN platform.users u ON u.id=p.user_id
		WHERE p.status='failed' ORDER BY p.created_at DESC LIMIT 8`)
	if err == nil {
		for rows.Next() {
			var id, number, desc, provider, reason, tenantName, payer string
			var amount float64
			var created time.Time
			if rows.Scan(&id, &number, &desc, &amount, &provider, &reason, &created, &tenantName, &payer) == nil {
				failedList = append(failedList, map[string]any{"id": id, "invoice_number": number, "description": desc, "amount": amount, "provider": provider, "reason": reason, "created_at": created, "tenant_name": tenantName, "payer": payer})
			}
		}
		rows.Close()
	}

	// Notification stats
	notifStats := map[string]int{"total": 0, "in_app": 0, "email_sent": 0, "email_queued": 0, "email_skipped": 0, "sms_skipped": 0, "push_skipped": 0, "failed": 0}
	notifTotal := 0
	_ = s.db.Admin.QueryRow(ctx, `SELECT COUNT(*) FROM platform.notifications`).Scan(&notifTotal)
	notifStats["total"] = notifTotal
	dRows, derr := s.db.Admin.Query(ctx, `SELECT channel, status, COUNT(*) FROM platform.notification_deliveries GROUP BY channel, status`)
	if derr == nil {
		for dRows.Next() {
			var ch, st string
			var n int
			if dRows.Scan(&ch, &st, &n) == nil {
				if ch == "in_app" {
					notifStats["in_app"] += n
				} else if ch == "email" {
					switch st {
					case "sent":
						notifStats["email_sent"] += n
					case "queued":
						notifStats["email_queued"] += n
					default:
						notifStats["email_skipped"] += n
					}
				} else if ch == "sms" {
					notifStats["sms_skipped"] += n
				} else if ch == "push" {
					notifStats["push_skipped"] += n
				}
				if st == "failed" {
					notifStats["failed"] += n
				}
			}
		}
		dRows.Close()
	}

	// System health
	var dbSizeMB, apiLatencyMS float64
	pingStart := time.Now()
	pingErr := s.db.Admin.Ping(ctx)
	apiLatencyMS = float64(time.Since(pingStart).Microseconds()) / 1000
	_ = s.db.Admin.QueryRow(ctx, `SELECT ROUND(pg_database_size(current_database()) / 1048576.0, 2)::float8`).Scan(&dbSizeMB)
	var storageBytes int64
	_ = filepath.Walk(s.cfg.UploadDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			storageBytes += info.Size()
		}
		return nil
	})
	recentAudit := []map[string]any{}
	aRows, aerr := s.db.Admin.Query(ctx, `SELECT id, COALESCE(actor_email,''), action, COALESCE(entity_type,''), COALESCE(entity_id,''), created_at FROM platform.audit_logs ORDER BY created_at DESC LIMIT 8`)
	if aerr == nil {
		for aRows.Next() {
			var id, email, action, etype, eid string
			var created time.Time
			if aRows.Scan(&id, &email, &action, &etype, &eid, &created) == nil {
				recentAudit = append(recentAudit, map[string]any{"id": id, "actor_email": email, "action": action, "entity_type": etype, "entity_id": eid, "created_at": created})
			}
		}
		aRows.Close()
	}

	resp["metrics"] = map[string]any{
		"total_products": totalProducts, "active_products": activeProducts, "total_tenants": totalTenants, "active_tenants": activeTenants, "pending_tenants": pendingTenants, "suspended_tenants": suspendedTenants,
		"total_users": totalUsers, "active_users": activeUsers, "new_users_this_month": newUsers, "active_subscriptions": subscriptions, "gym_subscriptions": gymSubs, "individual_subscriptions": individualSubs,
		"mrr": mrr, "arr": round2(mrr * 12), "mrr_gym": round2(mrrGym), "mrr_individual": round2(mrrInd), "revenue_total": round2(revTotal), "revenue_month": round2(revMonth),
		"revenue_saas": round2(revSaas), "revenue_memberships": round2(revMemberships), "revenue_individual": round2(revIndividual),
		"outstanding_amount": round2(outstanding), "outstanding_count": outstandingCount, "failed_payments_30d": failedPayments, "failed_amount_30d": round2(failedAmount),
	}
	resp["monthly"] = monthly
	resp["revenue_by_product"] = []map[string]any{
		{"product": "Gym SaaS subscriptions", "revenue": round2(revSaas), "mrr": round2(mrrGym)},
		{"product": "Gym membership payments", "revenue": round2(revMemberships), "mrr": 0},
		{"product": "Individual Pro subscriptions", "revenue": round2(revIndividual), "mrr": round2(mrrInd)},
	}
	resp["tenant_performance"] = tenantPerf
	resp["upcoming_renewals"] = renewals
	resp["recent_tenants"] = pendingList
	resp["failed_payments"] = failedList
	resp["notification_stats"] = notifStats
	resp["recent_audit"] = recentAudit
	resp["system_health"] = map[string]any{"api": map[bool]string{true: "ok", false: "degraded"}[pingErr == nil], "database": map[bool]string{true: "ok", false: "degraded"}[pingErr == nil],
		"api_latency_ms": round2(apiLatencyMS), "db_size_mb": dbSizeMB, "storage_mb": round2(float64(storageBytes) / 1048576), "email_configured": s.cfg.SMTPConfigured(), "razorpay_configured": s.cfg.RazorpayConfigured(), "environment": s.cfg.Env}
	writeJSON(w, 200, resp)
}

// ---------- tenants ----------

func (s *Server) handleAdminListTenants(w http.ResponseWriter, r *http.Request) {
	list := []map[string]any{}
	q := `SELECT t.id, t.name, t.slug, t.status, COALESCE(t.gym_type,''), COALESCE(t.city,''), COALESCE(t.state,''), COALESCE(t.email,''), COALESCE(t.phone,''), t.created_at, t.approved_at,
		COALESCE(s.plan_name,''), COALESCE(s.plan_code,''), COALESCE(s.status,''), COALESCE(s.billing_cycle,''), COALESCE(s.amount,0)::float8, COALESCE(s.end_at, t.created_at),
		COALESCE(mc.cnt,0), COALESCE(st.cnt,0), COALESCE(d.domain,'')
		FROM platform.tenants t
		LEFT JOIN LATERAL (SELECT p.name AS plan_name, p.code AS plan_code, s.status, s.billing_cycle, s.amount, s.current_period_end AS end_at
			FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id WHERE s.tenant_id=t.id AND s.audience='gym' ORDER BY s.created_at DESC LIMIT 1) s ON true
		LEFT JOIN LATERAL (SELECT COUNT(*) AS cnt FROM fitness.clients c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL) mc ON true
		LEFT JOIN LATERAL (SELECT COUNT(*) AS cnt FROM platform.tenant_memberships tm WHERE tm.tenant_id=t.id AND tm.status='active' AND tm.role_code <> 'gym_client') st ON true
		LEFT JOIN LATERAL (SELECT domain FROM platform.tenant_domains d WHERE d.tenant_id=t.id ORDER BY d.is_primary DESC, d.verified DESC LIMIT 1) d ON true
		WHERE t.deleted_at IS NULL`
	args := []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		q += fmt.Sprintf(` AND (t.name ILIKE $%d OR t.slug ILIKE $%d OR COALESCE(t.city,'') ILIKE $%d OR COALESCE(t.email,'') ILIKE $%d)`, len(args), len(args), len(args), len(args))
	}
	if st := r.URL.Query().Get("status"); st != "" {
		args = append(args, st)
		q += fmt.Sprintf(` AND t.status=$%d`, len(args))
	}
	q += ` ORDER BY t.created_at DESC LIMIT 200`
	rows, err := s.db.Admin.Query(r.Context(), q, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, slug, status, gymType, city, state, email, phone, planName, planCode, subStatus, cycle, domain string
		var created time.Time
		var approvedAt *time.Time
		var amount float64
		var periodEnd time.Time
		var members, staff int
		if err := rows.Scan(&id, &name, &slug, &status, &gymType, &city, &state, &email, &phone, &created, &approvedAt, &planName, &planCode, &subStatus, &cycle, &amount, &periodEnd, &members, &staff, &domain); err != nil {
			return
		}
		list = append(list, map[string]any{"id": id, "name": name, "slug": slug, "status": status, "gym_type": gymType, "city": city, "state": state, "email": email, "phone": phone,
			"created_at": created, "approved_at": approvedAt, "plan_name": planName, "plan_code": planCode, "subscription_status": subStatus, "billing_cycle": cycle, "amount": amount,
			"current_period_end": periodEnd, "members": members, "staff": staff, "domain": domain})
	}
	writeJSON(w, 200, map[string]any{"tenants": list})
}

func (s *Server) handleAdminGetTenant(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var name, slug, status, gymType, city, state, email, phone, country string
	var created time.Time
	var approvedAt *time.Time
	err = s.db.Admin.QueryRow(r.Context(), `SELECT name, slug, status, COALESCE(gym_type,''), COALESCE(city,''), COALESCE(state,''), COALESCE(email,''), COALESCE(phone,''), country, created_at, approved_at
		FROM platform.tenants WHERE id=$1 AND deleted_at IS NULL`, id).Scan(&name, &slug, &status, &gymType, &city, &state, &email, &phone, &country, &created, &approvedAt)
	if err != nil {
		writeErr(w, fail(404, "Gym not found."))
		return
	}
	tenant := map[string]any{"id": id, "name": name, "slug": slug, "status": status, "gym_type": gymType, "city": city, "state": state, "email": email, "phone": phone, "country": country, "created_at": created, "approved_at": approvedAt}
	var brand map[string]any
	var tagline, heroTitle, primary, secondary, accent, logo *string
	if err := s.db.Admin.QueryRow(r.Context(), `SELECT tagline, hero_title, primary_color, secondary_color, accent_color, logo_url FROM platform.branding_settings WHERE tenant_id=$1`, id).Scan(&tagline, &heroTitle, &primary, &secondary, &accent, &logo); err == nil {
		brand = map[string]any{"tagline": deref(tagline), "hero_title": deref(heroTitle), "primary_color": deref(primary), "secondary_color": deref(secondary), "accent_color": deref(accent), "logo_url": deref(logo)}
	}
	ownerName, ownerEmail, ownerPhone := "", "", ""
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT u.full_name, u.email, COALESCE(u.phone,'') FROM platform.tenant_memberships tm JOIN platform.users u ON u.id=tm.user_id WHERE tm.tenant_id=$1 AND tm.role_code='gym_owner' LIMIT 1`, id).Scan(&ownerName, &ownerEmail, &ownerPhone)
	owner := map[string]any{"full_name": ownerName, "email": ownerEmail, "phone": ownerPhone}

	subs := []map[string]any{}
	rows, _ := s.db.Admin.Query(r.Context(), `SELECT s.id, p.name, p.code, s.status, s.billing_cycle, s.amount::float8, s.current_period_start, s.current_period_end, s.trial_ends_at, s.created_at
		FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id WHERE s.tenant_id=$1 AND s.audience='gym' ORDER BY s.created_at DESC`, id)
	if rows != nil {
		for rows.Next() {
			var sid, pname, pcode, st, cycle string
			var amount float64
			var cps, cpe, created time.Time
			var trial *time.Time
			if rows.Scan(&sid, &pname, &pcode, &st, &cycle, &amount, &cps, &cpe, &trial, &created) == nil {
				subs = append(subs, map[string]any{"id": sid, "plan_name": pname, "plan_code": pcode, "status": st, "billing_cycle": cycle, "amount": amount, "current_period_start": cps, "current_period_end": cpe, "trial_ends_at": trial, "created_at": created})
			}
		}
		rows.Close()
	}
	domains := []map[string]any{}
	rows, _ = s.db.Admin.Query(r.Context(), `SELECT id, domain, is_primary, verified, ssl_status, verified_at FROM platform.tenant_domains WHERE tenant_id=$1 ORDER BY is_primary DESC`, id)
	if rows != nil {
		for rows.Next() {
			var did, domain, ssl string
			var primary, verified bool
			var verifiedAt *time.Time
			if rows.Scan(&did, &domain, &primary, &verified, &ssl, &verifiedAt) == nil {
				domains = append(domains, map[string]any{"id": did, "domain": domain, "is_primary": primary, "verified": verified, "ssl_status": ssl, "verified_at": verifiedAt})
			}
		}
		rows.Close()
	}
	var members, activeMembers, trainers, branches int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT (SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL),
		(SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active'),
		(SELECT COUNT(*) FROM fitness.trainers WHERE tenant_id=$1 AND deleted_at IS NULL),
		(SELECT COUNT(*) FROM fitness.branches WHERE tenant_id=$1 AND deleted_at IS NULL)`, id).Scan(&members, &activeMembers, &trainers, &branches)
	invoices := []InvoiceRow{}
	irows, _ := s.db.Admin.Query(r.Context(), invoiceSelect+` WHERE i.tenant_id=$1 ORDER BY i.issued_at DESC LIMIT 12`, id)
	if irows != nil {
		for irows.Next() {
			if inv, e := scanInvoice(irows); e == nil {
				invoices = append(invoices, *inv)
			}
		}
		irows.Close()
	}
	writeJSON(w, 200, map[string]any{"tenant": tenant, "branding": brand, "owner": owner, "subscriptions": subs, "domains": domains, "invoices": invoices,
		"usage": map[string]any{"members": members, "active_members": activeMembers, "trainers": trainers, "branches": branches}})
}

type adminCreateTenantReq struct {
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	OwnerName     string `json:"owner_name"`
	OwnerEmail    string `json:"owner_email"`
	OwnerPhone    string `json:"owner_phone"`
	OwnerPassword string `json:"owner_password"`
	PlanCode      string `json:"plan_code"`
	GymType       string `json:"gym_type"`
	City          string `json:"city"`
	State         string `json:"state"`
	PrimaryColor  string `json:"primary_color"`
}

func (s *Server) handleAdminCreateTenant(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	var req adminCreateTenantReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	ownerName := strings.TrimSpace(req.OwnerName)
	email := normalizeEmail(req.OwnerEmail)
	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	if slug == "" {
		slug = slugify(name)
	}
	if len(name) < 2 || len(ownerName) < 2 || !validEmail(email) {
		writeErr(w, fail(400, "Gym name, owner name and a valid owner email are required."))
		return
	}
	if !validSlug(slug) {
		writeErr(w, fail(400, "Slug must be 3-40 lowercase letters, numbers or hyphens."))
		return
	}
	planCode := valOr(req.PlanCode, "gym_growth")
	color := valOr(req.PrimaryColor, "#F97316")
	if !validHexColor(color) {
		color = "#F97316"
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "A user with this owner email already exists."))
		return
	}
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.tenants WHERE slug=$1)`, slug).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "That gym slug is already taken."))
		return
	}
	tempPassword := ""
	if req.OwnerPassword == "" {
		tempPassword = "Jfd@" + randomHex(3) + "1"
		req.OwnerPassword = tempPassword
	} else if !validPassword(req.OwnerPassword) {
		writeErr(w, fail(400, "Owner password must be at least 8 characters and include a letter and a number."))
		return
	}
	hash, err := bcryptHash(req.OwnerPassword)
	if err != nil {
		writeErr(w, err)
		return
	}
	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	var productID, planID uuid.UUID
	var trialDays int
	var priceMonthly float64
	if err := tx.QueryRow(r.Context(), `SELECT id FROM platform.products WHERE code='fitness'`).Scan(&productID); err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.QueryRow(r.Context(), `SELECT id, trial_days, price_monthly::float8 FROM platform.plans WHERE code=$1 AND audience='gym'`, planCode).Scan(&planID, &trialDays, &priceMonthly); err != nil {
		writeErr(w, fail(400, "Choose a valid gym plan."))
		return
	}
	var uid, tenantID, branchID uuid.UUID
	now := time.Now()
	if err := tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`, email, ownerName, nullStr(req.OwnerPhone), hash).Scan(&uid); err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.QueryRow(r.Context(), `INSERT INTO platform.tenants (product_id, name, slug, status, gym_type, email, phone, city, state, approved_at)
		VALUES ($1,$2,$3,'active',$4,$5,$6,$7,$8,now()) RETURNING id`, productID, name, slug, nullStr(valOr(req.GymType, "Fitness studio")), email, nullStr(req.OwnerPhone), nullStr(req.City), nullStr(req.State)).Scan(&tenantID); err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.branches (tenant_id, name, code, city, state, phone, email, opening_time, closing_time) VALUES ($1,'Main Branch','MAIN',$2,$3,$4,$5,'05:00','22:00') RETURNING id`,
		tenantID, nullStr(req.City), nullStr(req.State), nullStr(req.OwnerPhone), email).Scan(&branchID); err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.branding_settings (tenant_id, tagline, hero_title, hero_subtitle, about, primary_color, secondary_color, accent_color, contact_email, contact_phone, hero_image_url)
		VALUES ($1,'Train • Track • Transform',$2,'Personal training, group classes and a community that keeps you coming back.',$3,$4,'#0B1220',$4,$5,$6,'/images/gym-interior.jpg')`,
		tenantID, "Stronger every day at "+name, name+" is a modern fitness destination. Join expert-led workouts, personalised plans and a supportive community.", color, email, nullStr(req.OwnerPhone))
	if err != nil {
		writeErr(w, err)
		return
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code='gym_owner'`, uid, tenantID, branchID)
	_, _ = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,'gym_owner',$3,'active')`, tenantID, uid, branchID)
	_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.membership_plans (tenant_id, name, description, duration_months, price, features, sort_order) VALUES
		($1,'Monthly','Flexible month-to-month access to the gym floor.',1,999,'["Gym floor access","Group classes","Locker access"]',1),
		($1,'Quarterly','Three months of training with a lower monthly rate.',3,2499,'["Everything in Monthly","One fitness assessment","Priority class booking"]',2),
		($1,'Annual','Best value for a full year of consistent training.',12,7999,'["Everything in Quarterly","Two personal training sessions","Freeze up to 15 days"]',3)`, tenantID)
	_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.offers (tenant_id, code, name, discount_type, discount_value, valid_from, valid_until, is_active) VALUES ($1,'WELCOME10','Welcome offer','percent',10,CURRENT_DATE,CURRENT_DATE+365,true)`, tenantID)
	domain := slug + "." + s.cfg.RootDomain
	ssl := "active"
	if strings.Contains(s.cfg.RootDomain, "localhost") {
		ssl = "local"
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO platform.tenant_domains (tenant_id, domain, is_primary, verified, verification_token, verified_at, ssl_status) VALUES ($1,$2,true,true,$3,now(),$4)`, tenantID, domain, randomHex(12), ssl)
	status, amount, periodEnd := "trialing", 0.0, now.AddDate(0, 0, trialDays)
	if trialDays <= 0 {
		status, amount, periodEnd = "active", priceMonthly, now.AddDate(0, 1, 0)
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO platform.subscriptions (tenant_id, user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end, trial_ends_at)
		VALUES ($1,$2,$3,'gym',$4,'monthly',$5,$6,$6,$7,$8)`, tenantID, uid, planID, status, amount, now, periodEnd, periodEnd)
	_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), &tenantID, &actor.ID, actor.Email, "admin.tenant_created", "tenant", tenantID.String(), map[string]any{"name": name, "slug": slug, "owner": email, "plan": planCode}, clientIP(r))
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tenantID, Type: "welcome", Title: "Your gym workspace is ready", Body: "JourneyFitDaily created the workspace for " + name + ". You can now log in and configure your gym.", Link: "/gym/" + slug + "/dashboard", DedupeKey: "gym_welcome"})
	writeJSON(w, 201, map[string]any{"tenant_id": tenantID.String(), "slug": slug, "owner_user_id": uid.String(), "temp_password": tempPassword})
}

func (s *Server) handleAdminTenantStatus(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Status != "active" && req.Status != "suspended" && req.Status != "pending" && req.Status != "inactive" {
		writeErr(w, fail(400, "Invalid tenant status."))
		return
	}
	var name string
	err = s.db.Admin.QueryRow(r.Context(), `SELECT name FROM platform.tenants WHERE id=$1 AND deleted_at IS NULL`, id).Scan(&name)
	if err != nil {
		writeErr(w, fail(404, "Gym not found."))
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.tenants SET status=$2, approved_at=CASE WHEN $2='active' THEN COALESCE(approved_at, now()) ELSE approved_at END, updated_at=now() WHERE id=$1`, id, req.Status)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), &id, &actor.ID, actor.Email, "admin.tenant_status_changed", "tenant", id.String(), map[string]any{"name": name, "from": "changed", "to": req.Status, "reason": req.Reason}, clientIP(r))
	msg := "Your gym account status is now " + req.Status + "."
	if req.Status == "active" {
		msg = "Your gym account was approved and is now live."
	} else if req.Status == "suspended" {
		msg = "Your gym account was suspended. Contact platform support for details."
		if req.Reason != "" {
			msg += " Reason: " + req.Reason
		}
	}
	for _, ownerID := range s.tenantOwnerIDs(r.Context(), id) {
		_ = s.notify(r.Context(), NotifyInput{UserID: ownerID, TenantID: &id, Type: "tenant_status", Title: "Gym account "+req.Status, Body: msg, Link: "/gym/" + s.tenantSlug(r.Context(), id) + "/dashboard/settings"})
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": req.Status})
}

// ---------- users ----------

func (s *Server) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	q := `SELECT u.id, u.full_name, u.email, COALESCE(u.phone,''), u.status, u.created_at, u.last_login_at,
		COALESCE((SELECT string_agg(DISTINCT r.name, ', ') FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id),''),
		COALESCE((SELECT string_agg(DISTINCT r.code, ', ') FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id),''),
		COALESCE((SELECT string_agg(DISTINCT t.name, ', ') FROM platform.tenant_memberships tm JOIN platform.tenants t ON t.id=tm.tenant_id WHERE tm.user_id=u.id AND tm.status='active'),'')
		FROM platform.users u WHERE 1=1`
	args := []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		q += fmt.Sprintf(` AND (u.full_name ILIKE $%d OR u.email ILIKE $%d OR COALESCE(u.phone,'') ILIKE $%d)`, len(args), len(args), len(args))
	}
	if st := r.URL.Query().Get("status"); st != "" {
		args = append(args, st)
		q += fmt.Sprintf(` AND u.status=$%d`, len(args))
	}
	if role := r.URL.Query().Get("role"); role != "" {
		args = append(args, role)
		q += fmt.Sprintf(` AND EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles rr ON rr.id=ur.role_id WHERE ur.user_id=u.id AND rr.code=$%d)`, len(args))
	}
	q += ` ORDER BY u.created_at DESC LIMIT 300`
	rows, err := s.db.Admin.Query(r.Context(), q, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, name, email, phone, status, roles, roleCodes, gyms string
		var created time.Time
		var lastLogin *time.Time
		if err := rows.Scan(&id, &name, &email, &phone, &status, &created, &lastLogin, &roles, &roleCodes, &gyms); err != nil {
			return
		}
		list = append(list, map[string]any{"id": id, "full_name": name, "email": email, "phone": phone, "status": status, "created_at": created, "last_login_at": lastLogin, "roles": roles, "role_codes": roleCodes, "gyms": gyms})
	}
	writeJSON(w, 200, map[string]any{"users": list})
}

func (s *Server) handleAdminGetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var name, email, phone, status string
	var created time.Time
	var lastLogin *time.Time
	err = s.db.Admin.QueryRow(r.Context(), `SELECT full_name, email, COALESCE(phone,''), status, created_at, last_login_at FROM platform.users WHERE id=$1`, id).Scan(&name, &email, &phone, &status, &created, &lastLogin)
	if err != nil {
		writeErr(w, fail(404, "User not found."))
		return
	}
	roles := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT r.code, r.name, r.scope, COALESCE(t.name,'') FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id LEFT JOIN platform.tenants t ON t.id=ur.tenant_id WHERE ur.user_id=$1 ORDER BY r.scope, r.name`, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	for rows.Next() {
		var code, rname, scope, tenant string
		if rows.Scan(&code, &rname, &scope, &tenant) == nil {
			roles = append(roles, map[string]any{"code": code, "name": rname, "scope": scope, "tenant": tenant})
		}
	}
	rows.Close()
	subs := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT s.id, p.name, s.audience, s.status, s.billing_cycle, s.amount::float8, s.current_period_end FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id WHERE s.user_id=$1 ORDER BY s.created_at DESC LIMIT 10`, id)
	if err == nil {
		for rows.Next() {
			var sid, pname, aud, st, cycle string
			var amount float64
			var end time.Time
			if rows.Scan(&sid, &pname, &aud, &st, &cycle, &amount, &end) == nil {
				subs = append(subs, map[string]any{"id": sid, "plan_name": pname, "audience": aud, "status": st, "billing_cycle": cycle, "amount": amount, "current_period_end": end})
			}
		}
		rows.Close()
	}
	writeJSON(w, 200, map[string]any{"user": map[string]any{"id": id, "full_name": name, "email": email, "phone": phone, "status": status, "created_at": created, "last_login_at": lastLogin}, "roles": roles, "subscriptions": subs})
}

// handleAdminGetUserProgress returns a user's meals, photos, workouts and measurements for admins.
func (s *Server) handleAdminGetUserProgress(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var name, email string
	if err := s.db.Admin.QueryRow(r.Context(), `SELECT full_name, email FROM platform.users WHERE id=$1`, id).Scan(&name, &email); err != nil {
		writeErr(w, fail(404, "User not found."))
		return
	}
	measurements := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id::text, COALESCE(weight_kg,0)::float8, COALESCE(body_fat_pct,0)::float8, COALESCE(waist_cm,0)::float8, COALESCE(bmi,0)::float8, COALESCE(notes,''), recorded_at
		FROM fitness.measurements WHERE user_id=$1 ORDER BY recorded_at DESC LIMIT 24`, id)
	if err == nil {
		for rows.Next() {
			var mid, notes string
			var weight, bodyFat, waist, bmi float64
			var at time.Time
			if rows.Scan(&mid, &weight, &bodyFat, &waist, &bmi, &notes, &at) == nil {
				measurements = append(measurements, map[string]any{"id": mid, "weight_kg": weight, "body_fat_pct": bodyFat, "waist_cm": waist, "bmi": bmi, "notes": notes, "recorded_at": at})
			}
		}
		rows.Close()
	}
	goals := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT id::text, title, goal_type, COALESCE(current_value,0)::float8, COALESCE(target_value,0)::float8, COALESCE(unit,''), COALESCE(to_char(target_date,'YYYY-MM-DD'),''), status
		FROM fitness.goals WHERE user_id=$1 ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END, created_at DESC LIMIT 20`, id)
	if err == nil {
		for rows.Next() {
			var gid, title, gtype, unit, targetDate, status string
			var cur, target float64
			if rows.Scan(&gid, &title, &gtype, &cur, &target, &unit, &targetDate, &status) == nil {
				goals = append(goals, map[string]any{"id": gid, "title": title, "goal_type": gtype, "current_value": cur, "target_value": target, "unit": unit, "target_date": targetDate, "status": status})
			}
		}
		rows.Close()
	}
	nutritionLogs := []map[string]any{}
	nutritionPhotos := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT id::text, to_char(log_date,'YYYY-MM-DD'), meal_type, food_name, COALESCE(quantity,0)::float8, COALESCE(unit,''), calories::float8, protein_g::float8, carbs_g::float8, fat_g::float8, COALESCE(notes,''), COALESCE(photo_url,''), created_at
		FROM fitness.nutrition_logs WHERE user_id=$1 ORDER BY log_date DESC, created_at DESC LIMIT 120`, id)
	if err == nil {
		for rows.Next() {
			var lid, ld, mtype, food, unit, notes, photo string
			var qty, c, p, cb, f float64
			var created time.Time
			if rows.Scan(&lid, &ld, &mtype, &food, &qty, &unit, &c, &p, &cb, &f, &notes, &photo, &created) == nil {
				item := map[string]any{"id": lid, "log_date": ld, "meal_type": mtype, "food_name": food, "quantity": qty, "unit": unit, "calories": c, "protein_g": p, "carbs_g": cb, "fat_g": f, "notes": notes, "photo_url": photo, "created_at": created}
				nutritionLogs = append(nutritionLogs, item)
				if photo != "" && len(nutritionPhotos) < 60 {
					nutritionPhotos = append(nutritionPhotos, item)
				}
			}
		}
		rows.Close()
	}
	nutritionDaily := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), COALESCE(SUM(calories),0)::float8, COALESCE(SUM(protein_g),0)::float8, COUNT(*)::int
		FROM fitness.nutrition_logs WHERE user_id=$1 AND log_date >= CURRENT_DATE - 29 GROUP BY 1 ORDER BY 1 DESC`, id)
	if err == nil {
		for rows.Next() {
			var d string
			var c, p float64
			var cnt int
			if rows.Scan(&d, &c, &p, &cnt) == nil {
				nutritionDaily = append(nutritionDaily, map[string]any{"date": d, "calories": c, "protein_g": p, "meal_count": cnt})
			}
		}
		rows.Close()
	}
	workouts := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT workout_name, duration_mins, calories_burned, completed_at FROM fitness.workout_logs WHERE user_id=$1 ORDER BY completed_at DESC LIMIT 12`, id)
	if err == nil {
		for rows.Next() {
			var wname string
			var dur, cal int
			var at time.Time
			if rows.Scan(&wname, &dur, &cal, &at) == nil {
				workouts = append(workouts, map[string]any{"workout_name": wname, "duration_mins": dur, "calories_burned": cal, "completed_at": at})
			}
		}
		rows.Close()
	}
	workoutCount, workoutMins, workoutCal := 0, 0, 0
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*)::int, COALESCE(SUM(duration_mins),0)::int, COALESCE(SUM(calories_burned),0)::int FROM fitness.workout_logs WHERE user_id=$1 AND completed_at >= now() - interval '30 days'`, id).Scan(&workoutCount, &workoutMins, &workoutCal)
	waterDaily := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), COALESCE(SUM(amount_ml),0)::int FROM fitness.hydration_logs WHERE user_id=$1 AND log_date >= CURRENT_DATE - 6 GROUP BY 1 ORDER BY 1 DESC`, id)
	if err == nil {
		for rows.Next() {
			var d string
			var ml int
			if rows.Scan(&d, &ml) == nil {
				waterDaily = append(waterDaily, map[string]any{"date": d, "water_ml": ml})
			}
		}
		rows.Close()
	}
	writeJSON(w, 200, map[string]any{"user": map[string]any{"id": id, "full_name": name, "email": email},
		"measurements": measurements, "goals": goals, "nutrition_logs": nutritionLogs, "nutrition_photos": nutritionPhotos, "nutrition_daily": nutritionDaily,
		"workouts": workouts, "workout_summary": map[string]any{"count": workoutCount, "duration_mins": workoutMins, "calories_burned": workoutCal}, "water_daily": waterDaily})
}

func (s *Server) handleAdminUserStatus(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Status != "active" && req.Status != "suspended" {
		writeErr(w, fail(400, "Status must be active or suspended."))
		return
	}
	if id == actor.ID {
		writeErr(w, fail(400, "You cannot change your own account status."))
		return
	}
	var email string
	if err := s.db.Admin.QueryRow(r.Context(), `SELECT email FROM platform.users WHERE id=$1 AND deleted_at IS NULL`, id).Scan(&email); err != nil {
		writeErr(w, fail(404, "User not found."))
		return
	}
	var isSuper bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.code='super_admin')`, id).Scan(&isSuper)
	if isSuper && req.Status == "suspended" {
		writeErr(w, fail(400, "Super Admin accounts cannot be suspended."))
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.users SET status=$2, updated_at=now() WHERE id=$1`, id, req.Status)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.user_status_changed", "user", id.String(), map[string]any{"email": email, "to": req.Status, "reason": req.Reason}, clientIP(r))
	if req.Status == "active" {
		_ = s.notify(r.Context(), NotifyInput{UserID: id, Type: "account_restored", Title: "Account restored", Body: "Your JourneyFitDaily account is active again. Welcome back!", Link: "/app"})
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": req.Status})
}

// ---------- subscriptions ----------

func (s *Server) handleAdminListSubscriptions(w http.ResponseWriter, r *http.Request) {
	q := `SELECT s.id, s.audience, s.status, s.billing_cycle, s.amount::float8, s.current_period_start, s.current_period_end, s.trial_ends_at, s.created_at,
		p.name, p.code, COALESCE(s.tenant_id::text,''), COALESCE(t.name,''), COALESCE(t.slug,''), COALESCE(s.user_id::text,''), COALESCE(u.full_name,''), COALESCE(u.email,'')
		FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id LEFT JOIN platform.tenants t ON t.id=s.tenant_id LEFT JOIN platform.users u ON u.id=s.user_id WHERE 1=1`
	args := []any{}
	if aud := r.URL.Query().Get("audience"); aud == "gym" || aud == "individual" {
		args = append(args, aud)
		q += fmt.Sprintf(` AND s.audience=$%d`, len(args))
	}
	if st := r.URL.Query().Get("status"); st != "" {
		args = append(args, st)
		q += fmt.Sprintf(` AND s.status=$%d`, len(args))
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		q += fmt.Sprintf(` AND (COALESCE(t.name,'') ILIKE $%d OR COALESCE(u.email,'') ILIKE $%d OR COALESCE(u.full_name,'') ILIKE $%d OR p.name ILIKE $%d)`, len(args), len(args), len(args), len(args))
	}
	q += ` ORDER BY s.created_at DESC LIMIT 300`
	rows, err := s.db.Admin.Query(r.Context(), q, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, audience, status, cycle, planName, planCode, tenantID, tenantName, tenantSlug, userID, userName, userEmail string
		var amount float64
		var cps, cpe, created time.Time
		var trialEnds *time.Time
		if err := rows.Scan(&id, &audience, &status, &cycle, &amount, &cps, &cpe, &trialEnds, &created, &planName, &planCode, &tenantID, &tenantName, &tenantSlug, &userID, &userName, &userEmail); err != nil {
			return
		}
		months := float64(cycleMonths(cycle))
		if months == 0 {
			months = 1
		}
		list = append(list, map[string]any{"id": id, "audience": audience, "status": status, "billing_cycle": cycle, "amount": amount, "mrr": round2(amount / months), "current_period_start": cps, "current_period_end": cpe,
			"trial_ends_at": trialEnds, "created_at": created, "plan_name": planName, "plan_code": planCode, "tenant_id": tenantID, "tenant_name": tenantName, "tenant_slug": tenantSlug, "user_id": userID, "user_name": userName, "user_email": userEmail})
	}
	writeJSON(w, 200, map[string]any{"subscriptions": list})
}

func (s *Server) handleAdminSubscriptionStatus(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	switch req.Status {
	case "active", "trialing", "past_due", "cancelled", "paused":
	default:
		writeErr(w, fail(400, "Invalid subscription status."))
		return
	}
	var tenantID, userID *uuid.UUID
	var planName string
	err = s.db.Admin.QueryRow(r.Context(), `SELECT s.tenant_id, s.user_id, p.name FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id WHERE s.id=$1`, id).Scan(&tenantID, &userID, &planName)
	if err != nil {
		writeErr(w, fail(404, "Subscription not found."))
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.subscriptions SET status=$2, cancelled_at=CASE WHEN $2='cancelled' THEN now() ELSE NULL END, updated_at=now() WHERE id=$1`, id, req.Status)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), tenantID, &actor.ID, actor.Email, "admin.subscription_status_changed", "subscription", id.String(), map[string]any{"plan": planName, "to": req.Status, "reason": req.Reason}, clientIP(r))
	if userID != nil {
		_ = s.notify(r.Context(), NotifyInput{UserID: *userID, TenantID: tenantID, Type: "subscription_status", Title: "Subscription updated", Body: "Your " + planName + " subscription is now " + req.Status + ".", Link: "/app/membership"})
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": req.Status})
}

// ---------- plans ----------

func (s *Server) handleAdminListPlans(w http.ResponseWriter, r *http.Request) {
	plans := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT `+planColumns+`,
		(SELECT COUNT(*) FROM platform.subscriptions s WHERE s.plan_id=platform.plans.id AND s.status IN ('active','trialing')) FROM platform.plans ORDER BY audience, sort_order, price_monthly`)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, code, name, audience, desc string
		var pm, pq, py float64
		var trial, sortOrder, subs int
		var features []byte
		var maxC, maxT, maxB *int
		var active bool
		if err := rows.Scan(&id, &code, &name, &audience, &desc, &pm, &pq, &py, &trial, &features, &maxC, &maxT, &maxB, &active, &sortOrder, &subs); err != nil {
			return
		}
		plans = append(plans, map[string]any{"id": id, "code": code, "name": name, "audience": audience, "description": desc, "price_monthly": pm, "price_quarterly": pq, "price_yearly": py,
			"trial_days": trial, "features": parseFeatures(features), "max_clients": maxC, "max_trainers": maxT, "max_branches": maxB, "is_active": active, "sort_order": sortOrder, "subscribers": subs})
	}
	writeJSON(w, 200, map[string]any{"plans": plans})
}

type adminPlanReq struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Audience       string   `json:"audience"`
	Description    string   `json:"description"`
	PriceMonthly   *float64 `json:"price_monthly"`
	PriceQuarterly *float64 `json:"price_quarterly"`
	PriceYearly    *float64 `json:"price_yearly"`
	TrialDays      *int     `json:"trial_days"`
	Features       []string `json:"features"`
	MaxClients     *int     `json:"max_clients"`
	MaxTrainers    *int     `json:"max_trainers"`
	MaxBranches    *int     `json:"max_branches"`
	IsActive       *bool    `json:"is_active"`
	SortOrder      *int     `json:"sort_order"`
}

func (s *Server) handleAdminCreatePlan(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	var req adminPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	code := slugify(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || len(name) < 2 {
		writeErr(w, fail(400, "Plan code and name are required."))
		return
	}
	if req.Audience != "gym" && req.Audience != "individual" {
		writeErr(w, fail(400, "Audience must be gym or individual."))
		return
	}
	pm, pq, py := 0.0, 0.0, 0.0
	if req.PriceMonthly != nil {
		pm = *req.PriceMonthly
	}
	if req.PriceQuarterly != nil {
		pq = *req.PriceQuarterly
	}
	if req.PriceYearly != nil {
		py = *req.PriceYearly
	}
	if pm < 0 || pq < 0 || py < 0 {
		writeErr(w, fail(400, "Prices cannot be negative."))
		return
	}
	trial := 0
	if req.TrialDays != nil && *req.TrialDays > 0 {
		trial = *req.TrialDays
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	features := req.Features
	if features == nil {
		features = []string{}
	}
	fj, _ := json.Marshal(features)
	var id uuid.UUID
	err := s.db.Admin.QueryRow(r.Context(), `INSERT INTO platform.plans (product_id, code, name, audience, description, price_monthly, price_quarterly, price_yearly, trial_days, features, max_clients, max_trainers, max_branches, is_active, sort_order)
		SELECT p.id, $1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,$10,$11,$12,$13,COALESCE($14,0) FROM platform.products p WHERE p.code='fitness' RETURNING id`,
		code, name, req.Audience, nullStr(req.Description), pm, pq, py, trial, string(fj), req.MaxClients, req.MaxTrainers, req.MaxBranches, active, req.SortOrder).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "plans_code_key") {
			writeErr(w, fail(409, "A plan with this code already exists."))
			return
		}
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.plan_created", "plan", id.String(), map[string]any{"code": code, "name": name, "audience": req.Audience}, clientIP(r))
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleAdminUpdatePlan(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req adminPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	var cur adminPlanReq
	var curCode, curName, curAud string
	var curDesc string
	var pm, pq, py float64
	var trial, sortOrder int
	var features []byte
	var maxC, maxT, maxB *int
	var active bool
	err = s.db.Admin.QueryRow(r.Context(), `SELECT code, name, audience, COALESCE(description,''), price_monthly::float8, price_quarterly::float8, price_yearly::float8, trial_days, features, max_clients, max_trainers, max_branches, is_active, sort_order
		FROM platform.plans WHERE id=$1`, id).Scan(&curCode, &curName, &curAud, &curDesc, &pm, &pq, &py, &trial, &features, &maxC, &maxT, &maxB, &active, &sortOrder)
	if err != nil {
		writeErr(w, fail(404, "Plan not found."))
		return
	}
	cur = adminPlanReq{Features: parseFeatures(features)}
	if n := strings.TrimSpace(req.Name); n != "" {
		curName = n
	}
	if req.Description != "" {
		curDesc = req.Description
	}
	if req.PriceMonthly != nil {
		if *req.PriceMonthly < 0 {
			writeErr(w, fail(400, "Price cannot be negative."))
			return
		}
		pm = *req.PriceMonthly
	}
	if req.PriceQuarterly != nil {
		if *req.PriceQuarterly < 0 {
			writeErr(w, fail(400, "Price cannot be negative."))
			return
		}
		pq = *req.PriceQuarterly
	}
	if req.PriceYearly != nil {
		if *req.PriceYearly < 0 {
			writeErr(w, fail(400, "Price cannot be negative."))
			return
		}
		py = *req.PriceYearly
	}
	if req.TrialDays != nil && *req.TrialDays >= 0 {
		trial = *req.TrialDays
	}
	if req.Features != nil {
		cur.Features = req.Features
	}
	if req.MaxClients != nil {
		maxC = req.MaxClients
	}
	if req.MaxTrainers != nil {
		maxT = req.MaxTrainers
	}
	if req.MaxBranches != nil {
		maxB = req.MaxBranches
	}
	if req.IsActive != nil {
		active = *req.IsActive
	}
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	fj, _ := json.Marshal(cur.Features)
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.plans SET name=$2, description=$3, price_monthly=$4, price_quarterly=$5, price_yearly=$6, trial_days=$7, features=$8::jsonb, max_clients=$9, max_trainers=$10, max_branches=$11, is_active=$12, sort_order=$13, updated_at=now() WHERE id=$1`,
		id, curName, nullStr(curDesc), pm, pq, py, trial, string(fj), maxC, maxT, maxB, active, sortOrder)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.plan_updated", "plan", id.String(), map[string]any{"code": curCode, "monthly": pm, "quarterly": pq, "yearly": py, "active": active}, clientIP(r))
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- analytics + audit + settings ----------

func (s *Server) handleAdminAnalytics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	revByMonth := map[string]float64{}
	rows, err := s.db.Admin.Query(ctx, `SELECT to_char(paid_at,'YYYY-MM'), COALESCE(SUM(total),0)::float8 FROM platform.invoices WHERE status='paid' AND paid_at >= $1 GROUP BY 1`, monthStart.AddDate(0, -11, 0))
	if err == nil {
		for rows.Next() {
			var k string
			var v float64
			if rows.Scan(&k, &v) == nil {
				revByMonth[k] = v
			}
		}
		rows.Close()
	}
	revSplitByMonth := map[string][3]float64{}
	rows, err = s.db.Admin.Query(ctx, `SELECT to_char(paid_at,'YYYY-MM'),
		COALESCE(SUM(CASE WHEN reference_type='subscription' AND tenant_id IS NOT NULL THEN total ELSE 0 END),0)::float8,
		COALESCE(SUM(CASE WHEN reference_type='membership' THEN total ELSE 0 END),0)::float8,
		COALESCE(SUM(CASE WHEN reference_type='subscription' AND tenant_id IS NULL THEN total ELSE 0 END),0)::float8
		FROM platform.invoices WHERE status='paid' AND paid_at >= $1 GROUP BY 1`, monthStart.AddDate(0, -11, 0))
	if err == nil {
		for rows.Next() {
			var k string
			var a, b, c float64
			if rows.Scan(&k, &a, &b, &c) == nil {
				revSplitByMonth[k] = [3]float64{a, b, c}
			}
		}
		rows.Close()
	}
	monthly := []map[string]any{}
	for i := 11; i >= 0; i-- {
		m := monthStart.AddDate(0, -i, 0)
		k := monthKey(m)
		sp := revSplitByMonth[k]
		monthly = append(monthly, map[string]any{"month": monthLabel(m), "key": k, "revenue": round2(revByMonth[k]), "gym_saas": round2(sp[0]), "gym_memberships": round2(sp[1]), "individual": round2(sp[2])})
	}
	byGym := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT t.id, t.name, t.slug, COALESCE((SELECT SUM(i.total) FROM platform.invoices i WHERE i.tenant_id=t.id AND i.status='paid'),0)::float8,
		COALESCE((SELECT COUNT(*) FROM fitness.clients c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL),0)
		FROM platform.tenants t WHERE t.deleted_at IS NULL ORDER BY 4 DESC LIMIT 15`)
	if err == nil {
		for rows.Next() {
			var id, name, slug string
			var rev float64
			var members int
			if rows.Scan(&id, &name, &slug, &rev, &members) == nil {
				byGym = append(byGym, map[string]any{"id": id, "name": name, "slug": slug, "revenue": round2(rev), "members": members})
			}
		}
		rows.Close()
	}
	roleDist := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT r.name, r.scope, COUNT(DISTINCT ur.user_id) FROM platform.roles r LEFT JOIN platform.user_roles ur ON ur.role_id=r.id GROUP BY r.name, r.scope ORDER BY 3 DESC`)
	if err == nil {
		for rows.Next() {
			var name, scope string
			var users int
			if rows.Scan(&name, &scope, &users) == nil {
				roleDist = append(roleDist, map[string]any{"role": name, "scope": scope, "users": users})
			}
		}
		rows.Close()
	}
	planDist := []map[string]any{}
	rows, err = s.db.Admin.Query(ctx, `SELECT p.name, p.audience, COUNT(s.id), COALESCE(SUM(s.amount),0)::float8 FROM platform.plans p LEFT JOIN platform.subscriptions s ON s.plan_id=p.id AND s.status IN ('active','trialing') GROUP BY p.name, p.audience ORDER BY p.audience, 3 DESC`)
	if err == nil {
		for rows.Next() {
			var name, audience string
			var cnt int
			var amount float64
			if rows.Scan(&name, &audience, &cnt, &amount) == nil {
				planDist = append(planDist, map[string]any{"plan": name, "audience": audience, "subscriptions": cnt, "amount": round2(amount)})
			}
		}
		rows.Close()
	}
	writeJSON(w, 200, map[string]any{"monthly": monthly, "revenue_by_gym": byGym, "role_distribution": roleDist, "plan_distribution": planDist})
}

func (s *Server) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := `SELECT a.id, COALESCE(a.actor_email,''), a.action, COALESCE(a.entity_type,''), COALESCE(a.entity_id,''), COALESCE(a.tenant_id::text,''), COALESCE(t.name,''), a.metadata, COALESCE(a.ip,''), a.created_at
		FROM platform.audit_logs a LEFT JOIN platform.tenants t ON t.id=a.tenant_id WHERE 1=1`
	args := []any{}
	if act := strings.TrimSpace(r.URL.Query().Get("action")); act != "" {
		args = append(args, act+"%")
		q += fmt.Sprintf(` AND a.action LIKE $%d`, len(args))
	}
	if tid := strings.TrimSpace(r.URL.Query().Get("tenant_id")); tid != "" {
		if id, err := uuid.Parse(tid); err == nil {
			args = append(args, id)
			q += fmt.Sprintf(` AND a.tenant_id=$%d`, len(args))
		}
	}
	if actor := strings.TrimSpace(r.URL.Query().Get("actor")); actor != "" {
		args = append(args, "%"+actor+"%")
		q += fmt.Sprintf(` AND COALESCE(a.actor_email,'') ILIKE $%d`, len(args))
	}
	limit := 200
	q += ` ORDER BY a.created_at DESC LIMIT 200`
	rows, err := s.db.Admin.Query(r.Context(), q, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, email, action, etype, eid, tid, tenant, ip string
		var meta []byte
		var created time.Time
		if err := rows.Scan(&id, &email, &action, &etype, &eid, &tid, &tenant, &meta, &ip, &created); err != nil {
			return
		}
		list = append(list, map[string]any{"id": id, "actor_email": email, "action": action, "entity_type": etype, "entity_id": eid, "tenant_id": tid, "tenant_name": tenant, "metadata": parseJSONMap(meta), "ip": ip, "created_at": created})
	}
	_ = limit
	writeJSON(w, 200, map[string]any{"logs": list})
}

func (s *Server) handleAdminSettings(w http.ResponseWriter, r *http.Request) {
	flags := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id, code, name, COALESCE(description,''), is_enabled, audience, updated_at FROM platform.feature_flags ORDER BY name`)
	if err != nil {
		writeErr(w, err)
		return
	}
	for rows.Next() {
		var id, code, name, desc, audience string
		var enabled bool
		var updated time.Time
		if rows.Scan(&id, &code, &name, &desc, &enabled, &audience, &updated) == nil {
			flags = append(flags, map[string]any{"id": id, "code": code, "name": name, "description": desc, "is_enabled": enabled, "audience": audience, "updated_at": updated})
		}
	}
	rows.Close()
	var ticketOpen int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*) FROM platform.support_tickets WHERE status IN ('open','in_progress')`).Scan(&ticketOpen)
	writeJSON(w, 200, map[string]any{"feature_flags": flags,
		"config": map[string]any{"environment": s.cfg.Env, "root_domain": s.cfg.RootDomain, "payment_provider": map[bool]string{true: "razorpay", false: "sandbox"}[s.cfg.RazorpayConfigured()], "smtp_configured": s.cfg.SMTPConfigured(), "open_tickets": ticketOpen, "allowed_origins": s.cfg.AllowedOrigins}})
}

func (s *Server) handleAdminToggleFlag(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		IsEnabled *bool `json:"is_enabled"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.IsEnabled == nil {
		writeErr(w, fail(400, "is_enabled is required."))
		return
	}
	var code string
	if err := s.db.Admin.QueryRow(r.Context(), `UPDATE platform.feature_flags SET is_enabled=$2, updated_at=now() WHERE id=$1 RETURNING code`, id, *req.IsEnabled).Scan(&code); err != nil {
		writeErr(w, fail(404, "Feature flag not found."))
		return
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.feature_flag_toggled", "feature_flag", code, map[string]any{"enabled": *req.IsEnabled}, clientIP(r))
	writeJSON(w, 200, map[string]any{"ok": true, "code": code, "is_enabled": *req.IsEnabled})
}

func (s *Server) handleAdminBroadcast(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	var req struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		Audience string `json:"audience"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	title, body := strings.TrimSpace(req.Title), strings.TrimSpace(req.Body)
	if len(title) < 2 || len(body) < 2 || len(title) > 120 || len(body) > 2000 {
		writeErr(w, fail(400, "Title (under 120 chars) and message (under 2000 chars) are required."))
		return
	}
	aud := valOr(req.Audience, "all")
	q := `SELECT DISTINCT u.id FROM platform.users u WHERE u.status='active' AND u.deleted_at IS NULL`
	switch aud {
	case "all":
	case "clients":
		q += ` AND EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code IN ('gym_client','independent_user'))`
	case "independent":
		q += ` AND EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code='independent_user')`
	case "gym_owners":
		q += ` AND EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code='gym_owner')`
	case "trainers":
		q += ` AND EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=u.id AND r.code IN ('trainer','nutritionist'))`
	default:
		writeErr(w, fail(400, "Invalid audience."))
		return
	}
	q += ` LIMIT 1000`
	rows, err := s.db.Admin.Query(r.Context(), q)
	if err != nil {
		writeErr(w, err)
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
	batch := randomHex(6)
	for _, id := range ids {
		_ = s.notify(r.Context(), NotifyInput{UserID: id, Type: "broadcast", Title: title, Body: body, Link: "/app", DedupeKey: "broadcast:" + batch + ":" + id.String()})
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.broadcast_sent", "notification", batch, map[string]any{"audience": aud, "recipients": len(ids), "title": title}, clientIP(r))
	writeJSON(w, 200, map[string]any{"ok": true, "recipients": len(ids)})
}

func (s *Server) handleAdminRunJobs(w http.ResponseWriter, r *http.Request) {
	counts, err := s.RunNotificationJobs(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nil, "admin.jobs_run", "system", "notification_jobs", counts)
	writeJSON(w, 200, map[string]any{"ok": true, "counts": counts})
}

func (s *Server) handleAdminListTickets(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Admin.Query(r.Context(), `SELECT st.id, st.subject, st.body, st.status, st.priority, COALESCE(t.name,''), COALESCE(u.full_name,''), COALESCE(u.email,''), st.created_at
		FROM platform.support_tickets st LEFT JOIN platform.tenants t ON t.id=st.tenant_id LEFT JOIN platform.users u ON u.id=st.user_id ORDER BY st.created_at DESC LIMIT 100`)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, subject, body, status, priority, tenant, user, email string
		var created time.Time
		if rows.Scan(&id, &subject, &body, &status, &priority, &tenant, &user, &email, &created) == nil {
			list = append(list, map[string]any{"id": id, "subject": subject, "body": body, "status": status, "priority": priority, "tenant_name": tenant, "user_name": user, "user_email": email, "created_at": created})
		}
	}
	writeJSON(w, 200, map[string]any{"tickets": list})
}

func (s *Server) handleAdminUpdateTicket(w http.ResponseWriter, r *http.Request) {
	actor := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Status   string `json:"status"`
		Priority string `json:"priority"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Status != "" && req.Status != "open" && req.Status != "in_progress" && req.Status != "resolved" && req.Status != "closed" {
		writeErr(w, fail(400, "Invalid ticket status."))
		return
	}
	if req.Priority != "" && req.Priority != "low" && req.Priority != "normal" && req.Priority != "high" && req.Priority != "urgent" {
		writeErr(w, fail(400, "Invalid ticket priority."))
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `UPDATE platform.support_tickets SET status=COALESCE(NULLIF($2,''),status), priority=COALESCE(NULLIF($3,''),priority), updated_at=now() WHERE id=$1`, id, req.Status, req.Priority)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Ticket not found."))
		return
	}
	s.audit(r.Context(), nil, &actor.ID, actor.Email, "admin.ticket_updated", "support_ticket", id.String(), map[string]any{"status": req.Status, "priority": req.Priority}, clientIP(r))
	writeJSON(w, 200, map[string]any{"ok": true})
}

