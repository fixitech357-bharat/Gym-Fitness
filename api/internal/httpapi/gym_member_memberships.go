package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

func applyOfferTx(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, code, date string, price float64) (uuid.UUID, float64, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return uuid.Nil, 0, nil
	}
	var offerID uuid.UUID
	var dtype string
	var dval float64
	var maxUses *int
	var used int
	err := tx.QueryRow(ctx, `SELECT id, discount_type, discount_value::float8, max_uses, used_count FROM fitness.offers
		WHERE tenant_id=$1 AND upper(code)=$2 AND is_active=true AND valid_from <= $3 AND (valid_until IS NULL OR valid_until >= $3)`, tenantID, code, date).Scan(&offerID, &dtype, &dval, &maxUses, &used)
	if err != nil {
		return uuid.Nil, 0, fail(400, "This offer code is invalid or expired.")
	}
	if maxUses != nil && used >= *maxUses {
		return uuid.Nil, 0, fail(400, "This offer code has reached its limit.")
	}
	discount := 0.0
	if dtype == "percent" {
		discount = round2(price * dval / 100)
	} else {
		discount = round2(dval)
	}
	if discount > price {
		discount = price
	}
	_, _ = tx.Exec(ctx, `UPDATE fitness.offers SET used_count=used_count+1 WHERE id=$1`, offerID)
	return offerID, discount, nil
}

type createMembershipReq struct {
	PlanID        string `json:"plan_id"`
	StartDate     string `json:"start_date"`
	OfferCode     string `json:"offer_code"`
	RecordPayment bool   `json:"record_payment"`
	PaymentMethod string `json:"payment_method"`
	Notes         string `json:"notes"`
}

