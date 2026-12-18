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

// ---------- exercises ----------

func (s *Server) handleListExercises(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		q := `SELECT e.id, e.name, e.muscle_group, COALESCE(e.equipment,''), e.difficulty, COALESCE(e.instructions,''), COALESCE(e.video_url,''), e.is_global, (e.tenant_id IS NOT NULL)
			FROM fitness.exercises e WHERE e.deleted_at IS NULL AND (e.is_global=true OR e.tenant_id=$1)`
		args := []any{tc.TenantID}
		if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
			args = append(args, "%"+search+"%")
			q += fmt.Sprintf(` AND (e.name ILIKE $%d OR e.muscle_group ILIKE $%d)`, len(args), len(args))
		}
		if muscle := strings.TrimSpace(r.URL.Query().Get("muscle")); muscle != "" {
			args = append(args, muscle)
			q += fmt.Sprintf(` AND e.muscle_group = $%d`, len(args))
		}
		q += ` ORDER BY e.muscle_group, e.name`
		rows, err := tx.Query(r.Context(), q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, muscle, equip, diff, instr, video string
			var global, custom bool
			if err := rows.Scan(&id, &name, &muscle, &equip, &diff, &instr, &video, &global, &custom); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "name": name, "muscle_group": muscle, "equipment": equip, "difficulty": diff, "instructions": instr, "video_url": video, "is_global": global, "is_custom": custom})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"exercises": list})
}

type exerciseReq struct {
	Name         string `json:"name"`
	MuscleGroup  string `json:"muscle_group"`
	Equipment    string `json:"equipment"`
	Difficulty   string `json:"difficulty"`
	Instructions string `json:"instructions"`
	VideoURL     string `json:"video_url"`
}

func (s *Server) handleCreateExercise(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req exerciseReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	muscle := strings.TrimSpace(req.MuscleGroup)
	diff := valOr(req.Difficulty, "beginner")
	if len(name) < 2 || muscle == "" {
		writeErr(w, fail(400, "Exercise name and muscle group are required."))
		return
	}
	if diff != "beginner" && diff != "intermediate" && diff != "advanced" {
		writeErr(w, fail(400, "Difficulty must be beginner, intermediate or advanced."))
		return
	}
	if req.VideoURL != "" && !strings.HasPrefix(req.VideoURL, "https://") && !strings.HasPrefix(req.VideoURL, "http://") {
		writeErr(w, fail(400, "Video URL must start with http:// or https://."))
		return
	}
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.exercises (tenant_id, name, muscle_group, equipment, difficulty, instructions, video_url, is_global, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,false,$8) RETURNING id`, tc.TenantID, name, muscle, nullStr(req.Equipment), diff, nullStr(req.Instructions), nullStr(req.VideoURL), u.ID).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "exercise.created", "exercise", id.String(), map[string]any{"name": name})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

// ---------- workout plans ----------

func (s *Server) handleListWorkoutPlans(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT wp.id, wp.name, COALESCE(wp.description,''), COALESCE(wp.goal,''), wp.difficulty, wp.weeks, wp.days_per_week,
			wp.is_template, wp.is_global, wp.status, COALESCE(u.full_name,''), wp.created_at,
			(SELECT COUNT(*) FROM fitness.workout_plan_days d WHERE d.plan_id=wp.id),
			(SELECT COUNT(*) FROM fitness.client_workout_plans cwp JOIN fitness.clients c ON c.id=cwp.client_id WHERE cwp.plan_id=wp.id AND cwp.status='active' AND c.deleted_at IS NULL)
			FROM fitness.workout_plans wp LEFT JOIN platform.users u ON u.id=wp.created_by
			WHERE wp.deleted_at IS NULL AND (wp.tenant_id=$1 OR wp.is_global=true) ORDER BY wp.is_global, wp.created_at DESC`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, desc, goal, diff, status, creator string
			var weeks, dpw, days, assigned int
			var isTemplate, isGlobal bool
			var created time.Time
			if err := rows.Scan(&id, &name, &desc, &goal, &diff, &weeks, &dpw, &isTemplate, &isGlobal, &status, &creator, &created, &days, &assigned); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "name": name, "description": desc, "goal": goal, "difficulty": diff, "weeks": weeks, "days_per_week": dpw,
				"is_template": isTemplate, "is_global": isGlobal, "status": status, "created_by_name": creator, "created_at": created, "days_count": days, "assigned_count": assigned})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plans": list})
}

