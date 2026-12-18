package httpapi

import (
	"context"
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

const memberSelectBase = `SELECT c.id, c.user_id, u.full_name, u.email, COALESCE(u.phone,''), COALESCE(p.gender,''),
	COALESCE(c.goal,''), COALESCE(c.activity_level,''), c.status, c.joining_date, c.health_consent,
	c.branch_id::text, COALESCE(br.name,''), c.trainer_id::text, COALESCE(tu.full_name,''), c.nutritionist_id::text, COALESCE(nu.full_name,''),
	COALESCE(m.id::text,''), COALESCE(m.plan_name,''), COALESCE(m.status,'none'), COALESCE(to_char(m.end_date,'YYYY-MM-DD'),''),
	COALESCE((SELECT ROUND(AVG(CASE WHEN g.target_value > 0 THEN LEAST(g.current_value / g.target_value, 1) * 100 ELSE 0 END))::float8
		FROM fitness.goals g WHERE g.client_id=c.id AND g.status='active'), 0),
	COALESCE((SELECT weight_kg::float8 FROM fitness.measurements ms WHERE ms.client_id=c.id AND weight_kg IS NOT NULL ORDER BY recorded_at DESC LIMIT 1), 0),
	(SELECT MAX(check_in_at) FROM fitness.attendance a WHERE a.client_id=c.id),
	(SELECT COUNT(*) FROM fitness.workout_logs wl WHERE wl.client_id=c.id AND wl.completed_at > now() - interval '30 days')`

const memberFromBase = ` FROM fitness.clients c
	JOIN platform.users u ON u.id=c.user_id
	LEFT JOIN fitness.profiles p ON p.user_id=c.user_id
	LEFT JOIN fitness.branches br ON br.id=c.branch_id AND br.tenant_id=c.tenant_id
	LEFT JOIN fitness.trainers tr ON tr.id=c.trainer_id
	LEFT JOIN platform.users tu ON tu.id=tr.user_id
	LEFT JOIN fitness.trainers nt ON nt.id=c.nutritionist_id
	LEFT JOIN platform.users nu ON nu.id=nt.user_id
	LEFT JOIN LATERAL (
		SELECT cm.id, cm.status, cm.end_date, mp.name AS plan_name
		FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
		WHERE cm.client_id=c.id AND cm.status IN ('active','frozen','pending')
		ORDER BY CASE cm.status WHEN 'active' THEN 0 WHEN 'frozen' THEN 1 WHEN 'pending' THEN 2 ELSE 3 END, cm.end_date DESC
		LIMIT 1
	) m ON true`

func scanMemberRow(row interface{ Scan(...any) error }) (map[string]any, string, error) {
	var id, uid, name, email, phone, gender, goal, activity, status, branchID, branchName, trainerID, trainerName, nutritionistID, nutritionistName string
	var memberID, planName, membershipStatus, expiry string
	var joining time.Time
	var consent bool
	var progress, weight float64
	var lastCheckin *time.Time
	var workouts int
	err := row.Scan(&id, &uid, &name, &email, &phone, &gender, &goal, &activity, &status, &joining, &consent,
		&branchID, &branchName, &trainerID, &trainerName, &nutritionistID, &nutritionistName,
		&memberID, &planName, &membershipStatus, &expiry, &progress, &weight, &lastCheckin, &workouts)
	if err != nil {
		return nil, "", err
	}
	out := map[string]any{
		"id": id, "user_id": uid, "full_name": name, "email": email, "phone": phone, "gender": gender, "goal": goal, "activity_level": activity,
		"status": status, "joining_date": dateOnly(joining), "health_consent": consent, "branch_id": branchID, "branch_name": branchName,
		"trainer_id": trainerID, "trainer_name": trainerName, "nutritionist_id": nutritionistID, "nutritionist_name": nutritionistName,
		"membership_id": memberID, "plan_name": planName, "membership_status": membershipStatus, "expiry_date": expiry,
		"progress": progress, "latest_weight": weight, "last_checkin": lastCheckin, "workouts_30d": workouts,
	}
	return out, membershipIDForInternal(planName), nil
}

func membershipIDForInternal(string) string { return "" }

func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var members []map[string]any
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		sc, err := s.buildStaffScope(r.Context(), tx, tc)
		if err != nil {
			return err
		}
		where := ` WHERE c.tenant_id=$1 AND c.deleted_at IS NULL`
		args := []any{tc.TenantID}
		add := func(cond string, v any) {
			args = append(args, v)
			where += fmt.Sprintf(cond, len(args))
		}
		if q := strings.TrimSpace(r.URL.Query().Get("search")); q != "" {
			add(` AND (u.full_name ILIKE $%d OR u.email ILIKE $%d OR COALESCE(u.phone,'') ILIKE $%d)`, "%"+q+"%")
		}
		if st := r.URL.Query().Get("status"); st != "" {
			add(` AND c.status = $%d`, st)
		}
		if br := r.URL.Query().Get("branch_id"); br != "" {
			if id, perr := uuid.Parse(br); perr == nil {
				add(` AND c.branch_id = $%d`, id)
			}
		}
		if tr := r.URL.Query().Get("trainer_id"); tr != "" {
			if id, perr := uuid.Parse(tr); perr == nil {
				add(` AND (c.trainer_id = $%d OR c.nutritionist_id = $%d)`, id)
			}
		}
		if ms := r.URL.Query().Get("membership_status"); ms != "" {
			add(` AND COALESCE(m.status,'none') = $%d`, ms)
		}
		if sc.ViewBranch {
			add(` AND c.branch_id = $%d`, *sc.BranchID)
		} else if sc.ViewAssigned {
			col := "c.trainer_id"
			if sc.Kind == "nutritionist" {
				col = "c.nutritionist_id"
			}
			add(` AND `+col+` = $%d`, *sc.TrainerID)
		}
		rows, err := tx.Query(r.Context(), memberSelectBase+`, COALESCE(m.id::text,'')`+memberFromBase+where+` ORDER BY c.created_at DESC LIMIT 300`, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, uid, name, email, phone, gender, goal, activity, status, branchID, branchName, trainerID, trainerName, nutritionistID, nutritionistName string
			var memberID, planName, membershipStatus, expiry string
			var joining time.Time
			var consent bool
			var progress, weight float64
			var lastCheckin *time.Time
			var workouts int
			var mid string
			if err := rows.Scan(&id, &uid, &name, &email, &phone, &gender, &goal, &activity, &status, &joining, &consent,
				&branchID, &branchName, &trainerID, &trainerName, &nutritionistID, &nutritionistName,
				&memberID, &planName, &membershipStatus, &expiry, &progress, &weight, &lastCheckin, &workouts, &mid); err != nil {
				return err
			}
			members = append(members, map[string]any{
				"id": id, "user_id": uid, "full_name": name, "email": email, "phone": phone, "gender": gender, "goal": goal, "activity_level": activity,
				"status": status, "joining_date": dateOnly(joining), "health_consent": consent, "branch_id": branchID, "branch_name": branchName,
				"trainer_id": trainerID, "trainer_name": trainerName, "nutritionist_id": nutritionistID, "nutritionist_name": nutritionistName,
				"membership_id": memberID, "plan_name": planName, "membership_status": membershipStatus, "expiry_date": expiry,
				"progress": round2(progress), "latest_weight": weight, "last_checkin": lastCheckin, "workouts_30d": workouts,
			})
		}
		return rows.Err()
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	if members == nil {
		members = []map[string]any{}
	}
	writeJSON(w, 200, map[string]any{"members": members, "total": len(members)})
}