func (s *Server) handleCreateMembership(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req createMembershipReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		writeErr(w, fail(400, "Please choose a membership plan."))
		return
	}
	var membershipID, invoiceID uuid.UUID
	var startOut, endOut string
	var totalOut float64
	var statusOut string
	var clientUser uuid.UUID
	var planName string
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		var months int
		var price float64
		if err := tx.QueryRow(r.Context(), `SELECT name, duration_months, price::float8 FROM fitness.membership_plans WHERE id=$1 AND tenant_id=$2 AND is_active=true`, planID, tc.TenantID).Scan(&planName, &months, &price); err != nil {
			return fail(400, "The selected membership plan is not available.")
		}
		startDate := time.Now()
		if strings.TrimSpace(req.StartDate) != "" {
			startDate, err = parseDate(req.StartDate)
			if err != nil {
				return err
			}
		}
		// Renewals start when the current active membership ends so no paid days are lost.
		var maxEnd *time.Time
		_ = tx.QueryRow(r.Context(), `SELECT MAX(end_date) FROM fitness.client_memberships WHERE client_id=$1 AND status='active' AND end_date >= $2`, clientID, dateOnly(startDate)).Scan(&maxEnd)
		if maxEnd != nil && maxEnd.After(startDate) {
			startDate = *maxEnd
		}
		_, discount, err := applyOfferTx(r.Context(), tx, tc.TenantID, req.OfferCode, dateOnly(startDate), price)
		if err != nil {
			return err
		}
		total := round2(price - discount)
		status := "pending"
		var paidAt *time.Time
		paid := 0.0
		method := strings.ToLower(valOr(req.PaymentMethod, "cash"))
		if method != "cash" && method != "upi" && method != "card" && method != "netbanking" {
			method = "cash"
		}
		if req.RecordPayment {
			status = "active"
			paid = total
			now := time.Now()
			paidAt = &now
		}
		endDate := addMonths(startDate, months)
		err = tx.QueryRow(r.Context(), `INSERT INTO fitness.client_memberships (tenant_id, client_id, plan_id, start_date, end_date, status, price, discount, total, amount_paid, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
			tc.TenantID, clientID, planID, dateOnly(startDate), dateOnly(endDate), status, price, discount, total, paid, u.ID).Scan(&membershipID)
		if err != nil {
			return err
		}
		invoiceID, err = createInvoiceTx(r.Context(), tx, invoiceParams{
			TenantID: &tc.TenantID, UserID: c.UserID, ReferenceType: "membership", ReferenceID: &membershipID,
			Description: planName + " Membership - " + tc.Name, LineItemDesc: planName + " membership (" + dateOnly(startDate) + " to " + dateOnly(endDate) + ")",
			Price: price, Discount: discount, Total: total, Status: status, PaidAt: paidAt, Method: method, DueDate: time.Now(),
		})
		if err != nil {
			return err
		}
		if req.RecordPayment {
			if err := recordManualPaymentTx(r.Context(), tx, invoiceID, &tc.TenantID, c.UserID, total, method); err != nil {
				return err
			}
			if _, err := tx.Exec(r.Context(), `UPDATE fitness.clients SET status='active', updated_at=now() WHERE id=$1`, clientID); err != nil {
				return err
			}
		}
		startOut, endOut, totalOut, statusOut = dateOnly(startDate), dateOnly(endDate), total, status
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership.created", "client", clientID.String(), map[string]any{"membership_id": membershipID.String(), "plan": planName, "total": totalOut, "paid": req.RecordPayment})
	if req.RecordPayment {
		_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "payment_receipt", Title: "Membership payment received", Body: fmt.Sprintf("Your %s membership at %s is active. Amount paid: ₹%.0f.", planName, tc.Name, totalOut), Link: "/app/membership?gym=" + tc.Slug})
	} else {
		_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "payment_due", Title: "Membership payment due", Body: fmt.Sprintf("Your %s membership at %s is pending payment of ₹%.0f.", planName, tc.Name, totalOut), Link: "/app/membership?gym=" + tc.Slug})
	}
	writeJSON(w, 201, map[string]any{"membership_id": membershipID.String(), "invoice_id": invoiceID.String(), "status": statusOut, "start_date": startOut, "end_date": endOut, "total": totalOut})
}

type freezeReq struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Reason    string `json:"reason"`
}

func (s *Server) handleFreezeMembership(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	mid, err := parseUUID(chi.URLParam(r, "mid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req freezeReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	start := time.Now()
	if strings.TrimSpace(req.StartDate) != "" {
		start, err = parseDate(req.StartDate)
		if err != nil {
			writeErr(w, err)
			return
		}
	}
	end, err := parseDate(req.EndDate)
	if err != nil {
		writeErr(w, err)
		return
	}
	if start.Before(time.Now().AddDate(0, 0, -1)) {
		writeErr(w, fail(400, "Freeze start date cannot be in the past."))
		return
	}
	if !end.After(start) {
		writeErr(w, fail(400, "Freeze end date must be after the start date."))
		return
	}
	days := int(end.Sub(start).Hours()/24) + 1
	if days > 60 {
		writeErr(w, fail(400, "A membership can be frozen for up to 60 days at a time."))
		return
	}
	var newEnd string
	var clientUser uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		var st string
		var endDate time.Time
		if err := tx.QueryRow(r.Context(), `SELECT status, end_date FROM fitness.client_memberships WHERE id=$1 AND client_id=$2 AND tenant_id=$3 FOR UPDATE`, mid, clientID, tc.TenantID).Scan(&st, &endDate); err != nil {
			return fail(404, "Membership not found.")
		}
		if st != "active" {
			return fail(400, "Only an active membership can be frozen.")
		}
		newEndDate := endDate.AddDate(0, 0, days)
		_, err = tx.Exec(r.Context(), `UPDATE fitness.client_memberships SET status='frozen', freeze_start=$2, freeze_end=$3, end_date=$4, auto_renew=false, updated_at=now() WHERE id=$1`, mid, dateOnly(start), dateOnly(end), dateOnly(newEndDate))
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.clients SET status='frozen', updated_at=now() WHERE id=$1 AND status <> 'cancelled'`, clientID)
		newEnd = dateOnly(newEndDate)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership.frozen", "client", clientID.String(), map[string]any{"membership_id": mid.String(), "from": dateOnly(start), "to": dateOnly(end), "days": days})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "membership_frozen", Title: "Membership frozen", Body: fmt.Sprintf("Your membership is frozen from %s to %s. Your new expiry date is %s.", dateOnly(start), dateOnly(end), newEnd), Link: "/app/membership?gym=" + tc.Slug})
	writeJSON(w, 200, map[string]any{"ok": true, "new_end_date": newEnd, "frozen_days": days})
}