func getWorkoutPlanDetail(ctx context.Context, tx pgx.Tx, planID uuid.UUID) (map[string]any, error) {
	var id, name, desc, goal, diff, status, tenantID, ownerID, createdBy, creator string
	var weeks, dpw int
	var isTemplate, isGlobal bool
	var created time.Time
	err := tx.QueryRow(ctx, `SELECT wp.id, wp.name, COALESCE(wp.description,''), COALESCE(wp.goal,''), wp.difficulty, wp.weeks, wp.days_per_week, wp.is_template, wp.is_global, wp.status,
		COALESCE(wp.tenant_id::text,''), COALESCE(wp.owner_user_id::text,''), COALESCE(wp.created_by::text,''), COALESCE(u.full_name,''), wp.created_at
		FROM fitness.workout_plans wp LEFT JOIN platform.users u ON u.id=wp.created_by WHERE wp.id=$1 AND wp.deleted_at IS NULL`, planID).
		Scan(&id, &name, &desc, &goal, &diff, &weeks, &dpw, &isTemplate, &isGlobal, &status, &tenantID, &ownerID, &createdBy, &creator, &created)
	if err != nil {
		return nil, fail(404, "Workout plan not found.")
	}
	plan := map[string]any{"id": id, "name": name, "description": desc, "goal": goal, "difficulty": diff, "weeks": weeks, "days_per_week": dpw, "is_template": isTemplate,
		"is_global": isGlobal, "status": status, "tenant_id": tenantID, "owner_user_id": ownerID, "created_by": createdBy, "created_by_name": creator, "created_at": created}
	days := []map[string]any{}
	dayRows, err := tx.Query(ctx, `SELECT id, day_number, title, COALESCE(focus,''), is_rest, sort_order FROM fitness.workout_plan_days WHERE plan_id=$1 ORDER BY sort_order, day_number`, planID)
	if err != nil {
		return nil, err
	}
	type dayTmp struct {
		id   string
		mapv map[string]any
	}
	var dayList []dayTmp
	for dayRows.Next() {
		var did, title, focus string
		var num, sortOrder int
		var rest bool
		if err := dayRows.Scan(&did, &num, &title, &focus, &rest, &sortOrder); err != nil {
			dayRows.Close()
			return nil, err
		}
		m := map[string]any{"id": did, "day_number": num, "title": title, "focus": focus, "is_rest": rest, "sort_order": sortOrder, "exercises": []map[string]any{}}
		dayList = append(dayList, dayTmp{did, m})
	}
	dayRows.Close()
	for i := range dayList {
		exs := []map[string]any{}
		exRows, err := tx.Query(ctx, `SELECT pe.id, COALESCE(pe.exercise_id::text,''), pe.name, pe.sets, pe.reps, pe.rest_seconds, pe.weight_kg::float8, pe.duration_mins, COALESCE(pe.notes,''), pe.sort_order,
			COALESCE(e.muscle_group,''), COALESCE(e.equipment,''), COALESCE(e.instructions,'')
			FROM fitness.workout_plan_exercises pe LEFT JOIN fitness.exercises e ON e.id=pe.exercise_id
			WHERE pe.day_id=$1 ORDER BY pe.sort_order, pe.id`, dayList[i].id)
		if err != nil {
			return nil, err
		}
		for exRows.Next() {
			var eid, exID, ename, reps, notes, muscle, equip, instr string
			var sets, rest, sortOrder int
			var weight *float64
			var dur *int
			if err := exRows.Scan(&eid, &exID, &ename, &sets, &reps, &rest, &weight, &dur, &notes, &sortOrder, &muscle, &equip, &instr); err != nil {
				exRows.Close()
				return nil, err
			}
			exs = append(exs, map[string]any{"id": eid, "exercise_id": exID, "name": ename, "sets": sets, "reps": reps, "rest_seconds": rest, "weight_kg": weight,
				"duration_mins": dur, "notes": notes, "sort_order": sortOrder, "muscle_group": muscle, "equipment": equip, "instructions": instr})
		}
		exRows.Close()
		dayList[i].mapv["exercises"] = exs
		days = append(days, dayList[i].mapv)
	}
	plan["days"] = days
	return plan, nil
}

func (s *Server) handleGetWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var plan map[string]any
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var e error
		plan, e = getWorkoutPlanDetail(r.Context(), tx, planID)
		if e != nil {
			return e
		}
		tid, _ := plan["tenant_id"].(string)
		global, _ := plan["is_global"].(bool)
		if tid != "" && tid != tc.TenantID.String() {
			return fail(404, "Workout plan not found.")
		}
		if tid == "" && !global {
			return fail(404, "Workout plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plan": plan})
}

type workoutPlanReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Goal        string `json:"goal"`
	Difficulty  string `json:"difficulty"`
	Weeks       int    `json:"weeks"`
	DaysPerWeek int    `json:"days_per_week"`
	IsTemplate  *bool  `json:"is_template"`
	Status      string `json:"status"`
}

func (s *Server) handleCreateWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req workoutPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		writeErr(w, fail(400, "Plan name is required."))
		return
	}
	diff := valOr(req.Difficulty, "beginner")
	if diff != "beginner" && diff != "intermediate" && diff != "advanced" {
		writeErr(w, fail(400, "Difficulty must be beginner, intermediate or advanced."))
		return
	}
	if req.Weeks <= 0 {
		req.Weeks = 4
	}
	if req.Weeks > 52 || req.DaysPerWeek < 1 || req.DaysPerWeek > 7 {
		writeErr(w, fail(400, "Weeks must be 1-52 and days per week must be 1-7."))
		return
	}
	isTemplate := true
	if req.IsTemplate != nil {
		isTemplate = *req.IsTemplate
	}
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plans (tenant_id, name, description, goal, difficulty, weeks, days_per_week, is_template, is_global, status, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,false,'active',$9) RETURNING id`,
			tc.TenantID, name, nullStr(req.Description), nullStr(req.Goal), diff, req.Weeks, req.DaysPerWeek, isTemplate, u.ID).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout_plan.created", "workout_plan", id.String(), map[string]any{"name": name})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleUpdateWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req workoutPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var curName, curDesc, curGoal, curDiff, curStatus string
		var curWeeks, curDpw int
		if err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(description,''), COALESCE(goal,''), difficulty, weeks, days_per_week, status
			FROM fitness.workout_plans WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL FOR UPDATE`, planID, tc.TenantID).Scan(&curName, &curDesc, &curGoal, &curDiff, &curWeeks, &curDpw, &curStatus); err != nil {
			return fail(404, "Workout plan not found.")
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
		if req.Weeks > 0 {
			if req.Weeks > 52 {
				return fail(400, "Weeks cannot exceed 52.")
			}
			curWeeks = req.Weeks
		}
		if req.DaysPerWeek > 0 {
			if req.DaysPerWeek > 7 {
				return fail(400, "Days per week cannot exceed 7.")
			}
			curDpw = req.DaysPerWeek
		}
		if req.Status == "active" || req.Status == "draft" || req.Status == "archived" {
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
	s.auditReq(r, &tc.TenantID, "workout_plan.updated", "workout_plan", planID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteWorkoutPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.workout_plans SET deleted_at=now(), status='archived', updated_at=now() WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL`, planID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Workout plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout_plan.deleted", "workout_plan", planID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

type workoutDayReq struct {
	Title     string `json:"title"`
	Focus     string `json:"focus"`
	DayNumber int    `json:"day_number"`
	IsRest    *bool  `json:"is_rest"`
}

func (s *Server) handleAddWorkoutDay(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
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
	rest := false
	if req.IsRest != nil {
		rest = *req.IsRest
	}
	var id uuid.UUID
	var num int
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var exists bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.workout_plans WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, planID, tc.TenantID).Scan(&exists)
		if !exists {
			return fail(404, "Workout plan not found.")
		}
		if req.DayNumber > 0 {
			num = req.DayNumber
		} else {
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(day_number),0)+1 FROM fitness.workout_plan_days WHERE plan_id=$1`, planID).Scan(&num)
		}
		if num > 14 {
			return fail(400, "A plan can have at most 14 days.")
		}
		err := tx.QueryRow(r.Context(), `INSERT INTO fitness.workout_plan_days (plan_id, day_number, title, focus, is_rest, sort_order) VALUES ($1,$2,$3,$4,$5,$2) RETURNING id`,
			planID, num, title, nullStr(req.Focus), rest).Scan(&id)
		if err != nil && strings.Contains(err.Error(), "workout_plan_days_plan_id_day_number_key") {
			return fail(409, "Day number "+fmt.Sprint(num)+" already exists in this plan.")
		}
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "workout_plan.day_added", "workout_plan", planID.String(), map[string]any{"day_id": id.String(), "day_number": num})
	writeJSON(w, 201, map[string]any{"id": id.String(), "day_number": num})
}

