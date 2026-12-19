package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

)

// ---------- workouts ----------

func (s *Server) handleMyWorkouts(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		planIDs := []uuid.UUID{}
		var q string
		if mc.Client != nil {
			q = `SELECT wp.id FROM fitness.client_workout_plans cwp JOIN fitness.workout_plans wp ON wp.id=cwp.plan_id
				WHERE cwp.client_id=$1 AND cwp.status='active' AND wp.deleted_at IS NULL ORDER BY cwp.assigned_at DESC`
			rows, err := tx.Query(r.Context(), q, mc.Client.ID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				planIDs = append(planIDs, id)
			}
			rows.Close()
		} else {
			q = `SELECT id FROM fitness.workout_plans WHERE owner_user_id=$1 AND tenant_id IS NULL AND deleted_at IS NULL ORDER BY created_at DESC`
			rows, err := tx.Query(r.Context(), q, mc.User.ID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				planIDs = append(planIDs, id)
			}
			rows.Close()
		}
		plans := []map[string]any{}
		for _, id := range planIDs {
			if p, e := getWorkoutPlanDetail(r.Context(), tx, id); e == nil {
				plans = append(plans, p)
			}
		}
		templates := []map[string]any{}
		rows, err := tx.Query(r.Context(), `SELECT id FROM fitness.workout_plans WHERE is_global=true AND deleted_at IS NULL ORDER BY name`)
		if err != nil {
			return err
		}
		var tids []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if rows.Scan(&id) == nil {
				tids = append(tids, id)
			}
		}
		rows.Close()
		for _, id := range tids {
			if p, e := getWorkoutPlanDetail(r.Context(), tx, id); e == nil {
				templates = append(templates, p)
			}
		}
		logs, err := queryWorkoutLogs(r.Context(), tx, `WHERE wl.user_id=$1 ORDER BY wl.completed_at DESC LIMIT 40`, mc.User.ID)
		if err != nil {
			return err
		}
		var weekly int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fitness.workout_logs WHERE user_id=$1 AND completed_at >= date_trunc('week', now())`, mc.User.ID).Scan(&weekly)
		var todayDay map[string]any
		for _, p := range plans {
			st, _ := p["status"].(string)
			if st != "active" {
				continue
			}
			if days, ok := p["days"].([]map[string]any); ok && len(days) > 0 {
				todayDay = days[weekly%len(days)]
			}
			break
		}
		var premium bool
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, mc.User.ID).Scan(&premium)
		resp = map[string]any{"plans": plans, "templates": templates, "logs": logs, "today_day": todayDay, "weekly_count": weekly, "premium": premium, "is_gym_client": mc.Client != nil}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

type myPlanReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Goal        string `json:"goal"`
	Difficulty  string `json:"difficulty"`
	Weeks       int    `json:"weeks"`
	DaysPerWeek int    `json:"days_per_week"`
	Status      string `json:"status"`
}

func (s *Server) handleCreateMyPlan(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req myPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 80 {
		writeErr(w, fail(400, "Plan name is required (2-80 characters)."))
		return
	}
	diff := valOr(req.Difficulty, "beginner")
	if diff != "beginner" && diff != "intermediate" && diff != "advanced" {
		writeErr(w, fail(400, "Invalid difficulty."))
		return
	}
	if req.Weeks <= 0 {
		req.Weeks = 4
	}
	if req.Weeks > 52 || req.DaysPerWeek < 1 || req.DaysPerWeek > 7 {
		writeErr(w, fail(400, "Weeks must be 1-52 and days per week 1-7."))
		return
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plans (tenant_id, owner_user_id, name, description, goal, difficulty, weeks, days_per_week, is_template, is_global, status, created_by)
			VALUES (NULL,$1,$2,$3,$4,$5,$6,$7,false,false,'active',$1) RETURNING id`, mc.User.ID, name, nullStr(req.Description), nullStr(req.Goal), diff, req.Weeks, req.DaysPerWeek).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleCreatePlanFromTemplate(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		TemplateID string `json:"template_id"`
		Name       string `json:"name"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	tid, err := uuid.Parse(req.TemplateID)
	if err != nil {
		writeErr(w, fail(400, "Choose a template."))
		return
	}
	var newID uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tpl, err := getWorkoutPlanDetail(r.Context(), tx, tid)
		if err != nil {
			return fail(404, "Template not found.")
		}
		if global, _ := tpl["is_global"].(bool); !global {
			return fail(404, "Template not found.")
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = tpl["name"].(string)
		}
		if len(name) > 80 {
			name = name[:80]
		}
		if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plans (tenant_id, owner_user_id, name, description, goal, difficulty, weeks, days_per_week, is_template, is_global, status, created_by)
			VALUES (NULL,$1,$2,$3,$4,$5,$6,$7,false,false,'active',$1) RETURNING id`,
			mc.User.ID, name, nullStr(fmt.Sprint(tpl["description"])), nullStr(fmt.Sprint(tpl["goal"])), fmt.Sprint(tpl["difficulty"]), int(toFloat(tpl["weeks"])), int(toFloat(tpl["days_per_week"]))).Scan(&newID); err != nil {
			return err
		}
		days, _ := tpl["days"].([]map[string]any)
		for di, d := range days {
			var dayID uuid.UUID
			if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plan_days (plan_id, day_number, title, focus, is_rest, sort_order) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
				newID, int(toFloat(d["day_number"])), fmt.Sprint(d["title"]), nullStr(fmt.Sprint(d["focus"])), d["is_rest"] == true, di+1).Scan(&dayID); err != nil {
				return err
			}
			exs, _ := d["exercises"].([]map[string]any)
			for ei, ex := range exs {
				var exRef *uuid.UUID
				if s, ok := ex["exercise_id"].(string); ok && s != "" {
					if id, perr := uuid.Parse(s); perr == nil {
						exRef = &id
					}
				}
				var weight *float64
				if wv, ok := ex["weight_kg"]; ok && wv != nil {
					f := toFloat(wv)
					weight = &f
				}
				var dur *int
				if dv, ok := ex["duration_mins"]; ok && dv != nil {
					n := int(toFloat(dv))
					dur = &n
				}
				if _, err := tx.Exec(r.Context(), `INSERT INTO fitness.workout_plan_exercises (day_id, exercise_id, name, sets, reps, rest_seconds, weight_kg, duration_mins, notes, sort_order)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, dayID, exRef, fmt.Sprint(ex["name"]), int(toFloat(ex["sets"])), fmt.Sprint(ex["reps"]), int(toFloat(ex["rest_seconds"])), weight, dur, nullStr(fmt.Sprint(ex["notes"])), ei+1); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": newID.String()})
}

func (s *Server) handleUpdateMyPlan(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req myPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var curName, curDesc, curGoal, curDiff, curStatus string
		var curWeeks, curDpw int
		if err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(description,''), COALESCE(goal,''), difficulty, weeks, days_per_week, status
			FROM fitness.workout_plans WHERE id=$1 AND owner_user_id=$2 AND tenant_id IS NULL AND deleted_at IS NULL FOR UPDATE`, planID, mc.User.ID).Scan(&curName, &curDesc, &curGoal, &curDiff, &curWeeks, &curDpw, &curStatus); err != nil {
			return fail(404, "Plan not found.")
		}
		if n := strings.TrimSpace(req.Name); n != "" {
			curName = n
		}
		if req.Description != "" {
			curDesc = req.Description
		}
		if req.Goal != "" {
			curGoal = req.Goal
		}
		if req.Difficulty == "beginner" || req.Difficulty == "intermediate" || req.Difficulty == "advanced" {
			curDiff = req.Difficulty
		}
		if req.Weeks > 0 && req.Weeks <= 52 {
			curWeeks = req.Weeks
		}
		if req.DaysPerWeek > 0 && req.DaysPerWeek <= 7 {
			curDpw = req.DaysPerWeek
		}
		if req.Status == "active" || req.Status == "archived" {
			curStatus = req.Status
		}
		_, err := tx.Exec(r.Context(), `UPDATE fitness.workout_plans SET name=$2, description=$3, goal=$4, difficulty=$5, weeks=$6, days_per_week=$7, status=$8, updated_at=now() WHERE id=$1`,
			planID, curName, nullStr(curDesc), nullStr(curGoal), curDiff, curWeeks, curDpw, curStatus)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMyPlan(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.workout_plans SET deleted_at=now(), status='archived', updated_at=now() WHERE id=$1 AND owner_user_id=$2 AND tenant_id IS NULL AND deleted_at IS NULL`, planID, mc.User.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAddMyPlanDay(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req workoutDayReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	title := strings.TrimSpace(req.Title)
	if len(title) < 2 {
		writeErr(w, fail(400, "Day title is required."))
		return
	}
	rest := req.IsRest != nil && *req.IsRest
	var id uuid.UUID
	var num int
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var ok bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.workout_plans WHERE id=$1 AND owner_user_id=$2 AND tenant_id IS NULL AND deleted_at IS NULL)`, planID, mc.User.ID).Scan(&ok)
		if !ok {
			return fail(404, "Plan not found.")
		}
		if req.DayNumber > 0 {
			num = req.DayNumber
		} else {
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(day_number),0)+1 FROM fitness.workout_plan_days WHERE plan_id=$1`, planID).Scan(&num)
		}
		if num > 14 {
			return fail(400, "A plan can have at most 14 days.")
		}
		err := tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plan_days (plan_id, day_number, title, focus, is_rest, sort_order) VALUES ($1,$2,$3,$4,$5,$2) RETURNING id`, planID, num, title, nullStr(req.Focus), rest).Scan(&id)
		if err != nil && strings.Contains(err.Error(), "workout_plan_days_plan_id_day_number_key") {
			return fail(409, fmt.Sprintf("Day %d already exists in this plan.", num))
		}
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String(), "day_number": num})
}

