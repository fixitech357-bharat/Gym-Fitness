package httpapi

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

var domainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

func validAssetURL(u string) bool {
	if u == "" {
		return true
	}
	if strings.HasPrefix(u, "/images/") || strings.HasPrefix(u, "/api/backend/uploads/") {
		return true
	}
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://")
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var resp map[string]any
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		profile := map[string]any{}
		var id, name, slug, status, gymType, email, phone, city, state, country string
		var created time.Time
		err := tx.QueryRow(r.Context(), `SELECT id, name, slug, status, COALESCE(gym_type,''), COALESCE(email,''), COALESCE(phone,''), COALESCE(city,''), COALESCE(state,''), country, created_at
			FROM platform.tenants WHERE id=$1`, tc.TenantID).Scan(&id, &name, &slug, &status, &gymType, &email, &phone, &city, &state, &country, &created)
		if err != nil {
			return err
		}
		profile = map[string]any{"id": id, "name": name, "slug": slug, "status": status, "gym_type": gymType, "email": email, "phone": phone, "city": city, "state": state, "country": country, "created_at": created}
		branding := map[string]any{}
		rows, err := tx.Query(r.Context(), `SELECT tagline, hero_title, hero_subtitle, about, primary_color, secondary_color, accent_color, logo_url, hero_image_url,
			contact_email, contact_phone, address, instagram, facebook, youtube FROM platform.branding_settings WHERE tenant_id=$1`, tc.TenantID)
		if err != nil {
			return err
		}
		if rows.Next() {
			var tagline, heroTitle, heroSub, about, primary, secondary, accent, logo, heroImg, cEmail, cPhone, addr, ig, fb, yt *string
			if err := rows.Scan(&tagline, &heroTitle, &heroSub, &about, &primary, &secondary, &accent, &logo, &heroImg, &cEmail, &cPhone, &addr, &ig, &fb, &yt); err != nil {
				rows.Close()
				return err
			}
			branding = map[string]any{"tagline": deref(tagline), "hero_title": deref(heroTitle), "hero_subtitle": deref(heroSub), "about": deref(about), "primary_color": valOr(deref(primary), "#6FCF3F"),
				"secondary_color": valOr(deref(secondary), "#0B1220"), "accent_color": valOr(deref(accent), "#22C55E"), "logo_url": deref(logo), "hero_image_url": deref(heroImg),
				"contact_email": deref(cEmail), "contact_phone": deref(cPhone), "address": deref(addr), "instagram": deref(ig), "facebook": deref(fb), "youtube": deref(yt)}
		}
		rows.Close()
		branding["subdomain"] = slug + "." + s.cfg.RootDomain
		resp = map[string]any{"profile": profile, "branding": branding}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	// Subscription summary (staff view only needs settings.view).
	var sub map[string]any
	row := s.db.Admin.QueryRow(r.Context(), `SELECT s.id, s.plan_id, p.code, p.name, s.status, s.billing_cycle, s.amount::float8, s.current_period_start, s.current_period_end,
		s.trial_ends_at, s.cancel_at_period_end, p.features, p.max_clients, p.max_trainers, p.max_branches
		FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id
		WHERE s.tenant_id=$1 AND s.audience='gym' AND s.status IN ('active','trialing','past_due')
		ORDER BY s.created_at DESC LIMIT 1`, tc.TenantID)
	var sid, planID, pcode, pname, sstatus, cycle string
	var amount float64
	var cps, cpe time.Time
	var trialEnds *time.Time
	var cancelAt bool
	var featuresRaw []byte
	var maxClients, maxTrainers, maxBranches *int
	if err := row.Scan(&sid, &planID, &pcode, &pname, &sstatus, &cycle, &amount, &cps, &cpe, &trialEnds, &cancelAt, &featuresRaw, &maxClients, &maxTrainers, &maxBranches); err == nil {
		sub = map[string]any{"id": sid, "plan_id": planID, "plan_code": pcode, "plan_name": pname, "status": sstatus, "billing_cycle": cycle, "amount": amount,
			"current_period_start": cps, "current_period_end": cpe, "trial_ends_at": trialEnds, "cancel_at_period_end": cancelAt, "features": parseFeatures(featuresRaw),
			"max_clients": maxClients, "max_trainers": maxTrainers, "max_branches": maxBranches}
	}
	resp["subscription"] = sub
	writeJSON(w, 200, resp)
}

