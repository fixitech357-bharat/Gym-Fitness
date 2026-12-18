package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	emailRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	hexRe   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	slugRe  = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9\-]{1,38}[a-z0-9])$`)
)

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func validEmail(e string) bool { return emailRe.MatchString(e) }

func validPassword(p string) bool {
	if len(p) < 8 || len(p) > 72 {
		return false
	}
	hasLetter, hasDigit := false, false
	for _, c := range p {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
			hasLetter = true
		case c >= '0' && c <= '9':
			hasDigit = true
		}
	}
	return hasLetter && hasDigit
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 40 {
		out = strings.Trim(out[:40], "-")
	}
	return out
}

func validSlug(s string) bool {
	if len(s) < 3 || len(s) > 40 || !slugRe.MatchString(s) {
		return false
	}
	reserved := map[string]bool{"app": true, "admin": true, "api": true, "www": true, "login": true, "signup": true, "partner": true, "gym": true, "checkout": true, "mail": true, "support": true}
	return !reserved[s]
}

func validHexColor(c string) bool { return hexRe.MatchString(c) }

func chiURLParam(r *http.Request, key string) string { return chi.URLParam(r, key) }

func parseUUID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(s))
	if err != nil {
		return uuid.Nil, fail(400, "Invalid identifier.")
	}
	return id, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func calcBMI(weightKg, heightCm float64) float64 {
	if weightKg <= 0 || heightCm <= 0 {
		return 0
	}
	m := heightCm / 100
	return round2(weightKg / (m * m))
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func invoiceNumber(prefix string) string {
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().Format("200601"), strings.ToUpper(randomHex(3)))
}

func ptr[T any](v T) *T { return &v }

func bcryptHash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func valOr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func dateOnly(t time.Time) string { return t.Format("2006-01-02") }

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fail(400, "Invalid date. Use YYYY-MM-DD.")
	}
	return t, nil
}

func daysBetween(a, b time.Time) int {
	return int(b.Sub(a).Hours() / 24)
}

func addMonths(d time.Time, months int) time.Time {
	return d.AddDate(0, months, 0)
}

func bmiCategory(bmi float64) string {
	switch {
	case bmi <= 0:
		return "Unknown"
	case bmi < 18.5:
		return "Underweight"
	case bmi < 25:
		return "Normal"
	case bmi < 30:
		return "Overweight"
	default:
		return "Obese"
	}
}