func (s *Server) handleUpdateMyPlanDay(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	dayID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req workoutDayReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var curTitle, curFocus string
		var curRest bool
		err := tx.QueryRow(r.Context(), `SELECT d.title, COALESCE(d.focus,''), d.is_rest FROM fitness.workout_plan_days d JOIN fitness.workout_plans p ON p.id=d.plan_id
			WHERE d.id=$1 AND p.owner_user_id=$2 AND p.tenant_id IS NULL AND p.deleted_at IS NULL FOR UPDATE OF d`, dayID, mc.User.ID).Scan(&curTitle, &curFocus, &curRest)
		if err != nil {
			return fail(404, "Day not found.")
		}
		if n := strings.TrimSpace(req.Title); n != "" {
			curTitle = n
		}
		if req.Focus != "" {
			curFocus = req.Focus
		}
		if req.IsRest != nil {
			curRest = *req.IsRest
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.workout_plan_days SET title=$2, focus=$3, is_rest=$4 WHERE id=$1`, dayID, curTitle, nullStr(curFocus), curRest)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMyPlanDay(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	dayID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.workout_plan_days d USING fitness.workout_plans p WHERE d.id=$1 AND p.id=d.plan_id AND p.owner_user_id=$2 AND p.tenant_id IS NULL AND p.deleted_at IS NULL`, dayID, mc.User.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Day not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAddMyPlanExercise(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	dayID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req workoutExerciseReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Sets < 1 || req.Sets > 20 {
		writeErr(w, fail(400, "Sets must be between 1 and 20."))
		return
	}
	reps := strings.TrimSpace(req.Reps)
	if reps == "" || len(reps) > 30 {
		writeErr(w, fail(400, "Reps are required, for example 10 or 30 sec."))
		return
	}
	if req.RestSeconds < 0 || req.RestSeconds > 600 {
		writeErr(w, fail(400, "Rest must be 0-600 seconds."))
		return
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var planID uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT p.id FROM fitness.workout_plan_days d JOIN fitness.workout_plans p ON p.id=d.plan_id
			WHERE d.id=$1 AND p.owner_user_id=$2 AND p.tenant_id IS NULL AND p.deleted_at IS NULL`, dayID, mc.User.ID).Scan(&planID); err != nil {
			return fail(404, "Day not found.")
		}
		var exerciseID *uuid.UUID
		name := strings.TrimSpace(req.Name)
		if strings.TrimSpace(req.ExerciseID) != "" {
			eid, perr := uuid.Parse(req.ExerciseID)
			if perr != nil {
				return fail(400, "Invalid exercise.")
			}
			var ename string
			if err := tx.QueryRow(r.Context(), `SELECT name FROM fitness.exercises WHERE id=$1 AND deleted_at IS NULL AND is_global=true`, eid).Scan(&ename); err != nil {
				return fail(400, "The selected exercise is not available.")
			}
			exerciseID = &eid
			if name == "" {
				name = ename
			}
		}
		if len(name) < 2 {
			return fail(400, "Exercise name is required.")
		}
		var sortOrder int
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(sort_order),0)+1 FROM fitness.workout_plan_exercises WHERE day_id=$1`, dayID).Scan(&sortOrder)
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plan_exercises (day_id, exercise_id, name, sets, reps, rest_seconds, weight_kg, duration_mins, notes, sort_order)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, dayID, exerciseID, name, req.Sets, reps, req.RestSeconds, req.WeightKG, req.DurationMins, nullStr(req.Notes), sortOrder).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleDeleteMyPlanExercise(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	exID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.workout_plan_exercises pe USING fitness.workout_plan_days d, fitness.workout_plans p
			WHERE pe.id=$1 AND d.id=pe.day_id AND p.id=d.plan_id AND p.owner_user_id=$2 AND p.tenant_id IS NULL AND p.deleted_at IS NULL`, exID, mc.User.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Exercise not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

type workoutLogReq struct {
	PlanID         string           `json:"plan_id"`
	DayID          string           `json:"day_id"`
	WorkoutName    string           `json:"workout_name"`
	DurationMins   int              `json:"duration_mins"`
	CaloriesBurned int              `json:"calories_burned"`
	Exercises      []map[string]any `json:"exercises"`
	Notes          string           `json:"notes"`
}

func (s *Server) handleCreateWorkoutLog(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req workoutLogReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.WorkoutName)
	if len(name) < 2 || len(name) > 120 {
		writeErr(w, fail(400, "Workout name is required."))
		return
	}
	if req.DurationMins < 1 || req.DurationMins > 600 {
		writeErr(w, fail(400, "Workout duration must be between 1 and 600 minutes."))
		return
	}
	if req.CaloriesBurned < 0 || req.CaloriesBurned > 10000 {
		writeErr(w, fail(400, "Enter a valid calorie value."))
		return
	}
	if len(req.Exercises) > 60 {
		writeErr(w, fail(400, "Too many exercises in one workout."))
		return
	}
	if req.CaloriesBurned == 0 {
		req.CaloriesBurned = int(float64(req.DurationMins) * 6.5)
	}
	var planID, dayID *uuid.UUID
	if strings.TrimSpace(req.PlanID) != "" {
		id, perr := uuid.Parse(req.PlanID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid plan."))
			return
		}
		planID = &id
	}
	if strings.TrimSpace(req.DayID) != "" {
		id, perr := uuid.Parse(req.DayID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid workout day."))
			return
		}
		dayID = &id
	}
	exJSON, _ := json.Marshal(req.Exercises)
	var logID uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		if planID != nil {
			var ok bool
			_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.workout_plans WHERE id=$1 AND deleted_at IS NULL)`, *planID).Scan(&ok)
			if !ok {
				return fail(400, "This workout plan is not available to you.")
			}
		}
		if dayID != nil {
			var ok bool
			_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.workout_plan_days WHERE id=$1)`, *dayID).Scan(&ok)
			if !ok {
				return fail(400, "This workout day is not available to you.")
			}
		}
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		if err := tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_logs (tenant_id, user_id, client_id, plan_id, day_id, workout_name, duration_mins, calories_burned, exercises, notes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,$10) RETURNING id`, mc.TenantID, mc.User.ID, clientID, planID, dayID, name, req.DurationMins, req.CaloriesBurned, string(exJSON), nullStr(req.Notes)).Scan(&logID); err != nil {
			return err
		}
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.goals SET current_value = LEAST(COALESCE(target_value, current_value + 1), current_value + 1),
			status = CASE WHEN target_value IS NOT NULL AND current_value + 1 >= target_value THEN 'completed' ELSE status END, updated_at=now()
			WHERE user_id=$1 AND goal_type='workouts' AND status='active'`, mc.User.ID)
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	if mc.Client != nil && mc.Client.TrainerID != nil {
		if tuid, e := s.trainerUserID(r.Context(), *mc.Client.TrainerID); e == nil {
			_ = s.notify(r.Context(), NotifyInput{UserID: tuid, TenantID: mc.TenantID, Type: "workout_logged", Title: "Client completed a workout", Body: fmt.Sprintf("%s completed %s (%d min). Review and send feedback.", mc.Client.FullName, name, req.DurationMins), Link: "/gym/" + mc.GymSlug + "/trainer/clients/" + mc.Client.ID.String()})
		}
	}
	writeJSON(w, 201, map[string]any{"id": logID.String(), "calories_burned": req.CaloriesBurned})
}

func (s *Server) handleListWorkoutLogs(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	logs := []WorkoutLogRow{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var e error
		logs, e = queryWorkoutLogs(r.Context(), tx, `WHERE wl.user_id=$1 ORDER BY wl.completed_at DESC LIMIT 60`, mc.User.ID)
		return e
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"logs": logs})
}

// ---------- nutrition ----------

func (s *Server) handleMyNutrition(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	dateStr := strings.TrimSpace(r.URL.Query().Get("date"))
	if dateStr == "" {
		dateStr = dateOnly(time.Now())
	}
	if _, derr := time.Parse("2006-01-02", dateStr); derr != nil {
		writeErr(w, fail(400, "Invalid date. Use YYYY-MM-DD."))
		return
	}
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var dietPlan map[string]any
		dietList := []map[string]any{}
		if mc.Client != nil {
			type assignedDiet struct {
				id uuid.UUID
				at time.Time
			}
			var assigned []assignedDiet
			rows, err := tx.Query(r.Context(), `SELECT dp.id, cdp.status, cdp.assigned_at FROM fitness.client_diet_plans cdp JOIN fitness.diet_plans dp ON dp.id=cdp.plan_id
				WHERE cdp.client_id=$1 AND cdp.status='active' AND dp.deleted_at IS NULL ORDER BY cdp.assigned_at DESC`, mc.Client.ID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var id uuid.UUID
				var st string
				var at time.Time
				if err := rows.Scan(&id, &st, &at); err != nil {
					rows.Close()
					return err
				}
				assigned = append(assigned, assignedDiet{id: id, at: at})
			}
			rows.Close()
			// Fetch meal details only after the list query is closed (one query at a time per tx).
			for _, a := range assigned {
				if p, e := getDietPlanDetail(r.Context(), tx, a.id); e == nil {
					if dietPlan == nil {
						dietPlan = p
					}
					meals, _ := p["meals"].([]map[string]any)
					dietList = append(dietList, map[string]any{"id": p["id"], "name": p["name"], "goal": p["goal"], "target_calories": p["target_calories"], "target_protein_g": p["target_protein_g"], "meal_count": len(meals), "assigned_at": a.at})
				}
			}
		}
		logs := []map[string]any{}
		rows, err := tx.Query(r.Context(), `SELECT id::text, meal_type, food_name, COALESCE(quantity,0)::float8, COALESCE(unit,''), calories::float8, protein_g::float8, carbs_g::float8, fat_g::float8, COALESCE(notes,''), COALESCE(photo_url,''), created_at
			FROM fitness.nutrition_logs WHERE user_id=$1 AND log_date=$2 ORDER BY created_at`, mc.User.ID, dateStr)
		if err != nil {
			return err
		}
		var cal, pro, carb, fat float64
		for rows.Next() {
			var id, mtype, food, unit, notes, photo string
			var qty, c, p, cb, f float64
			var created time.Time
			if err := rows.Scan(&id, &mtype, &food, &qty, &unit, &c, &p, &cb, &f, &notes, &photo, &created); err != nil {
				rows.Close()
				return err
			}
			cal += c
			pro += p
			carb += cb
			fat += f
			logs = append(logs, map[string]any{"id": id, "meal_type": mtype, "food_name": food, "quantity": qty, "unit": unit, "calories": c, "protein_g": p, "carbs_g": cb, "fat_g": f, "notes": notes, "photo_url": photo, "created_at": created})
		}
		rows.Close()
		hydrations := []map[string]any{}
		water := 0
		rows, err = tx.Query(r.Context(), `SELECT id, amount_ml, created_at FROM fitness.hydration_logs WHERE user_id=$1 AND log_date=$2 ORDER BY created_at`, mc.User.ID, dateStr)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id string
			var amt int
			var created time.Time
			if err := rows.Scan(&id, &amt, &created); err != nil {
				rows.Close()
				return err
			}
			water += amt
			hydrations = append(hydrations, map[string]any{"id": id, "amount_ml": amt, "created_at": created})
		}
		rows.Close()
		var steps, activeMins, actCal int
		_ = tx.QueryRow(r.Context(), `SELECT steps, active_minutes, calories_burned FROM fitness.activity_logs WHERE user_id=$1 AND log_date=$2`, mc.User.ID, dateStr).Scan(&steps, &activeMins, &actCal)

		targetCal, targetPro, targetCarb, targetFat, targetWater := 2000, 100, 220, 60, 2500
		if dietPlan != nil {
			targetCal = int(toFloat(dietPlan["target_calories"]))
			targetPro = int(toFloat(dietPlan["target_protein_g"]))
			targetCarb = int(toFloat(dietPlan["target_carbs_g"]))
			targetFat = int(toFloat(dietPlan["target_fat_g"]))
		}
		// Weekly nutrition summary
		weeklyLogs := map[string][2]float64{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), COALESCE(SUM(calories),0)::float8, 0::float8 FROM fitness.nutrition_logs
			WHERE user_id=$1 AND log_date >= CURRENT_DATE - 6 GROUP BY 1`, mc.User.ID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d string
			var c, w float64
			if rows.Scan(&d, &c, &w) == nil {
				weeklyLogs[d] = [2]float64{c, w}
			}
		}
		rows.Close()
		waterByDay := map[string]float64{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), COALESCE(SUM(amount_ml),0)::float8 FROM fitness.hydration_logs WHERE user_id=$1 AND log_date >= CURRENT_DATE - 6 GROUP BY 1`, mc.User.ID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d string
			var w float64
			if rows.Scan(&d, &w) == nil {
				waterByDay[d] = w
			}
		}
		rows.Close()
		weekly := []map[string]any{}
		for i := 6; i >= 0; i-- {
			d := time.Now().AddDate(0, 0, -i)
			key := dateOnly(d)
			weekly = append(weekly, map[string]any{"date": key, "label": d.Format("Mon"), "calories": round2(weeklyLogs[key][0]), "water_ml": int(waterByDay[key])})
		}
		suggestions := nutritionSuggestions(cal, pro, fat, targetCal, targetPro, targetFat, water, targetWater, len(logs))
		resp = map[string]any{"date": dateStr, "plan": dietPlan, "diet_plans": dietList, "logs": logs,
			"totals": map[string]any{"calories": round2(cal), "protein_g": round2(pro), "carbs_g": round2(carb), "fat_g": round2(fat)},
			"targets": map[string]any{"calories": targetCal, "protein_g": targetPro, "carbs_g": targetCarb, "fat_g": targetFat, "water_ml": targetWater},
			"water_ml": water, "hydration_logs": hydrations, "activity": map[string]any{"steps": steps, "active_minutes": activeMins, "calories_burned": actCal}, "weekly": weekly, "suggestions": suggestions}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

type nutritionLogReq struct {
	LogDate   string   `json:"log_date"`
	MealType  string   `json:"meal_type"`
	FoodName  string   `json:"food_name"`
	Quantity  *float64 `json:"quantity"`
	Unit      string   `json:"unit"`
	Calories  float64  `json:"calories"`
	ProteinG  float64  `json:"protein_g"`
	CarbsG    float64  `json:"carbs_g"`
	FatG      float64  `json:"fat_g"`
	Notes     string   `json:"notes"`
	PhotoURL  string   `json:"photo_url"`
}

func (s *Server) handleAddNutritionLog(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req nutritionLogReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.FoodName)
	if len(name) < 2 || len(name) > 120 {
		writeErr(w, fail(400, "Enter the food or meal name."))
		return
	}
	if req.LogDate == "" {
		req.LogDate = dateOnly(time.Now())
	}
	if _, perr := time.Parse("2006-01-02", req.LogDate); perr != nil {
		writeErr(w, fail(400, "Invalid date."))
		return
	}
	if req.MealType == "" {
		req.MealType = "meal"
	}
	if req.MealType != "breakfast" && req.MealType != "lunch" && req.MealType != "dinner" && req.MealType != "snack" && req.MealType != "meal" && req.MealType != "pre_workout" && req.MealType != "post_workout" {
		writeErr(w, fail(400, "Invalid meal type."))
		return
	}
	if req.Calories < 0 || req.Calories > 10000 || req.ProteinG < 0 || req.CarbsG < 0 || req.FatG < 0 || req.ProteinG > 1000 || req.CarbsG > 2000 || req.FatG > 1000 {
		writeErr(w, fail(400, "Enter valid nutrition values."))
		return
	}
	var qty *float64
	if req.Quantity != nil {
		if *req.Quantity < 0 || *req.Quantity > 10000 {
			writeErr(w, fail(400, "Quantity must be between 0 and 10000."))
			return
		}
		if *req.Quantity > 0 {
			q := *req.Quantity
			qty = &q
		}
	}
	unit := strings.TrimSpace(req.Unit)
	if len(unit) > 20 {
		writeErr(w, fail(400, "Unit is too long."))
		return
	}
	photo := strings.TrimSpace(req.PhotoURL)
	if len(photo) > 500 {
		writeErr(w, fail(400, "Photo URL is too long."))
		return
	}
	if photo != "" && !strings.HasPrefix(photo, "https://res.cloudinary.com/") && !strings.HasPrefix(photo, "/api/backend/uploads/meals/") && !strings.HasPrefix(photo, "/api/uploads/meals/") {
		writeErr(w, fail(400, "Invalid meal photo."))
		return
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.nutrition_logs (tenant_id, user_id, client_id, log_date, meal_type, food_name, quantity, unit, calories, protein_g, carbs_g, fat_g, notes, photo_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING id`, mc.TenantID, mc.User.ID, clientID, req.LogDate, req.MealType, name, qty, nullStr(unit), req.Calories, req.ProteinG, req.CarbsG, req.FatG, nullStr(req.Notes), nullStr(photo)).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleDeleteNutritionLog(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.nutrition_logs WHERE id=$1 AND user_id=$2`, id, mc.User.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Food log not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func nutritionSuggestions(cal, pro, fat float64, targetCal, targetPro, targetFat, water, targetWater, mealCount int) []string {
	out := []string{}
	if mealCount == 0 {
		out = append(out, "No meals logged yet today. Log your first meal to start tracking.")
	}
	remaining := float64(targetCal) - cal
	if targetCal > 0 && remaining > 150 {
		out = append(out, fmt.Sprintf("You have about %d kcal left today. Add a balanced snack with protein and fibre.", int(remaining)))
	} else if targetCal > 0 && cal > float64(targetCal)*1.1 {
		out = append(out, "You are above your calorie target today. Keep the next meal light and rich in vegetables.")
	}
	if targetPro > 0 && mealCount > 0 && pro < float64(targetPro)*0.7 {
		out = append(out, fmt.Sprintf("Protein is low (%d g of %d g). Add eggs, paneer, dal, tofu or chicken.", int(pro), targetPro))
	}
	if targetWater > 0 && water < targetWater*60/100 {
		out = append(out, fmt.Sprintf("You have had %d ml of water. Sip water to reach %d ml.", water, targetWater))
	}
	if targetFat > 0 && fat > float64(targetFat)*1.1 {
		out = append(out, "Fat is above target. Choose grilled or steamed food for your next meal.")
	}
	if len(out) == 0 {
		out = append(out, "Good job. Your calories, protein and water are on track today. Keep it up.")
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// handleUploadMealPhoto accepts a meal photo and returns a hosted URL.
func (s *Server) handleUploadMealPhoto(w http.ResponseWriter, r *http.Request) {
	if _, err := s.memberContext(r); err != nil {
		writeErr(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		writeErr(w, fail(400, "Upload a PNG, JPG or WebP photo up to 5 MB."))
		return
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		writeErr(w, fail(400, "Choose a meal photo."))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 5<<20+1))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(data) == 0 {
		writeErr(w, fail(400, "The photo is empty."))
		return
	}
	if len(data) > 5<<20 {
		writeErr(w, fail(400, "Photo must be 5 MB or smaller."))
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
		cdnURL, cerr := s.uploadToCloudinary(r.Context(), data, "meals")
		if cerr != nil {
			log.Printf("cloudinary meal photo upload failed: %v", cerr)
			writeErr(w, fail(502, "Could not upload the photo to image storage. Please try again."))
			return
		}
		url = cdnURL
	} else {
		dir := filepath.Join(s.cfg.UploadDir, "meals")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			writeErr(w, err)
			return
		}
		filename := randomHex(12) + ext
		if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
			writeErr(w, err)
			return
		}
		url = "/api/backend/uploads/meals/" + filename
	}
	writeJSON(w, 201, map[string]any{"photo_url": url})
}

type nutritionDayAgg struct {
	cal, pro, carb, fat float64
	count, photos       int
}

// handleNutritionHistory returns meals and photos for a day, month or year.
func (s *Server) handleNutritionHistory(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	period := strings.TrimSpace(r.URL.Query().Get("period"))
	if period == "" {
		period = "month"
	}
	if period != "day" && period != "month" && period != "year" {
		writeErr(w, fail(400, "Period must be day, month or year."))
		return
	}
	dateStr := strings.TrimSpace(r.URL.Query().Get("date"))
	if dateStr == "" {
		dateStr = dateOnly(time.Now())
	}
	d, perr := time.Parse("2006-01-02", dateStr)
	if perr != nil {
		writeErr(w, fail(400, "Invalid date. Use YYYY-MM-DD."))
		return
	}
	var from, to time.Time
	switch period {
	case "day":
		from, to = d, d
	case "month":
		from = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
		to = from.AddDate(0, 1, -1)
	default:
		from = time.Date(d.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		to = time.Date(d.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	}
	fromStr, toStr := from.Format("2006-01-02"), to.Format("2006-01-02")
	logs := []map[string]any{}
	photos := []map[string]any{}
	days := []map[string]any{}
	daysMap := map[string]*nutritionDayAgg{}
	order := []string{}
	var totCal, totPro, totCarb, totFat float64
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id::text, to_char(log_date,'YYYY-MM-DD'), meal_type, food_name, COALESCE(quantity,0)::float8, COALESCE(unit,''), calories::float8, protein_g::float8, carbs_g::float8, fat_g::float8, COALESCE(notes,''), COALESCE(photo_url,''), created_at
			FROM fitness.nutrition_logs WHERE user_id=$1 AND log_date BETWEEN $2::date AND $3::date ORDER BY log_date DESC, created_at DESC LIMIT 500`, mc.User.ID, fromStr, toStr)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, ld, mtype, food, unit, notes, photo string
			var qty, c, p, cb, f float64
			var created time.Time
			if err := rows.Scan(&id, &ld, &mtype, &food, &qty, &unit, &c, &p, &cb, &f, &notes, &photo, &created); err != nil {
				return err
			}
			item := map[string]any{"id": id, "log_date": ld, "meal_type": mtype, "food_name": food, "quantity": qty, "unit": unit, "calories": c, "protein_g": p, "carbs_g": cb, "fat_g": f, "notes": notes, "photo_url": photo, "created_at": created}
			logs = append(logs, item)
			if photo != "" {
				photos = append(photos, item)
			}
			a := daysMap[ld]
			if a == nil {
				a = &nutritionDayAgg{}
				daysMap[ld] = a
				order = append(order, ld)
			}
			a.cal += c
			a.pro += p
			a.carb += cb
			a.fat += f
			a.count++
			if photo != "" {
				a.photos++
			}
			totCal += c
			totPro += p
			totCarb += cb
			totFat += f
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	for _, ld := range order {
		a := daysMap[ld]
		days = append(days, map[string]any{"date": ld, "calories": round2(a.cal), "protein_g": round2(a.pro), "carbs_g": round2(a.carb), "fat_g": round2(a.fat), "meal_count": a.count, "photo_count": a.photos})
	}
	writeJSON(w, 200, map[string]any{"period": period, "date": dateStr, "from": fromStr, "to": toStr, "logs": logs, "photos": photos, "days": days,
		"totals": map[string]any{"calories": round2(totCal), "protein_g": round2(totPro), "carbs_g": round2(totCarb), "fat_g": round2(totFat), "meal_count": len(logs), "photo_count": len(photos)}})
}

