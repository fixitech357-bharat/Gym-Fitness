package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"journeyfit/api/internal/db"
)

type memberCtx struct {
	User            *AuthUser
	GymSlug         string
	TenantID        *uuid.UUID
	GymName         string
	GymLogo         string
	GymPrimary      string
	GymSecondary    string
	GymAccent       string
	Client          *clientInfo
	TrainerName     string
	NutritionistName string
}

func (s *Server) memberContext(r *http.Request) (*memberCtx, error) {
	u := userFrom(r.Context())
	mc := &memberCtx{User: u, GymSlug: strings.TrimSpace(r.URL.Query().Get("gym")), GymPrimary: "#6FCF3F", GymSecondary: "#0B1220", GymAccent: "#22C55E"}
	if mc.GymSlug == "" {
		return mc, nil
	}
	var tid uuid.UUID
	err := s.db.Admin.QueryRow(r.Context(), `SELECT t.id, t.name, COALESCE(b.logo_url,''), COALESCE(b.primary_color,'#6FCF3F'), COALESCE(b.secondary_color,'#0B1220'), COALESCE(b.accent_color,'#22C55E')
		FROM platform.tenants t LEFT JOIN platform.branding_settings b ON b.tenant_id=t.id WHERE t.slug=$1 AND t.status='active' AND t.deleted_at IS NULL`, mc.GymSlug).
		Scan(&tid, &mc.GymName, &mc.GymLogo, &mc.GymPrimary, &mc.GymSecondary, &mc.GymAccent)
	if err != nil {
		return nil, fail(404, "This gym is not available.")
	}
	mc.TenantID = &tid
	var c clientInfo
	err = s.db.Admin.QueryRow(r.Context(), `SELECT c.id, c.tenant_id, c.user_id, u.full_name, u.email, c.branch_id, c.trainer_id, c.nutritionist_id, c.health_consent, c.status, COALESCE(c.notes,''), c.created_by
		FROM fitness.clients c JOIN platform.users u ON u.id=c.user_id WHERE c.tenant_id=$1 AND c.user_id=$2 AND c.deleted_at IS NULL`, tid, u.ID).
		Scan(&c.ID, &c.TenantID, &c.UserID, &c.FullName, &c.Email, &c.BranchID, &c.TrainerID, &c.NutritionistID, &c.HealthConsent, &c.Status, &c.Notes, &c.CreatedBy)
	if err != nil {
		return nil, fail(403, "You are not a member of this gym.")
	}
	mc.Client = &c
	if c.TrainerID != nil {
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT u.full_name FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1`, *c.TrainerID).Scan(&mc.TrainerName)
	}
	if c.NutritionistID != nil {
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT u.full_name FROM fitness.trainers t JOIN platform.users u ON u.id=t.user_id WHERE t.id=$1`, *c.NutritionistID).Scan(&mc.NutritionistName)
	}
	return mc, nil
}

func (mc *memberCtx) txAuth() db.TxAuth {
	return db.TxAuth{UserID: mc.User.ID, TenantID: mc.TenantID}
}

