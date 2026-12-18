package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type Workspace struct {
	TenantID       uuid.UUID  `json:"tenant_id"`
	Name           string     `json:"name"`
	Slug           string     `json:"slug"`
	Status         string     `json:"status"`
	LogoURL        string     `json:"logo_url"`
	PrimaryColor   string     `json:"primary_color"`
	SecondaryColor string     `json:"secondary_color"`
	RoleCode       string     `json:"role_code"`
	RoleName       string     `json:"role_name,omitempty"`
	BranchID       *uuid.UUID `json:"branch_id,omitempty"`
	IsStaff        bool       `json:"is_staff"`
	Kind           string     `json:"kind"`
}

type MeResponse struct {
	User                AuthUser    `json:"user"`
	Workspaces          []Workspace `json:"workspaces"`
	PlatformRoles       []string    `json:"platform_roles"`
	PlatformPermissions []string    `json:"platform_permissions"`
	HasIndividual       bool        `json:"has_individual"`
	Premium             bool        `json:"premium"`
	PrimaryRedirect     string      `json:"primary_redirect"`
}

func staffRole(code string) bool {
	switch code {
	case "gym_owner", "gym_admin", "branch_manager", "trainer", "nutritionist":
		return true
	}
	return false
}

func (s *Server) buildMe(ctx context.Context, u *AuthUser) (*MeResponse, error) {
	res := &MeResponse{User: *u, Workspaces: []Workspace{}, PlatformRoles: []string{}, PlatformPermissions: []string{}}
	rows, err := s.db.Admin.Query(ctx, `SELECT t.id, t.name, t.slug, t.status,
			COALESCE(b.logo_url,''), COALESCE(b.primary_color,'#6FCF3F'), COALESCE(b.secondary_color,'#0B1220'),
			tm.role_code, COALESCE(r.name, tm.role_code), tm.branch_id
		FROM platform.tenant_memberships tm
		JOIN platform.tenants t ON t.id=tm.tenant_id AND t.deleted_at IS NULL
		LEFT JOIN platform.branding_settings b ON b.tenant_id=t.id
		LEFT JOIN platform.roles r ON r.code=tm.role_code
		WHERE tm.user_id=$1 AND tm.status='active'
		ORDER BY (tm.role_code='gym_client'), t.name`, u.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var ws Workspace
		if err := rows.Scan(&ws.TenantID, &ws.Name, &ws.Slug, &ws.Status, &ws.LogoURL, &ws.PrimaryColor, &ws.SecondaryColor, &ws.RoleCode, &ws.RoleName, &ws.BranchID); err != nil {
			rows.Close()
			return nil, err
		}
		ws.IsStaff = staffRole(ws.RoleCode)
		ws.Kind = "client"
		if ws.IsStaff {
			ws.Kind = "staff"
		}
		res.Workspaces = append(res.Workspaces, ws)
	}
	rows.Close()

	err = s.db.Admin.QueryRow(ctx, `SELECT
		ARRAY(SELECT DISTINCT r.code FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.scope='platform'),
		ARRAY(SELECT DISTINCT p.code FROM platform.user_roles ur
			JOIN platform.role_permissions rp ON rp.role_id=ur.role_id
			JOIN platform.permissions p ON p.id=rp.permission_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL),
		EXISTS(SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.code='independent_user'),
		COALESCE(fitness.active_individual_premium($1), false)`, u.ID).Scan(&res.PlatformRoles, &res.PlatformPermissions, &res.HasIndividual, &res.Premium)
	if err != nil {
		return nil, err
	}
	// Primary redirect based on role, used by the login page.
	if len(res.PlatformRoles) > 0 {
		res.PrimaryRedirect = "/admin"
	}
	for _, ws := range res.Workspaces {
		if !ws.IsStaff {
			continue
		}
		if ws.RoleCode == "trainer" || ws.RoleCode == "nutritionist" {
			if res.PrimaryRedirect == "" {
				res.PrimaryRedirect = "/gym/" + ws.Slug + "/trainer"
			}
		} else if res.PrimaryRedirect == "" {
			res.PrimaryRedirect = "/gym/" + ws.Slug + "/dashboard"
		}
	}
	if res.PrimaryRedirect == "" {
		for _, ws := range res.Workspaces {
			if ws.RoleCode == "gym_client" {
				res.PrimaryRedirect = "/app?gym=" + ws.Slug
				break
			}
		}
	}
	if res.PrimaryRedirect == "" {
		res.PrimaryRedirect = "/app"
	}
	return res, nil
}