type gymProfileReq struct {
	Name    string `json:"name"`
	GymType string `json:"gym_type"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	City    string `json:"city"`
	State   string `json:"state"`
	Country string `json:"country"`
}

func (s *Server) handleUpdateGymProfile(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req gymProfileReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		writeErr(w, fail(400, "Gym name is required."))
		return
	}
	if req.Email != "" && !validEmail(req.Email) {
		writeErr(w, fail(400, "Enter a valid gym email address."))
		return
	}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE platform.tenants SET name=$2, gym_type=$3, email=$4, phone=$5, city=$6, state=$7, country=COALESCE(NULLIF($8,''), country), updated_at=now()
			WHERE id=$1`, tc.TenantID, name, nullStr(req.GymType), nullStr(req.Email), nullStr(req.Phone), nullStr(req.City), nullStr(req.State), req.Country)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Gym not found.")
		}
		_, _ = tx.Exec(r.Context(), `UPDATE platform.branding_settings SET contact_email=COALESCE(NULLIF($2,''), contact_email), contact_phone=COALESCE(NULLIF($3,''), contact_phone), updated_at=now() WHERE tenant_id=$1`,
			tc.TenantID, req.Email, req.Phone)
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "gym.profile_updated", "tenant", tc.TenantID.String(), map[string]any{"name": name})
	writeJSON(w, 200, map[string]any{"ok": true})
}

type brandingReq struct {
	Tagline        *string `json:"tagline"`
	HeroTitle      *string `json:"hero_title"`
	HeroSubtitle   *string `json:"hero_subtitle"`
	About          *string `json:"about"`
	PrimaryColor   *string `json:"primary_color"`
	SecondaryColor *string `json:"secondary_color"`
	AccentColor    *string `json:"accent_color"`
	LogoURL        *string `json:"logo_url"`
	HeroImageURL   *string `json:"hero_image_url"`
	ContactEmail   *string `json:"contact_email"`
	ContactPhone   *string `json:"contact_phone"`
	Address        *string `json:"address"`
	Instagram      *string `json:"instagram"`
	Facebook       *string `json:"facebook"`
	YouTube        *string `json:"youtube"`
}