func (s *Server) handleMemberDashboard(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	uid := mc.User.ID
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		// Profile + measurements
		profile := map[string]any{}
		var dob *time.Time
		var gender, goal, activity string
		var height *float64
		var consent bool
		var medNotes *string
		_ = tx.QueryRow(r.Context(), `SELECT date_of_birth, COALESCE(gender,''), height_cm::float8, COALESCE(goal,''), COALESCE(activity_level,''), medical_notes, health_consent FROM fitness.profiles WHERE user_id=$1`, uid).
			Scan(&dob, &gender, &height, &goal, &activity, &medNotes, &consent)
		profile = map[string]any{"gender": gender, "goal": goal, "activity_level": activity, "health_consent": consent, "medical_notes": deref(medNotes)}
		if dob != nil {
			profile["date_of_birth"] = dateOnly(*dob)
		}
		profile["height_cm"] = height

		measurements, err := queryMeasurements(r.Context(), tx, `WHERE m.user_id=$1 ORDER BY m.recorded_at DESC LIMIT 2`, uid)
		if err != nil {
			return err
		}
		var latest, previous *MeasurementRow
		if len(measurements) > 0 {
			latest = &measurements[0]
		}
		if len(measurements) > 1 {
			previous = &measurements[1]
		}
		var weightChange *float64
		if latest != nil && previous != nil && latest.WeightKG != nil && previous.WeightKG != nil {
			d := round2(*latest.WeightKG - *previous.WeightKG)
			weightChange = &d
		}
		bmi := 0.0
		if latest != nil && latest.BMI != nil {
			bmi = *latest.BMI
		}
		// Falls back to profile height + latest weight if BMI missing.
		if bmi == 0 && latest != nil && latest.WeightKG != nil && height != nil && *height > 0 {
			bmi = calcBMI(*latest.WeightKG, *height)
		}

		// Active plan (gym assigned or self-created D2C)
		var plan map[string]any
		var dietPlan map[string]any
		var planID, dietID uuid.UUID
		if mc.Client != nil {
			_ = tx.QueryRow(r.Context(), `SELECT wp.id FROM fitness.client_workout_plans cwp JOIN fitness.workout_plans wp ON wp.id=cwp.plan_id
				WHERE cwp.client_id=$1 AND cwp.status='active' AND wp.deleted_at IS NULL ORDER BY cwp.assigned_at DESC LIMIT 1`, mc.Client.ID).Scan(&planID)
			_ = tx.QueryRow(r.Context(), `SELECT dp.id FROM fitness.client_diet_plans cdp JOIN fitness.diet_plans dp ON dp.id=cdp.plan_id
				WHERE cdp.client_id=$1 AND cdp.status='active' AND dp.deleted_at IS NULL ORDER BY cdp.assigned_at DESC LIMIT 1`, mc.Client.ID).Scan(&dietID)
		} else {
			_ = tx.QueryRow(r.Context(), `SELECT id FROM fitness.workout_plans WHERE owner_user_id=$1 AND tenant_id IS NULL AND deleted_at IS NULL AND status='active' ORDER BY created_at DESC LIMIT 1`, uid).Scan(&planID)
			_ = tx.QueryRow(r.Context(), `SELECT id FROM fitness.diet_plans WHERE owner_user_id=$1 AND tenant_id IS NULL AND deleted_at IS NULL AND status='active' ORDER BY created_at DESC LIMIT 1`, uid).Scan(&dietID)
		}
		if planID != uuid.Nil {
			if p, e := getWorkoutPlanDetail(r.Context(), tx, planID); e == nil {
				plan = p
			}
		}
		if dietID != uuid.Nil {
			if p, e := getDietPlanDetail(r.Context(), tx, dietID); e == nil {
				dietPlan = p
			}
		}

		// Today's nutrition totals and water
		var cal, protein, carbs, fat float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(calories),0)::float8, COALESCE(SUM(protein_g),0)::float8, COALESCE(SUM(carbs_g),0)::float8, COALESCE(SUM(fat_g),0)::float8
			FROM fitness.nutrition_logs WHERE user_id=$1 AND log_date=CURRENT_DATE`, uid).Scan(&cal, &protein, &carbs, &fat)
		var water int
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(amount_ml),0) FROM fitness.hydration_logs WHERE user_id=$1 AND log_date=CURRENT_DATE`, uid).Scan(&water)
		var steps, activeMins, actCal int
		_ = tx.QueryRow(r.Context(), `SELECT steps, active_minutes, calories_burned FROM fitness.activity_logs WHERE user_id=$1 AND log_date=CURRENT_DATE`, uid).Scan(&steps, &activeMins, &actCal)

		// Weekly workout stats and logs
		var workoutsWeek, minutesWeek, caloriesWeek int
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COALESCE(SUM(duration_mins),0), COALESCE(SUM(calories_burned),0) FROM fitness.workout_logs
			WHERE user_id=$1 AND completed_at >= date_trunc('week', now())`, uid).Scan(&workoutsWeek, &minutesWeek, &caloriesWeek)
		recentLogs, err := queryWorkoutLogs(r.Context(), tx, `WHERE wl.user_id=$1 ORDER BY wl.completed_at DESC LIMIT 5`, uid)
		if err != nil {
			return err
		}
		// Streak
		streak := 0
		dateSet := map[string]bool{}
		rows, err := tx.Query(r.Context(), `SELECT DISTINCT completed_at::date FROM fitness.workout_logs WHERE user_id=$1 AND completed_at >= CURRENT_DATE - 120`, uid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d time.Time
			if err := rows.Scan(&d); err != nil {
				rows.Close()
				return err
			}
			dateSet[dateOnly(d)] = true
		}
		rows.Close()
		start := time.Now()
		if !dateSet[dateOnly(start)] {
			start = start.AddDate(0, 0, -1)
		}
		for dateSet[dateOnly(start)] {
			streak++
			start = start.AddDate(0, 0, -1)
		}

		// 7 day activity chart
		actByDate := map[string][3]int{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(log_date,'YYYY-MM-DD'), steps, active_minutes, calories_burned FROM fitness.activity_logs WHERE user_id=$1 AND log_date >= CURRENT_DATE - 6`, uid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d string
			var s, a, c int
			if err := rows.Scan(&d, &s, &a, &c); err != nil {
				rows.Close()
				return err
			}
			actByDate[d] = [3]int{s, a, c}
		}
		rows.Close()
		workoutByDate := map[string][3]int{}
		rows, err = tx.Query(r.Context(), `SELECT to_char(completed_at::date,'YYYY-MM-DD'), COUNT(*), COALESCE(SUM(calories_burned),0), COALESCE(SUM(duration_mins),0)
			FROM fitness.workout_logs WHERE user_id=$1 AND completed_at >= CURRENT_DATE - 6 GROUP BY 1`, uid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d string
			var c, cal, mins int
			if err := rows.Scan(&d, &c, &cal, &mins); err != nil {
				rows.Close()
				return err
			}
			workoutByDate[d] = [3]int{c, cal, mins}
		}
		rows.Close()
		weekly := []map[string]any{}
		today := time.Now()
		for i := 6; i >= 0; i-- {
			d := today.AddDate(0, 0, -i)
			key := dateOnly(d)
			act := actByDate[key]
			wk := workoutByDate[key]
			weekly = append(weekly, map[string]any{"date": key, "label": d.Format("Mon"), "steps": act[0], "active_minutes": act[1] + wk[2], "calories_burned": act[2] + wk[1], "workouts": wk[0]})
		}

		// Goals
		goals := []map[string]any{}
		rows, err = tx.Query(r.Context(), `SELECT id, title, goal_type, target_value::float8, current_value::float8, COALESCE(unit,''), COALESCE(to_char(target_date,'YYYY-MM-DD'),''), status
			FROM fitness.goals WHERE user_id=$1 AND status='active' ORDER BY created_at LIMIT 20`, uid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, title, gtype, unit, td, status string
			var target, current *float64
			if err := rows.Scan(&id, &title, &gtype, &target, &current, &unit, &td, &status); err != nil {
				rows.Close()
				return err
			}
			goals = append(goals, map[string]any{"id": id, "title": title, "goal_type": gtype, "target_value": target, "current_value": current, "unit": unit, "target_date": td, "status": status, "progress": goalProgress(current, target)})
		}
		rows.Close()

		// Membership + premium
		var membership map[string]any
		if mc.Client != nil {
			var mid, planName, mstatus, start, end string
			var price, total, paid float64
			var freezeStart, freezeEnd *string
			err := tx.QueryRow(r.Context(), `SELECT cm.id, mp.name, cm.status, to_char(cm.start_date,'YYYY-MM-DD'), to_char(cm.end_date,'YYYY-MM-DD'), cm.price::float8, cm.total::float8, cm.amount_paid::float8,
				to_char(cm.freeze_start,'YYYY-MM-DD'), to_char(cm.freeze_end,'YYYY-MM-DD')
				FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
				WHERE cm.client_id=$1 ORDER BY CASE cm.status WHEN 'active' THEN 0 WHEN 'frozen' THEN 1 WHEN 'pending' THEN 2 ELSE 3 END, cm.end_date DESC LIMIT 1`, mc.Client.ID).
				Scan(&mid, &planName, &mstatus, &start, &end, &price, &total, &paid, &freezeStart, &freezeEnd)
			if err == nil {
				membership = map[string]any{"id": mid, "plan_name": planName, "status": mstatus, "start_date": start, "end_date": end, "price": price, "total": total, "amount_paid": paid, "freeze_start": deref(freezeStart), "freeze_end": deref(freezeEnd)}
			}
		}
		premium := false
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, uid).Scan(&premium)

		// Targets from diet plan or defaults
		targetCal, targetPro, targetCarb, targetFat := 2000, 100, 220, 60
		if dietPlan != nil {
			targetCal = int(toFloat(dietPlan["target_calories"]))
			targetPro = int(toFloat(dietPlan["target_protein_g"]))
			targetCarb = int(toFloat(dietPlan["target_carbs_g"]))
			targetFat = int(toFloat(dietPlan["target_fat_g"]))
		}
		// Today's suggested workout day.
		var todayDay map[string]any
		if plan != nil {
			if days, ok := plan["days"].([]map[string]any); ok && len(days) > 0 {
				idx := workoutsWeek % len(days)
				todayDay = days[idx]
			}
		}
		gymInfo := map[string]any(nil)
		if mc.Client != nil {
			gymInfo = map[string]any{"slug": mc.GymSlug, "name": mc.GymName, "logo_url": mc.GymLogo, "primary_color": mc.GymPrimary, "secondary_color": mc.GymSecondary,
				"accent_color": mc.GymAccent, "trainer_name": mc.TrainerName, "nutritionist_name": mc.NutritionistName, "client_status": mc.Client.Status}
		}
		resp = map[string]any{
			"user":       map[string]any{"full_name": mc.User.FullName, "first_name": firstName(mc.User.FullName), "email": mc.User.Email},
			"profile":    profile,
			"gym":        gymInfo,
			"membership": membership,
			"premium":    premium,
			"summary": map[string]any{"weight_kg": measurementVal(latest, func(m *MeasurementRow) *float64 { return m.WeightKG }), "previous_weight_kg": measurementVal(previous, func(m *MeasurementRow) *float64 { return m.WeightKG }),
				"weight_change": weightChange, "bmi": bmi, "bmi_category": bmiCategory(bmi), "height_cm": height, "body_fat_pct": measurementVal(latest, func(m *MeasurementRow) *float64 { return m.BodyFatPct }),
				"muscle_mass_kg": measurementVal(latest, func(m *MeasurementRow) *float64 { return m.MuscleMassKG }), "streak": streak, "workouts_this_week": workoutsWeek, "minutes_this_week": minutesWeek,
				"calories_burned_week": weeklyTotal(weekly, "calories_burned"), "steps_today": steps, "active_minutes_today": activeMins, "latest_measurement": latest},
			"plan": plan, "diet_plan": dietPlan, "today_day": todayDay,
			"nutrition_today": map[string]any{"calories": round2(cal), "protein_g": round2(protein), "carbs_g": round2(carbs), "fat_g": round2(fat), "water_ml": water,
				"target_calories": targetCal, "target_protein_g": targetPro, "target_carbs_g": targetCarb, "target_fat_g": targetFat, "water_target_ml": 2500},
			"activity_today": map[string]any{"steps": steps, "active_minutes": activeMins, "calories_burned": actCal},
			"weekly_activity": weekly, "goals": goals, "recent_logs": recentLogs,
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func firstName(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return name
	}
	return parts[0]
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func measurementVal(m *MeasurementRow, f func(*MeasurementRow) *float64) *float64 {
	if m == nil {
		return nil
	}
	return f(m)
}

func goalProgress(current, target *float64) float64 {
	if current == nil || target == nil || *target <= 0 {
		return 0
	}
	p := *current / *target * 100
	if p > 100 {
		p = 100
	}
	if p < 0 {
		p = 0
	}
	return round2(p)
}

func weeklyTotal(weekly []map[string]any, key string) int {
	total := 0
	for _, w := range weekly {
		total += int(toFloat(w[key]))
	}
	return total
}

// ---------- profile ----------

type profileUpdateReq struct {
	FullName      *string `json:"full_name"`
	Phone         *string `json:"phone"`
	DateOfBirth   *string `json:"date_of_birth"`
	Gender        *string `json:"gender"`
	HeightCM      *float64 `json:"height_cm"`
	Goal          *string `json:"goal"`
	ActivityLevel *string `json:"activity_level"`
	MedicalNotes  *string `json:"medical_notes"`
	HealthConsent *bool   `json:"health_consent"`
	Preferences   *struct {
		EmailNotifications *bool `json:"email_notifications"`
		SMSNotifications   *bool `json:"sms_notifications"`
		PushNotifications  *bool `json:"push_notifications"`
		WorkoutReminders   *bool `json:"workout_reminders"`
	} `json:"preferences"`
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	uid := mc.User.ID
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var fullName, email, phone string
		var avatar *string
		if err := tx.QueryRow(r.Context(), `SELECT full_name, email, COALESCE(phone,''), avatar_url FROM platform.users WHERE id=$1`, uid).Scan(&fullName, &email, &phone, &avatar); err != nil {
			return err
		}
		var dob *time.Time
		var gender, pgoal, activity, medNotes *string
		var height *float64
		var consent bool
		var consentAt *time.Time
		_ = tx.QueryRow(r.Context(), `SELECT date_of_birth, gender, height_cm::float8, goal, activity_level, medical_notes, health_consent, health_consent_at FROM fitness.profiles WHERE user_id=$1`, uid).
			Scan(&dob, &gender, &height, &pgoal, &activity, &medNotes, &consent, &consentAt)
		profile := map[string]any{"date_of_birth": nil, "gender": deref(gender), "height_cm": height, "goal": deref(pgoal), "activity_level": deref(activity), "medical_notes": deref(medNotes), "health_consent": consent, "health_consent_at": consentAt}
		if dob != nil {
			profile["date_of_birth"] = dateOnly(*dob)
		}
		prefs := map[string]any{"email_notifications": true, "sms_notifications": false, "push_notifications": true, "workout_reminders": true}
		var e1, s1, p1, w1 bool
		if err := tx.QueryRow(r.Context(), `SELECT email_notifications, sms_notifications, push_notifications, workout_reminders FROM fitness.user_preferences WHERE user_id=$1`, uid).Scan(&e1, &s1, &p1, &w1); err == nil {
			prefs = map[string]any{"email_notifications": e1, "sms_notifications": s1, "push_notifications": p1, "workout_reminders": w1}
		}
		var premium bool
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(fitness.active_individual_premium($1),false)`, uid).Scan(&premium)
		resp = map[string]any{"user": map[string]any{"id": uid, "full_name": fullName, "email": email, "phone": phone, "avatar_url": deref(avatar)},
			"profile": profile, "preferences": prefs, "premium": premium, "platform_admin": s.userIsPlatformAdmin(r.Context(), uid)}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	uid := mc.User.ID
	var req profileUpdateReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.HeightCM != nil && *req.HeightCM != 0 && (*req.HeightCM < 80 || *req.HeightCM > 250) {
		writeErr(w, fail(400, "Height must be between 80 and 250 cm."))
		return
	}
	var dob *time.Time
	if req.DateOfBirth != nil {
		if strings.TrimSpace(*req.DateOfBirth) == "" {
			dob = nil
		} else {
			t, perr := time.Parse("2006-01-02", strings.TrimSpace(*req.DateOfBirth))
			if perr != nil {
				writeErr(w, fail(400, "Invalid date of birth. Use YYYY-MM-DD."))
				return
			}
			dob = &t
		}
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var curName, curPhone string
		if err := tx.QueryRow(r.Context(), `SELECT full_name, COALESCE(phone,'') FROM platform.users WHERE id=$1 FOR UPDATE`, uid).Scan(&curName, &curPhone); err != nil {
			return err
		}
		if req.FullName != nil {
			n := strings.TrimSpace(*req.FullName)
			if len(n) < 2 {
				return fail(400, "Full name is too short.")
			}
			curName = n
		}
		if req.Phone != nil {
			curPhone = strings.TrimSpace(*req.Phone)
		}
		if _, err := tx.Exec(r.Context(), `UPDATE platform.users SET full_name=$2, phone=$3, updated_at=now() WHERE id=$1`, uid, curName, nullStr(curPhone)); err != nil {
			return err
		}
		// Load or create profile.
		var curDob *time.Time
		var curGender, curGoal, curActivity, curMedNotes *string
		var curHeight *float64
		var curConsent bool
		var curConsentAt *time.Time
		err := tx.QueryRow(r.Context(), `SELECT date_of_birth, gender, height_cm::float8, goal, activity_level, medical_notes, health_consent, health_consent_at FROM fitness.profiles WHERE user_id=$1 FOR UPDATE`, uid).
			Scan(&curDob, &curGender, &curHeight, &curGoal, &curActivity, &curMedNotes, &curConsent, &curConsentAt)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		healthTouched := false
		if req.DateOfBirth != nil {
			healthTouched = true
			curDob = dob
		}
		if req.Gender != nil {
			curGender = req.Gender
		}
		if req.HeightCM != nil {
			healthTouched = true
			curHeight = req.HeightCM
		}
		if req.MedicalNotes != nil {
			healthTouched = true
			curMedNotes = req.MedicalNotes
		}
		if req.Goal != nil {
			curGoal = req.Goal
		}
		if req.ActivityLevel != nil {
			curActivity = req.ActivityLevel
		}
		if req.HealthConsent != nil {
			if *req.HealthConsent && !curConsent {
				now := time.Now()
				curConsent = true
				curConsentAt = &now
			} else if !*req.HealthConsent {
				curConsent = false
				curConsentAt = nil
				curMedNotes = nil
			}
		}
		if healthTouched && !curConsent {
			return fail(403, "Please give health data consent before saving height, date of birth or medical notes.")
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, phone, goal, activity_level, medical_notes, health_consent, health_consent_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (user_id) DO UPDATE SET date_of_birth=EXCLUDED.date_of_birth, gender=EXCLUDED.gender, height_cm=EXCLUDED.height_cm, phone=EXCLUDED.phone,
				goal=EXCLUDED.goal, activity_level=EXCLUDED.activity_level, medical_notes=EXCLUDED.medical_notes, health_consent=EXCLUDED.health_consent, health_consent_at=EXCLUDED.health_consent_at, updated_at=now()`,
			uid, curDob, curGender, curHeight, nullStr(curPhone), curGoal, curActivity, curMedNotes, curConsent, curConsentAt)
		if err != nil {
			return err
		}
		if req.Preferences != nil {
			p := req.Preferences
			_, _ = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, uid)
			_, err = tx.Exec(r.Context(), `UPDATE fitness.user_preferences SET
				email_notifications=COALESCE($2,email_notifications), sms_notifications=COALESCE($3,sms_notifications),
				push_notifications=COALESCE($4,push_notifications), workout_reminders=COALESCE($5,workout_reminders), updated_at=now() WHERE user_id=$1`,
				uid, p.EmailNotifications, p.SMSNotifications, p.PushNotifications, p.WorkoutReminders)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, mc.TenantID, "profile.updated", "user", uid.String(), nil)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- measurements ----------

