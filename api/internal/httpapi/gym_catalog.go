package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

// ---------- trainers / nutritionists ----------

func (s *Server) handleListTrainers(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	kind := r.URL.Query().Get("kind")
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		q := `SELECT t.id, t.user_id, u.full_name, u.email, COALESCE(u.phone,''), COALESCE(t.branch_id::text,''), COALESCE(b.name,''), t.kind,
			COALESCE(t.specialization,''), COALESCE(t.bio,''), t.experience_years, COALESCE(t.certification,''), t.hourly_rate::float8, t.status,
			(SELECT COUNT(*) FROM fitness.clients c WHERE c.deleted_at IS NULL AND c.tenant_id=t.tenant_id AND
				(CASE WHEN t.kind='nutritionist' THEN c.nutritionist_id ELSE c.trainer_id END) = t.id)
			FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id
			LEFT JOIN fitness.branches b ON b.id=t.branch_id
			WHERE t.tenant_id=$1 AND t.deleted_at IS NULL`
		args := []any{tc.TenantID}
		if kind == "trainer" || kind == "nutritionist" {
			q += ` AND t.kind=$2`
			args = append(args, kind)
		}
		q += ` ORDER BY t.kind, u.full_name`
		rows, err := tx.Query(r.Context(), q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, uid, name, email, phone, branchID, branchName, k, spec, bio, cert, status string
			var exp, clients int
			var rate float64
			if err := rows.Scan(&id, &uid, &name, &email, &phone, &branchID, &branchName, &k, &spec, &bio, &exp, &cert, &rate, &status, &clients); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "user_id": uid, "full_name": name, "email": email, "phone": phone, "branch_id": branchID, "branch_name": branchName,
				"kind": k, "specialization": spec, "bio": bio, "experience_years": exp, "certification": cert, "hourly_rate": rate, "status": status, "client_count": clients})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"trainers": list})
}

type trainerReq struct {
	FullName        string  `json:"full_name"`
	Email           string  `json:"email"`
	Phone           string  `json:"phone"`
	Password        string  `json:"password"`
	Kind            string  `json:"kind"`
	BranchID        string  `json:"branch_id"`
	Specialization  string  `json:"specialization"`
	Bio             string  `json:"bio"`
	ExperienceYears int     `json:"experience_years"`
	Certification   string  `json:"certification"`
	HourlyRate      float64 `json:"hourly_rate"`
	Status          string  `json:"status"`
}