// ---------- individual registration ----------

type registerReq struct {
	FullName      string  `json:"full_name"`
	Email         string  `json:"email"`
	Phone         string  `json:"phone"`
	Password      string  `json:"password"`
	Gender        string  `json:"gender"`
	DateOfBirth   string  `json:"date_of_birth"`
	HeightCM      float64 `json:"height_cm"`
	WeightKG      float64 `json:"weight_kg"`
	Goal          string  `json:"goal"`
	ActivityLevel string  `json:"activity_level"`
	HealthConsent bool    `json:"health_consent"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.FullName)
	if len(name) < 2 {
		writeErr(w, fail(400, "Please enter your full name."))
		return
	}
	if !validEmail(email) {
		writeErr(w, fail(400, "Please enter a valid email address."))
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
		writeErr(w, fail(400, "Your consent is required to store height, weight and health information."))
		return
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "An account with this email already exists. Please log in."))
		return
	}
	dob, err := s.optionalDate(req.DateOfBirth)
	if err != nil {
		writeErr(w, err)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, err)
		return
	}
	goal := valOr(req.Goal, "general_fitness")
	activity := valOr(req.ActivityLevel, "moderate")

	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()

	var uid uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash)
		VALUES ($1,$2,$3,$4) RETURNING id`, email, name, nullStr(req.Phone), string(hash)).Scan(&uid)
	if err != nil {
		if strings.Contains(err.Error(), "users_email_lower_uidx") {
			writeErr(w, fail(409, "An account with this email already exists. Please log in."))
			return
		}
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, phone, goal, activity_level, health_consent, health_consent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,true,now())`, uid, dob, nullStr(req.Gender), req.HeightCM, nullStr(req.Phone), goal, activity)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1)`, uid)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id)
		SELECT $1, id FROM platform.roles WHERE code='independent_user'`, uid)
	if err != nil {
		writeErr(w, err)
		return
	}
	bmi := calcBMI(req.WeightKG, req.HeightCM)
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.measurements (user_id, weight_kg, height_cm, bmi, notes, recorded_by)
		VALUES ($1,$2,$3,$4,'Starting measurement',$1)`, uid, req.WeightKG, req.HeightCM, bmi)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.goals (user_id, title, goal_type, target_value, current_value, unit, created_by) VALUES
		($1,'Work out 3 times a week','workouts',12,0,'sessions',$1),
		($1,'Drink 2.5 L water daily','water',2500,0,'ml',$1),
		($1,'Walk 7,000 steps daily','steps',7000,0,'steps',$1)`, uid)
	if err != nil {
		writeErr(w, err)
		return
	}
	var planID uuid.UUID
	var trialDays int
	var priceMonthly float64
	if err := tx.QueryRow(r.Context(), `SELECT id, trial_days, price_monthly FROM platform.plans WHERE code='individual_free'`).Scan(&planID, &trialDays, &priceMonthly); err != nil {
		writeErr(w, fail(500, "Free plan is not configured."))
		return
	}
	now := time.Now()
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.subscriptions (user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end)
		VALUES ($1,$2,'individual','active','monthly',0,$3,$3,$4)`, uid, planID, now, now.AddDate(100, 0, 0))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	u := &AuthUser{ID: uid, Email: email, FullName: name, Phone: req.Phone, Status: "active"}
	s.audit(r.Context(), nil, &uid, email, "auth.register", "user", uid.String(), map[string]any{"role": "independent_user"}, clientIP(r))
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, Type: "welcome", Title: "Welcome to JourneyFitDaily!", Body: "Your fitness journey starts now. Set a goal, pick a workout plan and log your first session this week.", Link: "/app", DedupeKey: "welcome"})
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
	writeJSON(w, 201, me)
}

func (s *Server) optionalDate(ds string) (*time.Time, error) {
	ds = strings.TrimSpace(ds)
	if ds == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", ds)
	if err != nil {
		return nil, fail(400, "Invalid date of birth. Use YYYY-MM-DD.")
	}
	return &t, nil
}