func (s *Server) handleListMeasurements(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var list []MeasurementRow
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var e error
		list, e = queryMeasurements(r.Context(), tx, `WHERE m.user_id=$1 ORDER BY m.recorded_at ASC LIMIT 200`, mc.User.ID)
		return e
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	if list == nil {
		list = []MeasurementRow{}
	}
	writeJSON(w, 200, map[string]any{"measurements": list})
}

func (s *Server) handleAddMeasurement(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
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
	var outID string
	var recordedAt time.Time
	var bmi *float64
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var consent bool
		_ = tx.QueryRow(r.Context(), `SELECT health_consent FROM fitness.profiles WHERE user_id=$1`, mc.User.ID).Scan(&consent)
		if !consent {
			return fail(403, "Please give health data consent in your profile before adding measurements.")
		}
		var height *float64
		_ = tx.QueryRow(r.Context(), `SELECT height_cm::float8 FROM fitness.profiles WHERE user_id=$1`, mc.User.ID).Scan(&height)
		var latestHeight *float64
		_ = tx.QueryRow(r.Context(), `SELECT height_cm::float8 FROM fitness.measurements WHERE user_id=$1 AND height_cm IS NOT NULL ORDER BY recorded_at DESC LIMIT 1`, mc.User.ID).Scan(&latestHeight)
		if latestHeight != nil {
			height = latestHeight
		}
		if req.HeightCM != nil {
			height = req.HeightCM
		}
		if req.WeightKG != nil && height != nil && *height > 0 {
			b := calcBMI(*req.WeightKG, *height)
			bmi = &b
		}
		recordedAt = time.Now()
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		err := tx.QueryRow(r.Context(), `INSERT INTO fitness.measurements (tenant_id, user_id, client_id, weight_kg, height_cm, body_fat_pct, muscle_mass_kg, waist_cm, chest_cm, hip_cm, arm_cm, thigh_cm, bmi, notes, recorded_by, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$2,$15) RETURNING id`,
			mc.TenantID, mc.User.ID, clientID, req.WeightKG, height, req.BodyFatPct, req.MuscleMassKG, req.WaistCM, req.ChestCM, req.HipCM, req.ArmCM, req.ThighCM, bmi, nullStr(req.Notes), recordedAt).Scan(&outID)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	if mc.Client != nil && mc.Client.TrainerID != nil {
		if tuid, e := s.trainerUserID(r.Context(), *mc.Client.TrainerID); e == nil {
			_ = s.notify(r.Context(), NotifyInput{UserID: tuid, TenantID: mc.TenantID, Type: "progress_update", Title: "Client added measurements", Body: mc.Client.FullName + " recorded new body measurements. Review their progress.", Link: "/gym/" + mc.GymSlug + "/trainer/clients/" + mc.Client.ID.String()})
		}
	}
	writeJSON(w, 201, map[string]any{"id": outID, "bmi": bmi, "recorded_at": recordedAt})
}