func (s *Server) handleCancelMembership(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	mid, err := parseUUID(chi.URLParam(r, "mid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var clientUser uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		var st string
		if err := tx.QueryRow(r.Context(), `SELECT status FROM fitness.client_memberships WHERE id=$1 AND client_id=$2 AND tenant_id=$3 FOR UPDATE`, mid, clientID, tc.TenantID).Scan(&st); err != nil {
			return fail(404, "Membership not found.")
		}
		if st == "cancelled" || st == "expired" {
			return fail(400, "This membership is already "+st+".")
		}
		if _, err := tx.Exec(r.Context(), `UPDATE fitness.client_memberships SET status='cancelled', auto_renew=false, updated_at=now() WHERE id=$1`, mid); err != nil {
			return err
		}
		// Cancel any pending invoice tied to this membership.
		_, _ = tx.Exec(r.Context(), `UPDATE platform.invoices SET status='cancelled', updated_at=now() WHERE reference_type='membership' AND reference_id=$1 AND status IN ('pending','failed')`, mid)
		var others int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.client_memberships WHERE client_id=$1 AND status IN ('active','pending','frozen')`, clientID).Scan(&others)
		if others == 0 {
			_, err = tx.Exec(r.Context(), `UPDATE fitness.clients SET status='cancelled', updated_at=now() WHERE id=$1`, clientID)
		}
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "membership.cancelled", "client", clientID.String(), map[string]any{"membership_id": mid.String()})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "membership_cancelled", Title: "Membership cancelled", Body: "Your membership at " + tc.Name + " was cancelled by the gym team.", Link: "/app/membership?gym=" + tc.Slug})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- trainer assignment ----------

type assignTrainerReq struct {
	TrainerID      *string `json:"trainer_id"`
	NutritionistID *string `json:"nutritionist_id"`
}

func (s *Server) handleAssignMemberTrainer(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req assignTrainerReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.TrainerID == nil && req.NutritionistID == nil {
		writeErr(w, fail(400, "Provide a trainer_id or nutritionist_id (empty to unassign)."))
		return
	}
	var clientUser uuid.UUID
	var newTrainerUser, newNutUser *uuid.UUID
	var trainerChanged bool
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		if req.TrainerID != nil {
			var tid *uuid.UUID
			if strings.TrimSpace(*req.TrainerID) != "" {
				parsed, perr := uuid.Parse(*req.TrainerID)
				if perr != nil {
					return fail(400, "Invalid trainer.")
				}
				var tuid uuid.UUID
				if err := tx.QueryRow(r.Context(), `SELECT user_id FROM fitness.trainers WHERE id=$1 AND tenant_id=$2 AND kind='trainer' AND deleted_at IS NULL`, parsed, tc.TenantID).Scan(&tuid); err != nil {
					return fail(400, "The selected trainer does not belong to this gym.")
				}
				tid = &parsed
				newTrainerUser = &tuid
			}
			trainerChanged = !sameUUIDPtr(c.TrainerID, tid)
			if _, err := tx.Exec(r.Context(), `UPDATE fitness.clients SET trainer_id=$2, updated_at=now() WHERE id=$1`, clientID, tid); err != nil {
				return err
			}
		}
		if req.NutritionistID != nil {
			var nid *uuid.UUID
			if strings.TrimSpace(*req.NutritionistID) != "" {
				parsed, perr := uuid.Parse(*req.NutritionistID)
				if perr != nil {
					return fail(400, "Invalid nutritionist.")
				}
				var nuid uuid.UUID
				if err := tx.QueryRow(r.Context(), `SELECT user_id FROM fitness.trainers WHERE id=$1 AND tenant_id=$2 AND kind='nutritionist' AND deleted_at IS NULL`, parsed, tc.TenantID).Scan(&nuid); err != nil {
					return fail(400, "The selected nutritionist does not belong to this gym.")
				}
				nid = &parsed
				newNutUser = &nuid
			}
			if _, err := tx.Exec(r.Context(), `UPDATE fitness.clients SET nutritionist_id=$2, updated_at=now() WHERE id=$1`, clientID, nid); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.trainer_assigned", "client", clientID.String(), map[string]any{"trainer": req.TrainerID, "nutritionist": req.NutritionistID})
	if newTrainerUser != nil {
		_ = s.notify(r.Context(), NotifyInput{UserID: *newTrainerUser, TenantID: &tc.TenantID, Type: "member_assigned", Title: "New client assigned", Body: "A new client was added to your client list at " + tc.Name + ".", Link: "/gym/" + tc.Slug + "/trainer/clients", DedupeKey: "assign:" + clientID.String() + ":" + newTrainerUser.String()})
	}
	if newNutUser != nil {
		_ = s.notify(r.Context(), NotifyInput{UserID: *newNutUser, TenantID: &tc.TenantID, Type: "member_assigned", Title: "New nutrition client", Body: "A new client was assigned to you for nutrition support at " + tc.Name + ".", Link: "/gym/" + tc.Slug + "/trainer/clients", DedupeKey: "assign:" + clientID.String() + ":" + newNutUser.String()})
	}
	if trainerChanged {
		_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "trainer_assigned", Title: "Your trainer was updated", Body: "Your gym team updated your trainer assignment. Open Messages to say hello.", Link: "/app/messages?gym=" + tc.Slug})
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func sameUUIDPtr(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// ---------- plan assignment ----------

func (s *Server) handleAssignWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "pid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var clientUser uuid.UUID
	var planName string
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		var tenantText string
		var isGlobal bool
		if err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(tenant_id::text,''), is_global, COALESCE(created_by::text,'') FROM fitness.workout_plans WHERE id=$1 AND deleted_at IS NULL`, planID).Scan(&planName, &tenantText, &isGlobal, new(string)); err != nil {
			return fail(404, "Workout plan not found.")
		}
		if tenantText != "" && tenantText != tc.TenantID.String() {
			return fail(404, "Workout plan not found.")
		}
		if tenantText == "" && !isGlobal {
			return fail(404, "Workout plan not found.")
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.client_workout_plans (tenant_id, client_id, plan_id, assigned_by, status)
			VALUES ($1,$2,$3,$4,'active') ON CONFLICT (client_id, plan_id) DO UPDATE SET status='active', assigned_by=EXCLUDED.assigned_by, assigned_at=now()`, tc.TenantID, clientID, planID, u.ID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout.assigned", "client", clientID.String(), map[string]any{"plan_id": planID.String(), "plan": planName})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "workout_assigned", Title: "New workout plan assigned", Body: "Your coach assigned the plan \"" + planName + "\" to you. Open Workouts to start your first session.", Link: "/app/workouts?gym=" + tc.Slug})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleUnassignWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "pid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if _, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.client_workout_plans SET status='archived' WHERE client_id=$1 AND plan_id=$2 AND tenant_id=$3`, clientID, planID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Assignment not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout.unassigned", "client", clientID.String(), map[string]any{"plan_id": planID.String()})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAssignDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "pid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var clientUser uuid.UUID
	var planName string
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, true)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		var tenantText string
		var isGlobal bool
		if err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(tenant_id::text,''), is_global FROM fitness.diet_plans WHERE id=$1 AND deleted_at IS NULL`, planID).Scan(&planName, &tenantText, &isGlobal); err != nil {
			return fail(404, "Diet plan not found.")
		}
		if tenantText != "" && tenantText != tc.TenantID.String() {
			return fail(404, "Diet plan not found.")
		}
		if tenantText == "" && !isGlobal {
			return fail(404, "Diet plan not found.")
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.client_diet_plans (tenant_id, client_id, plan_id, assigned_by, status)
			VALUES ($1,$2,$3,$4,'active') ON CONFLICT (client_id, plan_id) DO UPDATE SET status='active', assigned_by=EXCLUDED.assigned_by, assigned_at=now()`, tc.TenantID, clientID, planID, u.ID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "diet.assigned", "client", clientID.String(), map[string]any{"plan_id": planID.String(), "plan": planName})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "diet_assigned", Title: "New diet plan assigned", Body: "Your nutrition team assigned the plan \"" + planName + "\" to you. Open Nutrition to see your meals.", Link: "/app/nutrition?gym=" + tc.Slug})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleUnassignDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "pid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if _, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.client_diet_plans SET status='archived' WHERE client_id=$1 AND plan_id=$2 AND tenant_id=$3`, clientID, planID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Assignment not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "diet.unassigned", "client", clientID.String(), map[string]any{"plan_id": planID.String()})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- trainer feedback, notes, member messages ----------

