package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"journeyfit/api/internal/config"
)

type seeder struct {
	ctx      context.Context
	db       *pgxpool.Pool
	hashes   map[string]string
	exIDs    []uuid.UUID
	exNames  []string
	exGroups []string
	invSeq   int
}

type gym struct {
	ID         uuid.UUID
	Slug       string
	Name       string
	OwnerID    uuid.UUID
	BranchID   uuid.UUID
	BranchIDs  []uuid.UUID
	TrainerIDs []uuid.UUID
	TrainerUID []uuid.UUID
	ClientIDs  []uuid.UUID
	ClientUIDs []uuid.UUID
	PlanIDs    []uuid.UUID
	Membership []uuid.UUID
	DietID     uuid.UUID
}

type clientDef struct {
	Email      string
	Name       string
	Phone      string
	Password   string
	Goal       string
	Activity   string
	PlanIdx    int
	TrainerIdx int
	MonthsAgo  int
}

type tenantDef struct {
	Slug         string
	Name         string
	Status       string
	OwnerEmail   string
	OwnerName    string
	OwnerPhone   string
	Password     string
	GymType      string
	City         string
	State        string
	Primary      string
	Accent       string
	Tagline      string
	HeroTitle    string
	HeroSubtitle string
	About        string
	PlanCode     string
	PlanPrice    float64
	PlanStatus   string
	TrialDays    int
	PeriodEnd    time.Duration
	Memberships  [3]float64
	Clients      []clientDef
	TrainerName  string
	TrainerEmail string
	Nutritionist string
	NutriEmail   string
	TrainerBio   string
}

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	db, err := pgxpool.New(ctx, cfg.AdminDatabaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer db.Close()
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM platform.tenants WHERE slug='power-gym')`).Scan(&exists); err != nil {
		log.Fatalf("check seed state: %v", err)
	}
	if exists {
		log.Printf("seed data already present - skipping (drop/recreate DB to reseed)")
		return
	}
	s := &seeder{ctx: ctx, db: db, hashes: map[string]string{}}
	s.pw("Admin@12345")
	s.pw("Owner@12345")
	s.pw("Trainer@12345")
	s.pw("Client@12345")
	s.pw("User@12345")
	s.pw("Member@12345")

	rows, err := db.Query(ctx, `SELECT id, name, COALESCE(muscle_group,'') FROM fitness.exercises WHERE is_global=true ORDER BY id`)
	s.must(err)
	for rows.Next() {
		var id uuid.UUID
		var name, grp string
		s.must(rows.Scan(&id, &name, &grp))
		s.exIDs = append(s.exIDs, id)
		s.exNames = append(s.exNames, name)
		s.exGroups = append(s.exGroups, grp)
	}
	rows.Close()
	if len(s.exIDs) < 10 {
		log.Fatalf("base seed missing global exercises (%d)", len(s.exIDs))
	}

	// ---------- platform super admin + support admin ----------
	adminID := s.user("admin@journeyfitdaily.com", "Arjun Mehta", "+91 98000 10001", "Admin@12345", "Platform Administrator")
	s.platformRole(adminID, "super_admin", "Head of Platform")
	supportID := s.user("support@journeyfitdaily.com", "Riya Sen", "+91 98000 10002", "Admin@12345", "Customer Support")
	s.platformRole(supportID, "support_admin", "Customer Support")

	// ---------- individual (D2C) users ----------
	indID := s.user("independent@journeyfitdaily.com", "Aisha Kapoor", "+91 98200 20001", "User@12345", "Independent User")
	s.platformRole(indID, "independent_user", "")
	s.roleAndMembership(indID, uuid.Nil, "independent_user", uuid.Nil)
	s.profile(indID, "1996-04-12", "female", 164, "weight_loss", "moderate")
	s.insert(`INSERT INTO fitness.user_preferences (user_id, workout_reminders) VALUES ($1,true) ON CONFLICT DO NOTHING`, indID)
	proSubID := s.subscription(nil, &indID, "individual_pro", "individual", "active", "monthly", 499, time.Now().AddDate(0, -4, 0), time.Date(time.Now().Year(), time.Now().Month()+1, 18, 0, 0, 0, 0, time.Local))

	freeID := s.user("dev@journeyfitdaily.com", "Dev Patel", "+91 98200 20002", "User@12345", "Independent User")
	s.platformRole(freeID, "independent_user", "")
	s.roleAndMembership(freeID, uuid.Nil, "independent_user", uuid.Nil)
	s.profile(freeID, "1999-09-21", "male", 177, "muscle_gain", "light")
	ninaID := s.user("nina@journeyfitdaily.com", "Nina Dsouza", "+91 98200 20003", "User@12345", "Independent User")
	s.platformRole(ninaID, "independent_user", "")
	s.roleAndMembership(ninaID, uuid.Nil, "independent_user", uuid.Nil)
	s.profile(ninaID, "1993-01-30", "female", 160, "general_fitness", "moderate")
	s.subscription(nil, &ninaID, "individual_pro", "individual", "active", "yearly", 4499, time.Now().AddDate(0, -2, 0), time.Now().AddDate(0, 10, 0))
	for _, uid := range []uuid.UUID{freeID, ninaID} {
		pl := s.copyTemplatePlan("aaaaaaaa-0000-4000-8000-000000000001", nil, &uid, "My Foundation Plan")
		_ = pl
	}

	// D2C pro invoices + payments (last 5 months)
	for i := 4; i >= 0; i-- {
		paidAt := time.Now().AddDate(0, -i, -2)
		invID := s.invoice(nil, &indID, &proSubID, "subscription", &proSubID, "JourneyFitDaily Pro - Monthly", 499, 0, 499, "paid", paidAt)
		s.payment(invID, nil, &indID, 499, "paid", "upi", paidAt)
		if i == 2 {
			invFail := s.invoice(nil, &indID, &proSubID, "subscription", &proSubID, "JourneyFitDaily Pro - Monthly", 499, 0, 499, "failed", paidAt.AddDate(0, 0, 1))
			s.payment(invFail, nil, &indID, 499, "failed", "card", paidAt.AddDate(0, 0, 1))
			s.exec(`UPDATE platform.payments SET failure_reason='Card declined by issuer' WHERE invoice_id=$1`, invFail)
		}
	}

	// D2C independent measurements, goals, logs
	s.measurements(nil, indID, uuid.Nil, indID, 5, 78.5, 164, 33.5, 31.2, "Started JourneyFitDaily Pro")
	s.goals(nil, indID, nil, "Lose 8 kg", "weight_loss", 70, 74.4, "kg", 90)
	s.goals(nil, indID, nil, "Complete 20 workouts", "consistency", 20, 14, "workouts", 45)
	s.workoutLogs(nil, indID, nil, nil, nil, 9, "Full Body Strength")
	s.nutritionWeek(nil, indID, nil, 0)
	s.activityWeek(nil, indID, nil, 0, 4200.0)
	s.hydrationDays(nil, indID, nil)
	s.assessment(nil, indID, nil, 22, 28, 30, 55, 72, 610, 16.0, 64)
	diet := s.createDietPlan(nil, &indID, "Lean & Strong 1800", "High-protein plan built around Indian home cooking.", "weight_loss", 1800, 120, 170, 55)
	_ = diet

	// ---------- gyms ----------
	power := s.createTenant(tenantDef{
		Slug: "power-gym", Name: "Power Gym", Status: "active", OwnerEmail: "owner@powergym.in", OwnerName: "Rajesh Khanna", OwnerPhone: "+91 98111 30001", Password: "Owner@12345",
		GymType: "Strength & Conditioning", City: "Mumbai", State: "Maharashtra", Primary: "#F97316", Accent: "#FB923C",
		Tagline: "Unleash Your Power", HeroTitle: "Build strength. Feel unstoppable.",
		HeroSubtitle: "Expert coaching, modern equipment and a community that pushes you to be your strongest. Train with purpose at Power Gym, Bandra.",
		About:        "Power Gym has been Bandra's strength destination since 2012. Our 8,000 sq ft facility combines free weights, functional turf and expert coaching for every level.",
		PlanCode:     "gym_growth", PlanPrice: 4999, PlanStatus: "active", PeriodEnd: 9 * 24 * time.Hour, Memberships: [3]float64{999, 2499, 7999},
		TrainerName: "Rahul Sharma", TrainerEmail: "trainer@powergym.in", TrainerBio: "Strength coach with 9 years of experience. Specialises in powerlifting and muscle gain.",
		Nutritionist: "Priya Deshmukh", NutriEmail: "priya@powergym.in",
		Clients: []clientDef{
			{"client@powergym.in", "Aarav Mehta", "+91 98111 40001", "Client@12345", "fat_loss", "moderate", 0, 0, 5},
			{"priya.nair@example.com", "Priya Nair", "+91 98111 40002", "Member@12345", "weight_loss", "moderate", 1, 0, 4},
			{"rohan.verma@example.com", "Rohan Verma", "+91 98111 40003", "Member@12345", "muscle_gain", "very_active", 2, 1, 7},
			{"sneha.kapoor@example.com", "Sneha Kapoor", "+91 98111 40004", "Member@12345", "general_fitness", "light", 0, 0, 2},
			{"vikram.singh@example.com", "Vikram Singh", "+91 98111 40005", "Member@12345", "strength", "very_active", 0, 1, 3},
			{"ananya.iyer@example.com", "Ananya Iyer", "+91 98111 40006", "Member@12345", "endurance", "moderate", 1, 0, 1},
			{"karan.malhotra@example.com", "Karan Malhotra", "+91 98111 40007", "Member@12345", "muscle_gain", "active", 0, 1, 6},
			{"meera.joshi@example.com", "Meera Joshi", "+91 98111 40008", "Member@12345", "weight_loss", "moderate", 0, 0, 4},
			{"arjun.reddy@example.com", "Arjun Reddy", "+91 98111 40009", "Member@12345", "general_fitness", "light", 0, 1, 0},
		},
	})
	fitzone := s.createTenant(tenantDef{
		Slug: "fitzone", Name: "FitZone", Status: "active", OwnerEmail: "owner@fitzone.in", OwnerName: "Neha Sharma", OwnerPhone: "+91 98222 30002", Password: "Owner@12345",
		GymType: "Functional Fitness Studio", City: "Pune", State: "Maharashtra", Primary: "#3B82F6", Accent: "#60A5FA",
		Tagline: "Move Better. Live Stronger.", HeroTitle: "Fitness that fits your life.",
		HeroSubtitle: "Small-group functional training, personal coaching and nutrition support in the heart of Pune. Your first session is on us.",
		About:        "FitZone is a boutique functional fitness studio in Kalyani Nagar. We keep batches small so every member gets real coaching attention.",
		PlanCode:     "gym_starter", PlanPrice: 1999, PlanStatus: "active", PeriodEnd: 24 * 24 * time.Hour, Memberships: [3]float64{799, 1999, 6999},
		TrainerName: "Kunal Joshi", TrainerEmail: "trainer@fitzone.in", TrainerBio: "Functional training specialist focused on mobility, conditioning and sustainable fat loss.",
		Nutritionist: "Sneha Kulkarni", NutriEmail: "nutrition@fitzone.in",
		Clients: []clientDef{
			{"neha.gupta@example.com", "Neha Gupta", "+91 98222 40001", "Member@12345", "fat_loss", "moderate", 0, 0, 3},
			{"aditya.rao@example.com", "Aditya Rao", "+91 98222 40002", "Member@12345", "strength", "active", 1, 0, 2},
			{"ishita.shah@example.com", "Ishita Shah", "+91 98222 40003", "Member@12345", "general_fitness", "light", 0, 0, 4},
			{"sameer.khan@example.com", "Sameer Khan", "+91 98222 40004", "Member@12345", "muscle_gain", "moderate", 0, 0, 1},
		},
	})
	muscle := s.createTenant(tenantDef{
		Slug: "muscle-hub", Name: "Muscle Hub", Status: "active", OwnerEmail: "owner@musclehub.in", OwnerName: "Vikram Aditya", OwnerPhone: "+91 98333 30003", Password: "Owner@12345",
		GymType: "Bodybuilding Gym", City: "Hyderabad", State: "Telangana", Primary: "#EF4444", Accent: "#F87171",
		Tagline: "Forge Your Physique", HeroTitle: "Serious training. Serious results.",
		HeroSubtitle: "Heavy iron, competition-grade equipment and coaches who know how to build muscle. Step into the Muscle Hub arena in Jubilee Hills.",
		About:        "Muscle Hub is Hyderabad's home for bodybuilding and strength sports, with dedicated free-weight floors, posing rooms and contest-prep coaching.",
		PlanCode:     "gym_starter", PlanPrice: 1999, PlanStatus: "trialing", TrialDays: 14, PeriodEnd: 8 * 24 * time.Hour, Memberships: [3]float64{1499, 3999, 12999},
		TrainerName: "Sandeep Rao", TrainerEmail: "trainer@musclehub.in", TrainerBio: "IFBB-certified contest prep coach. 12 years building champions in Hyderabad.",
		Nutritionist: "Divya Menon", NutriEmail: "nutrition@musclehub.in",
		Clients: []clientDef{
			{"kabir.sethi@example.com", "Kabir Sethi", "+91 98333 40001", "Member@12345", "muscle_gain", "very_active", 0, 0, 5},
			{"tanvi.desai@example.com", "Tanvi Desai", "+91 98333 40002", "Member@12345", "strength", "active", 1, 0, 2},
			{"yash.patel@example.com", "Yash Patel", "+91 98333 40003", "Member@12345", "fat_loss", "moderate", 0, 0, 1},
		},
	})
	zen := s.createTenant(tenantDef{
		Slug: "zen-yoga", Name: "Zen Yoga Studio", Status: "pending", OwnerEmail: "owner@zenyoga.in", OwnerName: "Anjali Rao", OwnerPhone: "+91 98444 30004", Password: "Owner@12345",
		GymType: "Yoga Studio", City: "Bengaluru", State: "Karnataka", Primary: "#14B8A6", Accent: "#2DD4BF",
		Tagline: "Breathe. Flow. Grow.", HeroTitle: "Find your calm, build your strength.",
		HeroSubtitle: "Hatha, vinyasa and restorative yoga classes for every body. Join our waitlist for the grand opening.",
		About:        "Zen Yoga Studio is a new boutique yoga space in Indiranagar, opening soon.",
		PlanCode:     "gym_growth", PlanPrice: 0, PlanStatus: "trialing", TrialDays: 14, PeriodEnd: 14 * 24 * time.Hour, Memberships: [3]float64{1200, 3200, 10800},
		TrainerName: "Ananya Bhat", TrainerEmail: "trainer@zenyoga.in", TrainerBio: "Certified Hatha and vinyasa yoga teacher.",
		Nutritionist: "Kavya Reddy", NutriEmail: "nutrition@zenyoga.in",
		Clients: []clientDef{},
	})

	_ = fitzone
	_ = muscle
	_ = zen

	log.Printf("tenants and clients created; adding plans...")
	// ---------- workout / diet plans for gyms ----------
	s.gymPlans(power, "Strength Foundation", "Fat Loss Kickstart", "Muscle Builder", "Lean Cut 1800", 1800, 130, 170, 55, "High Protein 2200", 2200, 160, 200, 70)
	s.gymPlans(fitzone, "Functional Conditioning", "Fat Burn Circuit", "Core & Mobility", "Balanced Plate 1700", 1700, 110, 170, 55, "Active Day 2000", 2000, 130, 220, 60)
	s.gymPlans(muscle, "Hypertrophy Base", "Back & Biceps Blast", "Leg Day Strength", "Mass Gain 2800", 2800, 190, 320, 80, "Cutting 2000", 2000, 170, 170, 55)

	// assign random-ish (deterministic index based) plans to clients
	s.assignGymPlans(power)
	s.assignGymPlans(fitzone)
	s.assignGymPlans(muscle)

	// special: pending invoices / failed payment on FitZone for admin overview
	if len(fitzone.ClientIDs) > 3 {
		plan := fitzone.Membership[0]
		invPending := s.invoice(&fitzone.ID, &fitzone.ClientUIDs[3], nil, "membership", nil, "FitZone Monthly Membership", 799, 0, 799, "pending", time.Now().AddDate(0, 0, -3))
		_, _ = invPending, plan
		invFail := s.invoice(&fitzone.ID, &fitzone.ClientUIDs[3], nil, "membership", nil, "FitZone Monthly Membership", 799, 0, 799, "failed", time.Now().AddDate(0, 0, -6))
		s.payment(invFail, &fitzone.ID, &fitzone.ClientUIDs[3], 799, "failed", "card", time.Now().AddDate(0, 0, -6))
		s.exec(`UPDATE platform.payments SET failure_reason='Insufficient funds' WHERE invoice_id=$1`, invFail)
	}

	log.Printf("plans assigned; adding communication data...")
	// ---------- announcements, messages, support tickets, audit ----------
	s.exec(`INSERT INTO fitness.announcements (tenant_id, sender_id, title, body, audience, created_at) VALUES
		($1,$2,'New year, stronger you','Our 8-week transformation challenge starts next Monday. Register at the front desk.','clients',now() - interval '5 days'),
		($1,$2,'Holiday hours','The gym floor will be open 6 AM to 8 PM this Saturday. Group classes run as usual.','all',now() - interval '12 days')`, power.ID, power.OwnerID)
	s.exec(`INSERT INTO fitness.announcements (tenant_id, sender_id, title, body, audience) VALUES ($1,$2,'Weekend bootcamp','Join our free outdoor bootcamp this Sunday at 7 AM.','clients')`, fitzone.ID, fitzone.OwnerID)
	s.exec(`INSERT INTO fitness.announcements (tenant_id, sender_id, title, body, audience) VALUES ($1,$2,'Leg day clinic','Coach Sandeep is running a squat and deadlift technique clinic on Friday.','all')`, muscle.ID, muscle.OwnerID)

	s.messages(power, 0, 0, "Hi Rahul, I am travelling next week. Should I switch to the home workout version?", "Yes! Use the bodyweight day from your plan twice and keep your protein up. Log both sessions.")
	s.messages(power, 0, 0, "Completed today's push session. Shoulder felt much better with the lighter weight.", "Great work Aarav. Keep the same weight next week and focus on controlled reps.")
	s.messages(power, 2, 1, "Can we increase the bench weight next session?", "Let's hit all reps at the current weight first, then we bump it by 2.5 kg.")
	s.messages(fitzone, 0, 0, "I really enjoyed the circuit today. My knees feel fine!", "Awesome Neha, keep the same pace and we will progress next week.")
	s.messages(muscle, 0, 0, "Is 2800 calories enough on training days?", "Yes, add one shake if you are still hungry. Keep protein at 190g daily.")

	s.exec(`INSERT INTO platform.support_tickets (tenant_id, user_id, subject, body, status, priority, created_at) VALUES
		($1,$2,'Need help changing my domain','We connected fitzone.in but the badge still says Pending. Can you check?','open','high',now() - interval '1 day'),
		($3,$4,'Question about GST invoice','Please add our GSTIN to the subscription invoices.','in_progress','normal',now() - interval '4 days')`, fitzone.ID, fitzone.OwnerID, power.ID, power.OwnerID)

	s.audit(&power.ID, power.OwnerID, "owner@powergym.in", "gym.workspace_setup", "tenant", power.ID.String(), "3 months")
	s.audit(&fitzone.ID, fitzone.OwnerID, "owner@fitzone.in", "gym.membership_created", "tenant", fitzone.ID.String(), "3 months")
	s.audit(nil, adminID, "admin@journeyfitdaily.com", "gym.tenant_created", "tenant", power.ID.String(), "7 months")
	s.audit(nil, adminID, "admin@journeyfitdaily.com", "admin.plan_updated", "plan", "individual_pro", "1 month")
	s.audit(nil, supportID, "support@journeyfitdaily.com", "admin.ticket_updated", "support_ticket", fitzone.OwnerID.String(), "2 days")

	log.Printf("Seed complete: 4 gyms (3 active, 1 pending), 18 gym clients, 3 D2C users, exercises=%d", len(s.exIDs))
}

func (s *seeder) pw(p string) string {
	if h, ok := s.hashes[p]; ok {
		return h
	}
	b, _ := bcrypt.GenerateFromPassword([]byte(p), bcrypt.MinCost+2)
	s.hashes[p] = string(b)
	return s.hashes[p]
}

func (s *seeder) must(err error) {
	if err != nil {
		log.Fatalf("seed error: %v", err)
	}
}

func (s *seeder) exec(sql string, args ...any) {
	_, err := s.db.Exec(s.ctx, sql, args...)
	s.must(err)
}

func (s *seeder) insert(sql string, args ...any) {
	if _, err := s.db.Exec(s.ctx, sql, args...); err != nil {
		log.Fatalf("seed insert failed: %v\nSQL: %s", err, sql)
	}
}

func (s *seeder) user(email, name, phone, password, label string) uuid.UUID {
	var id uuid.UUID
	err := s.db.QueryRow(s.ctx, `INSERT INTO platform.users (email, full_name, phone, password_hash, last_login_at, created_at)
		VALUES ($1,$2,$3,$4,now() - interval '2 days', COALESCE($5, now())) RETURNING id`, email, name, phone, s.pw(password), nil).Scan(&id)
	if err != nil {
		// The first insert may have committed before a network timeout.
		// Look the user up before retrying so a seed run never duplicates a user.
		var existing uuid.UUID
		if qerr := s.db.QueryRow(s.ctx, `SELECT id FROM platform.users WHERE lower(email)=lower($1)`, email).Scan(&existing); qerr == nil {
			return existing
		}
		// created_at default; retry simple
		s.must(s.db.QueryRow(s.ctx, `INSERT INTO platform.users (email, full_name, phone, password_hash, last_login_at) VALUES ($1,$2,$3,$4,now() - interval '2 days') RETURNING id`, email, name, phone, s.pw(password)).Scan(&id))
	}
	return id
}

func (s *seeder) platformRole(uid uuid.UUID, roleCode, _ string) {
	s.exec(`INSERT INTO platform.user_roles (user_id, role_id) SELECT $1,id FROM platform.roles WHERE code=$2 ON CONFLICT DO NOTHING`, uid, roleCode)
}

func (s *seeder) roleAndMembership(uid, tenantID uuid.UUID, roleCode string, branchID uuid.UUID) {
	if roleCode == "independent_user" {
		s.exec(`INSERT INTO platform.user_roles (user_id, role_id, tenant_id) SELECT $1,id,NULL FROM platform.roles WHERE code=$2 ON CONFLICT DO NOTHING`, uid, roleCode)
		return
	}
	var b *uuid.UUID
	if branchID != uuid.Nil {
		b = &branchID
	}
	var t *uuid.UUID
	if tenantID != uuid.Nil {
		t = &tenantID
	}
	s.exec(`INSERT INTO platform.user_roles (user_id, role_id, tenant_id, branch_id) SELECT $1,id,$2,$3 FROM platform.roles WHERE code=$4 ON CONFLICT DO NOTHING`, uid, t, b, roleCode)
	if tenantID != uuid.Nil {
		s.exec(`INSERT INTO platform.tenant_memberships (tenant_id, user_id, role_code, branch_id, status) VALUES ($1,$2,$3,$4,'active') ON CONFLICT (tenant_id, user_id) DO NOTHING`, tenantID, uid, roleCode, b)
	}
}

func (s *seeder) profile(uid uuid.UUID, dob, gender string, height float64, goal, activity string) {
	s.exec(`INSERT INTO fitness.profiles (user_id, date_of_birth, gender, height_cm, goal, activity_level, health_consent, health_consent_at)
		VALUES ($1,$2::date,$3,$4,$5,$6,true,now() - interval '30 days') ON CONFLICT (user_id) DO NOTHING`, uid, dob, gender, height, goal, activity)
}

func (s *seeder) createTenant(t tenantDef) *gym {
	now := time.Now()
	g := &gym{Slug: t.Slug, Name: t.Name}
	var productID, planID uuid.UUID
	var trialDays int
	s.must(s.db.QueryRow(s.ctx, `SELECT id FROM platform.products WHERE code='fitness'`).Scan(&productID))
	s.must(s.db.QueryRow(s.ctx, `SELECT id, trial_days FROM platform.plans WHERE code=$1 AND audience='gym'`, t.PlanCode).Scan(&planID, &trialDays))

	owner := s.user(t.OwnerEmail, t.OwnerName, t.OwnerPhone, t.Password, "")
	g.OwnerID = owner
	s.profile(owner, "1988-06-15", "male", 175, "general_fitness", "active")

	joinedMonths := 4
	if t.Status == "active" && t.PlanStatus != "trialing" {
		joinedMonths = 7
	}
	created := now.AddDate(0, -joinedMonths, 0)
	var approvedAt *time.Time
	if t.Status == "active" {
		approvedAt = &created
	}
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO platform.tenants (product_id, name, slug, status, gym_type, email, phone, city, state, approved_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11) RETURNING id`, productID, t.Name, t.Slug, t.Status, t.GymType, t.OwnerEmail, t.OwnerPhone, t.City, t.State, approvedAt, created).Scan(&g.ID))

	s.exec(`INSERT INTO platform.branding_settings (tenant_id, tagline, hero_title, hero_subtitle, about, primary_color, secondary_color, accent_color, hero_image_url, contact_email, contact_phone, address, instagram, facebook, youtube)
		VALUES ($1,$2,$3,$4,$5,$6,'#0B1220',$7,$8,$9,$10,$11,$12,$13,$14)`,
		g.ID, t.Tagline, t.HeroTitle, t.HeroSubtitle, t.About, t.Primary, t.Accent, map[bool]string{true: "/images/gym-interior.jpg", false: "/images/hero-athlete.jpg"}[t.Slug != "fitzone"],
		t.OwnerEmail, t.OwnerPhone, "12 Fitness Avenue, "+t.City, "https://instagram.com/"+t.Slug, "https://facebook.com/"+t.Slug, "https://youtube.com/@"+t.Slug)

	// branches
	var b1, b2 uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.branches (tenant_id, name, code, address, city, state, pincode, phone, email, opening_time, closing_time, capacity)
		VALUES ($1,'Main Branch','MAIN',$2,$3,$4,$5,$6,$7,'05:00','22:30',120) RETURNING id`, g.ID, "12 Fitness Avenue, "+t.City, t.City, t.State, "400001", t.OwnerPhone, t.OwnerEmail).Scan(&b1))
	g.BranchID = b1
	g.BranchIDs = []uuid.UUID{b1}
	if t.Slug == "power-gym" {
		s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.branches (tenant_id, name, code, address, city, state, pincode, phone, email, opening_time, closing_time, capacity)
			VALUES ($1,'Riverside Branch','RIVERSIDE','88 Riverside Road, Bandra West',$2,$3,'400050',$4,$5,'06:00','22:00',80) RETURNING id`, g.ID, t.City, t.State, t.OwnerPhone, t.OwnerEmail).Scan(&b2))
		g.BranchIDs = append(g.BranchIDs, b2)
	}

	s.roleAndMembership(owner, g.ID, "gym_owner", b1)

	// domain
	domain := t.Slug + ".localhost"
	if _, err := s.db.Exec(s.ctx, `INSERT INTO platform.tenant_domains (tenant_id, domain, is_primary, verified, verification_token, verified_at, ssl_status) VALUES ($1,$2,true,true,$3,now(),'local') ON CONFLICT (domain) DO NOTHING`, g.ID, domain, "seed-"+t.Slug); err != nil {
		log.Printf("domain seed skipped (%s): %v", t.Slug, err)
	}
	if t.Slug == "fitzone" {
		s.exec(`INSERT INTO platform.tenant_domains (tenant_id, domain, is_primary, verified, verification_token, ssl_status) VALUES ($1,'fitzone.in',false,false,$2,'pending') ON CONFLICT (domain) DO NOTHING`, g.ID, "fzverify-"+uuid.NewString()[:10])
	}

	// subscription + SaaS invoices
	trialEnd := now.AddDate(0, 0, trialDays)
	periodEnd := now.Add(t.PeriodEnd)
	periodStart := periodEnd.AddDate(0, -1, 0)
	amount := t.PlanPrice
	if t.PlanStatus == "trialing" {
		amount = 0
		if t.TrialDays > 0 {
			trialEnd = now.AddDate(0, 0, t.TrialDays)
			periodEnd = trialEnd
		}
	}
	var subID uuid.UUID
	var trialArg *time.Time
	if t.PlanStatus == "trialing" {
		trialArg = &trialEnd
	}
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO platform.subscriptions (tenant_id, user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end, trial_ends_at, created_at)
		VALUES ($1,$2,$3,'gym',$4,'monthly',$5,$6,$7,$8,$9,$6) RETURNING id`, g.ID, owner, planID, t.PlanStatus, amount, created, periodStart, periodEnd, trialArg).Scan(&subID))
	if t.PlanStatus == "active" && amount > 0 {
		for i := 5; i >= 0; i-- {
			paidAt := time.Date(now.Year(), now.Month(), 3, 10, 15, 0, 0, time.Local).AddDate(0, -i, 0)
			if paidAt.After(now) {
				paidAt = now.AddDate(0, 0, -1)
			}
			inv := s.invoice(&g.ID, &owner, &subID, "subscription", &subID, t.Name+" - "+t.PlanCode+" plan (monthly)", amount, 0, amount, "paid", paidAt)
			s.payment(inv, &g.ID, &owner, amount, "paid", "upi", paidAt)
		}
	}

	// membership plans
	for i, price := range t.Memberships {
		names := []string{"Monthly", "Quarterly", "Annual"}
		months := []int{1, 3, 12}
		desc := []string{"Flexible month-to-month access to the gym floor and group classes.", "Three months of training with a lower effective monthly rate.", "Best value for a full year of consistent training and coaching."}[i]
		feats, _ := json.Marshal([]string{"Gym floor access", "Group classes", "Locker & shower access", map[bool]string{true: "Priority class booking", false: "Fitness assessment"}[i > 0]})
		var pid uuid.UUID
		s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.membership_plans (tenant_id, name, description, duration_months, price, features, sort_order) VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7) RETURNING id`,
			g.ID, names[i], desc, months[i], price, string(feats), i+1).Scan(&pid))
		g.Membership = append(g.Membership, pid)
	}
	s.exec(`INSERT INTO fitness.offers (tenant_id, code, name, discount_type, discount_value, valid_from, valid_until, is_active) VALUES ($1,'WELCOME10','Welcome 10% off','percent', 10, CURRENT_DATE - 30, CURRENT_DATE + 330, true) ON CONFLICT DO NOTHING`, g.ID)
	if t.Slug == "power-gym" {
		s.exec(`INSERT INTO fitness.offers (tenant_id, code, name, discount_type, discount_value, valid_from, valid_until, is_active) VALUES ($1,'NEWYEAR20','New Year 20% off','percent', 20, CURRENT_DATE - 10, CURRENT_DATE + 20, true) ON CONFLICT DO NOTHING`, g.ID)
	}

	// staff: lead trainer + nutritionist (+ second trainer for Power Gym)
	s.addStaff(g, t.TrainerName, t.TrainerEmail, t.TrainerBio, "trainer", b1, 9)
	s.addStaff(g, t.Nutritionist, t.NutriEmail, "Certified sports nutritionist helping members build sustainable eating habits.", "nutritionist", b1, 5)
	if t.Slug == "power-gym" {
		s.addStaff(g, "Vikram Rathore", "vikram@powergym.in", "Certified functional training coach focused on fat loss and conditioning.", "trainer", b2, 6)
	}
	if t.Slug == "fitzone" {
		s.addStaff(g, "Megha Pillai", "megha@fitzone.in", "Group fitness coach and mobility specialist.", "trainer", b1, 4)
	}

	// clients
	for idx, c := range t.Clients {
		s.createClient(g, c, idx)
	}

	// notifications
	s.notify(owner, &g.ID, "payment_receipt", "Payment received", fmt.Sprintf("We received your payment for the %s plan at %s.", t.PlanCode, t.Name), "/gym/"+t.Slug+"/dashboard/settings", true, now.AddDate(0, 0, -6))
	s.notify(owner, &g.ID, "welcome", "Welcome to JourneyFitDaily", "Your gym workspace is ready. Set up your trainers, plans and members to get started.", "/gym/"+t.Slug+"/dashboard", true, created)
	s.notify(owner, &g.ID, "subscription", "Upcoming renewal", "Your JourneyFitDaily plan renews soon. Review your billing details in Settings.", "/gym/"+t.Slug+"/dashboard/settings", false, now.AddDate(0, 0, -1))
	if t.PlanStatus == "active" && len(g.ClientIDs) > 0 {
		for i := range g.ClientIDs {
			if i > 2 {
				break
			}
			s.notify(g.ClientUIDs[i], &g.ID, "welcome", "Welcome to "+t.Name, "Your membership is active. Book your first session and meet your trainer.", "/app", true, now.AddDate(0, 0, -10))
			s.notify(g.ClientUIDs[i], &g.ID, "workout_reminder", "Time to train", "Your next workout is ready. Log it after you finish to keep your streak alive.", "/app/workouts", false, now.AddDate(0, 0, -1))
		}
	}
	if len(g.ClientUIDs) > 0 {
		s.notify(g.ClientUIDs[0], &g.ID, "payment_receipt", "Payment received", "Thank you! Your membership payment was received and your plan is active.", "/app/membership", true, now.AddDate(0, 0, -3))
	}

	if t.Status == "pending" {
		s.notify(owner, &g.ID, "account_pending", "Application received", "Thanks for applying! Our team is reviewing your gym and will activate it shortly.", "/gym/"+t.Slug+"/dashboard", false, now)
	}
	return g
}