// handleLeaderboard shows the weekly or monthly activity board.
func (s *Server) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	period := strings.TrimSpace(r.URL.Query().Get("period"))
	if period != "month" {
		period = "week"
	}
	since := "date_trunc('week', CURRENT_DATE)::date"
	if period == "month" {
		since = "date_trunc('month', CURRENT_DATE)::date"
	}
	q := fmt.Sprintf(`WITH w AS (SELECT user_id, COUNT(*)::int AS n FROM fitness.workout_logs WHERE completed_at::date >= %[1]s GROUP BY 1),
		m AS (SELECT user_id, COUNT(*)::int AS n FROM fitness.nutrition_logs WHERE log_date >= %[1]s GROUP BY 1),
		h AS (SELECT user_id, COUNT(*)::int AS n FROM fitness.hydration_logs WHERE log_date >= %[1]s GROUP BY 1)
		SELECT u.id::text, u.full_name,
			COALESCE(w.n,0)*10 + COALESCE(m.n,0)*2 + COALESCE(h.n,0) AS points,
			COALESCE(w.n,0), COALESCE(m.n,0), COALESCE(h.n,0)
		FROM platform.users u
		LEFT JOIN w ON w.user_id=u.id LEFT JOIN m ON m.user_id=u.id LEFT JOIN h ON h.user_id=u.id
		WHERE u.status='active' AND u.deleted_at IS NULL
			AND (COALESCE(w.n,0) + COALESCE(m.n,0) + COALESCE(h.n,0)) > 0
		ORDER BY points DESC, u.full_name ASC LIMIT 200`, since)
	rows, err := s.db.Admin.Query(r.Context(), q)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	all := []map[string]any{}
	meID := mc.User.ID.String()
	meRank, mePoints, meWorkouts, meMeals, meWater := 0, 0, 0, 0, 0
	rank := 0
	for rows.Next() {
		var uid, name string
		var points, workouts, meals, water int
		if err := rows.Scan(&uid, &name, &points, &workouts, &meals, &water); err != nil {
			return
		}
		rank++
		item := map[string]any{"rank": rank, "user_id": uid, "full_name": name, "points": points, "workouts": workouts, "meals": meals, "water": water, "is_me": uid == meID}
		if uid == meID {
			meRank, mePoints, meWorkouts, meMeals, meWater = rank, points, workouts, meals, water
		}
		if len(all) < 10 {
			all = append(all, item)
		}
	}
	writeJSON(w, 200, map[string]any{"period": period, "leaderboard": all,
		"me": map[string]any{"rank": meRank, "points": mePoints, "workouts": meWorkouts, "meals": meMeals, "water": meWater}})
}