func (s *Server) handleCreateTrainer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	var req trainerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.FullName)
	kind := valOr(req.Kind, "trainer")
	if kind != "trainer" && kind != "nutritionist" {
		writeErr(w, fail(400, "Kind must be trainer or nutritionist."))
		return
	}
	if len(name) < 2 || !validEmail(email) {
		writeErr(w, fail(400, "Full name and a valid email address are required."))
		return
	}
	if req.ExperienceYears < 0 || req.ExperienceYears > 60 || req.HourlyRate < 0 || req.HourlyRate > 100000 {
		writeErr(w, fail(400, "Enter a valid experience (0-60 years) and hourly rate."))
		return
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM platform.users WHERE lower(email)=$1)`, email).Scan(&exists)
	if exists {
		writeErr(w, fail(409, "An account with this email already exists. Use a different email for the new trainer."))
		return
	}
	password := req.Password
	tempPassword := ""
	if password == "" {
		tempPassword = "Jfd@" + randomHex(3) + "1"
		password = tempPassword
	} else if !validPassword(password) {
		writeErr(w, fail(400, "Password must be at least 8 characters and include a letter and a number."))
		return
	}
	hash, err := bcryptHash(password)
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
	var branchID uuid.UUID
	if strings.TrimSpace(req.BranchID) != "" {
		branchID, err = uuid.Parse(req.BranchID)
		if err != nil {
			writeErr(w, fail(400, "Invalid branch."))
			return
		}
		var ok bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.branches WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, branchID, tc.TenantID).Scan(&ok)
		if !ok {
			writeErr(w, fail(400, "The selected branch does not belong to this gym."))
			return
		}
	} else {
		branchID, err = firstBranch(r.Context(), tx, tc.TenantID)
		if err != nil {
			branchID = uuid.Nil
		}
	}
	var uid uuid.UUID
	if err := tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
		email, name, nullStr(req.Phone), hash).Scan(&uid); err != nil {
		writeErr(w, err)
		return
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code=$4 ON CONFLICT DO NOTHING`, uid, tc.TenantID, nullUUID(branchID.String()), kind)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,$3,$4,'active')`, tc.TenantID, uid, kind, nullUUID(branchID.String()))
	if err != nil {
		writeErr(w, err)
		return
	}
	var trainerID uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO fitness.trainers (tenant_id, user_id, branch_id, kind, specialization, bio, experience_years, certification, hourly_rate)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		tc.TenantID, uid, nullUUID(branchID.String()), kind, nullStr(req.Specialization), nullStr(req.Bio), req.ExperienceYears, nullStr(req.Certification), req.HourlyRate).Scan(&trainerID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "trainer.created", "trainer", trainerID.String(), map[string]any{"email": email, "kind": kind})
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "welcome", Title: "Welcome to " + tc.Name + " team", Body: "Your staff account is ready. Log in to see your assigned clients, assign plans and send progress feedback.", Link: "/gym/" + tc.Slug + "/trainer", DedupeKey: "staff_welcome"})
	writeJSON(w, 201, map[string]any{"id": trainerID.String(), "user_id": uid.String(), "temp_password": tempPassword})
}

func (s *Server) handleUpdateTrainer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	trainerID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req trainerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var uid uuid.UUID
		var curName, curPhone, curSpec, curBio, curCert, curStatus, curKind string
		var curExp int
		var curRate float64
		var curBranch *uuid.UUID
		var curBranchText string
		err := tx.QueryRow(r.Context(), `SELECT t.user_id, u.full_name, COALESCE(u.phone,''), COALESCE(t.specialization,''), COALESCE(t.bio,''), COALESCE(t.certification,''),
			t.experience_years, t.hourly_rate::float8, t.status, COALESCE(t.branch_id::text,''), t.kind
			FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1 AND t.tenant_id=$2 AND t.deleted_at IS NULL`, trainerID, tc.TenantID).Scan(&uid, &curName, &curPhone, &curSpec, &curBio, &curCert, &curExp, &curRate, &curStatus, &curBranchText, &curKind)
		if err != nil {
			return fail(404, "Trainer not found.")
		}
		if curBranchText != "" {
			if bid, perr := uuid.Parse(curBranchText); perr == nil {
				curBranch = &bid
			}
		}
		if n := strings.TrimSpace(req.FullName); len(n) >= 2 {
			curName = n
		}
		if req.Phone != "" {
			curPhone = strings.TrimSpace(req.Phone)
		}
		if req.Specialization != "" {
			curSpec = req.Specialization
		}
		if req.Bio != "" {
			curBio = req.Bio
		}
		if req.Certification != "" {
			curCert = req.Certification
		}
		if req.ExperienceYears > 0 {
			curExp = req.ExperienceYears
		}
		if req.HourlyRate > 0 {
			curRate = req.HourlyRate
		}
		if req.Status == "active" || req.Status == "inactive" {
			curStatus = req.Status
		}
		if strings.TrimSpace(req.BranchID) != "" {
			bid, perr := uuid.Parse(req.BranchID)
			if perr != nil {
				return fail(400, "Invalid branch.")
			}
			var ok bool
			_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.branches WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, bid, tc.TenantID).Scan(&ok)
			if !ok {
				return fail(400, "The selected branch does not belong to this gym.")
			}
			curBranch = &bid
		}
		if _, err := tx.Exec(r.Context(), `UPDATE platform.users SET full_name=$2, phone=$3, updated_at=now() WHERE id=$1`, uid, curName, nullStr(curPhone)); err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.trainers SET branch_id=$2, specialization=$3, bio=$4, experience_years=$5, certification=$6, hourly_rate=$7, status=$8, updated_at=now() WHERE id=$1`,
			trainerID, curBranch, nullStr(curSpec), nullStr(curBio), curExp, nullStr(curCert), curRate, curStatus)
		if err != nil {
			return err
		}
		_, _ = tx.Exec(r.Context(), `UPDATE platform.user_roles SET branch_id=$2 WHERE user_id=$1 AND tenant_id=$3 AND role_id=(SELECT id FROM platform.roles WHERE code=$4)`, uid, curBranch, tc.TenantID, curKind)
		_, _ = tx.Exec(r.Context(), `UPDATE platform.tenant_memberships SET branch_id=$2, status=$3 WHERE user_id=$1 AND tenant_id=$4`, uid, curBranch, map[bool]string{true: "active", false: "suspended"}[curStatus == "active"], tc.TenantID)
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "trainer.updated", "trainer", trainerID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeactivateTrainer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	trainerID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var uid uuid.UUID
	var kind, name string
	var activeClients int
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT t.user_id, t.kind, u.full_name FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1 AND t.tenant_id=$2 AND t.deleted_at IS NULL`, trainerID, tc.TenantID).Scan(&uid, &kind, &name); err != nil {
			return fail(404, "Trainer not found.")
		}
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE tenant_id=$1 AND deleted_at IS NULL AND (CASE WHEN $2='nutritionist' THEN nutritionist_id ELSE trainer_id END)=$3`, tc.TenantID, kind, trainerID).Scan(&activeClients)
		if activeClients > 0 {
			return fail(400, fmt.Sprintf("%s still has %d assigned clients. Reassign those clients before deactivating.", name, activeClients))
		}
		_, err := tx.Exec(r.Context(), `UPDATE fitness.trainers SET status='inactive', deleted_at=now(), updated_at=now() WHERE id=$1`, trainerID)
		return err
	})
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
	_, _ = tx.Exec(r.Context(), `DELETE FROM platform.user_roles WHERE user_id=$1 AND tenant_id=$2 AND role_id=(SELECT id FROM platform.roles WHERE code=$3)`, uid, tc.TenantID, kind)
	_, _ = tx.Exec(r.Context(), `UPDATE platform.tenant_memberships SET status='left' WHERE user_id=$1 AND tenant_id=$2 AND role_code=$3`, uid, tc.TenantID, kind)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "trainer.deactivated", "trainer", trainerID.String(), map[string]any{"kind": kind})
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "staff_removed", Title: "Staff access removed", Body: "Your staff access at " + tc.Name + " was removed by the gym owner.", Link: "/app"})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- staff (admins and branch managers) ----------