func (s *seeder) addStaff(g *gym, name, email, bio, kind string, branchID uuid.UUID, years int) {
	uid := s.user(email, name, "+91 90000 "+fmt.Sprintf("%05d", 10000+len(g.TrainerIDs)), "Trainer@12345", "")
	s.profile(uid, "1992-03-10", "male", 178, "general_fitness", "very_active")
	role := "trainer"
	if kind == "nutritionist" {
		role = "nutritionist"
	}
	s.roleAndMembership(uid, g.ID, role, branchID)
	spec := "Strength & Conditioning"
	if kind == "nutritionist" {
		spec = "Sports Nutrition"
	}
	cert := "ACE Certified Personal Trainer"
	if kind == "nutritionist" {
		cert = "Certified Sports Nutritionist (ISSN)"
	}
	var tid uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.trainers (tenant_id, user_id, branch_id, kind, specialization, bio, experience_years, certification, hourly_rate, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'active') RETURNING id`, g.ID, uid, branchID, kind, spec, bio, years, cert, 1200+years*50).Scan(&tid))
	g.TrainerIDs = append(g.TrainerIDs, tid)
	g.TrainerUID = append(g.TrainerUID, uid)
}

func (s *seeder) createClient(g *gym, c clientDef, idx int) {
	now := time.Now()
	joined := now.AddDate(0, -c.MonthsAgo, -min(c.MonthsAgo*2, 12)).AddDate(0, 0, -idx)
	startDate := joined
	uid := s.user(c.Email, c.Name, c.Phone, c.Password, "")
	gender := "male"
	height := 176.0
	if idx%2 == 1 {
		gender = "female"
		height = 163.0
	}
	s.profile(uid, map[bool]string{true: "1995-02-14", false: "1998-11-03"}[idx%2 == 0], gender, height, c.Goal, c.Activity)
	s.roleAndMembership(uid, g.ID, "gym_client", g.BranchIDs[0])

	trainerID := g.TrainerIDs[min(c.TrainerIdx, len(g.TrainerIDs)-1)]
	nutriID := g.TrainerIDs[len(g.TrainerIDs)-1]
	if len(g.TrainerIDs) > 1 {
		for i := len(g.TrainerIDs) - 1; i >= 0; i-- {
			var kind string
			_ = s.db.QueryRow(s.ctx, `SELECT kind FROM fitness.trainers WHERE id=$1`, g.TrainerIDs[i]).Scan(&kind)
			if kind == "nutritionist" {
				nutriID = g.TrainerIDs[i]
				break
			}
		}
	}
	branchID := g.BranchIDs[0]
	if len(g.BranchIDs) > 1 && idx%3 == 0 {
		branchID = g.BranchIDs[1]
	}
	activity := map[string]string{"fat_loss": "moderate", "weight_loss": "moderate", "muscle_gain": "active", "strength": "active", "general_fitness": "light", "endurance": "very_active", "maintenance": "moderate"}[c.Goal]
	var clientID uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.clients (tenant_id, user_id, branch_id, trainer_id, nutritionist_id, goal, activity_level, health_consent, health_consent_at, emergency_contact_name, emergency_contact_phone, city, status, joining_date, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,true,$8,'Emergency Contact','+91 90000 00000',$9,'active',$10,$11,$12) RETURNING id`,
		g.ID, uid, branchID, trainerID, nutriID, c.Goal, activity, joined, "Mumbai", dateOnly(joined), g.OwnerID, joined).Scan(&clientID))
	// some optional health context
	if idx == 1 {
		s.exec(`UPDATE fitness.clients SET medical_conditions='Mild seasonal asthma' WHERE id=$1`, clientID)
	}
	g.ClientIDs = append(g.ClientIDs, clientID)
	g.ClientUIDs = append(g.ClientUIDs, uid)

	planIdx := c.PlanIdx
	planID := g.Membership[planIdx]
	var months int
	var price float64
	_ = s.db.QueryRow(s.ctx, `SELECT duration_months, price::float8 FROM fitness.membership_plans WHERE id=$1`, planID).Scan(&months, &price)
	mStart := startDate
	if months == 1 && c.MonthsAgo > 1 {
		// monthly member: start the current cycle recently, but keep invoices for every prior month below
		mStart = now.AddDate(0, 0, -(idx%20 + 2))
	}
	mEnd := addMonths(mStart, months)
	var membershipID uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.client_memberships (tenant_id, client_id, plan_id, start_date, end_date, status, price, discount, total, amount_paid, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,'active',$6,0,$7,$7,$8,$9) RETURNING id`, g.ID, clientID, planID, dateOnly(mStart), dateOnly(mEnd), price, price, g.OwnerID, mStart).Scan(&membershipID))

	// invoice history + payments
	cycles := 1
	if months == 1 && c.MonthsAgo > 1 {
		cycles = c.MonthsAgo
	}
	for cyc := 0; cyc < cycles; cyc++ {
		invStart := mStart.AddDate(0, -cyc, 0)
		paidAt := invStart.Add(time.Duration(9+idx) * time.Hour)
		if paidAt.After(now) {
			paidAt = now.Add(-time.Duration(idx+1) * time.Hour)
		}
		discount := 0.0
		total := price
		if idx == 0 && cyc == cycles-1 {
			discount = roundTo(price*0.1, 1)
			total = price - discount
		}
		invID := s.invoice(&g.ID, &uid, nil, "membership", &membershipID, g.Name+" "+[]string{"Monthly", "Quarterly", "Annual"}[planIdx]+" Membership", price, discount, total, "paid", paidAt)
		method := []string{"upi", "card", "cash", "upi"}[int(paidAt.Unix())%4]
		if method == "cash" && paidAt.Before(now.AddDate(0, 0, -35)) {
			method = "upi"
		}
		s.payment(invID, &g.ID, &uid, total, "paid", method, paidAt)
	}

	s.measurements(&g.ID, uid, clientID, g.OwnerID, idx, startWeight(c.Goal, idx), height, 22+float64(idx%9)*2.5, 28+float64(idx%5), "Check-in measurement")
	s.goals(&g.ID, uid, &clientID, goalTitle(c.Goal), c.Goal, goalTarget(c.Goal, idx), goalCurrent(c.Goal, idx), goalUnit(c.Goal), 60+idx*5)
	if idx%2 == 0 {
		s.goals(&g.ID, uid, &clientID, "Attend 16 sessions this month", "consistency", 16, float64(8+idx%6), "sessions", 30)
	}
	if idx == 0 || idx == 3 {
		s.goals(&g.ID, uid, &clientID, "Drink 3L water daily", "habit", 3000, 2200, "ml", 21)
	}

	// attendance: 10-12 visits in last 30 days
	visits := 12 - idx%3
	for v := 0; v < visits; v++ {
		day := now.AddDate(0, 0, -(v*3 + idx%2 + 1))
		hour := 6 + (v+idx)%4
		if idx%2 == 0 && v%2 == 1 {
			hour = 18 + v%2
		}
		in := time.Date(day.Year(), day.Month(), day.Day(), hour, 10+(v*7+idx*3)%40, 0, 0, time.Local)
		out := in.Add(time.Duration(55+idx%4*10) * time.Minute)
		s.exec(`INSERT INTO fitness.attendance (tenant_id, client_id, branch_id, check_in_at, check_out_at, method, recorded_by) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			g.ID, clientID, branchID, in, out, map[int]string{0: "manual", 1: "self", 2: "qr"}[v%3], g.OwnerID)
	}

	if idx%2 == 1 || idx <= 1 {
		s.workoutLogs(&g.ID, uid, &clientID, &g.TrainerUID[min(c.TrainerIdx, len(g.TrainerUID)-1)], nil, 5+idx, []string{"Push Day", "Pull Day", "Leg Day", "Full Body Strength"}[idx%4])
	}
	s.nutritionWeek(&g.ID, uid, &clientID, idx)
	s.activityWeek(&g.ID, uid, &clientID, idx, 5200+float64(idx)*450)
	s.hydrationDays(&g.ID, uid, &clientID)
	if idx%2 == 0 {
		s.assessment(&g.ID, uid, &clientID, 18+idx, 24+idx, 26+idx, 45+idx*3, 68+idx%5, 620-idx*8, 15+float64(idx%5), 62+float64(idx%3*4))
	}
}