// ---------- gym registration (white-label tenant onboarding) ----------

type registerGymReq struct {
	OwnerName     string `json:"owner_name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Password      string `json:"password"`
	GymName       string `json:"gym_name"`
	Slug          string `json:"slug"`
	GymType       string `json:"gym_type"`
	City          string `json:"city"`
	State         string `json:"state"`
	PlanCode      string `json:"plan_code"`
	PrimaryColor  string `json:"primary_color"`
	HealthConsent bool   `json:"health_consent"`
}

func (s *Server) handleRegisterGym(w http.ResponseWriter, r *http.Request) {
	var req registerGymReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	owner := strings.TrimSpace(req.OwnerName)
	gymName := strings.TrimSpace(req.GymName)
	if len(owner) < 2 || len(gymName) < 2 {
		writeErr(w, fail(400, "Please enter your name and your gym name."))
		return
	}
	if !validEmail(email) {
		writeErr(w, fail(400, "Please enter a valid email address."))
		return
	}
	if !validPassword(req.Password) {
		writeErr(w, fail(400, "Password must be at least 8 characters and include a letter and a number."))
		return
	}
	if !req.HealthConsent {
		writeErr(w, fail(400, "Please accept the terms and privacy policy to create a gym account."))
		return
	}
	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	if slug == "" {
		slug = slugify(gymName)
	}
	if !validSlug(slug) {
		writeErr(w, fail(400, "Gym link must be 3-40 characters using lowercase letters, numbers or hyphens."))
		return
	}
	planCode := valOr(req.PlanCode, "gym_growth")
	if planCode != "gym_starter" && planCode != "gym_growth" && planCode != "gym_enterprise" {
		planCode = "gym_growth"
	}
	color := valOr(req.PrimaryColor, "#F97316")
	if !validHexColor(color) {
		color = "#F97316"
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "An account with this email already exists. Please log in."))
		return
	}
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.tenants WHERE slug=$1)`, slug).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "That gym link is already taken. Please choose another."))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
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

	var productID uuid.UUID
	if err := tx.QueryRow(r.Context(), `SELECT id FROM platform.products WHERE code='fitness'`).Scan(&productID); err != nil {
		writeErr(w, err)
		return
	}
	var planID uuid.UUID
	var planName string
	var trialDays int
	var priceMonthly float64
	if err := tx.QueryRow(r.Context(), `SELECT id, name, trial_days, price_monthly FROM platform.plans WHERE code=$1 AND audience='gym' AND is_active=true`, planCode).Scan(&planID, &planName, &trialDays, &priceMonthly); err != nil {
		writeErr(w, err)
		return
	}
	var uid uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
		email, owner, nullStr(req.Phone), string(hash)).Scan(&uid)
	if err != nil {
		if strings.Contains(err.Error(), "users_email_lower_uidx") {
			writeErr(w, fail(409, "An account with this email already exists. Please log in."))
			return
		}
		writeErr(w, err)
		return
	}
	var tenantID uuid.UUID
	now := time.Now()
	err = tx.QueryRow(r.Context(), `INSERT INTO platform.tenants (product_id, name, slug, status, gym_type, email, phone, city, state)
		VALUES ($1,$2,$3,'pending',$4,$5,$6,$7,$8) RETURNING id`,
		productID, gymName, slug, nullStr(valOr(req.GymType, "Fitness studio")), email, nullStr(req.Phone), nullStr(req.City), nullStr(req.State)).Scan(&tenantID)
	if err != nil {
		if strings.Contains(err.Error(), "tenants_slug_key") {
			writeErr(w, fail(409, "That gym link is already taken. Please choose another."))
			return
		}
		writeErr(w, err)
		return
	}
	var branchID uuid.UUID
	branchCity := valOr(req.City, "Your city")
	err = tx.QueryRow(r.Context(), `INSERT INTO fitness.branches (tenant_id, name, code, city, state, phone, email, opening_time, closing_time)
		VALUES ($1,'Main Branch','MAIN',$2,$3,$4,$5,'05:00','22:00') RETURNING id`,
		tenantID, branchCity, nullStr(req.State), nullStr(req.Phone), email).Scan(&branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.branding_settings
		(tenant_id, tagline, hero_title, hero_subtitle, about, primary_color, secondary_color, accent_color, contact_email, contact_phone, address, hero_image_url)
		VALUES ($1,'Train • Track • Transform',$2,'Personal training, group classes and a community that keeps you coming back.',
			$3,$4,'#0B1220',$4,$5,$6,$7,'/images/gym-interior.jpg')`,
		tenantID, fmt.Sprintf("Stronger every day at %s", gymName), fmt.Sprintf("%s is a modern fitness destination in %s. Join expert-led workouts, personalised plans and a supportive community.", gymName, branchCity),
		color, email, nullStr(req.Phone), valOr(req.City, ""))
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code='gym_owner'`, uid, tenantID, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,'gym_owner',$3,'active')`, tenantID, uid, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.membership_plans (tenant_id, name, description, duration_months, price, joining_fee, features, sort_order) VALUES
		($1,'Monthly','Flexible month-to-month access to the gym floor.',1,999,0,'["Gym floor access","Group classes","Locker access"]',1),
		($1,'Quarterly','Three months of training with a lower monthly rate.',3,2499,0,'["Everything in Monthly","One fitness assessment","Priority class booking"]',2),
		($1,'Annual','Best value for a full year of consistent training.',12,7999,0,'["Everything in Quarterly","Two personal training sessions","Freeze up to 15 days"]',3)`, tenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.offers (tenant_id, code, name, discount_type, discount_value, valid_from, valid_until, is_active)
		VALUES ($1,'WELCOME10','Welcome offer', 'percent',10,CURRENT_DATE,CURRENT_DATE + 365,true)`, tenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	domain := slug + "." + s.cfg.RootDomain
	ssl := "active"
	if strings.Contains(s.cfg.RootDomain, "localhost") {
		ssl = "local"
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_domains (tenant_id, domain, is_primary, verified, verification_token, verified_at, ssl_status)
		VALUES ($1,$2,true,true,$3,now(),$4)`, tenantID, domain, randomHex(12), ssl)
	if err != nil {
		writeErr(w, err)
		return
	}
	status, subAmount, periodEnd := "trialing", 0.0, now.AddDate(0, 0, trialDays)
	if trialDays <= 0 {
		status, subAmount, periodEnd = "active", priceMonthly, now.AddDate(0, 1, 0)
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.subscriptions (tenant_id, user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end, trial_ends_at)
		VALUES ($1,$2,$3,'gym',$4,'monthly',$5,$6,$6,$7,$8)`, tenantID, uid, planID, status, subAmount, now, periodEnd, periodEnd)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1)`, uid)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	u := &AuthUser{ID: uid, Email: email, FullName: owner, Phone: req.Phone, Status: "active"}
	s.audit(r.Context(), &tenantID, &uid, email, "tenant.registered", "tenant", tenantID.String(), map[string]any{"gym_name": gymName, "slug": slug, "plan": planCode}, clientIP(r))
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tenantID, Type: "welcome", Title: "Your gym workspace is ready", Body: fmt.Sprintf("%s is set up on the %s plan. Your site is pending approval by our team. You can already configure branding, add trainers and members.", gymName, planName), Link: "/gym/" + slug + "/dashboard/settings", DedupeKey: "gym_welcome"})
	superAdmins, _ := s.db.Admin.Query(r.Context(), `SELECT DISTINCT ur.user_id FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE r.code='super_admin' AND ur.tenant_id IS NULL`)
	if superAdmins != nil {
		for superAdmins.Next() {
			var aid uuid.UUID
			if superAdmins.Scan(&aid) == nil {
				_ = s.notify(r.Context(), NotifyInput{UserID: aid, TenantID: &tenantID, Type: "tenant_signup", Title: "New gym awaiting approval", Body: fmt.Sprintf("%s (%s) registered and needs review.", gymName, slug), Link: "/admin/tenants", DedupeKey: "tenant_signup:" + tenantID.String()})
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
	writeJSON(w, 201, me)
}

// ---------- slug availability ----------

func (s *Server) handleSlugAvailable(w http.ResponseWriter, r *http.Request) {
	slug := slugify(r.URL.Query().Get("slug"))
	if !validSlug(slug) {
		writeJSON(w, 200, map[string]any{"slug": slug, "available": false, "error": "Use 3-40 lowercase letters, numbers or hyphens."})
		return
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.tenants WHERE slug=$1)`, slug).Scan(&exists)
	resp := map[string]any{"slug": slug, "available": !exists, "domain": slug + "." + s.cfg.RootDomain}
	if exists {
		resp["suggestion"] = fmt.Sprintf("%s-%s", slug, randomHex(1))
	}
	writeJSON(w, 200, resp)
}

// ---------- login / logout / me ----------

type loginReq struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	TenantSlug string `json:"tenant_slug"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		writeErr(w, fail(400, "Please enter your email and password."))
		return
	}
	var u AuthUser
	var hash string
	err := s.db.Admin.QueryRow(r.Context(), `SELECT id, email, full_name, COALESCE(phone,''), COALESCE(avatar_url,''), status, password_hash
		FROM platform.users WHERE lower(email)=$1 AND deleted_at IS NULL`, email).Scan(&u.ID, &u.Email, &u.FullName, &u.Phone, &u.AvatarURL, &u.Status, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		writeErr(w, fail(401, "Invalid email or password."))
		return
	}
	if u.Status == "suspended" {
		writeErr(w, fail(403, "This account is suspended. Please contact support."))
		return
	}
	if u.Status != "active" {
		writeErr(w, fail(403, "This account is not active."))
		return
	}
	me, err := s.buildMe(r.Context(), &u)
	if err != nil {
		writeErr(w, err)
		return
	}
	if req.TenantSlug != "" {
		var match bool
		for _, ws := range me.Workspaces {
			if ws.Slug == req.TenantSlug {
				match = true
				break
			}
		}
		if !match && len(me.PlatformPermissions) == 0 {
			writeErr(w, fail(403, "This account is not a member of this gym. Use the main JourneyFitDaily login instead."))
			return
		}
	}
	_, _ = s.db.Admin.Exec(r.Context(), `UPDATE platform.users SET last_login_at=now() WHERE id=$1`, u.ID)
	var loginTenant *uuid.UUID
	var loginSlug string
	for _, ws := range me.Workspaces {
		if req.TenantSlug != "" && ws.Slug == req.TenantSlug {
			id := ws.TenantID
			loginTenant = &id
			loginSlug = ws.Slug
			break
		}
	}
	s.audit(r.Context(), loginTenant, &u.ID, u.Email, "auth.login", "user", u.ID.String(), map[string]any{"tenant_slug": loginSlug}, clientIP(r))
	token, err := s.issueToken(u)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.setAuthCookie(w, token)
	writeJSON(w, 200, me)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearAuthCookie(w)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	me, err := s.buildMe(r.Context(), u)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, me)
}

