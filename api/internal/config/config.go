package config

import (
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Host              string
	Env               string
	Port              string
	DatabaseURL       string
	AdminDatabaseURL  string
	JWTSecret         string
	WebURL            string
	RootDomain        string
	UploadDir         string
	AutoMigrate       bool
	CookieSecure      bool
	RazorpayKeyID     string
	RazorpayKeySecret string
	SMTPHost          string
	SMTPPort          string
	SMTPUser          string
	SMTPPass          string
	SMTPFrom          string
	AllowedOrigins    []string
	// AppDBRole is the restricted database role used for RLS-scoped queries.
	// Defaults to the username inside DATABASE_URL (journeyfit_app locally).
	AppDBRole string
	// Optional Cloudinary image storage. When empty, logos are stored on local disk.
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	CloudinaryFolder    string
}

func Load() Config {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	host := get("HOST", "127.0.0.1")
	env := get("APP_ENV", "development")
	port := get("PORT", "8090")
	if port == "0" {
		// Some sandboxes export PORT=0; bind to our explicit API port instead.
		port = "8090"
	}
	databaseURL := get("DATABASE_URL", "postgres://journeyfit_app:journeyfit_dev_password@127.0.0.1:5432/journeyfitdaily?sslmode=disable")
	appRole := strings.TrimSpace(os.Getenv("APP_DB_ROLE"))
	if appRole == "" {
		appRole = "journeyfit_app"
		if u, err := url.Parse(databaseURL); err == nil && u.User != nil {
			if uname := u.User.Username(); uname != "" {
				appRole = uname
			}
		}
	}
	c := Config{
		Host:                host,
		Env:                 env,
		Port:                port,
		AppDBRole:           appRole,
		CloudinaryCloudName: strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryAPIKey:    strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinaryAPISecret: strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
		CloudinaryFolder:    get("CLOUDINARY_FOLDER", "journeyfitdaily"),
		DatabaseURL:         databaseURL,
		AdminDatabaseURL:    get("ADMIN_DATABASE_URL", "postgres://postgres:postgres@127.0.0.1:5432/journeyfitdaily?sslmode=disable"),
		JWTSecret:           get("JWT_SECRET", "dev-only-change-this-secret-in-production-9f2c7a1b"),
		WebURL:              strings.TrimRight(get("WEB_URL", "http://localhost:3000"), "/"),
		RootDomain:          get("ROOT_DOMAIN", "localhost"),
		UploadDir:           get("UPLOAD_DIR", "uploads"),
		AutoMigrate:         get("AUTO_MIGRATE", "true") == "true",
		CookieSecure:        get("COOKIE_SECURE", "false") == "true",
		RazorpayKeyID:       os.Getenv("RAZORPAY_KEY_ID"),
		RazorpayKeySecret:   os.Getenv("RAZORPAY_KEY_SECRET"),
		SMTPHost:            os.Getenv("SMTP_HOST"),
		SMTPPort:            get("SMTP_PORT", "587"),
		SMTPUser:            os.Getenv("SMTP_USER"),
		SMTPPass:            os.Getenv("SMTP_PASS"),
		SMTPFrom:            get("SMTP_FROM", "JourneyFitDaily <no-reply@journeyfitdaily.local>"),
	}
	for _, o := range strings.Split(get("ALLOWED_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.AllowedOrigins = append(c.AllowedOrigins, o)
		}
	}
	return c
}

func (c Config) RazorpayConfigured() bool {
	return c.RazorpayKeyID != "" && c.RazorpayKeySecret != ""
}

func (c Config) CloudinaryConfigured() bool {
	return c.CloudinaryCloudName != "" && c.CloudinaryAPIKey != "" && c.CloudinaryAPISecret != ""
}

func (c Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.SMTPUser != "" && c.SMTPPass != ""
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