type seededPlan struct{ Workout, Diet uuid.UUID }

func (s *seeder) gymPlans(g *gym, w1, w2, w3, d1 string, c1, p1, cb1, f1 int, d2 string, c2, p2, cb2, f2 int) {
	// workout plans
	specs := []struct {
		name, desc, goal, diff string
		daysPerWeek, weeks     int
		begin, end             int
	}{
		{w1, "A balanced strength programme covering all major movement patterns.", "strength", "beginner", 3, 6, 0, 11},
		{w2, "Higher-rep conditioning circuits to raise your heart rate and burn calories.", "fat_loss", "intermediate", 4, 4, 12, 21},
		{w3, "Progressive hypertrophy split with compound lifts and isolation work.", "muscle_gain", "advanced", 5, 8, 4, 16},
	}
	var planIDs []uuid.UUID
	for i, sp := range specs {
		var pid uuid.UUID
		s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.workout_plans (tenant_id, name, description, goal, difficulty, weeks, days_per_week, is_template, is_global, status, created_by, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,true,false,'active',$8,now() - interval '40 days') RETURNING id`, g.ID, sp.name, sp.desc, sp.goal, sp.diff, sp.weeks, sp.daysPerWeek, g.OwnerID).Scan(&pid))
		planIDs = append(planIDs, pid)
		dayTitles := []string{"Day 1 - Full Body", "Day 2 - Upper Body", "Day 3 - Lower Body", "Day 4 - Conditioning", "Day 5 - Core & Mobility"}
		for d := 0; d < sp.daysPerWeek; d++ {
			var dayID uuid.UUID
			s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.workout_plan_days (plan_id, day_number, title, focus, sort_order) VALUES ($1,$2,$3,$4,$2) RETURNING id`, pid, d+1, dayTitles[d%len(dayTitles)], sp.goal).Scan(&dayID))
			for e := 0; e < 5; e++ {
				exIdx := (sp.begin + d*3 + e*2 + i) % len(s.exIDs)
				s.exec(`INSERT INTO fitness.workout_plan_exercises (day_id, exercise_id, name, sets, reps, rest_seconds, sort_order) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
					dayID, s.exIDs[exIdx], s.exNames[exIdx], 3+e%2, []string{"10", "12", "8-10", "30 sec", "15"}[e%5], 45+e*15, e+1)
			}
		}
	}
	// two diet plans
	dietSpecs := []struct {
		name, desc, goal      string
		cal, prot, carbs, fat int
	}{{d1, "Simple, protein-forward meals for fat loss without feeling hungry.", "fat_loss", c1, p1, cb1, f1}, {d2, "Higher-calorie plan to fuel training and recovery.", "muscle_gain", c2, p2, cb2, f2}}
	for i, ds := range dietSpecs {
		var did uuid.UUID
		s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.diet_plans (tenant_id, name, description, goal, target_calories, target_protein_g, target_carbs_g, target_fat_g, is_template, is_global, status, created_by, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,true,false,'active',$9,now() - interval '35 days') RETURNING id`, g.ID, ds.name, ds.desc, ds.goal, ds.cal, ds.prot, ds.carbs, ds.fat, g.OwnerID).Scan(&did))
		meals := []struct {
			typ, title, desc, tm string
			cal, p, c, f         int
		}{
			{"breakfast", "Masala oats with eggs", "Rolled oats cooked with veggies, served with 2 boiled eggs.", "07:30", ds.cal / 4, ds.prot / 4, ds.carbs / 4, ds.fat / 4},
			{"snack", "Greek yoghurt & almonds", "Plain Greek yoghurt topped with 8 almonds.", "11:00", ds.cal / 8, ds.prot / 5, ds.carbs / 10, ds.fat / 5},
			{"lunch", "Dal, roti & grilled chicken", "2 whole-wheat rotis, dal and 120g grilled chicken breast.", "13:30", ds.cal * 3 / 8, ds.prot * 2 / 5, ds.carbs * 2 / 5, ds.fat / 3},
			{"dinner", "Paneer bhurji with salad", "Low-oil paneer bhurji with a large cucumber-tomato salad.", "20:00", ds.cal / 4, ds.prot / 3, ds.carbs / 6, ds.fat / 3},
		}
		for mi, m := range meals {
			s.exec(`INSERT INTO fitness.diet_plan_meals (diet_plan_id, day_number, meal_type, title, description, calories, protein_g, carbs_g, fat_g, time, sort_order) VALUES ($1,0,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
				did, m.typ, m.title, m.desc, m.cal, m.p, m.c, m.f, m.tm, mi+1)
		}
		if i == 0 {
			g.DietID = did
		}
	}
	g.PlanIDs = planIDs
}

func (s *seeder) assignGymPlans(g *gym) {
	if len(g.PlanIDs) < 3 || g.DietID == uuid.Nil {
		return
	}
	// retrieve both diet plans
	var dietIDs []uuid.UUID
	rows, err := s.db.Query(s.ctx, `SELECT id FROM fitness.diet_plans WHERE tenant_id=$1 ORDER BY created_at`, g.ID)
	if err == nil {
		for rows.Next() {
			var id uuid.UUID
			if rows.Scan(&id) == nil {
				dietIDs = append(dietIDs, id)
			}
		}
		rows.Close()
	}
	for i, cid := range g.ClientIDs {
		pid := g.PlanIDs[i%len(g.PlanIDs)]
		s.exec(`INSERT INTO fitness.client_workout_plans (tenant_id, client_id, plan_id, assigned_by, assigned_at, status) VALUES ($1,$2,$3,$4,now() - interval '20 days','active') ON CONFLICT DO NOTHING`, g.ID, cid, pid, g.OwnerID)
		if len(dietIDs) > 0 {
			s.exec(`INSERT INTO fitness.client_diet_plans (tenant_id, client_id, plan_id, assigned_by, assigned_at, status) VALUES ($1,$2,$3,$4,now() - interval '18 days','active') ON CONFLICT DO NOTHING`, g.ID, cid, dietIDs[i%len(dietIDs)], g.OwnerID)
		}
		var clientUID uuid.UUID
		if err := s.db.QueryRow(s.ctx, `SELECT user_id FROM fitness.clients WHERE id=$1`, cid).Scan(&clientUID); err == nil {
			s.notify(clientUID, &g.ID, "plan_assigned", "Your new plan is ready", "Your coach assigned a personalised workout and nutrition plan to you.", "/app/workouts", false, time.Now().AddDate(0, 0, -2))
		}
	}
}

func (s *seeder) subscription(tenantID, userID *uuid.UUID, planCode, audience, status, cycle string, amount float64, start, end time.Time) uuid.UUID {
	var planID uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `SELECT id FROM platform.plans WHERE code=$1`, planCode).Scan(&planID))
	var id uuid.UUID
	var trialArg *time.Time
	if status == "trialing" {
		trialArg = &end
	}
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO platform.subscriptions (tenant_id, user_id, plan_id, audience, status, billing_cycle, amount, started_at, current_period_start, current_period_end, trial_ends_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8,$9,$10,$8) RETURNING id`, tenantID, userID, planID, audience, status, cycle, amount, start, end, trialArg).Scan(&id))
	return id
}

