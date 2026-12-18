package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

type updateMemberReq struct {
	FullName             *string  `json:"full_name"`
	Phone                *string  `json:"phone"`
	DateOfBirth          *string  `json:"date_of_birth"`
	Gender               *string  `json:"gender"`
	HeightCM             *float64 `json:"height_cm"`
	Goal                 *string  `json:"goal"`
	ActivityLevel        *string  `json:"activity_level"`
	MedicalConditions    *string  `json:"medical_conditions"`
	Injuries             *string  `json:"injuries"`
	EmergencyContactName *string  `json:"emergency_contact_name"`
	EmergencyContactPhone *string `json:"emergency_contact_phone"`
	Address              *string  `json:"address"`
	City                 *string  `json:"city"`
	Notes                *string  `json:"notes"`
	Status               *string  `json:"status"`
	BranchID             *string  `json:"branch_id"`
}

func (s *Server) handleUpdateMember(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req updateMemberReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		sc, err := s.buildStaffScope(r.Context(), tx, tc)
		if err != nil {
			return err
		}
		c, err := getClientInfo(r.Context(), tx, tc.TenantID, clientID, true)
		if err != nil {
			return err
		}
		if !sc.allows(c.BranchID, c.TrainerID, c.NutritionistID) {
			return fail(403, "This member is outside your assigned branch or client list.")
		}
		// Current values
		var curName, curPhone, curGender, curGoal, curActivity, curMed, curInj, curEmName, curEmPhone, curAddr, curCity, curNotes string
		var curDob *time.Time
		var curHeight *float64
		var curConsent bool
		var curConsentAt *time.Time
		var curBranch *uuid.UUID
		err = tx.QueryRow(r.Context(), `SELECT u.full_name, COALESCE(u.phone,''), p.date_of_birth, COALESCE(p.gender,''), p.height_cm::float8,
			COALESCE(c.goal,''), COALESCE(c.activity_level,''), COALESCE(c.medical_conditions,''), COALESCE(c.injuries,''),
			COALESCE(c.emergency_contact_name,''), COALESCE(c.emergency_contact_phone,''), COALESCE(c.address,''), COALESCE(c.city,''), COALESCE(c.notes,''),
			c.health_consent, c.health_consent_at, c.branch_id
			FROM fitness.clients c JOIN platform.users u ON u.id=c.user_id LEFT JOIN fitness.profiles p ON p.user_id=c.user_id
			WHERE c.id=$1`, clientID).Scan(&curName, &curPhone, &curDob, &curGender, &curHeight, &curGoal, &curActivity, &curMed, &curInj, &curEmName, &curEmPhone, &curAddr, &curCity, &curNotes, &curConsent, &curConsentAt, &curBranch)
		if err != nil {
			return err
		}
		// Apply updates
		if req.FullName != nil {
			n := strings.TrimSpace(*req.FullName)
			if len(n) < 2 {
				return fail(400, "Member name is too short.")
			}
			curName = n
		}
		if req.Phone != nil {
			curPhone = strings.TrimSpace(*req.Phone)
		}
		healthTouched := false
		if req.DateOfBirth != nil {
			healthTouched = true
			if strings.TrimSpace(*req.DateOfBirth) == "" {
				curDob = nil
			} else {
				d, derr := time.Parse("2006-01-02", strings.TrimSpace(*req.DateOfBirth))
				if derr != nil {
					return fail(400, "Invalid date of birth. Use YYYY-MM-DD.")
				}
				curDob = &d
			}
		}
		if req.Gender != nil {
			curGender = strings.TrimSpace(*req.Gender)
		}
		if req.HeightCM != nil {
			healthTouched = true
			if *req.HeightCM > 0 && (*req.HeightCM < 80 || *req.HeightCM > 250) {
				return fail(400, "Height must be between 80 and 250 cm.")
			}
			if *req.HeightCM <= 0 {
				curHeight = nil
			} else {
				h := *req.HeightCM
				curHeight = &h
			}
		}
		if req.Goal != nil {
			curGoal = strings.TrimSpace(*req.Goal)
		}
		if req.ActivityLevel != nil {
			curActivity = strings.TrimSpace(*req.ActivityLevel)
		}
		if req.MedicalConditions != nil {
			healthTouched = true
			curMed = strings.TrimSpace(*req.MedicalConditions)
		}
		if req.Injuries != nil {
			healthTouched = true
			curInj = strings.TrimSpace(*req.Injuries)
		}
		if req.EmergencyContactName != nil {
			curEmName = strings.TrimSpace(*req.EmergencyContactName)
		}
		if req.EmergencyContactPhone != nil {
			curEmPhone = strings.TrimSpace(*req.EmergencyContactPhone)
		}
		if req.Address != nil {
			curAddr = strings.TrimSpace(*req.Address)
		}
		if req.City != nil {
			curCity = strings.TrimSpace(*req.City)
		}
		if req.Notes != nil {
			curNotes = strings.TrimSpace(*req.Notes)
		}
		curStatus := c.Status
		if req.Status != nil {
			st := strings.ToLower(strings.TrimSpace(*req.Status))
			switch st {
			case "active", "inactive", "frozen", "cancelled":
				curStatus = st
			default:
				return fail(400, "Invalid member status.")
			}
		}
		if healthTouched && !curConsent {
			return fail(403, "This member has not consented to health data storage. Record consent before editing health fields.")
		}
		if req.BranchID != nil {
			if !sc.ViewAll {
				return fail(403, "You cannot change a member's branch.")
			}
			if strings.TrimSpace(*req.BranchID) == "" {
				curBranch = nil
			} else {
				bid, perr := uuid.Parse(*req.BranchID)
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
		}
		_, err = tx.Exec(r.Context(), `UPDATE platform.users SET full_name=$2, phone=$3, updated_at=now() WHERE id=$1`, c.UserID, curName, nullStr(curPhone))
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, phone, goal, activity_level, health_consent, health_consent_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			ON CONFLICT (user_id) DO UPDATE SET date_of_birth=EXCLUDED.date_of_birth, gender=EXCLUDED.gender, height_cm=EXCLUDED.height_cm,
				phone=EXCLUDED.phone, goal=EXCLUDED.goal, activity_level=EXCLUDED.activity_level, health_consent=EXCLUDED.health_consent,
				health_consent_at=EXCLUDED.health_consent_at, updated_at=now()`,
			c.UserID, curDob, nullStr(curGender), curHeight, nullStr(curPhone), nullStr(curGoal), nullStr(curActivity), curConsent, curConsentAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.clients SET goal=$2, activity_level=$3, medical_conditions=$4, injuries=$5,
			emergency_contact_name=$6, emergency_contact_phone=$7, address=$8, city=$9, notes=$10, status=$11, branch_id=$12, updated_at=now() WHERE id=$1`,
			clientID, nullStr(curGoal), nullStr(curActivity), nullStr(curMed), nullStr(curInj), nullStr(curEmName), nullStr(curEmPhone), nullStr(curAddr), nullStr(curCity), nullStr(curNotes), curStatus, curBranch)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.updated", "client", clientID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMember(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var cinfo *clientInfo
	// Scope + RLS check first.
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var e error
		cinfo, e = s.requireClientAccess(r.Context(), tx, tc, clientID, false)
		return e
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
	_, err = tx.Exec(r.Context(), `UPDATE fitness.clients SET deleted_at=now(), status='cancelled', updated_at=now() WHERE id=$1 AND tenant_id=$2`, clientID, tc.TenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE fitness.client_memberships SET status='cancelled', updated_at=now() WHERE client_id=$1 AND status IN ('pending','active','frozen')`, clientID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `DELETE FROM platform.user_roles WHERE user_id=$1 AND tenant_id=$2 AND role_id=(SELECT id FROM platform.roles WHERE code='gym_client')`, cinfo.UserID, tc.TenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE platform.tenant_memberships SET status='left' WHERE user_id=$1 AND tenant_id=$2 AND role_code='gym_client'`, cinfo.UserID, tc.TenantID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.deleted", "client", clientID.String(), map[string]any{"email": cinfo.Email, "name": cinfo.FullName})
	_ = s.notify(r.Context(), NotifyInput{UserID: cinfo.UserID, TenantID: &tc.TenantID, Type: "member_removed", Title: "Membership removed", Body: "Your membership at " + tc.Name + " was removed by the gym team.", Link: "/app"})
	writeJSON(w, 200, map[string]any{"ok": true})
}
