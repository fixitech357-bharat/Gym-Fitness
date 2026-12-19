package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"journeyfit/api/internal/config"
	"journeyfit/api/internal/db"
)

type Server struct {
	cfg        config.Config
	db         *db.Pools
	jwtSecret  []byte
	httpClient *http.Client
	jobMu      sync.Mutex
}

func New(cfg config.Config, pools *db.Pools) *Server {
	return &Server{
		cfg:        cfg,
		db:         pools,
		jwtSecret:  []byte(cfg.JWTSecret),
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.allowedOrigins(),
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Tenant-Slug", "X-Gym-Slug"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status := "ok"
		code := http.StatusOK
		if err := s.db.Admin.Ping(ctx); err != nil {
			status, code = "degraded", http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]any{"status": status, "service": "journeyfit-api", "time": time.Now().UTC()})
	})

	// Uploaded logos are served through the Next.js proxy at /api/backend/uploads/...
	fileServer := http.StripPrefix("/api/uploads/", http.FileServer(http.Dir(s.cfg.UploadDir)))
	r.Handle("/api/uploads/*", fileServer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/public/plans", s.handlePublicPlans)
		r.Get("/public/resolve", s.handlePublicResolve)
		r.Get("/public/gym/{slug}", s.handlePublicGym)
		r.Post("/public/gym/{slug}/join", s.handlePublicJoin)
		r.Get("/public/gym/{slug}/check-email", s.handlePublicCheckEmail)

		r.Post("/auth/register", s.handleRegister)
		r.Post("/auth/register-gym", s.handleRegisterGym)
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)
		r.Get("/auth/slug-available", s.handleSlugAvailable)

		r.Group(func(r chi.Router) {
			r.Use(s.authMiddleware)
			r.Get("/auth/me", s.handleMe)
			r.Post("/auth/change-password", s.handleChangePassword)
			r.Patch("/auth/profile", s.handleUpdateBasicProfile)

			r.Get("/notifications", s.handleListNotifications)
			r.Post("/notifications/{id}/read", s.handleReadNotification)
			r.Post("/notifications/read-all", s.handleReadAllNotifications)

			r.Get("/payments/invoices/{id}", s.handleGetInvoice)
			r.Post("/payments/invoices/{id}/pay", s.handlePayInvoice)

			// Member food library & workout guide read endpoints
			r.Get("/food-library/meta", s.handleFoodLibraryMeta)
			r.Get("/food-library/foods", s.handleFoodLibraryList)
			r.Get("/food-library/foods/{slug}", s.handleFoodLibraryDetail)
			r.Get("/food-library/highlights", s.handleFoodLibraryHighlights)
			r.Get("/workout-guide", s.handleWorkoutGuide)

			// Member / D2C portal APIs
			r.Route("/me", func(r chi.Router) {
				r.Get("/dashboard", s.handleMemberDashboard)
				r.Get("/profile", s.handleGetProfile)
				r.Patch("/profile", s.handleUpdateProfile)
				r.Get("/export", s.handleExportMyData)
				r.Delete("/account", s.handleDeleteAccount)

				r.Get("/measurements", s.handleListMeasurements)
				r.Post("/measurements", s.handleAddMeasurement)

				r.Get("/goals", s.handleListGoals)
				r.Post("/goals", s.handleCreateGoal)
				r.Patch("/goals/{id}", s.handleUpdateGoal)
				r.Delete("/goals/{id}", s.handleDeleteGoal)

				r.Get("/workouts", s.handleMyWorkouts)
				r.Post("/workout-plans", s.handleCreateMyPlan)
				r.Post("/workout-plans/from-template", s.handleCreatePlanFromTemplate)
				r.Patch("/workout-plans/{id}", s.handleUpdateMyPlan)
				r.Delete("/workout-plans/{id}", s.handleDeleteMyPlan)
				r.Post("/workout-plans/{id}/days", s.handleAddMyPlanDay)
				r.Patch("/plan-days/{id}", s.handleUpdateMyPlanDay)
				r.Delete("/plan-days/{id}", s.handleDeleteMyPlanDay)
				r.Post("/plan-days/{id}/exercises", s.handleAddMyPlanExercise)
				r.Delete("/plan-exercises/{id}", s.handleDeleteMyPlanExercise)
				r.Post("/workout-logs", s.handleCreateWorkoutLog)
				r.Get("/workout-logs", s.handleListWorkoutLogs)

				r.Get("/nutrition", s.handleMyNutrition)
				r.Post("/nutrition/logs", s.handleAddNutritionLog)
				r.Delete("/nutrition/logs/{id}", s.handleDeleteNutritionLog)
				r.Post("/nutrition/photo", s.handleUploadMealPhoto)
				r.Get("/nutrition/history", s.handleNutritionHistory)
				r.Get("/leaderboard", s.handleLeaderboard)
				r.Post("/hydration", s.handleAddHydration)
				r.Post("/activity", s.handleUpsertActivity)
				r.Get("/activity", s.handleGetActivity)
				r.Get("/assessments", s.handleListAssessments)
				r.Post("/assessments", s.handleCreateAssessment)

				r.Get("/messages", s.handleMyMessages)
				r.Post("/messages", s.handleSendMyMessage)
				r.Get("/content", s.handleListContent)
				r.Get("/content/{slug}", s.handleGetContent)
				r.Get("/messages/threads", s.handleMyMessageThreads)

				r.Get("/subscription", s.handleMySubscription)
				r.Post("/subscription/checkout", s.handleMySubscriptionCheckout)
			})

			// Gym workspace APIs (tenant staff)
			r.Route("/gym", func(r chi.Router) {
				r.Use(s.tenantMiddleware)
				r.Use(s.requireStaff)

				r.Get("/dashboard", s.requirePerm("gym.dashboard.view", s.handleGymDashboard))
				r.Get("/dashboard/trainer", s.requirePerm("gym.dashboard.view", s.handleTrainerDashboard))

				r.Route("/members", func(r chi.Router) {
					r.Get("/", s.requirePerm("clients.view_all", "clients.view_branch", "clients.view_assigned", s.handleListMembers))
					r.Post("/", s.requirePerm("clients.manage", s.handleCreateMember))
					r.Get("/{id}", s.requirePerm("clients.view_all", "clients.view_branch", "clients.view_assigned", s.handleGetMember))
					r.Patch("/{id}", s.requirePerm("clients.manage", s.handleUpdateMember))
					r.Delete("/{id}", s.requirePerm("clients.manage", s.handleDeleteMember))
					r.Post("/{id}/measurements", s.requirePerm("clients.measurements.manage", s.handleStaffAddMeasurement))
					r.Post("/{id}/checkin", s.requirePerm("attendance.manage", s.handleStaffCheckin))
					r.Post("/{id}/memberships", s.requirePerm("memberships.manage", s.handleCreateMembership))
					r.Post("/{id}/memberships/{mid}/freeze", s.requirePerm("memberships.manage", s.handleFreezeMembership))
					r.Post("/{id}/memberships/{mid}/cancel", s.requirePerm("memberships.manage", s.handleCancelMembership))
					r.Patch("/{id}/trainer", s.requirePerm("clients.manage", "trainers.manage", s.handleAssignMemberTrainer))
					r.Post("/{id}/workout-plans/{pid}/assign", s.requirePerm("workouts.assign", s.handleAssignWorkoutPlan))
					r.Post("/{id}/workout-plans/{pid}/unassign", s.requirePerm("workouts.assign", s.handleUnassignWorkoutPlan))
					r.Post("/{id}/diet-plans/{pid}/assign", s.requirePerm("nutrition.assign", s.handleAssignDietPlan))
					r.Post("/{id}/diet-plans/{pid}/unassign", s.requirePerm("nutrition.assign", s.handleUnassignDietPlan))
					r.Post("/{id}/feedback", s.requirePerm("workouts.assign", "workouts.view", s.handleWorkoutFeedback))
					r.Get("/{id}/messages", s.requirePerm("messages.use", s.handleStaffMemberMessages))
					r.Post("/{id}/messages", s.requirePerm("messages.use", s.handleStaffSendMemberMessage))
					r.Post("/{id}/notes", s.requirePerm("clients.manage", s.handleAddMemberNote))
				})

				r.Get("/trainers", s.requirePerm("trainers.view", "trainers.manage", "clients.view_all", s.handleListTrainers))
				r.Post("/trainers", s.requirePerm("trainers.manage", s.handleCreateTrainer))
				r.Patch("/trainers/{id}", s.requirePerm("trainers.manage", s.handleUpdateTrainer))
				r.Delete("/trainers/{id}", s.requirePerm("trainers.manage", s.handleDeactivateTrainer))

				r.Get("/staff", s.requirePerm("gym.staff.manage", "gym.settings.view", s.handleListStaff))
				r.Post("/staff", s.requirePerm("gym.staff.manage", s.handleCreateStaff))
				r.Patch("/staff/{id}/status", s.requirePerm("gym.staff.manage", s.handleStaffStatus))

				r.Get("/branches", s.requirePerm("gym.settings.view", "gym.branches.manage", "clients.view_all", s.handleListBranches))
				r.Post("/branches", s.requirePerm("gym.branches.manage", s.handleCreateBranch))
				r.Patch("/branches/{id}", s.requirePerm("gym.branches.manage", s.handleUpdateBranch))
				r.Delete("/branches/{id}", s.requirePerm("gym.branches.manage", s.handleDeleteBranch))

				r.Get("/membership-plans", s.requirePerm("gym.settings.view", "memberships.manage", s.handleListMembershipPlans))
				r.Post("/membership-plans", s.requirePerm("memberships.manage", "gym.settings.manage", s.handleCreateMembershipPlan))
				r.Patch("/membership-plans/{id}", s.requirePerm("memberships.manage", "gym.settings.manage", s.handleUpdateMembershipPlan))
				r.Delete("/membership-plans/{id}", s.requirePerm("memberships.manage", "gym.settings.manage", s.handleDeleteMembershipPlan))

				r.Get("/offers", s.requirePerm("gym.offers.manage", "payments.manage", s.handleListOffers))
				r.Post("/offers", s.requirePerm("gym.offers.manage", s.handleCreateOffer))
				r.Patch("/offers/{id}", s.requirePerm("gym.offers.manage", s.handleUpdateOffer))
				r.Delete("/offers/{id}", s.requirePerm("gym.offers.manage", s.handleDeleteOffer))

				r.Get("/exercises", s.requirePerm("workouts.view", s.handleListExercises))
				r.Post("/exercises", s.requirePerm("workouts.manage", s.handleCreateExercise))

				r.Get("/workout-plans", s.requirePerm("workouts.view", s.handleListWorkoutPlans))
				r.Post("/workout-plans", s.requirePerm("workouts.manage", s.handleCreateWorkoutPlan))
				r.Get("/workout-plans/{id}", s.requirePerm("workouts.view", s.handleGetWorkoutPlan))
				r.Patch("/workout-plans/{id}", s.requirePerm("workouts.manage", s.handleUpdateWorkoutPlan))
				r.Delete("/workout-plans/{id}", s.requirePerm("workouts.manage", s.handleDeleteWorkoutPlan))
				r.Post("/workout-plans/{id}/days", s.requirePerm("workouts.manage", s.handleAddWorkoutDay))
				r.Patch("/workout-days/{id}", s.requirePerm("workouts.manage", s.handleUpdateWorkoutDay))
				r.Delete("/workout-days/{id}", s.requirePerm("workouts.manage", s.handleDeleteWorkoutDay))
				r.Post("/workout-days/{id}/exercises", s.requirePerm("workouts.manage", s.handleAddWorkoutExercise))
				r.Delete("/workout-exercises/{id}", s.requirePerm("workouts.manage", s.handleDeleteWorkoutExercise))

				r.Get("/diet-plans", s.requirePerm("nutrition.view", s.handleListDietPlans))
				r.Post("/diet-plans", s.requirePerm("nutrition.manage", s.handleCreateDietPlan))
				r.Get("/diet-plans/{id}", s.requirePerm("nutrition.view", s.handleGetDietPlan))
				r.Patch("/diet-plans/{id}", s.requirePerm("nutrition.manage", s.handleUpdateDietPlan))
				r.Delete("/diet-plans/{id}", s.requirePerm("nutrition.manage", s.handleDeleteDietPlan))
				r.Post("/diet-plans/{id}/meals", s.requirePerm("nutrition.manage", s.handleAddDietMeal))
				r.Delete("/diet-meals/{id}", s.requirePerm("nutrition.manage", s.handleDeleteDietMeal))

				r.Get("/messages/threads", s.requirePerm("messages.use", s.handleStaffThreads))
				r.Get("/reports", s.requirePerm("reports.view", s.handleReports))
				r.Post("/announcements", s.requirePerm("notifications.use", s.handleCreateAnnouncement))

				r.Get("/settings", s.requirePerm("gym.settings.view", s.handleGetSettings))
				r.Patch("/settings/profile", s.requirePerm("gym.settings.manage", s.handleUpdateGymProfile))
				r.Patch("/settings/branding", s.requirePerm("gym.branding.manage", s.handleUpdateBranding))
				r.Post("/settings/logo", s.requirePerm("gym.branding.manage", s.handleUploadLogo))
				r.Get("/settings/domains", s.requirePerm("gym.domains.manage", "gym.settings.view", s.handleListDomains))
				r.Post("/settings/domains", s.requirePerm("gym.domains.manage", s.handleAddDomain))
				r.Post("/settings/domains/{id}/verify", s.requirePerm("gym.domains.manage", s.handleVerifyDomain))
				r.Delete("/settings/domains/{id}", s.requirePerm("gym.domains.manage", s.handleDeleteDomain))
				r.Get("/settings/subscription", s.requirePerm("gym.subscription.manage", "gym.settings.view", s.handleGetGymSubscription))
				r.Post("/settings/subscription/checkout", s.requirePerm("gym.subscription.manage", s.handleGymSubscriptionCheckout))
			})

			// Central Super Admin APIs
			r.Route("/admin", func(r chi.Router) {
				r.Use(s.platformMiddleware)
				r.Get("/overview", s.requirePlatformPerm("platform.overview", s.handleAdminOverview))
				r.Get("/tenants", s.requirePlatformPerm("platform.tenants.manage", s.handleAdminListTenants))
				r.Post("/tenants", s.requirePlatformPerm("platform.tenants.manage", s.handleAdminCreateTenant))
				r.Get("/tenants/{id}", s.requirePlatformPerm("platform.tenants.manage", s.handleAdminGetTenant))
				r.Patch("/tenants/{id}/status", s.requirePlatformPerm("platform.tenants.manage", s.handleAdminTenantStatus))
				r.Get("/users", s.requirePlatformPerm("platform.users.manage", s.handleAdminListUsers))
				r.Get("/users/{id}", s.requirePlatformPerm("platform.users.manage", "platform.support.manage", s.handleAdminGetUser))
				r.Get("/users/{id}/progress", s.requirePlatformPerm("platform.users.manage", "platform.support.manage", s.handleAdminGetUserProgress))
				r.Patch("/users/{id}/status", s.requirePlatformPerm("platform.users.manage", s.handleAdminUserStatus))
				r.Get("/subscriptions", s.requirePlatformPerm("platform.subscriptions.manage", "platform.billing.manage", "platform.analytics.view", s.handleAdminListSubscriptions))
				r.Patch("/subscriptions/{id}/status", s.requirePlatformPerm("platform.subscriptions.manage", s.handleAdminSubscriptionStatus))
				r.Get("/plans", s.requirePlatformPerm("platform.plans.manage", "platform.analytics.view", s.handleAdminListPlans))
				r.Post("/plans", s.requirePlatformPerm("platform.plans.manage", s.handleAdminCreatePlan))
				r.Patch("/plans/{id}", s.requirePlatformPerm("platform.plans.manage", s.handleAdminUpdatePlan))
				r.Get("/analytics", s.requirePlatformPerm("platform.analytics.view", s.handleAdminAnalytics))
				r.Get("/audit-logs", s.requirePlatformPerm("platform.audit.view", s.handleAdminAuditLogs))
				r.Get("/settings", s.requirePlatformPerm("platform.overview", s.handleAdminSettings))
				r.Patch("/feature-flags/{id}", s.requirePlatformPerm("platform.settings.manage", s.handleAdminToggleFlag))
				r.Post("/notifications/broadcast", s.requirePlatformPerm("platform.settings.manage", s.handleAdminBroadcast))
				r.Post("/jobs/run", s.requirePlatformPerm("platform.overview", s.handleAdminRunJobs))
				// Food library administration
				r.Get("/food-library/items", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodLibraryItems))
				r.Post("/food-library/categories", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodCategoryCreate))
				r.Patch("/food-library/categories/{id}", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodCategoryUpdate))
				r.Delete("/food-library/categories/{id}", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodCategoryDelete))
				r.Post("/food-library/foods", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodCreate))
				r.Patch("/food-library/foods/{id}", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodUpdate))
				r.Delete("/food-library/foods/{id}", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodDelete))
				r.Post("/food-library/foods/{id}/verify", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodVerify))
				r.Post("/food-library/foods/{id}/image", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodImage))
				r.Post("/food-library/foods/{id}/servings", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodServingAdd))
				r.Delete("/food-library/servings/{id}", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodServingDelete))
				r.Post("/food-library/import", s.requirePlatformPerm("platform.settings.manage", "platform.overview", s.handleAdminFoodImport))
				r.Get("/support-tickets", s.requirePlatformPerm("platform.support.manage", s.handleAdminListTickets))
				r.Patch("/support-tickets/{id}", s.requirePlatformPerm("platform.support.manage", s.handleAdminUpdateTicket))
			})
		})
	})
	return r
}

