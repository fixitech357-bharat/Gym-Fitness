package httpapi

import (
	"encoding/json"
	"time"
)

type Plan struct {
	ID             string   `json:"id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Audience       string   `json:"audience"`
	Description    string   `json:"description"`
	PriceMonthly   float64  `json:"price_monthly"`
	PriceQuarterly float64  `json:"price_quarterly"`
	PriceYearly    float64  `json:"price_yearly"`
	TrialDays      int      `json:"trial_days"`
	Features       []string `json:"features"`
	MaxClients     *int     `json:"max_clients"`
	MaxTrainers    *int     `json:"max_trainers"`
	MaxBranches    *int     `json:"max_branches"`
	IsActive       bool     `json:"is_active"`
	SortOrder      int      `json:"sort_order"`
	Subscribers    int      `json:"subscribers,omitempty"`
}

func parseFeatures(raw []byte) []string {
	out := []string{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func parseJSONMap(raw []byte) map[string]any {
	out := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func parseJSONArray(raw []byte) []any {
	out := []any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

type MeasurementRow struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id,omitempty"`
	ClientID     string    `json:"client_id,omitempty"`
	WeightKG     *float64  `json:"weight_kg"`
	HeightCM     *float64  `json:"height_cm"`
	BodyFatPct   *float64  `json:"body_fat_pct"`
	MuscleMassKG *float64  `json:"muscle_mass_kg"`
	WaistCM      *float64  `json:"waist_cm"`
	ChestCM      *float64  `json:"chest_cm"`
	HipCM        *float64  `json:"hip_cm"`
	ArmCM        *float64  `json:"arm_cm"`
	ThighCM      *float64  `json:"thigh_cm"`
	BMI          *float64  `json:"bmi"`
	Notes        string    `json:"notes,omitempty"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type WorkoutLogRow struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id,omitempty"`
	ClientID        string    `json:"client_id,omitempty"`
	PlanID          string    `json:"plan_id,omitempty"`
	DayID           string    `json:"day_id,omitempty"`
	WorkoutName     string    `json:"workout_name"`
	DurationMins    int       `json:"duration_mins"`
	CaloriesBurned  int       `json:"calories_burned"`
	Exercises       []any     `json:"exercises"`
	Notes           string    `json:"notes,omitempty"`
	TrainerFeedback string    `json:"trainer_feedback,omitempty"`
	CompletedAt     time.Time `json:"completed_at"`
	UserName        string    `json:"user_name,omitempty"`
}

type InvoiceRow struct {
	ID             string     `json:"id"`
	Number         string     `json:"number"`
	TenantID       string     `json:"tenant_id,omitempty"`
	UserID         string     `json:"user_id,omitempty"`
	SubscriptionID string     `json:"subscription_id,omitempty"`
	ReferenceType  string     `json:"reference_type"`
	ReferenceID    string     `json:"reference_id,omitempty"`
	Description    string     `json:"description"`
	LineItems      []any      `json:"line_items"`
	Subtotal       float64    `json:"subtotal"`
	Discount       float64    `json:"discount"`
	Tax            float64    `json:"tax"`
	Total          float64    `json:"total"`
	Status         string     `json:"status"`
	DueDate        string     `json:"due_date"`
	IssuedAt       time.Time  `json:"issued_at"`
	PaidAt         *time.Time `json:"paid_at"`
	PaymentMethod  string     `json:"payment_method,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	PayerName      string     `json:"payer_name,omitempty"`
	PayerEmail     string     `json:"payer_email,omitempty"`
	GymName        string     `json:"gym_name,omitempty"`
}

type NotificationRow struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id,omitempty"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Link      string    `json:"link,omitempty"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
