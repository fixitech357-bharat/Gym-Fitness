package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const planColumns = `id, code, name, audience, COALESCE(description,''), price_monthly::float8, price_quarterly::float8, price_yearly::float8,
	trial_days, features, max_clients, max_trainers, max_branches, is_active, sort_order`

func scanPlan(row interface {
	Scan(dest ...any) error
}) (*Plan, error) {
	var p Plan
	var features []byte
	err := row.Scan(&p.ID, &p.Code, &p.Name, &p.Audience, &p.Description, &p.PriceMonthly, &p.PriceQuarterly, &p.PriceYearly,
		&p.TrialDays, &features, &p.MaxClients, &p.MaxTrainers, &p.MaxBranches, &p.IsActive, &p.SortOrder)
	if err != nil {
		return nil, err
	}
	p.Features = parseFeatures(features)
	return &p, nil
}

func queryPlans(ctx context.Context, q *pgxpool.Pool, where string, args ...any) ([]Plan, error) {
	rows, err := q.Query(ctx, `SELECT `+planColumns+` FROM platform.plans `+where+` ORDER BY sort_order, price_monthly`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Plan{}
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Server) handlePublicPlans(w http.ResponseWriter, r *http.Request) {
	audience := r.URL.Query().Get("audience")
	var plans []Plan
	var err error
	if audience == "gym" || audience == "individual" {
		plans, err = queryPlans(r.Context(), s.db.Admin, `WHERE audience=$1 AND is_active=true`, audience)
	} else {
		plans, err = queryPlans(r.Context(), s.db.Admin, `WHERE is_active=true`)
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plans": plans})
}

func (s *Server) handlePublicResolve(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host")))
	if host == "" {
		writeErr(w, fail(400, "host is required"))
		return
	}
	if i := strings.Index(host, ":"); i >= 0 {
		host = host[:i]
	}
	root := strings.ToLower(s.cfg.RootDomain)
	if i := strings.Index(root, ":"); i >= 0 {
		root = root[:i]
	}
	if host != root && host != "www."+root && host != "127.0.0.1" && host != "localhost" {
		slug := ""
		if strings.HasSuffix(host, "."+root) {
			slug = strings.TrimSuffix(host, "."+root)
			if strings.Contains(slug, ".") {
				slug = ""
			}
		}
		if slug != "" {
			var tenantSlug string
			err := s.db.Admin.QueryRow(r.Context(), `SELECT slug FROM platform.tenants WHERE slug=$1 AND status='active' AND deleted_at IS NULL`, slug).Scan(&tenantSlug)
			if err == nil {
				writeJSON(w, 200, map[string]any{"slug": tenantSlug, "via": "subdomain"})
				return
			}
		}
		var tenantSlug string
		err := s.db.Admin.QueryRow(r.Context(), `SELECT t.slug FROM platform.tenant_domains d JOIN platform.tenants t ON t.id=d.tenant_id
			WHERE lower(d.domain)=$1 AND d.verified=true AND t.status='active' AND t.deleted_at IS NULL`, host).Scan(&tenantSlug)
		if err == nil {
			writeJSON(w, 200, map[string]any{"slug": tenantSlug, "via": "custom_domain"})
			return
		}
	}
	writeJSON(w, 404, map[string]any{"error": "No gym website is mapped to this domain."})
}

func (s *Server) handlePublicGym(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	type gymInfo struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Slug    string `json:"slug"`
		City    string `json:"city"`
		State   string `json:"state"`
		GymType string `json:"gym_type"`
		Email   string `json:"email"`
		Phone   string `json:"phone"`
	}
	var g gymInfo
	err := s.db.Admin.QueryRow(r.Context(), `SELECT id, name, slug, COALESCE(city,''), COALESCE(state,''), COALESCE(gym_type,'Fitness studio'), COALESCE(email,''), COALESCE(phone,'')
		FROM platform.tenants WHERE slug=$1 AND status='active' AND deleted_at IS NULL`, slug).Scan(&g.ID, &g.Name, &g.Slug, &g.City, &g.State, &g.GymType, &g.Email, &g.Phone)
	if err != nil {
		writeErr(w, fail(404, "This gym website is not available. It may be pending approval."))
		return
	}
	branding := map[string]any{}
	var tagline, heroTitle, heroSubtitle, about, primary, secondary, accent, logo, heroImage, contactEmail, contactPhone, address, instagram, facebook, youtube string
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COALESCE(tagline,''), COALESCE(hero_title,''), COALESCE(hero_subtitle,''), COALESCE(about,''),
		primary_color, secondary_color, accent_color, COALESCE(logo_url,''), COALESCE(hero_image_url,''), COALESCE(contact_email,''),
		COALESCE(contact_phone,''), COALESCE(address,''), COALESCE(instagram,''), COALESCE(facebook,''), COALESCE(youtube,'')
		FROM platform.branding_settings WHERE tenant_id=$1`, g.ID).Scan(&tagline, &heroTitle, &heroSubtitle, &about, &primary, &secondary, &accent, &logo, &heroImage, &contactEmail, &contactPhone, &address, &instagram, &facebook, &youtube)
	branding = map[string]any{"tagline": tagline, "hero_title": heroTitle, "hero_subtitle": heroSubtitle, "about": about, "primary_color": primary, "secondary_color": secondary,
		"accent_color": accent, "logo_url": logo, "hero_image_url": heroImage, "contact_email": contactEmail, "contact_phone": contactPhone, "address": address,
		"instagram": instagram, "facebook": facebook, "youtube": youtube}

	branches := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id, name, COALESCE(address,''), COALESCE(city,''), COALESCE(state,''), COALESCE(phone,''), COALESCE(opening_time,''), COALESCE(closing_time,'')
		FROM fitness.branches WHERE tenant_id=$1 AND is_active=true AND deleted_at IS NULL ORDER BY name`, g.ID)
	if err == nil {
		for rows.Next() {
			var id, name, addr, city, state, phone, open, close string
			if rows.Scan(&id, &name, &addr, &city, &state, &phone, &open, &close) == nil {
				branches = append(branches, map[string]any{"id": id, "name": name, "address": addr, "city": city, "state": state, "phone": phone, "opening_time": open, "closing_time": close})
			}
		}
		rows.Close()
	}
	trainers := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT t.id, u.full_name, t.kind, COALESCE(t.specialization,''), COALESCE(t.bio,''), t.experience_years, COALESCE(t.certification,''), COALESCE(b.name,'')
		FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id LEFT JOIN fitness.branches b ON b.id=t.branch_id
		WHERE t.tenant_id=$1 AND t.status='active' AND t.deleted_at IS NULL ORDER BY t.kind, t.experience_years DESC`, g.ID)
	if err == nil {
		for rows.Next() {
			var id, name, kind, spec, bio, cert, branch string
			var exp int
			if rows.Scan(&id, &name, &kind, &spec, &bio, &exp, &cert, &branch) == nil {
				trainers = append(trainers, map[string]any{"id": id, "name": name, "kind": kind, "specialization": spec, "bio": bio, "experience_years": exp, "certification": cert, "branch": branch})
			}
		}
		rows.Close()
	}
	plans := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT id, name, COALESCE(description,''), duration_months, price::float8, joining_fee::float8, pt_sessions, features
		FROM fitness.membership_plans WHERE tenant_id=$1 AND is_active=true ORDER BY sort_order, price`, g.ID)
	if err == nil {
		for rows.Next() {
			var id, name, desc string
			var months, pt int
			var price, joining float64
			var featRaw []byte
			if rows.Scan(&id, &name, &desc, &months, &price, &joining, &pt, &featRaw) == nil {
				plans = append(plans, map[string]any{"id": id, "name": name, "description": desc, "duration_months": months, "price": price, "joining_fee": joining, "pt_sessions": pt, "features": parseFeatures(featRaw)})
			}
		}
		rows.Close()
	}
	offers := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT code, name, discount_type, discount_value::float8 FROM fitness.offers
		WHERE tenant_id=$1 AND is_active=true AND valid_from <= CURRENT_DATE AND (valid_until IS NULL OR valid_until >= CURRENT_DATE) ORDER BY created_at DESC`, g.ID)
	if err == nil {
		for rows.Next() {
			var code, name, dtype string
			var val float64
			if rows.Scan(&code, &name, &dtype, &val) == nil {
				offers = append(offers, map[string]any{"code": code, "name": name, "discount_type": dtype, "discount_value": val})
			}
		}
		rows.Close()
	}
	var memberCount, trainerCount int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL`, g.ID).Scan(&memberCount)
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.trainers WHERE tenant_id=$1 AND deleted_at IS NULL`, g.ID).Scan(&trainerCount)
	writeJSON(w, 200, map[string]any{
		"gym": g, "branding": branding, "branches": branches, "trainers": trainers, "plans": plans, "offers": offers,
		"stats": map[string]any{"members": memberCount, "trainers": trainerCount, "branches": len(branches)},
	})
}

func (s *Server) handlePublicCheckEmail(w http.ResponseWriter, r *http.Request) {
	email := normalizeEmail(r.URL.Query().Get("email"))
	if !validEmail(email) {
		writeJSON(w, 200, map[string]any{"email": email, "available": false})
		return
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	writeJSON(w, 200, map[string]any{"email": email, "available": !exists})
}

type joinReq struct {
	PlanID               string   `json:"plan_id"`
	FullName             string   `json:"full_name"`
	Email                string   `json:"email"`
	Phone                string   `json:"phone"`
	Password             string   `json:"password"`
	DateOfBirth          string   `json:"date_of_birth"`
	Gender               string   `json:"gender"`
	HeightCM             float64  `json:"height_cm"`
	WeightKG             float64  `json:"weight_kg"`
	Goal                 string   `json:"goal"`
	ActivityLevel        string   `json:"activity_level"`
	MedicalConditions    string   `json:"medical_conditions"`
	EmergencyContactName string   `json:"emergency_contact_name"`
	EmergencyPhone       string   `json:"emergency_contact_phone"`
	GuardianName         string   `json:"guardian_name"`
	GuardianConsent      bool     `json:"guardian_consent"`
	OfferCode            string   `json:"offer_code"`
	HealthConsent        bool     `json:"health_consent"`
	StartDate            string   `json:"start_date"`
}

func (s *Server) handlePublicJoin(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	var req joinReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.FullName)
	if len(name) < 2 || !validEmail(email) {
		writeErr(w, fail(400, "Please enter your full name and a valid email address."))
		return
	}
	if !validPassword(req.Password) {
		writeErr(w, fail(400, "Password must be at least 8 characters and include a letter and a number."))
		return
	}
	if req.HeightCM < 80 || req.HeightCM > 250 || req.WeightKG < 20 || req.WeightKG > 400 {
		writeErr(w, fail(400, "Please enter a valid height (80-250 cm) and weight (20-400 kg)."))
		return
	}
	if !req.HealthConsent {
		writeErr(w, fail(400, "Your explicit consent is required to store health and body measurement data. You can withdraw it later."))
		return
	}
	dob, err := s.optionalDate(req.DateOfBirth)
	if err != nil || dob == nil {
		writeErr(w, fail(400, "Please enter your date of birth."))
		return
	}
	today := time.Now()
	age := today.Year() - dob.Year()
	if today.YearDay() < dob.YearDay() {
		age--
	}
	if age < 13 {
		writeErr(w, fail(400, "Members under 13 need to join at the gym with a parent or guardian."))
		return
	}
	if age < 18 && (strings.TrimSpace(req.GuardianName) == "" || !req.GuardianConsent) {
		writeErr(w, fail(400, "For members under 18, a parent or guardian name and consent are required."))
		return
	}
	startDate := today
	if strings.TrimSpace(req.StartDate) != "" {
		startDate, err = parseDate(req.StartDate)
		if err != nil {
			writeErr(w, err)
			return
		}
		if startDate.Before(today.AddDate(0, 0, -1)) {
			writeErr(w, fail(400, "Start date cannot be in the past."))
			return
		}
	}

	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()

	var tenantID uuid.UUID
	var tenantName, tenantStatus string
	err = tx.QueryRow(r.Context(), `SELECT id, name, status FROM platform.tenants WHERE slug=$1 AND deleted_at IS NULL`, slug).Scan(&tenantID, &tenantName, &tenantStatus)
	if err != nil || tenantStatus != "active" {
		writeErr(w, fail(404, "This gym is not accepting new members right now."))
		return
	}
	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		writeErr(w, fail(400, "Please choose a membership plan."))
		return
	}
	var planName string
	var months int
	var price float64
	err = tx.QueryRow(r.Context(), `SELECT name, duration_months, price::float8 FROM fitness.membership_plans WHERE id=$1 AND tenant_id=$2 AND is_active=true`, planID, tenantID).Scan(&planName, &months, &price)
	if err != nil {
		writeErr(w, fail(400, "The selected membership plan is not available."))
		return
	}
	var exists bool
	_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "An account with this email already exists. Log in and ask the gym to link your membership, or use another email."))
		return
	}
	branchID, err := firstBranch(r.Context(), tx, tenantID)
	if err != nil {
		writeErr(w, fail(400, "This gym has no active branch yet."))
		return
	}
	discount := 0.0
	offerID := uuid.Nil
	offerCode := strings.ToUpper(strings.TrimSpace(req.OfferCode))
	if offerCode != "" {
		var dtype string
		var dval float64
		var maxUses *int
		var used int
		err := tx.QueryRow(r.Context(), `SELECT id, discount_type, discount_value::float8, max_uses, used_count FROM fitness.offers
			WHERE tenant_id=$1 AND upper(code)=$2 AND is_active=true AND valid_from <= $3 AND (valid_until IS NULL OR valid_until >= $3)`,
			tenantID, offerCode, dateOnly(startDate)).Scan(&offerID, &dtype, &dval, &maxUses, &used)
		if err != nil {
			writeErr(w, fail(400, "This offer code is invalid or expired."))
			return
		}
		if maxUses != nil && used >= *maxUses {
			writeErr(w, fail(400, "This offer code has reached its limit."))
			return
		}
		if dtype == "percent" {
			discount = round2(price * dval / 100)
		} else {
			discount = round2(dval)
		}
		if discount > price {
			discount = price
		}
	}
	total := round2(price - discount)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, err)
		return
	}
	var uid uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
		email, name, nullStr(req.Phone), string(hash)).Scan(&uid)
	if err != nil {
		if strings.Contains(err.Error(), "users_email_lower_uidx") {
			writeErr(w, fail(409, "An account with this email already exists. Log in and ask the gym to link your membership."))
			return
		}
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, phone, goal, activity_level, medical_notes, health_consent, health_consent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,true,now())`, uid, dob, nullStr(req.Gender), req.HeightCM, nullStr(req.Phone), valOr(req.Goal, "general_fitness"), valOr(req.ActivityLevel, "moderate"), nullStr(req.MedicalConditions))
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1)`, uid)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code='gym_client'`, uid, tenantID, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,'gym_client',$3,'active')`, tenantID, uid, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	var clientID uuid.UUID
	emergencyName := valOr(req.EmergencyContactName, req.GuardianName)
	err = tx.QueryRow(r.Context(), `INSERT INTO fitness.clients (tenant_id, user_id, branch_id, goal, activity_level, health_consent, health_consent_at,
		medical_conditions, emergency_contact_name, emergency_contact_phone, status, joining_date, created_by)
		VALUES ($1,$2,$3,$4,$5,true,now(),$6,$7,$8,'active',$9,$2) RETURNING id`,
		tenantID, uid, branchID, valOr(req.Goal, "general_fitness"), valOr(req.ActivityLevel, "moderate"), nullStr(req.MedicalConditions), nullStr(emergencyName), nullStr(req.EmergencyPhone), dateOnly(startDate)).Scan(&clientID)
	if err != nil {
		writeErr(w, err)
		return
	}
	var membershipID uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO fitness.client_memberships (tenant_id, client_id, plan_id, start_date, end_date, status, price, discount, total, created_by)
		VALUES ($1,$2,$3,$4,$5,'pending',$6,$7,$8,$9) RETURNING id`,
		tenantID, clientID, planID, dateOnly(startDate), dateOnly(addMonths(startDate, months)), price, discount, total, uid).Scan(&membershipID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if offerID != uuid.Nil {
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.offers SET used_count=used_count+1 WHERE id=$1`, offerID)
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.measurements (tenant_id, user_id, client_id, weight_kg, height_cm, bmi, notes, recorded_by)
		VALUES ($1,$2,$3,$4,$5,$6,'Starting measurement',$2)`, tenantID, uid, clientID, req.WeightKG, req.HeightCM, calcBMI(req.WeightKG, req.HeightCM))
	if err != nil {
		writeErr(w, err)
		return
	}
	lineItems, _ := json.Marshal([]map[string]any{{"description": planName + " membership (" + dateOnly(startDate) + " to " + dateOnly(addMonths(startDate, months)) + ")", "amount": price}})
	var invoiceID uuid.UUID
	invNum := invoiceNumber("INV")
	err = tx.QueryRow(r.Context(), `INSERT INTO platform.invoices (number, tenant_id, user_id, reference_type, reference_id, description, line_items, subtotal, discount, tax, total, status, due_date)
		VALUES ($1,$2,$3,'membership',$4,$5,$6::jsonb,$7,$8,0,$9,'pending',$10) RETURNING id`,
		invNum, tenantID, uid, membershipID, planName+" Membership - "+tenantName, string(lineItems), price, discount, total, dateOnly(today)).Scan(&invoiceID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	u := &AuthUser{ID: uid, Email: email, FullName: name, Phone: req.Phone, Status: "active"}
	s.audit(r.Context(), &tenantID, &uid, email, "member.joined_online", "client", clientID.String(), map[string]any{"plan": planName, "invoice": invNum, "offer": offerCode}, clientIP(r))
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tenantID, Type: "welcome", Title: "Welcome to " + tenantName + "!", Body: "Your account is ready. Complete your membership payment to activate your plan.", Link: "/app/membership", DedupeKey: "gym_welcome"})
	superAdmins, _ := s.db.Admin.Query(r.Context(), `SELECT DISTINCT ur.user_id FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE r.code='super_admin' AND ur.tenant_id IS NULL`)
	if superAdmins != nil {
		for superAdmins.Next() {
			var aid uuid.UUID
			if superAdmins.Scan(&aid) == nil {
				_ = s.notify(r.Context(), NotifyInput{UserID: aid, Type: "tenant_signup", Title: "New gym signup", Body: tenantName + " received a new online member.", Link: "/admin/tenants"})
			}
		}
		superAdmins.Close()
	}
	token, err := s.issueToken(*u)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.setAuthCookie(w, token)
	me, err := s.buildMe(r.Context(), u)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{
		"user": me.User, "me": me, "tenant_slug": slug, "client_id": clientID, "membership_id": membershipID,
		"invoice_id": invoiceID, "redirect": "/checkout/" + invoiceID.String() + "?gym=" + slug,
	})
}

func firstBranch(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM fitness.branches WHERE tenant_id=$1 AND is_active=true AND deleted_at IS NULL ORDER BY created_at LIMIT 1`, tenantID).Scan(&id)
	if err != nil {
		return uuid.Nil, errNotFound
	}
	return id, nil
}