func (s *Server) handleUpdateBranding(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req brandingReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	for name, c := range map[string]*string{"primary_color": req.PrimaryColor, "secondary_color": req.SecondaryColor, "accent_color": req.AccentColor} {
		if c != nil && !validHexColor(*c) {
			writeErr(w, fail(400, name+" must be a hex colour like #6FCF3F."))
			return
		}
	}
	if req.LogoURL != nil && !validAssetURL(*req.LogoURL) {
		writeErr(w, fail(400, "Logo URL must be an uploaded file or an http(s) URL."))
		return
	}
	if req.HeroImageURL != nil && !validAssetURL(*req.HeroImageURL) {
		writeErr(w, fail(400, "Hero image URL must be an uploaded file or an http(s) URL."))
		return
	}
	if req.ContactEmail != nil && *req.ContactEmail != "" && !validEmail(*req.ContactEmail) {
		writeErr(w, fail(400, "Enter a valid contact email."))
		return
	}
	for name, v := range map[string]*string{"hero_title": req.HeroTitle, "hero_subtitle": req.HeroSubtitle, "about": req.About, "tagline": req.Tagline} {
		if v != nil && len([]rune(*v)) > 2000 {
			writeErr(w, fail(400, name+" is too long."))
			return
		}
	}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO platform.branding_settings (tenant_id) VALUES ($1) ON CONFLICT (tenant_id) DO NOTHING`, tc.TenantID)
		if err != nil {
			return err
		}
		var cur brandingReq
		var tagline, heroTitle, heroSub, about, primary, secondary, accent, logo, heroImg, cEmail, cPhone, addr, ig, fb, yt *string
		if err := tx.QueryRow(r.Context(), `SELECT tagline, hero_title, hero_subtitle, about, primary_color, secondary_color, accent_color, logo_url, hero_image_url,
			contact_email, contact_phone, address, instagram, facebook, youtube FROM platform.branding_settings WHERE tenant_id=$1 FOR UPDATE`, tc.TenantID).
			Scan(&tagline, &heroTitle, &heroSub, &about, &primary, &secondary, &accent, &logo, &heroImg, &cEmail, &cPhone, &addr, &ig, &fb, &yt); err != nil {
			return err
		}
		cur = brandingReq{Tagline: tagline, HeroTitle: heroTitle, HeroSubtitle: heroSub, About: about, PrimaryColor: primary, SecondaryColor: secondary, AccentColor: accent, LogoURL: logo, HeroImageURL: heroImg,
			ContactEmail: cEmail, ContactPhone: cPhone, Address: addr, Instagram: ig, Facebook: fb, YouTube: yt}
		merge := func(dst **string, src *string) {
			if src != nil {
				v := strings.TrimSpace(*src)
				*dst = &v
			}
		}
		merge(&cur.Tagline, req.Tagline)
		merge(&cur.HeroTitle, req.HeroTitle)
		merge(&cur.HeroSubtitle, req.HeroSubtitle)
		merge(&cur.About, req.About)
		merge(&cur.PrimaryColor, req.PrimaryColor)
		merge(&cur.SecondaryColor, req.SecondaryColor)
		merge(&cur.AccentColor, req.AccentColor)
		merge(&cur.LogoURL, req.LogoURL)
		merge(&cur.HeroImageURL, req.HeroImageURL)
		merge(&cur.ContactEmail, req.ContactEmail)
		merge(&cur.ContactPhone, req.ContactPhone)
		merge(&cur.Address, req.Address)
		merge(&cur.Instagram, req.Instagram)
		merge(&cur.Facebook, req.Facebook)
		merge(&cur.YouTube, req.YouTube)
		_, err = tx.Exec(r.Context(), `UPDATE platform.branding_settings SET tagline=$2, hero_title=$3, hero_subtitle=$4, about=$5, primary_color=$6, secondary_color=$7,
			accent_color=$8, logo_url=$9, hero_image_url=$10, contact_email=$11, contact_phone=$12, address=$13, instagram=$14, facebook=$15, youtube=$16, updated_at=now()
			WHERE tenant_id=$1`, tc.TenantID, cur.Tagline, cur.HeroTitle, cur.HeroSubtitle, cur.About, valOr(deref(cur.PrimaryColor), "#6FCF3F"), valOr(deref(cur.SecondaryColor), "#0B1220"),
			valOr(deref(cur.AccentColor), "#22C55E"), cur.LogoURL, cur.HeroImageURL, cur.ContactEmail, cur.ContactPhone, cur.Address, cur.Instagram, cur.Facebook, cur.YouTube)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "gym.branding_updated", "tenant", tc.TenantID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleUploadLogo(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeErr(w, fail(400, "Upload a PNG, JPG or WebP file up to 1 MB."))
		return
	}
	file, _, err := r.FormFile("logo")
	if err != nil {
		writeErr(w, fail(400, "Choose a logo file."))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 1<<20+1))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(data) == 0 {
		writeErr(w, fail(400, "The uploaded file is empty."))
		return
	}
	if len(data) > 1<<20 {
		writeErr(w, fail(400, "Logo must be 1 MB or smaller."))
		return
	}
	ext := ""
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/webp":
		ext = ".webp"
	default:
		writeErr(w, fail(400, "Only PNG, JPG and WebP images are allowed."))
		return
	}
	var url string
	if s.cfg.CloudinaryConfigured() {
		cdnURL, cerr := s.uploadToCloudinary(r.Context(), data, "logos")
		if cerr != nil {
			log.Printf("cloudinary logo upload failed: %v", cerr)
			writeErr(w, fail(502, "Could not upload the logo to image storage. Please try again."))
			return
		}
		url = cdnURL
	} else {
		dir := filepath.Join(s.cfg.UploadDir, "logos")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			writeErr(w, err)
			return
		}
		filename := tc.TenantID.String() + "-" + randomHex(6) + ext
		if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
			writeErr(w, err)
			return
		}
		url = "/api/backend/uploads/logos/" + filename
	}
	var oldLogo string
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COALESCE(logo_url,'') FROM platform.branding_settings WHERE tenant_id=$1`, tc.TenantID).Scan(&oldLogo)
	_, err = s.db.Admin.Exec(r.Context(), `INSERT INTO platform.branding_settings (tenant_id, logo_url) VALUES ($1,$2)
		ON CONFLICT (tenant_id) DO UPDATE SET logo_url=EXCLUDED.logo_url, updated_at=now()`, tc.TenantID, url)
	if err != nil {
		writeErr(w, err)
		return
	}
	if strings.HasPrefix(oldLogo, "/api/backend/uploads/logos/") {
		_ = os.Remove(filepath.Join(s.cfg.UploadDir, "logos", filepath.Base(oldLogo)))
	}
	s.auditReq(r, &tc.TenantID, "gym.logo_uploaded", "tenant", tc.TenantID.String(), map[string]any{"url": url})
	writeJSON(w, 200, map[string]any{"logo_url": url})
}