type feedbackReq struct {
	WorkoutLogID string `json:"workout_log_id"`
	Feedback     string `json:"feedback"`
}

func (s *Server) handleWorkoutFeedback(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req feedbackReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	logID, err := uuid.Parse(req.WorkoutLogID)
	if err != nil {
		writeErr(w, fail(400, "Invalid workout log."))
		return
	}
	feedback := strings.TrimSpace(req.Feedback)
	if feedback == "" || len(feedback) > 2000 {
		writeErr(w, fail(400, "Enter feedback between 1 and 2000 characters."))
		return
	}
	var clientUser uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.workout_logs SET trainer_feedback=$2, feedback_by=$3, feedback_at=now()
			WHERE id=$1 AND client_id=$4 AND tenant_id=$5`, logID, feedback, u.ID, clientID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Workout log not found for this member.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout.feedback_added", "client", clientID.String(), map[string]any{"workout_log_id": logID.String()})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "workout_feedback", Title: "New coach feedback", Body: "Your coach reviewed a workout: \"" + feedback + "\"", Link: "/app/workouts?gym=" + tc.Slug})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAddMemberNote(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	note := strings.TrimSpace(req.Note)
	if note == "" || len(note) > 2000 {
		writeErr(w, fail(400, "Enter a note between 1 and 2000 characters."))
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if _, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false); err != nil {
			return err
		}
		entry := fmt.Sprintf("[%s — %s] %s", time.Now().Format("02 Jan 2006 15:04"), u.FullName, note)
		_, err := tx.Exec(r.Context(), `UPDATE fitness.clients SET notes = CASE WHEN COALESCE(notes,'')='' THEN $2 ELSE notes || E'\n' || $2 END, updated_at=now() WHERE id=$1`, clientID, entry)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.note_added", "client", clientID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleStaffMemberMessages(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false)
		if err != nil {
			return err
		}
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.messages SET read_at=now() WHERE client_id=$1 AND to_user_id=$2 AND read_at IS NULL`, clientID, u.ID)
		rows, err := tx.Query(r.Context(), `SELECT m.id, m.from_user_id, u.full_name, m.to_user_id, m.body, m.read_at, m.created_at
			FROM fitness.messages m JOIN platform.users u ON u.id=m.from_user_id
			WHERE m.client_id=$1 ORDER BY m.created_at ASC LIMIT 300`, clientID)
		if err != nil {
			return err
		}
		defer rows.Close()
		msgs := []map[string]any{}
		for rows.Next() {
			var id, fromID, fromName, toID, body string
			var readAt *time.Time
			var created time.Time
			if err := rows.Scan(&id, &fromID, &fromName, &toID, &body, &readAt, &created); err != nil {
				return err
			}
			msgs = append(msgs, map[string]any{"id": id, "from_user_id": fromID, "from_name": fromName, "to_user_id": toID, "body": body, "read_at": readAt, "created_at": created, "mine": fromID == u.ID.String()})
		}
		resp = map[string]any{
			"client": map[string]any{"id": c.ID, "full_name": c.FullName, "user_id": c.UserID},
			"staff":  map[string]any{"id": u.ID, "full_name": u.FullName},
			"messages": msgs,
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleStaffSendMemberMessage(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	body := strings.TrimSpace(req.Body)
	if body == "" || len(body) > 2000 {
		writeErr(w, fail(400, "Enter a message between 1 and 2000 characters."))
		return
	}
	var msgID uuid.UUID
	var clientUser uuid.UUID
	var created time.Time
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		c, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false)
		if err != nil {
			return err
		}
		clientUser = c.UserID
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.messages (tenant_id, client_id, from_user_id, to_user_id, body) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
			tc.TenantID, clientID, u.ID, c.UserID, body).Scan(&msgID, &created)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "message.sent", "client", clientID.String(), map[string]any{"message_id": msgID.String()})
	_ = s.notify(r.Context(), NotifyInput{UserID: clientUser, TenantID: &tc.TenantID, Type: "message", Title: "New message from " + u.FullName, Body: body, Link: "/app/messages?gym=" + tc.Slug})
	writeJSON(w, 201, map[string]any{"id": msgID.String(), "created_at": created, "body": body})
}