// ---------- goals ----------

type goalReq struct {
	Title        string   `json:"title"`
	GoalType     string   `json:"goal_type"`
	TargetValue  *float64 `json:"target_value"`
	CurrentValue *float64 `json:"current_value"`
	Unit         string   `json:"unit"`
	TargetDate   string   `json:"target_date"`
	Status       string   `json:"status"`
}

func (s *Server) handleListGoals(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	list := []map[string]any{}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, title, goal_type, target_value::float8, current_value::float8, COALESCE(unit,''), COALESCE(to_char(target_date,'YYYY-MM-DD'),''), status, created_at
			FROM fitness.goals WHERE user_id=$1 ORDER BY status='active' DESC, created_at DESC`, mc.User.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, title, gtype, unit, td, status string
			var target, current *float64
			var created time.Time
			if err := rows.Scan(&id, &title, &gtype, &target, &current, &unit, &td, &status, &created); err != nil {
				return err
			}
			list = append(list, map[string]any{"id": id, "title": title, "goal_type": gtype, "target_value": target, "current_value": current, "unit": unit, "target_date": td, "status": status, "created_at": created, "progress": goalProgress(current, target)})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"goals": list})
}

func (s *Server) handleCreateGoal(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var req goalReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	title := strings.TrimSpace(req.Title)
	if len(title) < 2 || len(title) > 120 {
		writeErr(w, fail(400, "Enter a goal title under 120 characters."))
		return
	}
	if req.TargetValue != nil && (*req.TargetValue <= 0 || *req.TargetValue > 1000000) {
		writeErr(w, fail(400, "Target value must be greater than zero."))
		return
	}
	cur := 0.0
	if req.CurrentValue != nil {
		cur = *req.CurrentValue
	}
	if cur < 0 {
		writeErr(w, fail(400, "Current value cannot be negative."))
		return
	}
	var td *time.Time
	if strings.TrimSpace(req.TargetDate) != "" {
		t, perr := time.Parse("2006-01-02", req.TargetDate)
		if perr != nil {
			writeErr(w, fail(400, "Invalid target date."))
			return
		}
		td = &t
	}
	var id uuid.UUID
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var clientID *uuid.UUID
		if mc.Client != nil {
			clientID = &mc.Client.ID
		}
		return tx.QueryRow(r.Context(), `INSERT INTO fitness.goals (tenant_id, user_id, client_id, title, goal_type, target_value, current_value, unit, target_date, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$2) RETURNING id`, mc.TenantID, mc.User.ID, clientID, title, valOr(req.GoalType, "custom"), req.TargetValue, cur, nullStr(req.Unit), td).Scan(&id)
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id.String()})
}

func (s *Server) handleUpdateGoal(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	goalID, err := parseUUID(chiURLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req goalReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		var curTitle, curType, curUnit, curStatus string
		var curTarget, curCurrent *float64
		var curDate *time.Time
		err := tx.QueryRow(r.Context(), `SELECT title, goal_type, target_value::float8, current_value::float8, COALESCE(unit,''), target_date, status FROM fitness.goals WHERE id=$1 AND user_id=$2 FOR UPDATE`, goalID, mc.User.ID).
			Scan(&curTitle, &curType, &curTarget, &curCurrent, &curUnit, &curDate, &curStatus)
		if err != nil {
			return fail(404, "Goal not found.")
		}
		if n := strings.TrimSpace(req.Title); n != "" {
			curTitle = n
		}
		if req.GoalType != "" {
			curType = req.GoalType
		}
		if req.TargetValue != nil {
			if *req.TargetValue <= 0 {
				return fail(400, "Target value must be greater than zero.")
			}
			curTarget = req.TargetValue
		}
		if req.CurrentValue != nil {
			if *req.CurrentValue < 0 {
				return fail(400, "Current value cannot be negative.")
			}
			curCurrent = req.CurrentValue
		}
		if req.Unit != "" {
			curUnit = req.Unit
		}
		if req.Status == "active" || req.Status == "completed" || req.Status == "archived" {
			curStatus = req.Status
		} else if curTarget != nil && curCurrent != nil && *curCurrent >= *curTarget && curStatus == "active" {
			curStatus = "completed"
		}
		if req.TargetDate != "" {
			t, perr := time.Parse("2006-01-02", req.TargetDate)
			if perr != nil {
				return fail(400, "Invalid target date.")
			}
			curDate = &t
		}
		_, err = tx.Exec(r.Context(), `UPDATE fitness.goals SET title=$2, goal_type=$3, target_value=$4, current_value=$5, unit=$6, target_date=$7, status=$8, updated_at=now() WHERE id=$1`,
			goalID, curTitle, curType, curTarget, curCurrent, nullStr(curUnit), curDate, curStatus)
		return err
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDeleteGoal(w http.ResponseWriter, r *http.Request) {
	mc, err := s.memberContext(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	goalID, err := parseUUID(chiURLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	err = s.db.WithAppTx(r.Context(), mc.txAuth(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM fitness.goals WHERE id=$1 AND user_id=$2`, goalID, mc.User.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fail(404, "Goal not found.")
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}
