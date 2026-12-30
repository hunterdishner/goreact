package config

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/sethvargo/go-envconfig"
)

// Config holds environment-driven settings for sillplate.
type Config struct {
	AppPort     string `env:"APP_PORT,required"`
	UIPort      string `env:"UI_PORT,required"`
	AppBaseURL  string `env:"APP_BASE_URL,required"`
	UIBaseURL   string `env:"UI_BASE_URL,required"`
	CORSOrigins string `env:"CORS_ORIGINS,required"`

	CookieSecure bool   `env:"COOKIE_SECURE,default=true"`
	EnableHSTS   bool   `env:"ENABLE_HSTS,default=true"`
	CSPHeader    string `env:"CSP_HEADER"`

	DBHost     string `env:"DB_HOST,default=localhost"`
	DBPort     int    `env:"DB_PORT,default=5432"`
	DBUser     string `env:"DB_USER,required"`
	DBPassword string `env:"DB_PASSWORD"`
	DBName     string `env:"DB_NAME,required"`
	DBSSLMode  string `env:"DB_SSLMODE,default=disable"`

	MigrateDBUser     string `env:"MIGRATE_DB_USER"`
	MigrateDBPassword string `env:"MIGRATE_DB_PASSWORD"`

	GoogleOAuthClientID     string `env:"GOOGLE_OAUTH_CLIENT_ID,required"`
	GoogleOAuthClientSecret string `env:"GOOGLE_OAUTH_CLIENT_SECRET,required"`
	GoogleOAuthRedirectURL  string `env:"GOOGLE_OAUTH_REDIRECT_URL,required"`

	ResendAPIKey    string `env:"RESEND_API_KEY"`
	ResendFromEmail string `env:"RESEND_FROM_EMAIL"`
	SessionSecret   string `env:"SESSION_SECRET,required"`

	StripePublishableKey  string `env:"STRIPE_PUBLISHABLE_KEY"`
	StripeSecretKey       string `env:"STRIPE_SECRET_KEY"`
	StripeWebhookSecret   string `env:"STRIPE_WEBHOOK_SECRET"`
	StripePriceID         string `env:"STRIPE_PRICE_ID"`
	StripePriceIDYearly   string `env:"STRIPE_PRICE_ID_YEARLY"`
	StripeTrialPeriodDays int    `env:"STRIPE_TRIAL_DAYS,default=0"`

	SpacesEndpoint          string `env:"SPACES_ENDPOINT"`
	SpacesRegion            string `env:"SPACES_REGION"`
	SpacesBucket            string `env:"SPACES_BUCKET"`
	SpacesAccessKey         string `env:"SPACES_ACCESS_KEY"`
	SpacesSecretKey         string `env:"SPACES_SECRET_KEY"`
	SpacesObjectPrefix      string `env:"SPACES_OBJECT_PREFIX,default=dev"`
	SpacesMaxImageBytes     int64  `env:"SPACES_MAX_IMAGE_BYTES,default=10485760"`
	SpacesPresignPutMinutes int    `env:"SPACES_PRESIGN_PUT_MINUTES,default=15"`
	SpacesPresignGetMinutes int    `env:"SPACES_PRESIGN_GET_MINUTES,default=60"`
}

// Load reads configuration from the environment.
func Load(ctx context.Context) (*Config, error) {
	cfg := &Config{}
	if err := envconfig.Process(ctx, cfg); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate checks required values and constraints.
func (c *Config) Validate() error {
	if c.AppPort == "" {
		return fmt.Errorf("APP_PORT is required")
	}
	if c.UIPort == "" {
		return fmt.Errorf("UI_PORT is required")
	}
	if c.DBHost == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.DBPort <= 0 || c.DBPort > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535, got: %d", c.DBPort)
	}
	if c.DBUser == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.DBName == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if c.AppBaseURL == "" {
		return fmt.Errorf("APP_BASE_URL is required")
	}
	if c.UIBaseURL == "" {
		return fmt.Errorf("UI_BASE_URL is required")
	}
	if c.CORSOrigins == "" {
		return fmt.Errorf("CORS_ORIGINS is required")
	}
	if c.GoogleOAuthClientID == "" {
		return fmt.Errorf("GOOGLE_OAUTH_CLIENT_ID is required")
	}
	if c.GoogleOAuthClientSecret == "" {
		return fmt.Errorf("GOOGLE_OAUTH_CLIENT_SECRET is required")
	}
	if c.GoogleOAuthRedirectURL == "" {
		return fmt.Errorf("GOOGLE_OAUTH_REDIRECT_URL is required")
	}
	if len(c.SessionSecret) < 32 {
		return fmt.Errorf("SESSION_SECRET must be at least 32 characters")
	}

	validSSLModes := map[string]bool{
		"disable":     true,
		"require":     true,
		"verify-ca":   true,
		"verify-full": true,
	}
	if !validSSLModes[c.DBSSLMode] {
		return fmt.Errorf("DB_SSLMODE must be one of: disable, require, verify-ca, verify-full, got: %s", c.DBSSLMode)
	}

	return nil
}

// CORSAllowedOrigins returns comma-separated CORS origins as a slice.
func (c *Config) CORSAllowedOrigins() []string {
	parts := strings.Split(c.CORSOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

// DatabaseURL constructs a PostgreSQL connection string for the application user.
func (c *Config) DatabaseURL() string {
	return c.buildDatabaseURL(c.DBUser, c.DBPassword, c.DBName)
}

// MigrationDatabaseURL constructs a connection string for schema migrations.
func (c *Config) MigrationDatabaseURL() string {
	user := c.MigrateDBUser
	pass := c.MigrateDBPassword
	if user == "" {
		user = c.DBUser
		pass = c.DBPassword
	}
	return c.buildDatabaseURL(user, pass, c.DBName)
}

func (c *Config) buildDatabaseURL(user, password, dbName string) string {
	userInfo := url.UserPassword(user, password)

	u := &url.URL{
		Scheme: "postgres",
		User:   userInfo,
		Host:   fmt.Sprintf("%s:%d", c.DBHost, c.DBPort),
		Path:   "/" + dbName,
	}

	query := url.Values{}
	query.Set("sslmode", c.DBSSLMode)
	query.Set("connect_timeout", "10")
	u.RawQuery = query.Encode()

	return u.String()
}

// DatabaseURLSafe returns a connection string with the password redacted.
func (c *Config) DatabaseURLSafe() string {
	return c.buildSafeURL(c.DBUser)
}

// MigrationDatabaseURLSafe returns a migration URL with the password redacted.
func (c *Config) MigrationDatabaseURLSafe() string {
	user := c.MigrateDBUser
	if user == "" {
		user = c.DBUser
	}
	return c.buildSafeURL(user)
}

func (c *Config) buildSafeURL(user string) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.User(user),
		Host:   fmt.Sprintf("%s:%d", c.DBHost, c.DBPort),
		Path:   "/" + c.DBName,
	}

	query := url.Values{}
	query.Set("sslmode", c.DBSSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}