func (s *Server) handleListStaff(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT u.id, u.full_name, u.email, COALESCE(u.phone,''), tm.role_code, COALESCE(r.name,''), COALESCE(tm.branch_id::text,''), COALESCE(b.name,''), tm.status, tm.joined_at
			FROM platform.tenant_memberships tm JOIN platform.users u ON u.id=tm.user_id LEFT JOIN platform.roles r ON r.code=tm.role_code
			LEFT JOIN fitness.branches b ON b.id=tm.branch_id
			WHERE tm.tenant_id=$1 AND tm.role_code IN ('gym_owner','gym_admin','branch_manager') ORDER BY tm.role_code, u.full_name`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, email, phone, roleCode, roleName, branchID, branchName, status string
			var joined time.Time
			if err := rows.Scan(&id, &name, &email, &phone, &roleCode, &roleName, &branchID, &branchName, &status, &joined); err != nil {
				return err
			}
			list = append(list, map[string]any{"user_id": id, "full_name": name, "email": email, "phone": phone, "role_code": roleCode, "role_name": roleName, "branch_id": branchID, "branch_name": branchName, "status": status, "joined_at": joined})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"staff": list})
}

type staffReq struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	RoleCode string `json:"role_code"`
	BranchID string `json:"branch_id"`
}

func (s *Server) handleCreateStaff(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	actor := userFrom(r.Context())
	var req staffReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.FullName)
	if len(name) < 2 || !validEmail(email) {
		writeErr(w, fail(400, "Full name and a valid email address are required."))
		return
	}
	if req.RoleCode != "gym_admin" && req.RoleCode != "branch_manager" {
		writeErr(w, fail(400, "Role must be gym_admin or branch_manager."))
		return
	}
	var branchID *uuid.UUID
	if req.RoleCode == "branch_manager" && strings.TrimSpace(req.BranchID) == "" {
		writeErr(w, fail(400, "Choose a branch for the branch manager."))
		return
	}
	if strings.TrimSpace(req.BranchID) != "" {
		id, perr := uuid.Parse(req.BranchID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid branch."))
			return
		}
		var ok bool
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.branches WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, id, tc.TenantID).Scan(&ok)
		if !ok {
			writeErr(w, fail(400, "The selected branch does not belong to this gym."))
			return
		}
		branchID = &id
	}
	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	var uid uuid.UUID
	var tempPassword string
	err = tx.QueryRow(r.Context(), `SELECT id FROM platform.users WHERE lower(email)=$1 AND deleted_at IS NULL`, email).Scan(&uid)
	if err == pgx.ErrNoRows {
		if req.Password == "" {
			tempPassword = "Jfd@" + randomHex(3) + "1"
			req.Password = tempPassword
		} else if !validPassword(req.Password) {
			writeErr(w, fail(400, "Password must be at least 8 characters and include a letter and a number."))
			return
		}
		hash, herr := bcryptHash(req.Password)
		if herr != nil {
			writeErr(w, herr)
			return
		}
		if err := tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
			email, name, nullStr(req.Phone), hash).Scan(&uid); err != nil {
			writeErr(w, err)
			return
		}
		_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
	} else if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code=$4 ON CONFLICT DO NOTHING`, uid, tc.TenantID, branchID, req.RoleCode)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,$3,$4,'active')
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET role_code=EXCLUDED.role_code, branch_id=EXCLUDED.branch_id, status='active'`, tc.TenantID, uid, req.RoleCode, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "staff.created", "user", uid.String(), map[string]any{"email": email, "role": req.RoleCode, "branch_id": req.BranchID})
	_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "welcome", Title: "You were added to " + tc.Name, Body: "You now have " + strings.ReplaceAll(req.RoleCode, "_", " ") + " access. Log in to your workspace to begin.", Link: "/gym/" + tc.Slug + "/dashboard", DedupeKey: "staff_welcome"})
	_ = actor
	writeJSON(w, 201, map[string]any{"user_id": uid.String(), "temp_password": tempPassword})
}

func (s *Server) handleStaffStatus(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	actor := userFrom(r.Context())
	targetID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Status != "active" && req.Status != "suspended" {
		writeErr(w, fail(400, "Status must be active or suspended."))
		return
	}
	if targetID == actor.ID {
		writeErr(w, fail(400, "You cannot change your own staff status."))
		return
	}
	var roleCode string
	err = s.db.Admin.QueryRow(r.Context(), `SELECT role_code FROM platform.tenant_memberships WHERE user_id=$1 AND tenant_id=$2`, targetID, tc.TenantID).Scan(&roleCode)
	if err != nil {
		writeErr(w, fail(404, "Staff member not found."))
		return
	}
	if roleCode == "gym_owner" {
		writeErr(w, fail(400, "The gym owner account cannot be suspended here."))
		return
	}
	_, err = s.db.Admin.Exec(r.Context(), `UPDATE platform.tenant_memberships SET status=$3 WHERE user_id=$1 AND tenant_id=$2`, targetID, tc.TenantID, req.Status)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "staff.status_changed", "user", targetID.String(), map[string]any{"status": req.Status, "role": roleCode})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- branches ----------

func (s *Server) handleListBranches(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT b.id, b.name, COALESCE(b.code,''), COALESCE(b.address,''), COALESCE(b.city,''), COALESCE(b.state,''), COALESCE(b.pincode,''),
			COALESCE(b.phone,''), COALESCE(b.email,''), COALESCE(b.opening_time,''), COALESCE(b.closing_time,''), COALESCE(b.capacity,0), b.is_active,
			(SELECT COUNT(*) FROM fitness.clients c WHERE c.branch_id=b.id AND c.deleted_at IS NULL),
			(SELECT COUNT(*) FROM fitness.trainers t WHERE t.branch_id=b.id AND t.deleted_at IS NULL)
			FROM fitness.branches b WHERE b.tenant_id=$1 AND b.deleted_at IS NULL ORDER BY b.created_at`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, code, addr, city, state, pin, phone, email, open, close string
			var cap, members, trainers int
			var active bool
			if err := rows.Scan(&id, &name, &code, &addr, &city, &state, &pin, &phone, &email, &open, &close, &cap, &active, &members, &trainers); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "name": name, "code": code, "address": addr, "city": city, "state": state, "pincode": pin, "phone": phone, "email": email,
				"opening_time": open, "closing_time": close, "capacity": cap, "is_active": active, "member_count": members, "trainer_count": trainers})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"branches": list})
}