func (s *Server) handleGetMember(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	clientID, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var resp map[string]any
	err = s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		if _, err := s.requireClientAccess(r.Context(), tx, tc, clientID, false); err != nil {
			return err
		}
		row := tx.QueryRow(r.Context(), memberSelectBase+`, COALESCE(m.id::text,'')`+memberFromBase+` WHERE c.id=$1 AND c.tenant_id=$2 AND c.deleted_at IS NULL`, clientID, tc.TenantID)
		var id, uid, name, email, phone, gender, goal, activity, status, branchID, branchName, trainerID, trainerName, nutritionistID, nutritionistName string
		var memberID, planName, membershipStatus, expiry, mid string
		var joining time.Time
		var consent bool
		var progress, weight float64
		var lastCheckin *time.Time
		var workouts int
		if err := row.Scan(&id, &uid, &name, &email, &phone, &gender, &goal, &activity, &status, &joining, &consent,
			&branchID, &branchName, &trainerID, &trainerName, &nutritionistID, &nutritionistName,
			&memberID, &planName, &membershipStatus, &expiry, &progress, &weight, &lastCheckin, &workouts, &mid); err != nil {
			return fail(404, "Member not found.")
		}
		member := map[string]any{
			"id": id, "user_id": uid, "full_name": name, "email": email, "phone": phone, "gender": gender, "goal": goal, "activity_level": activity,
			"status": status, "joining_date": dateOnly(joining), "health_consent": consent, "branch_id": branchID, "branch_name": branchName,
			"trainer_id": trainerID, "trainer_name": trainerName, "nutritionist_id": nutritionistID, "nutritionist_name": nutritionistName,
			"membership_id": memberID, "plan_name": planName, "membership_status": membershipStatus, "expiry_date": expiry,
			"progress": round2(progress), "latest_weight": weight, "last_checkin": lastCheckin, "workouts_30d": workouts,
		}
		// Extra member/profile fields
		var dob *time.Time
		var height *float64
		var med, injuries, emName, emPhone, address, city, notes, consentAt *string
		_ = tx.QueryRow(r.Context(), `SELECT p.date_of_birth, p.height_cm::float8, c.medical_conditions, c.injuries, c.emergency_contact_name,
			c.emergency_contact_phone, c.address, c.city, c.notes, c.health_consent_at
			FROM fitness.clients c LEFT JOIN fitness.profiles p ON p.user_id=c.user_id WHERE c.id=$1`, clientID).Scan(&dob, &height, &med, &injuries, &emName, &emPhone, &address, &city, &notes, &consentAt)
		member["date_of_birth"] = nil
		if dob != nil {
			member["date_of_birth"] = dateOnly(*dob)
		}
		member["height_cm"] = height
		member["medical_conditions"] = deref(med)
		member["injuries"] = deref(injuries)
		member["emergency_contact_name"] = deref(emName)
		member["emergency_contact_phone"] = deref(emPhone)
		member["address"] = deref(address)
		member["city"] = deref(city)
		member["notes"] = deref(notes)
		member["health_consent_at"] = consentAt
		member["health_consent"] = consent

		// Memberships
		memberships := []map[string]any{}
		rows, err := tx.Query(r.Context(), `SELECT cm.id, cm.plan_id, mp.name, to_char(cm.start_date,'YYYY-MM-DD'), to_char(cm.end_date,'YYYY-MM-DD'), cm.status,
			cm.price::float8, cm.discount::float8, cm.total::float8, cm.amount_paid::float8, to_char(cm.freeze_start,'YYYY-MM-DD'), to_char(cm.freeze_end,'YYYY-MM-DD'), cm.auto_renew, cm.created_at
			FROM fitness.client_memberships cm JOIN fitness.membership_plans mp ON mp.id=cm.plan_id
			WHERE cm.client_id=$1 ORDER BY cm.created_at DESC`, clientID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var mid, planID, pname, start, end, st string
			var price, disc, total, paid float64
			var fs, fe *string
			var auto bool
			var created time.Time
			if err := rows.Scan(&mid, &planID, &pname, &start, &end, &st, &price, &disc, &total, &paid, &fs, &fe, &auto, &created); err != nil {
				rows.Close()
				return err
			}
			memberships = append(memberships, map[string]any{"id": mid, "plan_id": planID, "plan_name": pname, "start_date": start, "end_date": end, "status": st,
				"price": price, "discount": disc, "total": total, "amount_paid": paid, "freeze_start": deref(fs), "freeze_end": deref(fe), "auto_renew": auto, "created_at": created})
		}
		rows.Close()

		// Invoices for this member
		invoiceRows, err := tx.Query(r.Context(), invoiceSelect+` WHERE i.tenant_id=$1 AND i.user_id=$2 ORDER BY i.issued_at DESC LIMIT 50`, tc.TenantID, uid)
		if err != nil {
			return err
		}
		invoices := []InvoiceRow{}
		for invoiceRows.Next() {
			inv, err := scanInvoice(invoiceRows)
			if err != nil {
				invoiceRows.Close()
				return err
			}
			invoices = append(invoices, *inv)
		}
		invoiceRows.Close()

		// Measurements
		measurements, err := queryMeasurements(r.Context(), tx, `WHERE m.client_id=$1 ORDER BY m.recorded_at ASC LIMIT 100`, clientID)
		if err != nil {
			return err
		}
		// Goals
		goals := []map[string]any{}
		goalRows, err := tx.Query(r.Context(), `SELECT id, title, goal_type, target_value::float8, current_value::float8, COALESCE(unit,''), to_char(target_date,'YYYY-MM-DD'), status, created_at
			FROM fitness.goals WHERE client_id=$1 ORDER BY created_at DESC`, clientID)
		if err != nil {
			return err
		}
		for goalRows.Next() {
			var gid, title, gtype, unit, td, st string
			var target, current *float64
			var created time.Time
			if err := goalRows.Scan(&gid, &title, &gtype, &target, &current, &unit, &td, &st, &created); err != nil {
				goalRows.Close()
				return err
			}
			goals = append(goals, map[string]any{"id": gid, "title": title, "goal_type": gtype, "target_value": target, "current_value": current, "unit": unit, "target_date": td, "status": st, "created_at": created})
		}
		goalRows.Close()

		// Assigned workout plans
		wPlans := []map[string]any{}
		wpRows, err := tx.Query(r.Context(), `SELECT cwp.id, wp.id, wp.name, COALESCE(wp.goal,''), wp.difficulty, wp.weeks, wp.days_per_week, cwp.status, cwp.assigned_at
			FROM fitness.client_workout_plans cwp JOIN fitness.workout_plans wp ON wp.id=cwp.plan_id
			WHERE cwp.client_id=$1 ORDER BY cwp.assigned_at DESC`, clientID)
		if err != nil {
			return err
		}
		for wpRows.Next() {
			var aid, pid, name, goal, diff, st string
			var weeks, dpw int
			var assigned time.Time
			if err := wpRows.Scan(&aid, &pid, &name, &goal, &diff, &weeks, &dpw, &st, &assigned); err != nil {
				wpRows.Close()
				return err
			}
			wPlans = append(wPlans, map[string]any{"assignment_id": aid, "plan_id": pid, "name": name, "goal": goal, "difficulty": diff, "weeks": weeks, "days_per_week": dpw, "status": st, "assigned_at": assigned})
		}
		wpRows.Close()

		// Assigned diet plans
		dPlans := []map[string]any{}
		dpRows, err := tx.Query(r.Context(), `SELECT cdp.id, dp.id, dp.name, COALESCE(dp.goal,''), dp.target_calories, dp.target_protein_g, cdp.status, cdp.assigned_at
			FROM fitness.client_diet_plans cdp JOIN fitness.diet_plans dp ON dp.id=cdp.plan_id
			WHERE cdp.client_id=$1 ORDER BY cdp.assigned_at DESC`, clientID)
		if err != nil {
			return err
		}
		for dpRows.Next() {
			var aid, pid, name, goal, st string
			var cal, protein int
			var assigned time.Time
			if err := dpRows.Scan(&aid, &pid, &name, &goal, &cal, &protein, &st, &assigned); err != nil {
				dpRows.Close()
				return err
			}
			dPlans = append(dPlans, map[string]any{"assignment_id": aid, "plan_id": pid, "name": name, "goal": goal, "target_calories": cal, "target_protein_g": protein, "status": st, "assigned_at": assigned})
		}
		dpRows.Close()

		// Workout logs
		logs, err := queryWorkoutLogs(r.Context(), tx, `WHERE wl.client_id=$1 ORDER BY wl.completed_at DESC LIMIT 30`, clientID)
		if err != nil {
			return err
		}
		// Attendance
		attendance := []map[string]any{}
		attRows, err := tx.Query(r.Context(), `SELECT a.id, a.check_in_at, a.check_out_at, COALESCE(b.name,''), a.method, COALESCE(a.notes,'')
			FROM fitness.attendance a LEFT JOIN fitness.branches b ON b.id=a.branch_id
			WHERE a.client_id=$1 ORDER BY a.check_in_at DESC LIMIT 60`, clientID)
		if err != nil {
			return err
		}
		for attRows.Next() {
			var aid, branch, method, notes string
			var cin time.Time
			var cout *time.Time
			if err := attRows.Scan(&aid, &cin, &cout, &branch, &method, &notes); err != nil {
				attRows.Close()
				return err
			}
			attendance = append(attendance, map[string]any{"id": aid, "check_in_at": cin, "check_out_at": cout, "branch_name": branch, "method": method, "notes": notes})
		}
		attRows.Close()

		// Nutrition logs (last 30 days)
		nutrition := []map[string]any{}
		nutRows, err := tx.Query(r.Context(), `SELECT id, to_char(log_date,'YYYY-MM-DD'), meal_type, food_name, calories::float8, protein_g::float8, carbs_g::float8, fat_g::float8, created_at
			FROM fitness.nutrition_logs WHERE client_id=$1 AND log_date >= CURRENT_DATE - 30 ORDER BY log_date DESC, created_at DESC LIMIT 200`, clientID)
		if err != nil {
			return err
		}
		for nutRows.Next() {
			var nid, ld, mt, fn string
			var cal, pro, carb, fat float64
			var created time.Time
			if err := nutRows.Scan(&nid, &ld, &mt, &fn, &cal, &pro, &carb, &fat, &created); err != nil {
				nutRows.Close()
				return err
			}
			nutrition = append(nutrition, map[string]any{"id": nid, "log_date": ld, "meal_type": mt, "food_name": fn, "calories": cal, "protein_g": pro, "carbs_g": carb, "fat_g": fat, "created_at": created})
		}
		nutRows.Close()

		// Assessments
		assessments := []map[string]any{}
		asRows, err := tx.Query(r.Context(), `SELECT id, pushups, situps, squats, plank_seconds, resting_heart_rate, run_1600m_seconds, flexibility_cm::float8, score, COALESCE(notes,''), assessed_at
			FROM fitness.fitness_assessments WHERE client_id=$1 ORDER BY assessed_at DESC LIMIT 10`, clientID)
		if err != nil {
			return err
		}
		for asRows.Next() {
			var aid, notes string
			var push, sit, squat, plank, rhr, run, score int
			var flex *float64
			var at time.Time
			if err := asRows.Scan(&aid, &push, &sit, &squat, &plank, &rhr, &run, &flex, &score, &notes, &at); err != nil {
				asRows.Close()
				return err
			}
			assessments = append(assessments, map[string]any{"id": aid, "pushups": push, "situps": sit, "squats": squat, "plank_seconds": plank, "resting_heart_rate": rhr, "run_1600m_seconds": run, "flexibility_cm": flex, "score": score, "notes": notes, "assessed_at": at})
		}
		asRows.Close()

		resp = map[string]any{
			"member": member, "memberships": memberships, "invoices": invoices, "measurements": measurements, "goals": goals,
			"workout_plans": wPlans, "diet_plans": dPlans, "workout_logs": logs, "nutrition_logs": nutrition,
			"attendance": attendance, "assessments": assessments,
		}
		return nil
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, resp)
}