func (s *seeder) nextInvNumber(paidAt time.Time) string {
	s.invSeq++
	return fmt.Sprintf("JFD-%s-%05d", paidAt.Format("200601"), s.invSeq)
}

func (s *seeder) invoice(tenantID, userID *uuid.UUID, subID *uuid.UUID, refType string, refID *uuid.UUID, desc string, subtotal, discount, total float64, status string, when time.Time) uuid.UUID {
	var id uuid.UUID
	items, _ := json.Marshal([]map[string]any{{"description": desc, "amount": subtotal}})
	var paidAt *time.Time
	if status == "paid" {
		paidAt = &when
	}
	due := dateOnly(when)
	var method *string
	if status == "paid" {
		m := []string{"upi", "card", "cash"}[int(when.Unix())%3]
		method = &m
	}
	number := s.nextInvNumber(when)
	err := s.db.QueryRow(s.ctx, `INSERT INTO platform.invoices (number, tenant_id, user_id, subscription_id, reference_type, reference_id, description, line_items, subtotal, discount, tax, total, status, due_date, issued_at, paid_at, payment_method, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9,$10,0,$11,$12,$13::date,$14,$15,$16,$14) RETURNING id`,
		number, tenantID, userID, subID, refType, refID, desc, string(items), subtotal, discount, total, status, due, when, paidAt, method).Scan(&id)
	if err != nil {
		log.Fatalf("seed invoice insert failed (number=%s when=%s): %v", number, when.Format(time.RFC3339), err)
	}
	return id
}