// ---------- custom domains ----------

func (s *Server) handleListDomains(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, domain, is_primary, verified, verification_token, verified_at, ssl_status, created_at FROM platform.tenant_domains WHERE tenant_id=$1 ORDER BY is_primary DESC, created_at`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, domain, token, ssl string
			var primary, verified bool
			var verifiedAt *time.Time
			var created time.Time
			if err := rows.Scan(&id, &domain, &primary, &verified, &token, &verifiedAt, &ssl, &created); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "domain": domain, "is_primary": primary, "verified": verified, "verification_token": token,
				"dns_txt_name": "_journeyfit." + domain, "dns_txt_value": "jfd-verify=" + token, "cname_target": s.cfg.RootDomain,
				"verified_at": verifiedAt, "ssl_status": ssl, "created_at": created})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"domains": list, "root_domain": s.cfg.RootDomain})
}

func normalizeDomain(in string) string {
	d := strings.ToLower(strings.TrimSpace(in))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	if i := strings.IndexAny(d, "/:"); i >= 0 {
		d = d[:i]
	}
	return strings.TrimSuffix(d, ".")
}

func (s *Server) handleAddDomain(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req struct {
		Domain string `json:"domain"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	domain := normalizeDomain(req.Domain)
	if !domainRe.MatchString(domain) || len(domain) > 253 {
		writeErr(w, fail(400, "Enter a valid domain such as gym.example.com."))
		return
	}
	root := strings.ToLower(strings.TrimPrefix(s.cfg.RootDomain, "www."))
	if domain == root || strings.HasSuffix(domain, "."+root) || strings.HasSuffix(domain, ".localhost") || domain == "localhost" {
		writeErr(w, fail(400, "Use a domain you own. Subdomains of the platform are managed automatically."))
		return
	}
	var token string
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var exists bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.tenant_domains WHERE domain=$1)`, domain).Scan(&exists)
		if exists {
			return fail(409, "That domain is already connected to an account.")
		}
		token = randomHex(16)
		_, err := tx.Exec(r.Context(), `INSERT INTO platform.tenant_domains (tenant_id, domain, verification_token) VALUES ($1,$2,$3)`, tc.TenantID, domain, token)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "domain.added", "domain", domain, nil)
	writeJSON(w, 201, map[string]any{"domain": domain, "verified": false, "dns_txt_name": "_journeyfit." + domain, "dns_txt_value": "jfd-verify=" + token, "cname_target": s.cfg.RootDomain})
}

func (s *Server) handleVerifyDomain(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var domain, token string
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `SELECT domain, verification_token FROM platform.tenant_domains WHERE id=$1 AND tenant_id=$2 AND is_primary=false`, id, tc.TenantID).Scan(&domain, &token)
		if err != nil {
			return fail(404, "Domain not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	lookupCtx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	records, lookupErr := net.DefaultResolver.LookupTXT(lookupCtx, "_journeyfit."+domain)
	expected := "jfd-verify=" + token
	found := false
	for _, rec := range records {
		if strings.TrimSpace(rec) == expected {
			found = true
			break
		}
	}
	if !found {
		msg := "TXT record not found yet. Add _journeyfit." + domain + " with value " + expected + " and wait for DNS to update."
		if lookupErr != nil {
			msg = "DNS lookup failed: " + lookupErr.Error() + ". Check the TXT record and try again."
		}
		writeErr(w, fail(400, msg))
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.tenant_domains SET verified=true, verified_at=now(), ssl_status='dns_verified' WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "domain.verified", "domain", domain, nil)
	writeJSON(w, 200, map[string]any{"ok": true, "verified": true, "ssl_status": "dns_verified", "message": "DNS verified. In production, TLS is issued automatically by the reverse proxy."})
}

func (s *Server) handleDeleteDomain(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var primary bool
		var domain string
		if err := tx.QueryRow(r.Context(), `SELECT is_primary, domain FROM platform.tenant_domains WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID).Scan(&primary, &domain); err != nil {
			return fail(404, "Domain not found.")
		}
		if primary {
			return fail(400, "Your gym subdomain is managed automatically and cannot be removed.")
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM platform.tenant_domains WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "domain.removed", "domain", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- gym SaaS subscription ----------

func (s *Server) handleGetGymSubscription(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	plans, err := queryPlans(r.Context(), s.db.Admin, `WHERE audience='gym'`)
	if err != nil {
		writeErr(w, err)
		return
	}
	var sub map[string]any
	row := s.db.Admin.QueryRow(r.Context(), `SELECT s.id, s.plan_id, p.code, p.name, s.status, s.billing_cycle, s.amount::float8, s.current_period_start, s.current_period_end,
		s.trial_ends_at, s.cancel_at_period_end, p.features, p.max_clients, p.max_trainers, p.max_branches
		FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id
		WHERE s.tenant_id=$1 AND s.audience='gym' AND s.status IN ('active','trialing','past_due')
		ORDER BY s.created_at DESC LIMIT 1`, tc.TenantID)
	var sid, planID, pcode, pname, status, cycle string
	var amount float64
	var cps, cpe time.Time
	var trialEnds *time.Time
	var cancelAt bool
	var featuresRaw []byte
	var maxClients, maxTrainers, maxBranches *int
	if err := row.Scan(&sid, &planID, &pcode, &pname, &status, &cycle, &amount, &cps, &cpe, &trialEnds, &cancelAt, &featuresRaw, &maxClients, &maxTrainers, &maxBranches); err == nil {
		sub = map[string]any{"id": sid, "plan_id": planID, "plan_code": pcode, "plan_name": pname, "status": status, "billing_cycle": cycle, "amount": amount,
			"current_period_start": cps, "current_period_end": cpe, "trial_ends_at": trialEnds, "cancel_at_period_end": cancelAt, "features": parseFeatures(featuresRaw),
			"max_clients": maxClients, "max_trainers": maxTrainers, "max_branches": maxBranches}
	}
	var members, trainers, branches int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT (SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active'),
		(SELECT COUNT(*) FROM fitness.trainers WHERE tenant_id=$1 AND deleted_at IS NULL AND status='active'),
		(SELECT COUNT(*) FROM fitness.branches WHERE tenant_id=$1 AND deleted_at IS NULL AND is_active=true)`, tc.TenantID).Scan(&members, &trainers, &branches)
	invoices := []InvoiceRow{}
	invRows, err := s.db.Admin.Query(r.Context(), invoiceSelect+` WHERE i.tenant_id=$1 AND i.reference_type='subscription' ORDER BY i.issued_at DESC LIMIT 24`, tc.TenantID)
	if err == nil {
		for invRows.Next() {
			inv, err := scanInvoice(invRows)
			if err == nil {
				invoices = append(invoices, *inv)
			}
		}
		invRows.Close()
	}
	writeJSON(w, 200, map[string]any{"subscription": sub, "plans": plans, "invoices": invoices, "usage": map[string]any{"members": members, "trainers": trainers, "branches": branches}, "payment_mode": "upi"})
}

type gymCheckoutReq struct {
	PlanID       string `json:"plan_id"`
	BillingCycle string `json:"billing_cycle"`
}

func cycleMonths(cycle string) int {
	switch cycle {
	case "yearly":
		return 12
	case "quarterly":
		return 3
	}
	return 1
}

func planPriceForCycle(p Plan, cycle string) float64 {
	switch cycle {
	case "yearly":
		return p.PriceYearly
	case "quarterly":
		return p.PriceQuarterly
	}
	return p.PriceMonthly
}

func (s *Server) handleGymSubscriptionCheckout(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req gymCheckoutReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		writeErr(w, fail(400, "Choose a plan."))
		return
	}
	cycle := req.BillingCycle
	if cycle != "monthly" && cycle != "quarterly" && cycle != "yearly" {
		writeErr(w, fail(400, "Billing cycle must be monthly, quarterly or yearly."))
		return
	}
	plan, err := scanPlan(s.db.Admin.QueryRow(r.Context(), `SELECT `+planColumns+` FROM platform.plans WHERE id=$1 AND audience='gym' AND is_active=true`, planID))
	if err != nil {
		writeErr(w, fail(400, "This plan is not available."))
		return
	}
	amount := planPriceForCycle(*plan, cycle)
	if amount <= 0 {
		writeErr(w, fail(400, "This plan is not available for online checkout."))
		return
	}
	var invoiceID, subID uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		// Cancel any abandoned paused checkout subscriptions for this tenant.
		_, _ = tx.Exec(r.Context(), `UPDATE platform.subscriptions SET status='cancelled', cancelled_at=now(), updated_at=now() WHERE tenant_id=$1 AND audience='gym' AND status='paused'`, tc.TenantID)
		now := time.Now()
		if err := tx.QueryRow(r.Context(), `INSERT INTO platform.subscriptions (tenant_id, user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end)
			VALUES ($1,$2,$3,'gym','paused',$4,$5,$6,$6,$7) RETURNING id`, tc.TenantID, u.ID, planID, cycle, amount, now, now.AddDate(0, cycleMonths(cycle), 0)).Scan(&subID); err != nil {
			return err
		}
		var err error
		invoiceID, err = createInvoiceTx(r.Context(), tx, invoiceParams{
			TenantID: &tc.TenantID, UserID: u.ID, SubscriptionID: &subID, ReferenceType: "subscription", ReferenceID: &subID,
			Description: fmt.Sprintf("%s plan - %s billing", plan.Name, cycle), LineItemDesc: fmt.Sprintf("JourneyFitDaily %s plan (%s)", plan.Name, cycle),
			Price: amount, Total: amount, Status: "pending", DueDate: now,
		})
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "gym.subscription_checkout", "subscription", subID.String(), map[string]any{"plan": plan.Code, "cycle": cycle, "amount": amount, "invoice_id": invoiceID.String()})
	writeJSON(w, 201, map[string]any{"invoice_id": invoiceID.String(), "amount": amount, "redirect": "/checkout/" + invoiceID.String() + "?gym=" + tc.Slug})
}