func (s *Server) handleAddHydration(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		AmountML int    `json:"amount_ml"`
		LogDate  string `json:"log_date"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.AmountML < 50 || req.AmountML > 3000 {
		writeErr(w, fail(400, "Water amount must be between 50 and 3000 ml."))
		return
	}
	if req.LogDate == "" {
		req.LogDate = dateOnly(time.Now())
	}
	if _, perr := time.Parse("2006-01-02", req.LogDate); perr != nil {
		writeErr(w, fail(400, "Invalid date."))
		return
	}
	var total int
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO fitness.hydration_logs (tenant_id, user_id, client_id, log_date, amount_ml) VALUES ($1,$2,$3,$4,$5)`, mc.TenantID, mc.User.ID, clientID, req.LogDate, req.AmountML); err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(amount_ml),0) FROM fitness.hydration_logs WHERE user_id=$1 AND log_date=$2`, mc.User.ID, req.LogDate).Scan(&total); err != nil {
			return err
		}
		if req.LogDate == dateOnly(time.Now()) {
			_, _ = tx.Exec(r.Context(), `UPDATE fitness.goals SET current_value = $2, status = CASE WHEN target_value IS NOT NULL AND $2 >= target_value THEN 'completed' WHEN status='completed' THEN 'completed' ELSE status END, updated_at=now()
				WHERE user_id=$1 AND goal_type='water' AND status='active'`, mc.User.ID, total)
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"ok": true, "water_ml": total})
}

func (s *Server) handleUpsertActivity(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		LogDate        string `json:"log_date"`
		Steps          int    `json:"steps"`
		ActiveMinutes  int    `json:"active_minutes"`
		CaloriesBurned int    `json:"calories_burned"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.LogDate == "" {
		req.LogDate = dateOnly(time.Now())
	}
	if _, perr := time.Parse("2006-01-02", req.LogDate); perr != nil {
		writeErr(w, fail(400, "Invalid date."))
		return
	}
	if req.Steps < 0 || req.Steps > 200000 || req.ActiveMinutes < 0 || req.ActiveMinutes > 1440 || req.CaloriesBurned < 0 || req.CaloriesBurned > 15000 {
		writeErr(w, fail(400, "Enter valid activity values (steps 0-200,000, minutes 0-1440)."))
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO fitness.activity_logs (tenant_id, user_id, client_id, log_date, steps, active_minutes, calories_burned)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (user_id, log_date) DO UPDATE SET steps=EXCLUDED.steps, active_minutes=EXCLUDED.active_minutes, calories_burned=EXCLUDED.calories_burned, updated_at=now()`,
			mc.TenantID, mc.User.ID, clientID, req.LogDate, req.Steps, req.ActiveMinutes, req.CaloriesBurned); err != nil {
			return err
		}
		if req.LogDate == dateOnly(time.Now()) {
			_, _ = tx.Exec(r.Context(), `UPDATE fitness.goals SET current_value = $2, status = CASE WHEN target_value IS NOT NULL AND $2 >= target_value THEN 'completed' ELSE status END, updated_at=now()
				WHERE user_id=$1 AND goal_type='steps' AND status='active'`, mc.User.ID, req.Steps)
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleGetActivity(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if to == "" {
		to = dateOnly(time.Now())
	}
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	if from == "" {
		from = dateOnly(time.Now().AddDate(0, 0, -29))
	}
	if _, e1 := time.Parse("2006-01-02", from); e1 != nil {
		writeErr(w, fail(400, "Invalid from date."))
		return
	}
	if _, e2 := time.Parse("2006-01-02", to); e2 != nil {
		writeErr(w, fail(400, "Invalid to date."))
		return
	}
	list := []map[string]any{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), steps, active_minutes, calories_burned FROM fitness.activity_logs
			WHERE user_id=$1 AND log_date BETWEEN $2 AND $3 ORDER BY log_date`, mc.User.ID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d string
			var st, am, cb int
			if err := rows.Scan(&d, &st, &am, &cb); err != nil {
				return err
			}
			list = append(list, map[string]any{"date": d, "steps": st, "active_minutes": am, "calories_burned": cb})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"activity": list})
}