func (s *Server) handleUpdateWorkoutDay(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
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
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var curTitle, curFocus string
		var curRest bool
		err := tx.QueryRow(r.Context(), `SELECT d.title, COALESCE(d.focus,''), d.is_rest FROM fitness.workout_plan_days d
			JOIN fitness.workout_plans p ON p.id=d.plan_id WHERE d.id=$1 AND p.tenant_id=$2 AND p.deleted_at IS NULL FOR UPDATE OF d`, dayID, tc.TenantID).Scan(&curTitle, &curFocus, &curRest)
		if err != nil {
			return fail(404, "Workout day not found.")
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

func (s *Server) handleDeleteWorkoutDay(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	dayID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.workout_plan_days d USING fitness.workout_plans p WHERE d.id=$1 AND p.id=d.plan_id AND p.tenant_id=$2 AND p.deleted_at IS NULL`, dayID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Workout day not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

type workoutExerciseReq struct {
	ExerciseID string   `json:"exercise_id"`
	Name       string   `json:"name"`
	Sets       int      `json:"sets"`
	Reps       string   `json:"reps"`
	RestSeconds int     `json:"rest_seconds"`
	WeightKG   *float64 `json:"weight_kg"`
	DurationMins *int   `json:"duration_mins"`
	Notes      string   `json:"notes"`
}

func (s *Server) handleAddWorkoutExercise(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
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
	if req.WeightKG != nil && (*req.WeightKG < 0 || *req.WeightKG > 1000) {
		writeErr(w, fail(400, "Enter a valid weight."))
		return
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var planID uuid.UUID
		if err := tx.QueryRow(r.Context(), `SELECT p.id FROM fitness.workout_plan_days d JOIN fitness.workout_plans p ON p.id=d.plan_id
			WHERE d.id=$1 AND p.tenant_id=$2 AND p.deleted_at IS NULL`, dayID, tc.TenantID).Scan(&planID); err != nil {
			return fail(404, "Workout day not found.")
		}
		var exerciseID *uuid.UUID
		name := strings.TrimSpace(req.Name)
		if strings.TrimSpace(req.ExerciseID) != "" {
			eid, perr := uuid.Parse(req.ExerciseID)
			if perr != nil {
				return fail(400, "Invalid exercise.")
			}
			var ename string
			if err := tx.QueryRow(r.Context(), `SELECT name FROM fitness.exercises WHERE id=$1 AND deleted_at IS NULL AND (is_global=true OR tenant_id=$2)`, eid, tc.TenantID).Scan(&ename); err != nil {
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

func (s *Server) handleDeleteWorkoutExercise(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	exID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.workout_plan_exercises pe USING fitness.workout_plan_days d, fitness.workout_plans p
			WHERE pe.id=$1 AND d.id=pe.day_id AND p.id=d.plan_id AND p.tenant_id=$2 AND p.deleted_at IS NULL`, exID, tc.TenantID)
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

// ---------- diet plans ----------

func (s *Server) handleListDietPlans(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	list := []map[string]any{}
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT dp.id, dp.name, COALESCE(dp.description,''), COALESCE(dp.goal,''), dp.target_calories, dp.target_protein_g, dp.target_carbs_g, dp.target_fat_g,
			dp.is_template, dp.status, COALESCE(u.full_name,''), dp.created_at,
			(SELECT COUNT(*) FROM fitness.diet_plan_meals m WHERE m.diet_plan_id=dp.id),
			(SELECT COUNT(*) FROM fitness.client_diet_plans cdp JOIN fitness.clients c ON c.id=cdp.client_id WHERE cdp.plan_id=dp.id AND cdp.status='active' AND c.deleted_at IS NULL)
			FROM fitness.diet_plans dp LEFT JOIN platform.users u ON u.id=dp.created_by
			WHERE dp.deleted_at IS NULL AND (dp.tenant_id=$1 OR dp.is_global=true) ORDER BY dp.created_at DESC`, tc.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, desc, goal, status, creator string
			var cal, protein, carbs, fat, meals, assigned int
			var isTemplate bool
			var created time.Time
			if err := rows.Scan(&id, &name, &desc, &goal, &cal, &protein, &carbs, &fat, &isTemplate, &status, &creator, &created, &meals, &assigned); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "name": name, "description": desc, "goal": goal, "target_calories": cal, "target_protein_g": protein, "target_carbs_g": carbs, "target_fat_g": fat,
				"is_template": isTemplate, "status": status, "created_by_name": creator, "created_at": created, "meals_count": meals, "assigned_count": assigned})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plans": list})
}

func getDietPlanDetail(ctx context.Context, tx pgx.Tx, planID uuid.UUID) (map[string]any, error) {
	var id, name, desc, goal, status, tenantID, ownerID, createdBy, creator string
	var cal, protein, carbs, fat int
	var isTemplate, isGlobal bool
	var created time.Time
	err := tx.QueryRow(ctx, `SELECT dp.id, dp.name, COALESCE(dp.description,''), COALESCE(dp.goal,''), dp.target_calories, dp.target_protein_g, dp.target_carbs_g, dp.target_fat_g,
		dp.is_template, dp.is_global, dp.status, COALESCE(dp.tenant_id::text,''), COALESCE(dp.owner_user_id::text,''), COALESCE(dp.created_by::text,''), COALESCE(u.full_name,''), dp.created_at
		FROM fitness.diet_plans dp LEFT JOIN platform.users u ON u.id=dp.created_by WHERE dp.id=$1 AND dp.deleted_at IS NULL`, planID).
		Scan(&id, &name, &desc, &goal, &cal, &protein, &carbs, &fat, &isTemplate, &isGlobal, &status, &tenantID, &ownerID, &createdBy, &creator, &created)
	if err != nil {
		return nil, fail(404, "Diet plan not found.")
	}
	meals := []map[string]any{}
	rows, err := tx.Query(ctx, `SELECT id, day_number, meal_type, title, COALESCE(description,''), calories, protein_g, carbs_g, fat_g, COALESCE(time,''), sort_order
		FROM fitness.diet_plan_meals WHERE diet_plan_id=$1 ORDER BY day_number, sort_order, id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var mid, mtype, title, desc, mt string
		var day, cals, pro, carb, fat, sortOrder int
		if err := rows.Scan(&mid, &day, &mtype, &title, &desc, &cals, &pro, &carb, &fat, &mt, &sortOrder); err != nil {
			return nil, err
		}
		meals = append(meals, map[string]any{"id": mid, "day_number": day, "meal_type": mtype, "title": title, "description": desc, "calories": cals, "protein_g": pro, "carbs_g": carb, "fat_g": fat, "time": mt, "sort_order": sortOrder})
	}
	return map[string]any{"id": id, "name": name, "description": desc, "goal": goal, "target_calories": cal, "target_protein_g": protein, "target_carbs_g": carbs, "target_fat_g": fat,
		"is_template": isTemplate, "is_global": isGlobal, "status": status, "tenant_id": tenantID, "owner_user_id": ownerID, "created_by": createdBy, "created_by_name": creator, "created_at": created, "meals": meals}, nil
}

type dietPlanReq struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Goal           string `json:"goal"`
	TargetCalories int    `json:"target_calories"`
	TargetProteinG int    `json:"target_protein_g"`
	TargetCarbsG   int    `json:"target_carbs_g"`
	TargetFatG     int    `json:"target_fat_g"`
	IsTemplate     *bool  `json:"is_template"`
	Status         string `json:"status"`
}