func queryMeasurements(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, where string, args ...any) ([]MeasurementRow, error) {
	rows, err := q.Query(ctx, `SELECT m.id, m.user_id, COALESCE(m.client_id::text,''), m.weight_kg::float8, m.height_cm::float8, m.body_fat_pct::float8, m.muscle_mass_kg::float8,
		m.waist_cm::float8, m.chest_cm::float8, m.hip_cm::float8, m.arm_cm::float8, m.thigh_cm::float8, m.bmi::float8, COALESCE(m.notes,''), m.recorded_at
		FROM fitness.measurements m `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MeasurementRow{}
	for rows.Next() {
		var m MeasurementRow
		if err := rows.Scan(&m.ID, &m.UserID, &m.ClientID, &m.WeightKG, &m.HeightCM, &m.BodyFatPct, &m.MuscleMassKG, &m.WaistCM, &m.ChestCM, &m.HipCM, &m.ArmCM, &m.ThighCM, &m.BMI, &m.Notes, &m.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func queryWorkoutLogs(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, where string, args ...any) ([]WorkoutLogRow, error) {
	rows, err := q.Query(ctx, `SELECT wl.id, wl.user_id, COALESCE(wl.client_id::text,''), COALESCE(wl.plan_id::text,''), COALESCE(wl.day_id::text,''),
		wl.workout_name, wl.duration_mins, wl.calories_burned, wl.exercises, COALESCE(wl.notes,''), COALESCE(wl.trainer_feedback,''), wl.completed_at, u.full_name
		FROM fitness.workout_logs wl JOIN platform.users u ON u.id=wl.user_id `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WorkoutLogRow{}
	for rows.Next() {
		var l WorkoutLogRow
		var raw []byte
		if err := rows.Scan(&l.ID, &l.UserID, &l.ClientID, &l.PlanID, &l.DayID, &l.WorkoutName, &l.DurationMins, &l.CaloriesBurned, &raw, &l.Notes, &l.TrainerFeedback, &l.CompletedAt, &l.UserName); err != nil {
			return nil, err
		}
		l.Exercises = parseJSONArray(raw)
		out = append(out, l)
	}
	return out, rows.Err()
}

// ---------- create member (staff) ----------

type createMemberReq struct {
	FullName             string  `json:"full_name"`
	Email                string  `json:"email"`
	Phone                string  `json:"phone"`
	Password             string  `json:"password"`
	DateOfBirth          string  `json:"date_of_birth"`
	Gender               string  `json:"gender"`
	HeightCM             float64 `json:"height_cm"`
	WeightKG             float64 `json:"weight_kg"`
	Goal                 string  `json:"goal"`
	ActivityLevel        string  `json:"activity_level"`
	MedicalConditions    string  `json:"medical_conditions"`
	Injuries             string  `json:"injuries"`
	EmergencyContactName string  `json:"emergency_contact_name"`
	EmergencyPhone       string  `json:"emergency_contact_phone"`
	Address              string  `json:"address"`
	City                 string  `json:"city"`
	BranchID             string  `json:"branch_id"`
	TrainerID            string  `json:"trainer_id"`
	NutritionistID       string  `json:"nutritionist_id"`
	PlanID               string  `json:"plan_id"`
	StartDate            string  `json:"start_date"`
	OfferCode            string  `json:"offer_code"`
	RecordPayment        bool    `json:"record_payment"`
	PaymentMethod        string  `json:"payment_method"`
	HealthConsent        bool    `json:"health_consent"`
	Notes                string  `json:"notes"`
	JoiningDate          string  `json:"joining_date"`
}

func (s *Server) handleCreateMember(w http.ResponseWriter, r *http.Request) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var req createMemberReq
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.FullName)
	if len(name) < 2 || !validEmail(email) {
		writeErr(w, fail(400, "Member name and a valid email address are required."))
		return
	}
	if !req.HealthConsent {
		writeErr(w, fail(400, "The member must give explicit consent before you store health or body measurement data."))
		return
	}
	// Determine branch within scope.
	var branchID uuid.UUID
	if sc, err := s.staffScopeFromRequest(r); err == nil && sc.ViewBranch {
		branchID = *sc.BranchID
	} else if req.BranchID != "" {
		id, perr := uuid.Parse(req.BranchID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid branch."))
			return
		}
		branchID = id
	}
	var trainerID, nutritionistID *uuid.UUID
	if req.TrainerID != "" {
		id, perr := uuid.Parse(req.TrainerID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid trainer."))
			return
		}
		trainerID = &id
	}
	if req.NutritionistID != "" {
		id, perr := uuid.Parse(req.NutritionistID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid nutritionist."))
			return
		}
		nutritionistID = &id
	}

	tx, err := s.db.Admin.Begin(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()

	if branchID == uuid.Nil {
		bid, berr := firstBranch(r.Context(), tx, tc.TenantID)
		if berr != nil {
			writeErr(w, fail(400, "Create a branch in Settings before adding members."))
			return
		}
		branchID = bid
	} else {
		var ok bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.branches WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL)`, branchID, tc.TenantID).Scan(&ok)
		if !ok {
			writeErr(w, fail(400, "The selected branch does not belong to this gym."))
			return
		}
	}
	if trainerID != nil {
		var ok bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.trainers WHERE id=$1 AND tenant_id=$2 AND kind='trainer' AND deleted_at IS NULL)`, *trainerID, tc.TenantID).Scan(&ok)
		if !ok {
			writeErr(w, fail(400, "The selected trainer does not belong to this gym."))
			return
		}
	}
	if nutritionistID != nil {
		var ok bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.trainers WHERE id=$1 AND tenant_id=$2 AND kind='nutritionist' AND deleted_at IS NULL)`, *nutritionistID, tc.TenantID).Scan(&ok)
		if !ok {
			writeErr(w, fail(400, "The selected nutritionist does not belong to this gym."))
			return
		}
	}
	dob, err := s.optionalDate(req.DateOfBirth)
	if err != nil {
		writeErr(w, err)
		return
	}
	startDate := time.Now()
	if strings.TrimSpace(req.StartDate) != "" {
		startDate, err = parseDate(req.StartDate)
		if err != nil {
			writeErr(w, err)
			return
		}
	}
	joiningDate := startDate
	if strings.TrimSpace(req.JoiningDate) != "" {
		if jd, jerr := parseDate(req.JoiningDate); jerr == nil {
			joiningDate = jd
		}
	}

	// Find or create the user account.
	var uid uuid.UUID
	var existingName string
	var tempPassword string
	existing := false
	err = tx.QueryRow(r.Context(), `SELECT id, full_name FROM platform.users WHERE lower(email)=$1 AND deleted_at IS NULL`, email).Scan(&uid, &existingName)
	if err == nil {
		existing = true
	} else if err != pgx.ErrNoRows {
		writeErr(w, err)
		return
	}
	if existing {
		var already bool
		_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.clients WHERE tenant_id=$1 AND user_id=$2 AND deleted_at IS NULL)`, tc.TenantID, uid).Scan(&already)
		if already {
			writeErr(w, fail(409, "This person is already a member of your gym."))
			return
		}
		_, err = tx.Exec(r.Context(), `UPDATE platform.users SET phone=COALESCE(NULLIF($2,''), phone), updated_at=now() WHERE id=$1`, uid, req.Phone)
		if err != nil {
			writeErr(w, err)
			return
		}
		name = existingName
	} else {
		password := req.Password
		if password == "" {
			tempPassword = "Jfd@" + randomHex(3) + "1"
			password = tempPassword
		} else if !validPassword(password) {
			writeErr(w, fail(400, "Initial password must be at least 8 characters and include a letter and a number."))
			return
		}
		hash, herr := bcryptHash(password)
		if herr != nil {
			writeErr(w, herr)
			return
		}
		err = tx.QueryRow(r.Context(), `INSERT INTO platform.users (email, full_name, phone, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
			email, name, nullStr(req.Phone), hash).Scan(&uid)
		if err != nil {
			writeErr(w, err)
			return
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.user_preferences (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
		if err != nil {
			writeErr(w, err)
			return
		}
	}
	// Profile (merge with any existing data for linked accounts).
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, phone, goal, activity_level, health_consent, health_consent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,true,now())
		ON CONFLICT (user_id) DO UPDATE SET
			date_of_birth=COALESCE(EXCLUDED.date_of_birth, fitness.profiles.date_of_birth),
			gender=COALESCE(NULLIF(EXCLUDED.gender,''), fitness.profiles.gender),
			height_cm=COALESCE(EXCLUDED.height_cm, fitness.profiles.height_cm),
			phone=COALESCE(NULLIF(EXCLUDED.phone,''), fitness.profiles.phone),
			goal=COALESCE(NULLIF(EXCLUDED.goal,''), fitness.profiles.goal),
			activity_level=COALESCE(NULLIF(EXCLUDED.activity_level,''), fitness.profiles.activity_level),
			health_consent=true, health_consent_at=COALESCE(fitness.profiles.health_consent_at, now()), updated_at=now()`,
		uid, dob, nullStr(req.Gender), nullIfZero(req.HeightCM), nullStr(req.Phone), nullStr(req.Goal), nullStr(req.ActivityLevel))
	if err != nil {
		writeErr(w, err)
		return
	}
	// Roles + membership
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code='gym_client' ON CONFLICT DO NOTHING`, uid, tc.TenantID, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,'gym_client',$3,'active')
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET status='active', branch_id=COALESCE(platform.tenant_memberships.branch_id, EXCLUDED.branch_id)`, tc.TenantID, uid, branchID)
	if err != nil {
		writeErr(w, err)
		return
	}
	var clientID uuid.UUID
	err = tx.QueryRow(r.Context(), `INSERT INTO fitness.clients (tenant_id, user_id, branch_id, trainer_id, nutritionist_id, goal, activity_level, health_consent, health_consent_at,
		medical_conditions, injuries, emergency_contact_name, emergency_contact_phone, address, city, status, joining_date, notes, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,true,now(),$8,$9,$10,$11,$12,$13,'active',$14,$15,$16) RETURNING id`,
		tc.TenantID, uid, branchID, trainerID, nutritionistID, nullStr(req.Goal), nullStr(req.ActivityLevel), nullStr(req.MedicalConditions), nullStr(req.Injuries),
		nullStr(req.EmergencyContactName), nullStr(req.EmergencyPhone), nullStr(req.Address), nullStr(req.City), dateOnly(joiningDate), nullStr(req.Notes), u.ID).Scan(&clientID)
	if err != nil {
		if strings.Contains(err.Error(), "clients_tenant_user_active_uidx") {
			writeErr(w, fail(409, "This person is already a member of your gym."))
			return
		}
		writeErr(w, err)
		return
	}
	if req.WeightKG > 0 && req.HeightCM > 0 {
		if req.WeightKG < 20 || req.WeightKG > 400 || req.HeightCM < 80 || req.HeightCM > 250 {
			writeErr(w, fail(400, "Please enter valid height and weight values."))
			return
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO fitness.measurements (tenant_id, user_id, client_id, weight_kg, height_cm, bmi, notes, recorded_by)
			VALUES ($1,$2,$3,$4,$5,$6,'Baseline measurement at joining',$7)`, tc.TenantID, uid, clientID, req.WeightKG, req.HeightCM, calcBMI(req.WeightKG, req.HeightCM), u.ID)
		if err != nil {
			writeErr(w, err)
			return
		}
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO fitness.goals (tenant_id, user_id, client_id, title, goal_type, target_value, current_value, unit, created_by) VALUES
		($1,$2,$3,'Complete 12 workouts this month','workouts',12,0,'sessions',$4),
		($1,$2,$3,'Check in 15 days this month','attendance',15,0,'days',$4),
		($1,$2,$3,'Drink 2.5 L water daily','water',2500,0,'ml',$4)`, tc.TenantID, uid, clientID, u.ID)
	if err != nil {
		writeErr(w, err)
		return
	}

	var invoiceID string
	var membershipID string
	if req.PlanID != "" {
		planID, perr := uuid.Parse(req.PlanID)
		if perr != nil {
			writeErr(w, fail(400, "Invalid membership plan."))
			return
		}
		var planName string
		var months int
		var price float64
		if err := tx.QueryRow(r.Context(), `SELECT name, duration_months, price::float8 FROM fitness.membership_plans WHERE id=$1 AND tenant_id=$2 AND is_active=true`, planID, tc.TenantID).Scan(&planName, &months, &price); err != nil {
			writeErr(w, fail(400, "The selected membership plan is not available."))
			return
		}
		discount := 0.0
		offerCode := strings.ToUpper(strings.TrimSpace(req.OfferCode))
		if offerCode != "" {
			var offerID uuid.UUID
			var maxUses *int
			var used int
			var dtype string
			var dval float64
			err := tx.QueryRow(r.Context(), `SELECT id, discount_type, discount_value::float8, max_uses, used_count FROM fitness.offers
				WHERE tenant_id=$1 AND upper(code)=$2 AND is_active=true AND valid_from <= $3 AND (valid_until IS NULL OR valid_until >= $3)`,
				tc.TenantID, offerCode, dateOnly(startDate)).Scan(&offerID, &dtype, &dval, &maxUses, &used)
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
			_, _ = tx.Exec(r.Context(), `UPDATE fitness.offers SET used_count=used_count+1 WHERE id=$1`, offerID)
		}
		total := round2(price - discount)
		mStatus := "pending"
		var paid float64
		paymentMethod := strings.ToLower(valOr(req.PaymentMethod, "cash"))
		if paymentMethod != "cash" && paymentMethod != "upi" && paymentMethod != "card" && paymentMethod != "netbanking" {
			paymentMethod = "cash"
		}
		if req.RecordPayment {
			mStatus = "active"
			paid = total
		}
		err = tx.QueryRow(r.Context(), `INSERT INTO fitness.client_memberships (tenant_id, client_id, plan_id, start_date, end_date, status, price, discount, total, amount_paid, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
			tc.TenantID, clientID, planID, dateOnly(startDate), dateOnly(addMonths(startDate, months)), mStatus, price, discount, total, paid, u.ID).Scan(&membershipID)
		if err != nil {
			writeErr(w, err)
			return
		}
		lineItems, _ := json.Marshal([]map[string]any{{"description": planName + " membership", "amount": price}})
		invStatus := "pending"
		var paidAt *time.Time
		if req.RecordPayment {
			invStatus = "paid"
			now := time.Now()
			paidAt = &now
		}
		invNum := invoiceNumber("INV")
		var invUUID uuid.UUID
		err = tx.QueryRow(r.Context(), `INSERT INTO platform.invoices (number, tenant_id, user_id, reference_type, reference_id, description, line_items, subtotal, discount, tax, total, status, due_date, paid_at, payment_method)
			VALUES ($1,$2,$3,'membership',$4,$5,$6::jsonb,$7,$8,0,$9,$10,$11,$12,NULLIF($13,'')) RETURNING id`,
			invNum, tc.TenantID, uid, membershipID, planName+" Membership - "+tc.Name, string(lineItems), price, discount, total, invStatus, dateOnly(time.Now()), paidAt, paymentMethod).Scan(&invUUID)
		if err != nil {
			writeErr(w, err)
			return
		}
		invoiceID = invUUID.String()
		if req.RecordPayment {
			_, err = tx.Exec(r.Context(), `INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, provider_payment_id, method, status)
				VALUES ($1,$2,$3,$4,'sandbox',$5,$6,$7,'paid')`, invUUID, tc.TenantID, uid, total, "order_manual_"+randomHex(5), "pay_manual_"+randomHex(5), paymentMethod)
			if err != nil {
				writeErr(w, err)
				return
			}
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, err)
		return
	}
	s.auditReq(r, &tc.TenantID, "member.created", "client", clientID.String(), map[string]any{"email": email, "linked_existing": existing, "invoice_id": invoiceID, "record_payment": req.RecordPayment})
	if !existing {
		_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "welcome", Title: "Welcome to " + tc.Name + "!", Body: "Your member account is ready. Open your fitness portal to see your plan, workouts and progress.", Link: "/app?gym=" + tc.Slug, DedupeKey: "gym_welcome"})
	} else {
		_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "member_linked", Title: "You were added to " + tc.Name, Body: "The gym team added you as a member. Open your fitness portal to get started.", Link: "/app?gym=" + tc.Slug})
	}
	if invoiceID != "" && !req.RecordPayment {
		var invTotal float64
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT total::float8 FROM platform.invoices WHERE id=$1`, invoiceID).Scan(&invTotal)
		_ = s.notify(r.Context(), NotifyInput{UserID: uid, TenantID: &tc.TenantID, Type: "payment_due", Title: "Membership payment due", Body: fmt.Sprintf("Your membership at %s is pending payment of ₹%.0f.", tc.Name, invTotal), Link: "/app/membership"})
		// Notify owner/admin about outstanding payment.
		for _, ownerID := range s.tenantOwnerIDs(r.Context(), tc.TenantID) {
			_ = s.notify(r.Context(), NotifyInput{UserID: ownerID, TenantID: &tc.TenantID, Type: "payment_due", Title: "New member payment pending", Body: fmt.Sprintf("%s was added with a pending membership payment of ₹%.0f.", name, invTotal), Link: "/gym/" + tc.Slug + "/dashboard/members/" + clientID.String()})
		}
	}
	if trainerID != nil {
		var tuid uuid.UUID
		if err := s.db.Admin.QueryRow(r.Context(), `SELECT user_id FROM fitness.trainers WHERE id=$1`, *trainerID).Scan(&tuid); err == nil {
			_ = s.notify(r.Context(), NotifyInput{UserID: tuid, TenantID: &tc.TenantID, Type: "member_assigned", Title: "New client assigned", Body: fmt.Sprintf("%s is now in your client list at %s.", name, tc.Name), Link: "/gym/" + tc.Slug + "/trainer/clients", DedupeKey: "assign:" + clientID.String() + ":" + tuid.String()})
		}
	}
	writeJSON(w, 201, map[string]any{"member_id": clientID.String(), "user_id": uid.String(), "invoice_id": invoiceID, "membership_id": membershipID, "temp_password": tempPassword, "linked_existing": existing})
}

func (s *Server) staffScopeFromRequest(r *http.Request) (*staffScope, error) {
	tc := tenantFrom(r.Context())
	u := userFrom(r.Context())
	var sc *staffScope
	err := s.db.WithAppTx(r.Context(), db.TxAuth{UserID: u.ID, TenantID: &tc.TenantID, IsStaff: true}, func(tx pgx.Tx) error {
		var e error
		sc, e = s.buildStaffScope(r.Context(), tx, tc)
		return e
	})
	return sc, err
}

func nullIfZero(v float64) *float64 {
	if v == 0 {
		return nil
	}
	return &v
}