// ---------- assessments ----------

func (s *Server) handleListAssessments(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	list := []map[string]any{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, pushups, situps, squats, plank_seconds, COALESCE(resting_heart_rate,0), COALESCE(run_1600m_seconds,0), flexibility_cm::float8, score, COALESCE(notes,''), assessed_at
			FROM fitness.fitness_assessments WHERE user_id=$1 ORDER BY assessed_at DESC LIMIT 20`, mc.User.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, notes string
			var push, sit, squat, plank, rhr, run, score int
			var flex *float64
			var at time.Time
			if err := rows.Scan(&id, &push, &sit, &squat, &plank, &rhr, &run, &flex, &score, &notes, &at); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "pushups": push, "situps": sit, "squats": squat, "plank_seconds": plank, "resting_heart_rate": rhr, "run_1600m_seconds": run, "flexibility_cm": flex, "score": score, "notes": notes, "assessed_at": at})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"assessments": list})
}

func (s *Server) handleCreateAssessment(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Pushups         int      `json:"pushups"`
		Situps          int      `json:"situps"`
		Squats          int      `json:"squats"`
		PlankSeconds    int      `json:"plank_seconds"`
		RestingHeartRate int     `json:"resting_heart_rate"`
		Run1600mSeconds int      `json:"run_1600m_seconds"`
		FlexibilityCM   *float64 `json:"flexibility_cm"`
		Notes           string   `json:"notes"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Pushups < 0 || req.Pushups > 200 || req.Situps < 0 || req.Situps > 300 || req.Squats < 0 || req.Squats > 300 || req.PlankSeconds < 0 || req.PlankSeconds > 1800 || req.RestingHeartRate < 0 || req.RestingHeartRate > 220 || req.Run1600mSeconds < 0 || req.Run1600mSeconds > 7200 {
		writeErr(w, fail(400, "Enter valid fitness assessment values."))
		return
	}
	if req.FlexibilityCM != nil && (*req.FlexibilityCM < -50 || *req.FlexibilityCM > 100) {
		writeErr(w, fail(400, "Enter a valid flexibility value."))
		return
	}
	score := 0.0
	score += minF(float64(req.Pushups)*0.8, 20)
	score += minF(float64(req.Situps)*0.5, 20)
	score += minF(float64(req.Squats)*0.4, 15)
	score += minF(float64(req.PlankSeconds)/6, 15)
	if req.RestingHeartRate > 0 {
		score += minF(maxF(0, float64(100-req.RestingHeartRate))*0.15, 15)
	}
	if req.Run1600mSeconds > 0 {
		score += minF(maxF(0, float64(900-req.Run1600mSeconds))/60, 10)
	}
	if req.FlexibilityCM != nil {
		score += minF(maxF(0, *req.FlexibilityCM)*1.6, 5)
	}
	scoreInt := int(score + 0.5)
	if scoreInt > 100 {
		scoreInt = 100
	}
	var id uuid.UUID
	var at time.Time
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var consent bool
		_ = tx.QueryRow(r.Context(), `SELECT health_consent FROM fitness.profiles WHERE user_id=$1`, mc.User.ID).Scan(&consent)
		if !consent {
			return fail(403, "Please give health data consent in your profile before taking an assessment.")
		}
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.fitness_assessments (tenant_id, user_id, client_id, pushups, situps, squats, plank_seconds, resting_heart_rate, run_1600m_seconds, flexibility_cm, score, notes, assessed_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$2) RETURNING id, assessed_at`,
			mc.TenantID, mc.User.ID, clientID, req.Pushups, req.Situps, req.Squats, req.PlankSeconds, nullableInt(req.RestingHeartRate), nullableInt(req.Run1600mSeconds), req.FlexibilityCM, scoreInt, nullStr(req.Notes)).Scan(&id, &at)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String(), "score": scoreInt, "assessed_at": at})
}

func nullableInt(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// ---------- messages ----------

func (s *Server) cooldownRecipient(r *http.Request, mc *memberCtx) (uuid.UUID, string, error) {
	if mc.Client == nil {
		return uuid.Nil, "", fail(400, "You are not linked to a gym coach yet.")
	}
	var tid *uuid.UUID
	if mc.Client.TrainerID != nil {
		tid = mc.Client.TrainerID
	} else if mc.Client.NutritionistID != nil {
		tid = mc.Client.NutritionistID
	}
	if tid == nil {
		return uuid.Nil, "", fail(400, "Your gym has not assigned a coach yet. Please contact the gym team.")
	}
	var uid uuid.UUID
	var name string
	err := s.db.Admin.QueryRow(r.Context(), `SELECT t.user_id, u.full_name FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1 AND t.tenant_id=$2`, *tid, mc.Client.TenantID).Scan(&uid, &name)
	if err != nil {
		return uuid.Nil, "", fail(404, "Coach not found.")
	}
	return uid, name, nil
}

func (s *Server) handleMyMessages(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if mc.Client == nil {
		writeJSON(w, 200, map[string]any{"available": false, "reason": "Join a gym or ask your gym team to link your account to message a coach.", "messages": []any{}})
		return
	}
	recipientID, coachName, cerr := s.cooldownRecipient(r, mc)
	if cerr != nil {
		writeJSON(w, 200, map[string]any{"available": false, "reason": cerr.Error(), "messages": []any{}, "gym": map[string]any{"name": mc.GymName, "slug": mc.GymSlug}})
		return
	}
	msgs := []map[string]any{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		_, _ = tx.Exec(r.Context(), `UPDATE fitness.messages SET read_at=now() WHERE client_id=$1 AND to_user_id=$2 AND read_at IS NULL`, mc.Client.ID, mc.User.ID)
		rows, err := tx.Query(r.Context(), `SELECT m.id, m.from_user_id, u.full_name, m.to_user_id, m.body, m.read_at, m.created_at
			FROM fitness.messages m JOIN platform.users u ON u.id=m.from_user_id WHERE m.client_id=$1 ORDER BY m.created_at ASC LIMIT 300`, mc.Client.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, fromID, fromName, toID, body string
			var readAt *time.Time
			var created time.Time
			if err := rows.Scan(&id, &fromID, &fromName, &toID, &body, &readAt, &created); err != nil {
				return err
			}
			msgs = append(msgs, map[string]any{"id": id, "from_user_id": fromID, "from_name": fromName, "to_user_id": toID, "body": body, "read_at": readAt, "created_at": created, "mine": fromID == mc.User.ID.String()})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"available": true, "coach": map[string]any{"user_id": recipientID, "full_name": coachName},
		"client": map[string]any{"id": mc.Client.ID, "full_name": mc.Client.FullName}, "messages": msgs, "gym": map[string]any{"name": mc.GymName, "slug": mc.GymSlug}})
}

func (s *Server) handleSendMyMessage(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if mc.Client == nil {
		writeErr(w, fail(400, "You are not linked to a gym coach yet."))
		return
	}
	recipientID, coachName, cerr := s.cooldownRecipient(r, mc)
	if cerr != nil {
		writeErr(w, cerr)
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
	var created time.Time
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.messages (tenant_id, client_id, from_user_id, to_user_id, body) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
			mc.Client.TenantID, mc.Client.ID, mc.User.ID, recipientID, body).Scan(&msgID, &created)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	_ = s.notify(r.Context(), NotifyInput{UserID: recipientID, TenantID: mc.TenantID, Type: "message", Title: "New message from " + mc.Client.FullName, Body: body, Link: "/gym/" + mc.GymSlug + "/trainer/messages"})
	writeJSON(w, 201, map[string]any{"id": msgID.String(), "created_at": created, "body": body, "from_user_id": mc.User.ID, "from_name": mc.Client.FullName, "mine": true, "coach_name": coachName})
}

func (s *Server) handleMyMessageThreads(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	threads := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT t.slug, t.name, COALESCE(b.logo_url,''), COALESCE(b.primary_color,'#6FCF3F'),
			(SELECT COUNT(*) FROM fitness.messages m JOIN fitness.clients c ON c.id=m.client_id WHERE c.tenant_id=t.id AND c.user_id=$1 AND m.to_user_id=$1 AND m.read_at IS NULL)
		FROM platform.tenant_memberships tm JOIN platform.tenants t ON t.id=tm.tenant_id LEFT JOIN platform.branding_settings b ON b.tenant_id=t.id
		WHERE tm.user_id=$1 AND tm.status='active' AND tm.role_code='gym_client' AND t.deleted_at IS NULL`, mc.User.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var slug, name, logo, color string
		var unread int
		if err := rows.Scan(&slug, &name, &logo, &color, &unread); err == nil {
			threads = append(threads, map[string]any{"gym_slug": slug, "gym_name": name, "logo_url": logo, "primary_color": color, "unread": unread})
		}
	}
	writeJSON(w, 200, map[string]any{"threads": threads})
}