func validateDietTargets(cal, protein, carbs, fat int) error {
	if cal < 800 || cal > 8000 {
		return fail(400, "Target calories must be between 800 and 8000 kcal.")
	}
	if protein < 0 || protein > 500 || carbs < 0 || carbs > 1000 || fat < 0 || fat > 400 {
		return fail(400, "Enter valid macronutrient targets in grams.")
	}
	return nil
}

func (s *Server) handleCreateDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req dietPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if len(strings.TrimSpace(req.Name)) < 2 {
		writeErr(w, fail(400, "Diet plan name is required."))
		return
	}
	if err := validateDietTargets(req.TargetCalories, req.TargetProteinG, req.TargetCarbsG, req.TargetFatG); err != nil {
		writeErr(w, err)
		return
	}
	isTemplate := true
	if req.IsTemplate != nil {
		isTemplate = *req.IsTemplate
	}
	var id uuid.UUID
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.diet_plans (tenant_id, name, description, goal, target_calories, target_protein_g, target_carbs_g, target_fat_g, is_template, is_global, status, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,false,'active',$10) RETURNING id`,
			tc.TenantID, strings.TrimSpace(req.Name), nullStr(req.Description), nullStr(req.Goal), req.TargetCalories, req.TargetProteinG, req.TargetCarbsG, req.TargetFatG, isTemplate, u.ID).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "diet_plan.created", "diet_plan", id.String(), map[string]any{"name": req.Name})
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleGetDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var plan map[string]any
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var e error
		plan, e = getDietPlanDetail(r.Context(), tx, planID)
		if e != nil {
			return e
		}
		tid, _ := plan["tenant_id"].(string)
		global, _ := plan["is_global"].(bool)
		if tid != "" && tid != tc.TenantID.String() {
			return fail(404, "Diet plan not found.")
		}
		if tid == "" && !global {
			return fail(404, "Diet plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"plan": plan})
}

func (s *Server) handleUpdateDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req dietPlanReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var curName, curDesc, curGoal, curStatus string
		var cal, pro, carb, fat int
		if err := tx.QueryRow(r.Context(), `SELECT name, COALESCE(description,''), COALESCE(goal,''), target_calories, target_protein_g, target_carbs_g, target_fat_g, status
			FROM fitness.diet_plans WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL FOR UPDATE`, planID, tc.TenantID).Scan(&curName, &curDesc, &curGoal, &cal, &pro, &carb, &fat, &curStatus); err != nil {
			return fail(404, "Diet plan not found.")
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
		if req.TargetCalories > 0 {
			cal = req.TargetCalories
		}
		if req.TargetProteinG > 0 {
			pro = req.TargetProteinG
		}
		if req.TargetCarbsG > 0 {
			carb = req.TargetCarbsG
		}
		if req.TargetFatG > 0 {
			fat = req.TargetFatG
		}
		if err := validateDietTargets(cal, pro, carb, fat); err != nil {
			return err
		}
		if req.Status == "active" || req.Status == "draft" || req.Status == "archived" {
			curStatus = req.Status
		}
		_, err := tx.Exec(r.Context(), `UPDATE fitness.diet_plans SET name=$2, description=$3, goal=$4, target_calories=$5, target_protein_g=$6, target_carbs_g=$7, target_fat_g=$8, status=$9, updated_at=now() WHERE id=$1`,
			planID, curName, nullStr(curDesc), nullStr(curGoal), cal, pro, carb, fat, curStatus)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "diet_plan.updated", "diet_plan", planID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteDietPlan(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE fitness.diet_plans SET deleted_at=now(), status='archived', updated_at=now() WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL`, planID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Diet plan not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "diet_plan.deleted", "diet_plan", planID.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

