package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

// ---------- measurements ----------

type measurementReq struct {
	WeightKG     *float64 `json:"weight_kg"`
	HeightCM     *float64 `json:"height_cm"`
	BodyFatPct   *float64 `json:"body_fat_pct"`
	MuscleMassKG *float64 `json:"muscle_mass_kg"`
	WaistCM      *float64 `json:"waist_cm"`
	ChestCM      *float64 `json:"chest_cm"`
	HipCM        *float64 `json:"hip_cm"`
	ArmCM        *float64 `json:"arm_cm"`
	ThighCM      *float64 `json:"thigh_cm"`
	Notes        string   `json:"notes"`
}

func validateMeasurement(req *measurementReq) error {
	check := func(name string, v *float64, min, max float64) error {
		if v != nil && (*v < min || *v > max) {
			return fail(400, fmt.Sprintf("%s must be between %.0f and %.0f.", name, min, max))
		}
		return nil
	}
	if err := check("Weight", req.WeightKG, 20, 400); err != nil {
		return err
	}
	if err := check("Height", req.HeightCM, 80, 250); err != nil {
		return err
	}
	if err := check("Body fat", req.BodyFatPct, 2, 75); err != nil {
		return err
	}
	if err := check("Muscle mass", req.MuscleMassKG, 3, 150); err != nil {
		return err
	}
	for name, v := range map[string]*float64{"Waist": req.WaistCM, "Chest": req.ChestCM, "Hip": req.HipCM, "Arm": req.ArmCM, "Thigh": req.ThighCM} {
		if err := check(name, v, 15, 250); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) handleStaffAddMeasurement(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req measurementReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if err := validateMeasurement(&req); err != nil {
		writeErr(w, err)
		return
	}
	if req.WeightKG == nil && req.HeightCM == nil && req.BodyFatPct == nil && req.MuscleMassKG == nil && req.WaistCM == nil && req.ChestCM == nil && req.HipCM == nil && req.ArmCM == nil && req.ThighCM == nil {
		writeErr(w, fail(400, "Enter at least one measurement value."))
		return
	}
	var measuredAt time.Time
	var bmiVal *float64
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false)
		if err != nil {
			return err
		}
		if !c.HealthConsent {
			return fail(403, "This member has not consented to health data storage. Record consent first.")
		}
		var profileHeight *float64
		_ = tx.QueryRow(r.Context(), `SELECT height_cm::float8 FROM fitness.profiles WHERE user_id=$1`, c.UserID).Scan(&profileHeight)
		var latestHeight *float64
		_ = tx.QueryRow(r.Context(), `SELECT height_cm::float8 FROM fitness.measurements WHERE client_id=$1 AND height_cm IS NOT NULL ORDER BY recorded_at DESC LIMIT 1`, clientID).Scan(&latestHeight)
		height := profileHeight
		if latestHeight != nil {
			height = latestHeight
		}
		if req.HeightCM != nil {
			height = req.HeightCM
		}
		var bmi *float64
		if req.WeightKG != nil && height != nil && *height > 0 {
			b := calcBMI(*req.WeightKG, *height)
			bmi = &b
			bmiVal = &b
		}
		measuredAt = time.Now()
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.measurements (tenant_id, user_id, client_id, weight_kg, height_cm, body_fat_pct, muscle_mass_kg,
			waist_cm, chest_cm, hip_cm, arm_cm, thigh_cm, bmi, notes, recorded_by, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
			tc.TenantID, c.UserID, clientID, req.WeightKG, height, req.BodyFatPct, req.MuscleMassKG, req.WaistCM, req.ChestCM, req.HipCM, req.ArmCM, req.ThighCM, bmi, nullStr(req.Notes), u.ID, measuredAt)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.measurement_added", "client", clientID.String(), map[string]any{"weight_kg": req.WeightKG})
	var clientUser uuid.UUID
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT user_id FROM fitness.clients WHERE id=$1`, clientID).Scan(&clientUser)
	summary := "New progress measurements were recorded by your gym team."
	if req.WeightKG != nil {
		summary = fmt.Sprintf("New progress update: weight %.1f kg.", *req.WeightKG)
		if bmiVal != nil {
			summary = fmt.Sprintf("New progress update: weight %.1f kg, BMI %.1f (%s).", *req.WeightKG, *bmiVal, bmiCategory(*bmiVal))
		}
	}
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "progress_update", Title: "Progress update recorded", Body: summary, Link: "/app/progress?gym=" + tc.Slug})
	writeJSON(w, 201, map[string]any{"ok": true, "recorded_at": measuredAt, "bmi": bmiVal})
}

// ---------- attendance ----------

func (s *Server) handleStaffCheckin(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var body struct {
		Notes string `json:"notes"`
	}
	_ = decodeBody(w, r, &body)
	var attID uuid.UUID
	var clientUser uuid.UUID
	var trainerID *uuid.UUID
	var clientName string
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		if c.Status == "cancelled" || c.Status == "frozen" {
			return fail(400, "This member's account is "+c.Status+". Reactivate it before check-in.")
		}
		clientUser, trainerID, clientName = c.UserID, c.TrainerID, c.FullName
		var active bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.client_memberships WHERE client_id=$1 AND status='active' AND start_date <= CURRENT_DATE AND end_date >= CURRENT_DATE)`, clientID).Scan(&active)
		if !active {
			return fail(400, "No active membership. Please pay or renew the membership before check-in.")
		}
		var today bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.attendance WHERE client_id=$1 AND check_in_at::date = CURRENT_DATE)`, clientID).Scan(&today)
		if today {
			return fail(409, "This member has already checked in today.")
		}
		if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.attendance (tenant_id, client_id, branch_id, method, recorded_by, notes)
			VALUES ($1,$2,$3,'manual',$4,$5) RETURNING id`, tc.TenantID, clientID, c.BranchID, u.ID, nullStr(body.Notes)).Scan(&attID); err != nil {
			return err
		}
		// Update attendance goals.
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.goals SET current_value = LEAST(COALESCE(target_value, current_value + 1), current_value + 1),
			status = CASE WHEN target_value IS NOT NULL AND current_value + 1 >= target_value THEN 'completed' ELSE status END, updated_at=now()
			WHERE client_id=$1 AND goal_type='attendance' AND status='active'`, clientID)
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "attendance.checkin", "client", clientID.String(), map[string]any{"attendance_id": attID.String(), "method": "manual"})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "attendance", Title: "Check-in recorded", Body: "You checked in at " + tc.Name + " today. Have a great workout!", Link: "/app?gym=" + tc.Slug})
	if trainerID != nil {
		if tuid, e := s.trainerUserID(r.Context(), *trainerID); e == nil {
			_ = s.notify(r.Context(), NotifyInput{UserID: tuid, TenantID: &tc.TenantID, Type: "attendance", Title: "Client checked in", Body: clientName + " checked in at " + tc.Name + " today.", Link: "/gym/" + tc.Slug + "/trainer/clients/" + clientID.String()})
		}
	}
	writeJSON(w, 201, map[string]any{"id": attID.String(), "ok": true})
}

func (s *Server) trainerUserID(ctx context.Context, trainerID uuid.UUID) (uuid.UUID, error) {
	var uid uuid.UUID
	err := s.db.Admin.QueryRow(ctx, `SELECT user_id FROM fitness.trainers WHERE id=$1`, trainerID).Scan(&uid)
	return uid, err
}