// ---------- educational content ----------

func (s *Server) handleListContent(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	premium := false
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, mc.User.ID).Scan(&premium)
	articles := []map[string]any{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, title, slug, category, COALESCE(excerpt,''), COALESCE(author_name,''), read_minutes, is_premium, COALESCE(cover_image,''), created_at
			FROM fitness.content_articles WHERE is_published=true ORDER BY is_premium, created_at DESC`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, title, slug, cat, excerpt, author, cover string
			var mins int
			var isPrem bool
			var created time.Time
			if err := rows.Scan(&id, &title, &slug, &cat, &excerpt, &author, &mins, &isPrem, &cover, &created); err != nil {
				return err
			}
			articles = append(articles, map[string]any{"id": id, "title": title, "slug": slug, "category": cat, "excerpt": excerpt, "author_name": author, "read_minutes": mins,
				"is_premium": isPrem, "locked": isPrem && !premium, "cover_image": cover, "created_at": created})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"articles": articles, "premium": premium})
}

func (s *Server) handleGetContent(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	var article map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var id, title, catslug, category, excerpt, body, author, cover string
		var mins int
		var isPrem, published bool
		var created time.Time
		err := tx.QueryRow(r.Context(), `SELECT id, title, slug, category, COALESCE(excerpt,''), body, COALESCE(author_name,''), read_minutes, is_premium, is_published, COALESCE(cover_image,''), created_at
			FROM fitness.content_articles WHERE slug=$1`, slug).Scan(&id, &title, &catslug, &category, &excerpt, &body, &author, &mins, &isPrem, &published, &cover, &created)
		if err != nil {
			return fail(404, "Article not found.")
		}
		var premium bool
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, mc.User.ID).Scan(&premium)
		if isPrem && !premium {
			return fail(403, "This article is part of JourneyFitDaily Pro. Upgrade to read it.")
		}
		article = map[string]any{"id": id, "title": title, "slug": catslug, "category": category, "excerpt": excerpt, "body": body, "author_name": author, "read_minutes": mins, "is_premium": isPrem, "cover_image": cover, "created_at": created, "premium": premium}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"article": article})
}

// ---------- subscription / billing ----------

func (s *Server) handleMySubscription(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	uid := mc.User.ID
	d2cSub := map[string]any(nil)
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		// D2C subscription
		var sid, planID, pcode, pname, sstatus, cycle string
		var amount float64
		var cps, cpe time.Time
		var trialEnds *time.Time
		err := tx.QueryRow(r.Context(), `SELECT s.id, s.plan_id, p.code, p.name, s.status, s.billing_cycle, s.amount::float8, s.current_period_start, s.current_period_end, s.trial_ends_at
			FROM platform.subscriptions s JOIN platform.plans p ON p.id=s.plan_id
			WHERE s.user_id=$1 AND s.audience='individual' AND s.status IN ('active','trialing','past_due') ORDER BY s.created_at DESC LIMIT 1`, uid).
			Scan(&sid, &planID, &pcode, &pname, &sstatus, &cycle, &amount, &cps, &cpe, &trialEnds)
		if err == nil {
			d2cSub = map[string]any{"id": sid, "plan_id": planID, "plan_code": pcode, "plan_name": pname, "status": sstatus, "billing_cycle": cycle, "amount": amount,
				"current_period_start": cps, "current_period_end": cpe, "trial_ends_at": trialEnds}
		}
		d2cInvoices := []InvoiceRow{}
		rows, err := tx.Query(r.Context(), invoiceSelect+` WHERE i.user_id=$1 AND i.tenant_id IS NULL ORDER BY i.issued_at DESC LIMIT 30`, uid)
		if err != nil {
			return err
		}
		for rows.Next() {
			inv, e := scanInvoice(rows)
			if e == nil {
				d2cInvoices = append(d2cInvoices, *inv)
			}
		}
		rows.Close()
		var premium bool
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, uid).Scan(&premium)
		resp = map[string]any{"subscription": d2cSub, "invoices": d2cInvoices, "premium": premium}
		// Gym membership context
		if mc.Client != nil {
			memberships := []map[string]any{}
			mrows, err := tx.Query(r.Context(), `SELECT cm.id, mp.name, cm.status, to_char(cm.start_date,'YYYY-MM-DD'), to_char(cm.end_date,'YYYY-MM-DD'), cm.price::float8, cm.discount::float8, cm.total::float8, cm.amount_paid::float8,
				to_char(cm.freeze_start,'YYYY-MM-DD'), to_char(cm.freeze_end,'YYYY-MM-DD'), cm.created_at
				FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id WHERE cm.client_id=$1 ORDER BY cm.created_at DESC`, mc.Client.ID)
			if err != nil {
				return err
			}
			for mrows.Next() {
				var mid, name, st, start, end string
				var price, disc, total, paid float64
				var fs, fe *string
				var created time.Time
				if err := mrows.Scan(&mid, &name, &st, &start, &end, &price, &disc, &total, &paid, &fs, &fe, &created); err != nil {
					mrows.Close()
					return err
				}
				memberships = append(memberships, map[string]any{"id": mid, "plan_name": name, "status": st, "start_date": start, "end_date": end, "price": price, "discount": disc, "total": total, "amount_paid": paid,
					"freeze_start": deref(fs), "freeze_end": deref(fe), "created_at": created})
			}
			mrows.Close()
			gymInvoices := []InvoiceRow{}
			irows, err := tx.Query(r.Context(), invoiceSelect+` WHERE i.tenant_id=$1 AND i.user_id=$2 AND i.reference_type='membership' ORDER BY i.issued_at DESC LIMIT 40`, mc.Client.TenantID, uid)
			if err != nil {
				return err
			}
			for irows.Next() {
				inv, e := scanInvoice(irows)
				if e == nil {
					gymInvoices = append(gymInvoices, *inv)
				}
			}
			irows.Close()
			resp["gym"] = map[string]any{"slug": mc.GymSlug, "name": mc.GymName, "logo_url": mc.GymLogo, "primary_color": mc.GymPrimary, "secondary_color": mc.GymSecondary, "accent_color": mc.GymAccent,
				"trainer_name": mc.TrainerName, "nutritionist_name": mc.NutritionistName, "client_status": mc.Client.Status, "trainer_id": mc.Client.TrainerID, "nutritionist_id": mc.Client.NutritionistID}
			resp["memberships"] = memberships
			resp["gym_invoices"] = gymInvoices
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	plans, perr := queryPlans(r.Context(), s.db.Admin, `WHERE audience='individual' AND is_active=true`)
	if perr == nil {
		resp["plans"] = plans
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleMySubscriptionCheckout(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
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
	plan, err := scanPlan(s.db.Admin.QueryRow(r.Context(), `SELECT `+planColumns+` FROM platform.plans WHERE id=$1 AND audience='individual' AND is_active=true`, planID))
	if err != nil || plan.PriceMonthly <= 0 {
		writeErr(w, fail(400, "This plan is not available for online checkout."))
		return
	}
	amount := planPriceForCycle(*plan, cycle)
	if amount <= 0 {
		writeErr(w, fail(400, "This billing cycle is not available for this plan."))
		return
	}
	var invoiceID, subID uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		_, _ = tx.Exec(r.Context(), `UPDATE platform.subscriptions SET status='cancelled', cancelled_at=now(), updated_at=now() WHERE user_id=$1 AND audience='individual' AND status='paused'`, mc.User.ID)
		now := time.Now()
		if err := tx.QueryRow(r.Context(), `INSERT INTO platform.subscriptions (user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end)
			VALUES ($1,$2,'individual','paused',$3,$4,$5,$5,$6) RETURNING id`, mc.User.ID, planID, cycle, amount, now, now.AddDate(0, cycleMonths(cycle), 0)).Scan(&subID); err != nil {
			return err
		}
		var err error
		invoiceID, err = createInvoiceTx(r.Context(), tx, invoiceParams{
			UserID: mc.User.ID, SubscriptionID: &subID, ReferenceType: "subscription", ReferenceID: &subID,
			Description: fmt.Sprintf("JourneyFitDaily %s - %s billing", plan.Name, cycle), LineItemDesc: fmt.Sprintf("Pro membership (%s)", cycle),
			Price: amount, Total: amount, Status: "pending", DueDate: now,
		})
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"invoice_id": invoiceID.String(), "amount": amount, "redirect": "/checkout/" + invoiceID.String()})
}

// ---------- data export + account deletion ----------

func (s *Server) handleExportMyData(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	var raw string
	err := s.db.Admin.QueryRow(r.Context(), `SELECT json_build_object(
		'exported_at', now(),
		'account', (SELECT row_to_json(x) FROM (SELECT id, email, full_name, phone, created_at, last_login_at FROM platform.users WHERE id=$1) x),
		'profile', (SELECT row_to_json(p) FROM (SELECT date_of_birth, gender, height_cm, phone, goal, activity_level, medical_notes, health_consent, health_consent_at FROM fitness.profiles WHERE user_id=$1) p),
		'preferences', (SELECT row_to_json(p) FROM (SELECT email_notifications, sms_notifications, push_notifications, workout_reminders FROM fitness.user_preferences WHERE user_id=$1) p),
		'measurements', COALESCE((SELECT json_agg(m) FROM (SELECT tenant_id, weight_kg, height_cm, body_fat_pct, muscle_mass_kg, waist_cm, chest_cm, hip_cm, arm_cm, thigh_cm, bmi, notes, recorded_at FROM fitness.measurements WHERE user_id=$1 ORDER BY recorded_at) m), '[]'::json),
		'goals', COALESCE((SELECT json_agg(g) FROM (SELECT title, goal_type, target_value, current_value, unit, target_date, status, created_at FROM fitness.goals WHERE user_id=$1 ORDER BY created_at) g), '[]'::json),
		'activity_logs', COALESCE((SELECT json_agg(a) FROM (SELECT log_date, steps, active_minutes, calories_burned, notes FROM fitness.activity_logs WHERE user_id=$1 ORDER BY log_date) a), '[]'::json),
		'hydration_logs', COALESCE((SELECT json_agg(a) FROM (SELECT log_date, amount_ml, created_at FROM fitness.hydration_logs WHERE user_id=$1 ORDER BY created_at) a), '[]'::json),
		'nutrition_logs', COALESCE((SELECT json_agg(a) FROM (SELECT log_date, meal_type, food_name, calories, protein_g, carbs_g, fat_g, notes, created_at FROM fitness.nutrition_logs WHERE user_id=$1 ORDER BY created_at) a), '[]'::json),
		'fitness_assessments', COALESCE((SELECT json_agg(a) FROM (SELECT pushups, situps, squats, plank_seconds, resting_heart_rate, run_1600m_seconds, flexibility_cm, score, notes, assessed_at FROM fitness.fitness_assessments WHERE user_id=$1 ORDER BY assessed_at) a), '[]'::json),
		'workout_logs', COALESCE((SELECT json_agg(a) FROM (SELECT workout_name, duration_mins, calories_burned, exercises, notes, trainer_feedback, completed_at FROM fitness.workout_logs WHERE user_id=$1 ORDER BY completed_at) a), '[]'::json),
		'gym_memberships', COALESCE((SELECT json_agg(a) FROM (SELECT t.name AS gym, c.status, c.joining_date, c.goal, c.health_consent, c.medical_conditions, c.injuries FROM fitness.clients c JOIN platform.tenants t ON t.id=c.tenant_id WHERE c.user_id=$1) a), '[]'::json),
		'client_memberships', COALESCE((SELECT json_agg(a) FROM (SELECT cm.status, cm.start_date, cm.end_date, cm.total, cm.amount_paid, mp.name AS plan FROM fitness.client_memberships cm JOIN fitness.clients c ON c.id=cm.client_id JOIN fitness.membership_plans mp ON mp.id=cm.plan_id WHERE c.user_id=$1 ORDER BY cm.created_at) a), '[]'::json),
		'attendance', COALESCE((SELECT json_agg(a) FROM (SELECT a.check_in_at, a.method, t.name AS gym FROM fitness.attendance a JOIN fitness.clients c ON c.id=a.client_id JOIN platform.tenants t ON t.id=c.tenant_id WHERE c.user_id=$1 ORDER BY a.check_in_at) a), '[]'::json),
		'invoices', COALESCE((SELECT json_agg(a) FROM (SELECT number, description, subtotal, discount, tax, total, status, due_date, issued_at, paid_at FROM platform.invoices WHERE user_id=$1 ORDER BY issued_at) a), '[]'::json),
		'notifications', COALESCE((SELECT json_agg(a) FROM (SELECT type, title, body, created_at, read_at FROM platform.notifications WHERE user_id=$1 ORDER BY created_at) a), '[]'::json)
	)::text`, u.ID).Scan(&raw)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, nil, "privacy.data_exported", "user", u.ID.String(), nil)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="journeyfitdaily-data-export.json"`)
	w.WriteHeader(200)
	_, _ = w.Write([]byte(raw))
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	if s.userIsPlatformAdmin(r.Context(), u.ID) {
		writeErr(w, fail(403, "Platform administrator accounts cannot be deleted here."))
		return
	}
	roles := []string{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT r.code FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id WHERE ur.user_id=$1`, u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			roles = append(roles, c)
		}
	}
	rows.Close()
	for _, rcode := range roles {
		if staffRole(rcode) {
			writeErr(w, fail(400, "Staff and gym owner accounts must be removed or transferred by the gym owner. Please contact your gym."))
			return
		}
	}
	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	anonEmail := fmt.Sprintf("deleted+%s@deleted.local", u.ID.String())
	hash, _ := bcryptHash(randomHex(24) + "A1")
	stmts := []string{
		`DELETE FROM fitness.profiles WHERE user_id=$1`,
		`DELETE FROM fitness.measurements WHERE user_id=$1`,
		`DELETE FROM fitness.goals WHERE user_id=$1`,
		`DELETE FROM fitness.activity_logs WHERE user_id=$1`,
		`DELETE FROM fitness.hydration_logs WHERE user_id=$1`,
		`DELETE FROM fitness.nutrition_logs WHERE user_id=$1`,
		`DELETE FROM fitness.fitness_assessments WHERE user_id=$1`,
		`DELETE FROM fitness.messages WHERE from_user_id=$1 OR to_user_id=$1`,
		`DELETE FROM fitness.client_workout_plans WHERE client_id IN (SELECT id FROM fitness.clients WHERE user_id=$1)`,
		`DELETE FROM fitness.client_diet_plans WHERE client_id IN (SELECT id FROM fitness.clients WHERE user_id=$1)`,
		`UPDATE fitness.client_memberships SET status='cancelled', updated_at=now() WHERE client_id IN (SELECT id FROM fitness.clients WHERE user_id=$1) AND status IN ('pending','active','frozen')`,
		`UPDATE fitness.clients SET status='cancelled', deleted_at=now(), medical_conditions=NULL, injuries=NULL, notes=NULL, emergency_contact_name=NULL, emergency_contact_phone=NULL, address=NULL, city=NULL, health_consent=false, health_consent_at=NULL, updated_at=now() WHERE user_id=$1`,
		`DELETE FROM platform.user_roles WHERE user_id=$1`,
		`UPDATE platform.tenant_memberships SET status='left' WHERE user_id=$1`,
		`UPDATE platform.subscriptions SET status='cancelled', cancelled_at=now(), updated_at=now() WHERE user_id=$1 AND status IN ('active','trialing','past_due','paused')`,
		`UPDATE platform.invoices SET status='cancelled', updated_at=now() WHERE user_id=$1 AND status IN ('pending','failed')`,
		`DELETE FROM platform.notifications WHERE user_id=$1`,
		`DELETE FROM platform.support_tickets WHERE user_id=$1`,
	}
	for _, q := range stmts {
		if _, err := tx.Exec(r.Context(), q, u.ID); err != nil {
			writeErr(w, err)
			return
		}
	}
	_, err = tx.Exec(r.Context(), `UPDATE platform.users SET email=$2, full_name='Deleted user', phone=NULL, avatar_url=NULL, password_hash=$3, status='deleted', deleted_at=now(), updated_at=now() WHERE id=$1`, u.ID, anonEmail, hash)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.audit(r.Context(), nil, &u.ID, u.Email, "privacy.account_deleted", "user", u.ID.String(), map[string]any{"roles": roles}, clientIP(r))
	s.clearAuthCookie(w)
	writeJSON(w, 200, map[string]any{"ok": true, "message": "Your account and personal health data were deleted."})
}

var _ = json.Marshal