type branchReq struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Address     string `json:"address"`
	City        string `json:"city"`
	State       string `json:"state"`
	Pincode     string `json:"pincode"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	OpeningTime string `json:"opening_time"`
	ClosingTime string `json:"closing_time"`
	Capacity    int    `json:"capacity"`
	IsActive    *bool  `json:"is_active"`
}

func (s *Server) handleCreateBranch(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req branchReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if len(strings.TrimSpace(req.Name)) < 2 {
		writeErr(w, fail(400, "Branch name is required."))
		return
	}
	if req.Email != "" && !validEmail(req.Email) {
		writeErr(w, fail(400, "Enter a valid branch email."))
		return
	}
	if req.Capacity < 0 {
		writeErr(w, fail(400, "Capacity cannot be negative."))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.branches (tenant_id, name, code, address, city, state, pincode, phone, email, opening_time, closing_time, capacity, is_active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`,
			tc.TenantID, strings.TrimSpace(req.Name), nullStr(req.Code), nullStr(req.Address), nullStr(req.City), nullStr(req.State), nullStr(req.Pincode), nullStr(req.Phone), nullStr(req.Email),
			nullStr(valOr(req.OpeningTime, "05:00")), nullStr(valOr(req.ClosingTime, "22:00")), req.Capacity, active).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "branch.created", "branch", id.String(), map[string]any{"name": req.Name})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleUpdateBranch(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req branchReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var cur branchReq
		var active bool
		err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(code,''), COALESCE(address,''), COALESCE(city,''), COALESCE(state,''), COALESCE(pincode,''), COALESCE(phone,''), COALESCE(email,''),
			COALESCE(opening_time,''), COALESCE(closing_time,''), COALESCE(capacity,0), is_active FROM fitness.branches WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL FOR UPDATE`, id, tc.TenantID).
			Scan(&cur.Name, &cur.Code, &cur.Address, &cur.City, &cur.State, &cur.Pincode, &cur.Phone, &cur.Email, &cur.OpeningTime, &cur.ClosingTime, &cur.Capacity, &active)
		if err != nil {
			return fail(404, "Branch not found.")
		}
		if n := strings.TrimSpace(req.Name); n != "" {
			cur.Name = n
		}
		if req.Code != "" {
			cur.Code = req.Code
		}
		if req.Address != "" {
			cur.Address = req.Address
		}
		if req.City != "" {
			cur.City = req.City
		}
		if req.State != "" {
			cur.State = req.State
		}
		if req.Pincode != "" {
			cur.Pincode = req.Pincode
		}
		if req.Phone != "" {
			cur.Phone = req.Phone
		}
		if req.Email != "" {
			if !validEmail(req.Email) {
				return fail(400, "Enter a valid branch email.")
			}
			cur.Email = req.Email
		}
		if req.OpeningTime != "" {
			cur.OpeningTime = req.OpeningTime
		}
		if req.ClosingTime != "" {
			cur.ClosingTime = req.ClosingTime
		}
		if req.Capacity > 0 {
			cur.Capacity = req.Capacity
		}
		if req.IsActive != nil {
			active = *req.IsActive
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.branches SET name=$2, code=$3, address=$4, city=$5, state=$6, pincode=$7, phone=$8, email=$9, opening_time=$10, closing_time=$11, capacity=$12, is_active=$13, updated_at=now() WHERE id=$1`,
			id, cur.Name, nullStr(cur.Code), nullStr(cur.Address), nullStr(cur.City), nullStr(cur.State), nullStr(cur.Pincode), nullStr(cur.Phone), nullStr(cur.Email), nullStr(cur.OpeningTime), nullStr(cur.ClosingTime), cur.Capacity, active)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "branch.updated", "branch", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteBranch(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var members, staff, branches int
		if err := tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.clients WHERE branch_id=$1 AND deleted_at IS NULL`, id).Scan(&members); err != nil {
			return fail(404, "Branch not found.")
		}
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.trainers WHERE branch_id=$1 AND deleted_at IS NULL`, id).Scan(&staff)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.branches WHERE tenant_id=$2 AND deleted_at IS NULL`, id, tc.TenantID).Scan(&branches)
		if branches <= 1 {
			return fail(400, "A gym needs at least one branch.")
		}
		if members > 0 || staff > 0 {
			return fail(400, fmt.Sprintf("This branch still has %d members and %d staff. Move them to another branch first.", members, staff))
		}
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.branches SET deleted_at=now(), is_active=false, updated_at=now() WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "branch.deleted", "branch", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- membership plans ----------

type membershipPlanReq struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	DurationMonths  int      `json:"duration_months"`
	Price           float64  `json:"price"`
	JoiningFee      float64  `json:"joining_fee"`
	PTSessions      int      `json:"pt_sessions"`
	Features        []string `json:"features"`
	IsActive        *bool    `json:"is_active"`
	SortOrder       int      `json:"sort_order"`
}

func (s *Server) handleListMembershipPlans(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT mp.id, mp.name, COALESCE(mp.description,''), mp.duration_months, mp.price::float8, mp.joining_fee::float8, mp.pt_sessions, mp.features, mp.is_active, mp.sort_order,
			(SELECT COUNT(*) FROM fitness.client_memberships cm WHERE cm.plan_id=mp.id AND cm.status IN ('active','pending','frozen'))
			FROM fitness.membership_plans mp WHERE mp.tenant_id=$1 ORDER BY mp.sort_order, mp.price`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, desc string
			var months, pt, sortOrder, activeCount int
			var price, joining float64
			var features []byte
			var active bool
			if err := rows.Scan(&id, &name, &desc, &months, &price, &joining, &pt, &features, &active, &sortOrder, &activeCount); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "name": name, "description": desc, "duration_months": months, "price": price, "joining_fee": joining,
				"pt_sessions": pt, "features": parseFeatures(features), "is_active": active, "sort_order": sortOrder, "active_memberships": activeCount})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plans": list})
}