func (s *Server) allowedOrigins() []string {
	origins := []string{s.cfg.WebURL, "http://localhost:3000", "http://127.0.0.1:3000"}
	origins = append(origins, s.cfg.AllowedOrigins...)
	return origins
}

// ---------- errors + JSON helpers ----------

type appError struct {
	Status int
	Msg    string
}

func (e *appError) Error() string { return e.Msg }

func fail(status int, msg string) error { return &appError{Status: status, Msg: msg} }

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	var ae *appError
	if errors.As(err, &ae) {
		writeJSON(w, ae.Status, map[string]any{"error": ae.Msg})
		return
	}
	log.Printf("internal error: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "Something went wrong. Please try again."})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fail(http.StatusBadRequest, "Invalid request body")
	}
	return nil
}

func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.TrimSpace(strings.Split(ip, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ---------- context + JWT ----------

type ctxKey string

const (
	ctxUser          ctxKey = "user"
	ctxTenant        ctxKey = "tenant"
	ctxPlatformPerms ctxKey = "platform_perms"
	ctxPlatformRoles ctxKey = "platform_roles"
)

type AuthUser struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Phone     string    `json:"phone,omitempty"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Status    string    `json:"status"`
}

type TenantContext struct {
	TenantID        uuid.UUID
	Slug            string
	Name            string
	Status          string
	PrimaryColor    string
	SecondaryColor  string
	AccentColor     string
	LogoURL         string
	RoleCodes       []string
	Permissions     []string
	permSet         map[string]bool
	BranchID        *uuid.UUID
	IsPlatformAdmin bool
}

func (t *TenantContext) can(perm string) bool { return t != nil && t.permSet[perm] }

type claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (s *Server) issueToken(u AuthUser) (string, error) {
	now := time.Now()
	c := claims{
		Email: u.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			Issuer:    "journeyfit",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.jwtSecret)
}

func (s *Server) setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "jfd_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.CookieSecure,
		MaxAge:   7 * 24 * 3600,
	})
}

func (s *Server) clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: "jfd_token", Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.cfg.CookieSecure, MaxAge: -1,
	})
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie("jfd_token"); err == nil {
			token = c.Value
		}
		if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
			token = strings.TrimPrefix(h, "Bearer ")
		}
		if token == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Please log in to continue."})
			return
		}
		parsed, err := jwt.ParseWithClaims(token, &claims{}, func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return s.jwtSecret, nil
		})
		if err != nil || !parsed.Valid {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Your session has expired. Please log in again."})
			return
		}
		cl, ok := parsed.Claims.(*claims)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Invalid session."})
			return
		}
		uid, err := uuid.Parse(cl.Subject)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Invalid session."})
			return
		}
		var u AuthUser
		err = s.db.Admin.QueryRow(r.Context(), `SELECT id, email, full_name, COALESCE(phone,''), COALESCE(avatar_url,''), status
			FROM platform.users WHERE id=$1 AND deleted_at IS NULL`, uid).Scan(&u.ID, &u.Email, &u.FullName, &u.Phone, &u.AvatarURL, &u.Status)
		if err != nil || u.Status != "active" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "This account is not active."})
			return
		}
		ctx := context.WithValue(r.Context(), ctxUser, &u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userFrom(ctx context.Context) *AuthUser {
	u, _ := ctx.Value(ctxUser).(*AuthUser)
	return u
}

func tenantFrom(ctx context.Context) *TenantContext {
	t, _ := ctx.Value(ctxTenant).(*TenantContext)
	return t
}

func (s *Server) txAuth(r *http.Request, tenantID *uuid.UUID) db.TxAuth {
	u := userFrom(r.Context())
	return db.TxAuth{UserID: u.ID, TenantID: tenantID}
}

func (s *Server) staffTxAuth(r *http.Request) db.TxAuth {
	u := userFrom(r.Context())
	t := tenantFrom(r.Context())
	tid := t.TenantID
	return db.TxAuth{UserID: u.ID, TenantID: &tid, IsStaff: t.can("gym.dashboard.view") || len(t.Permissions) > 0}
}

func (s *Server) platformMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r.Context())
		rows, err := s.db.Admin.Query(r.Context(), `SELECT r.code, r.name FROM platform.user_roles ur
			JOIN platform.roles r ON r.id = ur.role_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.scope='platform'`, u.ID)
		if err != nil {
			writeErr(w, err)
			return
		}
		defer rows.Close()
		var roles []string
		var roleNames []string
		for rows.Next() {
			var code, name string
			if err := rows.Scan(&code, &name); err != nil {
				writeErr(w, err)
				return
			}
			roles = append(roles, code)
			roleNames = append(roleNames, name)
		}
		if len(roles) == 0 {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Platform administrator access is required."})
			return
		}
		permRows, err := s.db.Admin.Query(r.Context(), `SELECT DISTINCT p.code FROM platform.user_roles ur
			JOIN platform.role_permissions rp ON rp.role_id = ur.role_id
			JOIN platform.permissions p ON p.id = rp.permission_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL`, u.ID)
		if err != nil {
			writeErr(w, err)
			return
		}
		defer permRows.Close()
		perms := []string{}
		for permRows.Next() {
			var c string
			if err := permRows.Scan(&c); err != nil {
				writeErr(w, err)
				return
			}
			perms = append(perms, c)
		}
		ctx := context.WithValue(r.Context(), ctxPlatformPerms, perms)
		ctx = context.WithValue(ctx, ctxPlatformRoles, roleNames)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requirePlatformPerm accepts any number of permission codes followed by the
// handler (route definitions read naturally as requirePlatformPerm("perm", handler)).
func (s *Server) requirePlatformPerm(args ...any) http.HandlerFunc {
	var next http.HandlerFunc
	var perms []string
	for _, a := range args {
		switch v := a.(type) {
		case string:
			perms = append(perms, v)
		case http.HandlerFunc:
			next = v
		case func(http.ResponseWriter, *http.Request):
			next = http.HandlerFunc(v)
		}
	}
	return func(w http.ResponseWriter, r *http.Request) {
		have, _ := r.Context().Value(ctxPlatformPerms).([]string)
		for _, need := range perms {
			for _, p := range have {
				if p == need {
					next(w, r)
					return
				}
			}
		}
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "You do not have permission to do this."})
	}
}

func (s *Server) tenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r.Context())
		slug := strings.TrimSpace(r.Header.Get("X-Tenant-Slug"))
		if slug == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "X-Tenant-Slug header is required."})
			return
		}
		var tc TenantContext
		err := s.db.Admin.QueryRow(r.Context(), `SELECT t.id, t.name, t.slug, t.status,
				COALESCE(b.primary_color,'#6FCF3F'), COALESCE(b.secondary_color,'#0B1220'), COALESCE(b.accent_color,'#22C55E'), COALESCE(b.logo_url,'')
			FROM platform.tenants t LEFT JOIN platform.branding_settings b ON b.tenant_id=t.id
			WHERE t.slug=$1 AND t.deleted_at IS NULL`, slug).Scan(&tc.TenantID, &tc.Name, &tc.Slug, &tc.Status,
			&tc.PrimaryColor, &tc.SecondaryColor, &tc.AccentColor, &tc.LogoURL)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "Gym workspace not found."})
			return
		}
		// Platform admins can inspect any gym workspace (read-only still guarded by perms).
		var isPlatformAdmin bool
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(
			SELECT 1 FROM platform.user_roles ur JOIN platform.roles r ON r.id=ur.role_id
			WHERE ur.user_id=$1 AND ur.tenant_id IS NULL AND r.code IN ('super_admin','platform_admin'))`, u.ID).Scan(&isPlatformAdmin)
		tc.IsPlatformAdmin = isPlatformAdmin
		if !isPlatformAdmin && (tc.Status == "suspended" || tc.Status == "inactive") {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "This gym workspace is " + tc.Status + ". Contact the platform administrator."})
			return
		}

		rows, err := s.db.Admin.Query(r.Context(), `SELECT r.code, ur.branch_id FROM platform.user_roles ur
			JOIN platform.roles r ON r.id=ur.role_id
			WHERE ur.user_id=$1 AND ur.tenant_id=$2`, u.ID, tc.TenantID)
		if err != nil {
			writeErr(w, err)
			return
		}
		for rows.Next() {
			var code string
			var branchID *uuid.UUID
			if err := rows.Scan(&code, &branchID); err != nil {
				rows.Close()
				writeErr(w, err)
				return
			}
			tc.RoleCodes = append(tc.RoleCodes, code)
			if tc.BranchID == nil && branchID != nil {
				tc.BranchID = branchID
			}
		}
		rows.Close()
		if len(tc.RoleCodes) == 0 && isPlatformAdmin {
			tc.RoleCodes = []string{"platform_admin"}
		}
		if len(tc.RoleCodes) == 0 {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "You do not have access to this gym workspace."})
			return
		}

		tc.permSet = map[string]bool{}
		permRows, err := s.db.Admin.Query(r.Context(), `SELECT DISTINCT p.code FROM platform.permissions p
			WHERE ($1 AND p.code IN ('platform.overview','platform.tenants.manage','platform.users.manage','platform.billing.manage','platform.audit.view'))
			OR p.id IN (
				SELECT rp.permission_id FROM platform.role_permissions rp
				JOIN platform.roles r ON r.id=rp.role_id
				JOIN platform.user_roles ur ON ur.role_id=r.id
				WHERE ur.user_id=$2 AND ur.tenant_id=$3
			)`, isPlatformAdmin, u.ID, tc.TenantID)
		if err != nil {
			writeErr(w, err)
			return
		}
		for permRows.Next() {
			var c string
			if err := permRows.Scan(&c); err != nil {
				permRows.Close()
				writeErr(w, err)
				return
			}
			tc.Permissions = append(tc.Permissions, c)
			tc.permSet[c] = true
		}
		permRows.Close()
		// A platform admin inspecting a gym gets tenant-level operational view perms for support.
		if isPlatformAdmin {
			for _, p := range []string{"gym.dashboard.view", "gym.settings.view", "clients.view_all", "clients.health.view", "trainers.view", "workouts.view", "nutrition.view", "reports.view", "messages.use", "notifications.use", "attendance.manage", "membership.manage", "memberships.manage", "payments.manage"} {
				tc.permSet[p] = true
			}
		}
		ctx := context.WithValue(r.Context(), ctxTenant, &tc)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) requireStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tc := tenantFrom(r.Context())
		if tc == nil || !(tc.permSet["gym.dashboard.view"] || tc.permSet["clients.view_all"] || tc.permSet["clients.view_branch"] || tc.permSet["clients.view_assigned"]) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Gym staff access is required."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requirePerm accepts one or more permission codes followed by the handler.
// Any one of the listed permissions grants access.
func (s *Server) requirePerm(args ...any) http.HandlerFunc {
	if len(args) < 2 {
		panic("requirePerm needs at least one permission and a handler")
	}
	var next http.HandlerFunc
	switch h := args[len(args)-1].(type) {
	case http.HandlerFunc:
		next = h
	case func(http.ResponseWriter, *http.Request):
		next = http.HandlerFunc(h)
	default:
		panic("requirePerm: last argument must be a handler")
	}
	perms := make([]string, 0, len(args)-1)
	for _, a := range args[:len(args)-1] {
		perms = append(perms, a.(string))
	}
	return s.requirePermList(perms, next)
}

func (s *Server) requirePermList(perms []string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tc := tenantFrom(r.Context())
		for _, p := range perms {
			if tc != nil && tc.permSet[p] {
				next(w, r)
				return
			}
		}
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "You do not have permission to do this."})
		return
	}
}

// requirePerm supports "a", "b" style calls through a variadic wrapper used by routes.
func (s *Server) requirePerms(perms []string, next http.HandlerFunc) http.HandlerFunc {
	return s.requirePermList(perms, next)
}