type mealReq struct {
	DayNumber   int    `json:"day_number"`
	MealType    string `json:"meal_type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Calories    int    `json:"calories"`
	ProteinG    int    `json:"protein_g"`
	CarbsG      int    `json:"carbs_g"`
	FatG        int    `json:"fat_g"`
	Time        string `json:"time"`
}

func (s *Server) handleAddDietMeal(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	planID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req mealReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if len(strings.TrimSpace(req.Title)) < 2 {
		writeErr(w, fail(400, "Meal title is required."))
		return
	}
	if req.DayNumber < 0 || req.DayNumber > 7 {
		writeErr(w, fail(400, "Day must be 0 (every day) or 1-7."))
		return
	}
	mt := valOr(req.MealType, "meal")
	if mt != "breakfast" && mt != "lunch" && mt != "dinner" && mt != "snack" && mt != "meal" {
		writeErr(w, fail(400, "Meal type must be breakfast, lunch, dinner, snack or meal."))
		return
	}
	if req.Calories < 0 || req.Calories > 5000 || req.ProteinG < 0 || req.CarbsG < 0 || req.FatG < 0 || req.ProteinG > 500 || req.CarbsG > 1000 || req.FatG > 400 {
		writeErr(w, fail(400, "Enter valid meal nutrition values."))
		return
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var exists bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.diet_plans WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, planID, tc.TenantID).Scan(&exists)
		if !exists {
			return fail(404, "Diet plan not found.")
		}
		sortOrder := 0
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(sort_order),0)+1 FROM fitness.diet_plan_meals WHERE diet_plan_id=$1 AND day_number=$2 AND meal_type=$3`, planID, req.DayNumber, mt).Scan(&sortOrder)
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.diet_plan_meals (diet_plan_id, day_number, meal_type, title, description, calories, protein_g, carbs_g, fat_g, time, sort_order)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`, planID, req.DayNumber, mt, strings.TrimSpace(req.Title), nullStr(req.Description), req.Calories, req.ProteinG, req.CarbsG, req.FatG, nullStr(req.Time), sortOrder).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleDeleteDietMeal(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	mealID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.diet_plan_meals m USING fitness.diet_plans p WHERE m.id=$1 AND p.id=m.diet_plan_id AND p.tenant_id=$2 AND p.deleted_at IS NULL`, mealID, tc.TenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Meal not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