func (s *Server) handleCreateMembershipPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req membershipPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if len(strings.TrimSpace(req.Name)) < 2 || req.DurationMonths < 1 || req.DurationMonths > 120 || req.Price < 0 || req.Price > 10000000 {
		writeErr(w, fail(400, "Enter a plan name, duration (1-120 months) and a valid price."))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	if req.Features == nil {
		req.Features = []string{}
	}
	features, _ := json.Marshal(req.Features)
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.membership_plans (tenant_id, name, description, duration_months, price, joining_fee, pt_sessions, features, is_active, sort_order)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9,$10) RETURNING id`,
			tc.TenantID, strings.TrimSpace(req.Name), nullStr(req.Description), req.DurationMonths, req.Price, req.JoiningFee, req.PTSessions, string(features), active, req.SortOrder).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership_plan.created", "membership_plan", id.String(), map[string]any{"name": req.Name, "price": req.Price})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleUpdateMembershipPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req membershipPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var curName, curDesc string
		var curMonths, curPT, curSort int
		var curPrice, curFee float64
		var curFeatures []byte
		var curActive bool
		err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(description,''), duration_months, price::float8, joining_fee::float8, pt_sessions, features, is_active, sort_order
			FROM fitness.membership_plans WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, tc.TenantID).Scan(&curName, &curDesc, &curMonths, &curPrice, &curFee, &curPT, &curFeatures, &curActive, &curSort)
		if err != nil {
			return fail(404, "Membership plan not found.")
		}
		if n := strings.TrimSpace(req.Name); n != "" {
			curName = n
		}
		if req.Description != "" {
			curDesc = req.Description
		}
		if req.DurationMonths > 0 {
			if req.DurationMonths > 120 {
				return fail(400, "Duration cannot exceed 120 months.")
			}
			curMonths = req.DurationMonths
		}
		if req.Price > 0 {
			curPrice = req.Price
		}
		if req.JoiningFee > 0 {
			curFee = req.JoiningFee
		}
		if req.PTSessions > 0 {
			curPT = req.PTSessions
		}
		if req.Features != nil {
			curFeatures, _ = json.Marshal(req.Features)
		}
		if req.IsActive != nil {
			curActive = *req.IsActive
		}
		if req.SortOrder > 0 {
			curSort = req.SortOrder
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.membership_plans SET name=$2, description=$3, duration_months=$4, price=$5, joining_fee=$6, pt_sessions=$7, features=$8::jsonb, is_active=$9, sort_order=$10, updated_at=now() WHERE id=$1`,
			id, curName, nullStr(curDesc), curMonths, curPrice, curFee, curPT, string(curFeatures), curActive, curSort)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership_plan.updated", "membership_plan", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMembershipPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	deactivated := false
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var used int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id WHERE cm.plan_id=$1 AND mp.tenant_id=$2`, id, tc.TenantID).Scan(&used)
		if used > 0 {
			tag, err := tx.Exec(r.Context(), `UPDATE fitness.membership_plans SET is_active=false, updated_at=now() WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return fail(404, "Membership plan not found.")
			}
			deactivated = true
			return nil
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.membership_plans WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Membership plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership_plan.deleted", "membership_plan", id.String(), map[string]any{"deactivated": deactivated})
	writeJSON(w, 200, map[string]any{"ok": true, "deactivated": deactivated})
}