func (s *seeder) payment(invoiceID uuid.UUID, tenantID, userID *uuid.UUID, amount float64, status, method string, when time.Time) {
	orderID := "seed_order_" + uuid.NewString()[:12]
	payID := "seed_pay_" + uuid.NewString()[:12]
	s.exec(`INSERT INTO platform.payments (invoice_id, tenant_id, user_id, amount, provider, provider_order_id, provider_payment_id, method, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,'sandbox',$5,$6,$7,$8,$9,$9)`, invoiceID, tenantID, userID, amount, orderID, payID, method, status, when)
}

func (s *seeder) measurements(tenantID *uuid.UUID, uid, clientID, recordedBy uuid.UUID, idx int, startWeight, height, bodyFat, waist float64, note string) {
	base := time.Now().AddDate(0, -3, -idx%7)
	for p := 0; p < 4; p++ {
		at := base.AddDate(0, 0, p*21)
		if at.After(time.Now()) {
			at = time.Now().Add(-time.Duration(4-p) * 24 * time.Hour)
		}
		w := startWeight - float64(p)*0.9 + float64(idx%3)*0.2
		bf := bodyFat - float64(p)*0.6
		bmi := w / ((height / 100) * (height / 100))
		s.exec(`INSERT INTO fitness.measurements (tenant_id, user_id, client_id, weight_kg, height_cm, body_fat_pct, muscle_mass_kg, waist_cm, chest_cm, hip_cm, arm_cm, bmi, notes, recorded_by, recorded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
			tenantID, uid, nullUUID(clientID), roundTo(w, 1), height, roundTo(bf, 1), roundTo(w*(1-bf/100)*0.55, 1), roundTo(waist-float64(p)*1.2, 1), roundTo(waist+22, 1), roundTo(waist+10, 1), roundTo(31+float64(idx%4)-float64(p)*0.2, 1), roundTo(bmi, 1), note, recordedBy, at)
	}
}

func (s *seeder) goals(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID, title, goalType string, target, current float64, unit string, days int) {
	status := "active"
	if current >= target && target > 0 {
		status = "completed"
	}
	s.exec(`INSERT INTO fitness.goals (tenant_id, user_id, client_id, title, goal_type, target_value, current_value, unit, target_date, status, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,CURRENT_DATE + $9::int,$10,$2)`, tenantID, uid, clientID, title, goalType, target, current, unit, days, status)
}

func (s *seeder) workoutLogs(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID, feedbackBy *uuid.UUID, _ *uuid.UUID, count int, name string) {
	for i := 0; i < count; i++ {
		at := time.Now().AddDate(0, 0, -(i*3 + 1)).Add(time.Duration(6+i%3) * time.Hour)
		if at.After(time.Now()) {
			at = time.Now().Add(-time.Duration(i+1) * time.Hour)
		}
		ex, _ := json.Marshal([]map[string]any{
			{"name": "Bench Press", "sets": 4, "reps": "8", "weight_kg": 40 + i*2},
			{"name": "Lat Pulldown", "sets": 3, "reps": "10", "weight_kg": 35 + i*2},
			{"name": "Shoulder Press", "sets": 3, "reps": "10", "weight_kg": 12 + i%3*2},
		})
		dur := 42 + i*3
		cals := 260 + i*22
		var feedback *string
		var fbAt *time.Time
		if feedbackBy != nil && i == 0 {
			fb := "Strong session! Keep the tempo slow on the eccentric and add 2.5 kg next week."
			feedback = &fb
			t := at.Add(8 * time.Hour)
			fbAt = &t
		}
		s.exec(`INSERT INTO fitness.workout_logs (tenant_id, user_id, client_id, workout_name, duration_mins, calories_burned, exercises, notes, trainer_feedback, feedback_by, feedback_at, completed_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8,$9,$10,$11,$12)`, tenantID, uid, clientID, name, dur, cals, string(ex), "Felt good, energy was steady throughout.", feedback, feedbackBy, fbAt, at)
	}
}

func (s *seeder) nutritionWeek(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID, idx int) {
	baseCal := 1850 + float64(idx%4)*130
	meals := []struct {
		typ, name    string
		cal, p, c, f float64
	}{{"breakfast", "Masala oats with eggs", 380, 22, 46, 12}, {"lunch", "Dal, roti & grilled chicken", 610, 44, 64, 18}, {"snack", "Greek yoghurt & almonds", 210, 15, 16, 10}, {"dinner", "Paneer bhurji with salad", 470, 32, 24, 26}}
	for d := 0; d < 4; d++ {
		day := time.Now().AddDate(0, 0, -d)
		for mi, m := range meals {
			if d == 3 && mi == 3 {
				continue
			}
			at := time.Date(day.Year(), day.Month(), day.Day(), []int{8, 13, 17, 20}[mi], 0, 0, 0, time.Local)
			if at.After(time.Now()) {
				at = time.Now().Add(-time.Duration(4-mi) * time.Hour)
			}
			factor := 1.0 + float64(idx%3)*0.06
			s.exec(`INSERT INTO fitness.nutrition_logs (tenant_id, user_id, client_id, log_date, meal_type, food_name, calories, protein_g, carbs_g, fat_g, created_at)
				VALUES ($1,$2,$3,CURRENT_DATE - $4::int,$5,$6,$7,$8,$9,$10,$11)`, tenantID, uid, clientID, d, m.typ, m.name, roundTo(baseCal/4*factor*float64(m.cal)/460, 0), roundTo(m.p*factor, 1), roundTo(m.c*factor, 1), roundTo(m.f*factor, 1), at)
		}
	}
}

func (s *seeder) activityWeek(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID, idx int, stepBase float64) {
	for d := 0; d < 7; d++ {
		if d == 3 && idx%2 == 0 {
			continue
		}
		steps := int(stepBase) + ((d*1733 + idx*911) % 3200) - 900
		if steps < 1800 {
			steps = 1800 + d*300
		}
		mins := steps/110 + 8
		cals := steps/22 + mins*4
		day := time.Now().AddDate(0, 0, -d)
		s.exec(`INSERT INTO fitness.activity_logs (tenant_id, user_id, client_id, log_date, steps, active_minutes, calories_burned, notes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,'Daily activity sync') ON CONFLICT (user_id, log_date) DO NOTHING`, tenantID, uid, clientID, dateOnly(day), steps, mins, cals)
	}
}

func (s *seeder) hydrationDays(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID) {
	for d := 0; d < 4; d++ {
		day := time.Now().AddDate(0, 0, -d)
		for _, amt := range []int{500, 750, 500, 250} {
			if d == 0 && amt == 250 {
				continue
			}
			at := day.Add(-time.Duration(d*24+amt/100) * time.Minute)
			if at.After(time.Now()) {
				at = time.Now().Add(-time.Duration(amt) * time.Minute)
			}
			s.exec(`INSERT INTO fitness.hydration_logs (tenant_id, user_id, client_id, log_date, amount_ml, created_at) VALUES ($1,$2,$3,$4,$5,$6)`, tenantID, uid, clientID, dateOnly(day), amt, at)
		}
	}
}

func (s *seeder) assessment(tenantID *uuid.UUID, uid uuid.UUID, clientID *uuid.UUID, push, sit, squat, plank, rhr, run int, flex, _ float64) {
	score := int(float64(push)*1.5 + float64(sit)*1.2 + float64(squat)*0.8 + float64(plank)*0.3 + flex*0.5)
	if score > 100 {
		score = 100
	}
	s.exec(`INSERT INTO fitness.fitness_assessments (tenant_id, user_id, client_id, pushups, situps, squats, plank_seconds, resting_heart_rate, run_1600m_seconds, flexibility_cm, score, notes, assessed_by, assessed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'Baseline fitness assessment',$2,now() - interval '25 days')`, tenantID, uid, clientID, push, sit, squat, plank, rhr, run, flex, score)
}

func (s *seeder) createDietPlan(tenantID, ownerUserID *uuid.UUID, name, desc, goal string, cal, prot, carbs, fat int) uuid.UUID {
	createdBy := uuid.Nil
	if ownerUserID != nil {
		createdBy = *ownerUserID
	}
	var did uuid.UUID
	s.must(s.db.QueryRow(s.ctx, `INSERT INTO fitness.diet_plans (tenant_id, owner_user_id, name, description, goal, target_calories, target_protein_g, target_carbs_g, target_fat_g, is_template, status, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,false,'active',$10) RETURNING id`, tenantID, ownerUserID, name, desc, goal, cal, prot, carbs, fat, nullUUID(createdBy)).Scan(&did))
	meals := []struct {
		typ, title, desc, tm string
		cal, p, c, f         int
	}{{"breakfast", "Moong dal chilla with curd", "2 moong dal chillas with mint chutney and a bowl of curd.", "08:00", cal / 4, prot / 4, carbs / 4, fat / 4},
		{"lunch", "Brown rice, rajma & salad", "One cup brown rice, rajma curry and a fresh salad.", "13:00", cal * 3 / 8, prot * 2 / 5, carbs * 2 / 5, fat / 3},
		{"snack", "Roasted chana & green tea", "A handful of roasted chana with unsweetened green tea.", "17:00", cal / 8, prot / 6, carbs / 10, fat / 6},
		{"dinner", "Grilled fish with sauteed veggies", "Grilled fish fillet with seasonal vegetables.", "20:00", cal / 4, prot / 3, carbs / 6, fat / 3}}
	for i, m := range meals {
		s.exec(`INSERT INTO fitness.diet_plan_meals (diet_plan_id, day_number, meal_type, title, description, calories, protein_g, carbs_g, fat_g, time, sort_order) VALUES ($1,0,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			did, m.typ, m.title, m.desc, m.cal, m.p, m.c, m.f, m.tm, i+1)
	}
	return did
}

func (s *seeder) copyTemplatePlan(templateID string, _ *uuid.UUID, ownerUserID *uuid.UUID, name string) uuid.UUID {
	tplID := uuid.MustParse(templateID)
	var newID uuid.UUID
	err := s.db.QueryRow(s.ctx, `INSERT INTO fitness.workout_plans (owner_user_id, name, description, goal, difficulty, weeks, days_per_week, is_template, status, created_by)
		SELECT $2, $3, description, goal, difficulty, weeks, days_per_week, false, 'active', $2 FROM fitness.workout_plans WHERE id=$1 RETURNING id`, tplID, ownerUserID, name).Scan(&newID)
	if err != nil {
		log.Printf("template copy failed: %v", err)
		return uuid.Nil
	}
	rows, err := s.db.Query(s.ctx, `SELECT id, day_number, title, focus, is_rest, sort_order FROM fitness.workout_plan_days WHERE plan_id=$1`, tplID)
	if err != nil {
		return newID
	}
	type drow struct {
		id         uuid.UUID
		num, order int
		title      string
		focus      *string
		rest       bool
	}
	var days []drow
	for rows.Next() {
		var d drow
		if rows.Scan(&d.id, &d.num, &d.title, &d.focus, &d.rest, &d.order) == nil {
			days = append(days, d)
		}
	}
	rows.Close()
	for _, d := range days {
		var newDay uuid.UUID
		if err := s.db.QueryRow(s.ctx, `INSERT INTO fitness.workout_plan_days (plan_id, day_number, title, focus, is_rest, sort_order) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, newID, d.num, d.title, d.focus, d.rest, d.order).Scan(&newDay); err != nil {
			continue
		}
		_, _ = s.db.Exec(s.ctx, `INSERT INTO fitness.workout_plan_exercises (day_id, exercise_id, name, sets, reps, rest_seconds, weight_kg, duration_mins, notes, sort_order)
			SELECT $1, exercise_id, name, sets, reps, rest_seconds, weight_kg, duration_mins, notes, sort_order FROM fitness.workout_plan_exercises WHERE day_id=$2`, newDay, d.id)
	}
	return newID
}

func (s *seeder) messages(g *gym, clientIdx, trainerIdx int, clientMsg, trainerReply string) {
	if clientIdx >= len(g.ClientIDs) || trainerIdx >= len(g.TrainerUID) {
		return
	}
	cid, cuid := g.ClientIDs[clientIdx], g.ClientUIDs[clientIdx]
	tuid := g.TrainerUID[trainerIdx]
	t1 := time.Now().Add(-26 * time.Hour)
	t2 := t1.Add(35 * time.Minute)
	t3 := time.Now().Add(-3 * time.Hour)
	s.exec(`INSERT INTO fitness.messages (tenant_id, client_id, from_user_id, to_user_id, body, read_at, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`, g.ID, cid, cuid, tuid, clientMsg, t2, t1)
	s.exec(`INSERT INTO fitness.messages (tenant_id, client_id, from_user_id, to_user_id, body, read_at, created_at) VALUES ($1,$2,$3,$4,$5,NULL,$6)`, g.ID, cid, tuid, cuid, trainerReply, t2)
	s.exec(`INSERT INTO fitness.messages (tenant_id, client_id, from_user_id, to_user_id, body, read_at, created_at) VALUES ($1,$2,$3,$4,$5,NULL,$6)`, g.ID, cid, cuid, tuid, "Thanks coach, I will follow that this week.", t3)
}

func (s *seeder) notify(userID uuid.UUID, tenantID *uuid.UUID, typ, title, body, link string, read bool, when time.Time) {
	var id uuid.UUID
	var readAt *time.Time
	if read {
		readAt = &when
	}
	err := s.db.QueryRow(s.ctx, `INSERT INTO platform.notifications (user_id, tenant_id, type, title, body, link, channel, is_read, created_at, read_at)
		VALUES ($1,$2,$3,$4,$5,$6,'in_app',$7,$8,$9) ON CONFLICT DO NOTHING RETURNING id`, userID, tenantID, typ, title, body, link, read, when, readAt).Scan(&id)
	if err != nil || id == uuid.Nil {
		return
	}
	s.exec(`INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, created_at, sent_at) VALUES ($1,'in_app','sent','internal',$2,$3,$3)`, id, userID.String(), when)
	s.exec(`INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, error, created_at) VALUES ($1,'email','skipped','smtp',$2,'SMTP not configured in development',$3)`, id, "user-"+userID.String()[:8]+"@example.com", when)
	s.exec(`INSERT INTO platform.notification_deliveries (notification_id, channel, status, provider, recipient, error, created_at) VALUES ($1,'sms','skipped','none',$2,'SMS provider not configured',$3)`, id, "+910000000000", when)
}

func (s *seeder) audit(tenantID *uuid.UUID, actorID uuid.UUID, email, action, entityType, entityID, ago string) {
	s.exec(`INSERT INTO platform.audit_logs (tenant_id, actor_user_id, actor_email, action, entity_type, entity_id, metadata, ip, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,'{}'::jsonb,'127.0.0.1', now() - $7::interval)`, tenantID, actorID, email, action, entityType, entityID, ago)
}

func nullUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func dateOnly(t time.Time) string { return t.Format("2006-01-02") }

func addMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

func roundTo(v float64, places int) float64 {
	p := 1.0
	for i := 0; i < places; i++ {
		p *= 10
	}
	return float64(int64(v*p+0.5*sign(v))) / p
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func startWeight(goal string, idx int) float64 {
	switch goal {
	case "muscle_gain", "strength":
		return 68 + float64(idx%4)*5
	case "fat_loss", "weight_loss":
		return 82 + float64(idx%4)*6
	default:
		return 68 + float64(idx%5)*4
	}
}

func goalTitle(goal string) string {
	switch goal {
	case "fat_loss", "weight_loss":
		return "Reach target body weight"
	case "muscle_gain":
		return "Build lean muscle mass"
	case "strength":
		return "Improve strength on compound lifts"
	case "endurance":
		return "Run 5K without stopping"
	default:
		return "Stay consistent with training"
	}
}

func goalTarget(goal string, idx int) float64 {
	switch goal {
	case "fat_loss", "weight_loss":
		return 72 + float64(idx%3)*3
	case "muscle_gain":
		return 4 + float64(idx%3)*2
	case "strength":
		return 100 + float64(idx%4)*10
	case "endurance":
		return 5
	default:
		return 16
	}
}

func goalCurrent(goal string, idx int) float64 {
	switch goal {
	case "fat_loss", "weight_loss":
		return 78 + float64(idx%3)*3
	case "muscle_gain":
		return 2 + float64(idx%3)
	case "strength":
		return 80 + float64(idx%4)*10
	case "endurance":
		return float64(3 + idx%2)
	default:
		return float64(6 + idx%6)
	}
}

func goalUnit(goal string) string {
	switch goal {
	case "fat_loss", "weight_loss":
		return "kg"
	case "muscle_gain":
		return "kg lean mass"
	case "strength":
		return "kg"
	case "endurance":
		return "km"
	default:
		return "sessions"
	}
}