type changePasswordReq struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var req changePasswordReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if !validPassword(req.NewPassword) {
		writeErr(w, fail(400, "New password must be at least 8 characters and include a letter and a number."))
		return
	}
	var hash string
	if err := s.db.Admin.QueryRow(r.Context(), `SELECT password_hash FROM platform.users WHERE id=$1`, u.ID).Scan(&hash); err != nil {
		writeErr(w, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.CurrentPassword)) != nil {
		writeErr(w, fail(400, "Your current password is incorrect."))
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.users SET password_hash=$2, updated_at=now() WHERE id=$1`, u.ID, string(newHash))
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nil, "auth.password_changed", "user", u.ID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

type basicProfileReq struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

func (s *Server) handleUpdateBasicProfile(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var req basicProfileReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.FullName)
	if len(name) < 2 {
		writeErr(w, fail(400, "Please enter your full name."))
		return
	}
	_, err := s.db.Admin.Exec(r.Context(), `UPDATE platform.users SET full_name=$2, phone=$3, updated_at=now() WHERE id=$1`, u.ID, name, nullStr(req.Phone))
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nil, "user.profile_updated", "user", u.ID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true, "full_name": name, "phone": req.Phone})
}

var errNotFound = errors.New("not found")

func ensureRowsAffected(tag interface{ RowsAffected() int64 }, msg string) error {
	if tag.RowsAffected() == 0 {
		return fail(404, msg)
	}
	return nil
}

var _ = pgx.ErrNoRows