// ---------- offers ----------

type offerReq struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	DiscountType  string  `json:"discount_type"`
	DiscountValue float64 `json:"discount_value"`
	ValidFrom     string  `json:"valid_from"`
	ValidUntil    string  `json:"valid_until"`
	MaxUses       *int    `json:"max_uses"`
	IsActive      *bool   `json:"is_active"`
}

func (s *Server) handleListOffers(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, code, name, discount_type, discount_value::float8, to_char(valid_from,'YYYY-MM-DD'), to_char(valid_until,'YYYY-MM-DD'),
			max_uses, used_count, is_active FROM fitness.offers WHERE tenant_id=$1 ORDER BY created_at DESC`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, code, name, dtype, vf, vu string
			var dval float64
			var maxUses *int
			var used int
			var active bool
			if err := rows.Scan(&id, &code, &name, &dtype, &dval, &vf, &vu, &maxUses, &used, &active); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "code": code, "name": name, "discount_type": dtype, "discount_value": dval, "valid_from": vf, "valid_until": vu, "max_uses": maxUses, "used_count": used, "is_active": active})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"offers": list})
}

func (s *Server) handleCreateOffer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req offerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if len(code) < 3 || len(code) > 24 || strings.ContainsAny(code, " \t\n") {
		writeErr(w, fail(400, "Offer code must be 3-24 characters with no spaces."))
		return
	}
	if len(strings.TrimSpace(req.Name)) < 2 {
		writeErr(w, fail(400, "Offer name is required."))
		return
	}
	if req.DiscountType != "percent" && req.DiscountType != "fixed" {
		writeErr(w, fail(400, "Discount type must be percent or fixed."))
		return
	}
	if req.DiscountValue <= 0 || (req.DiscountType == "percent" && req.DiscountValue > 100) {
		writeErr(w, fail(400, "Enter a valid discount value."))
		return
	}
	if req.MaxUses != nil && *req.MaxUses <= 0 {
		writeErr(w, fail(400, "Max uses must be positive."))
		return
	}
	validFrom := time.Now()
	if strings.TrimSpace(req.ValidFrom) != "" {
		validFrom, _ = time.Parse("2006-01-02", req.ValidFrom)
	}
	var validUntil *time.Time
	if strings.TrimSpace(req.ValidUntil) != "" {
		t, err := time.Parse("2006-01-02", req.ValidUntil)
		if err != nil {
			writeErr(w, fail(400, "Invalid valid-until date."))
			return
		}
		if t.Before(validFrom) {
			writeErr(w, fail(400, "Valid-until date must be on or after the start date."))
			return
		}
		validUntil = &t
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `INSERT INTO fitness.offers (tenant_id, code, name, discount_type, discount_value, valid_from, valid_until, max_uses, is_active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, tc.TenantID, code, strings.TrimSpace(req.Name), req.DiscountType, req.DiscountValue, dateOnly(validFrom), validUntil, req.MaxUses, active).Scan(&id)
		if err != nil && strings.Contains(err.Error(), "offers_tenant_id_code_key") {
			return fail(409, "An offer with this code already exists.")
		}
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "offer.created", "offer", id.String(), map[string]any{"code": code})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleUpdateOffer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req offerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var curName, curDtype, curUntil string
		var curVal float64
		var curMax *int
		var curActive bool
		err := tx.QueryRow(r.Context(), `SELECT name, discount_type, discount_value::float8, COALESCE(to_char(valid_until,'YYYY-MM-DD'),''), max_uses, is_active
			FROM fitness.offers WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, tc.TenantID).Scan(&curName, &curDtype, &curVal, &curUntil, &curMax, &curActive)
		if err != nil {
			return fail(404, "Offer not found.")
		}
		if n := strings.TrimSpace(req.Name); n != "" {
			curName = n
		}
		if req.DiscountType == "percent" || req.DiscountType == "fixed" {
			curDtype = req.DiscountType
		}
		if req.DiscountValue > 0 {
			curVal = req.DiscountValue
		}
		if curDtype == "percent" && curVal > 100 {
			return fail(400, "Percentage discount cannot exceed 100.")
		}
		if req.ValidUntil != "" {
			curUntil = req.ValidUntil
		}
		if req.MaxUses != nil {
			curMax = req.MaxUses
		}
		if req.IsActive != nil {
			curActive = *req.IsActive
		}
		var untilPtr *string
		if curUntil != "" {
			untilPtr = &curUntil
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.offers SET name=$2, discount_type=$3, discount_value=$4, valid_until=$5::date, max_uses=$6, is_active=$7 WHERE id=$1`, id, curName, curDtype, curVal, untilPtr, curMax, curActive)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "offer.updated", "offer", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteOffer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.offers WHERE id=$1 AND tenant_id=$2`, id, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Offer not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "offer.deleted", "offer", id.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}
