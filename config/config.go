// Package config holds environment-driven settings for goreact.
// Full Load/Validate implementation lands with ADR 0001 (env contract).
package config

// Config documents required and optional environment variables.
// Placeholder names only — see .env.example and docs/adr/README.md.
type Config struct {
	// Required — ports and URLs
	AppPort     string // env: APP_PORT
	UIPort      string // env: UI_PORT
	AppBaseURL  string // env: APP_BASE_URL
	UIBaseURL   string // env: UI_BASE_URL
	CORSOrigins string // env: CORS_ORIGINS

	// Required — session
	SessionSecret string // env: SESSION_SECRET

	// Optional — security defaults (true in production)
	CookieSecure bool // env: COOKIE_SECURE, default=true
	EnableHSTS   bool // env: ENABLE_HSTS, default=true

	// Required — database
	DBHost     string // env: DB_HOST
	DBPort     int    // env: DB_PORT
	DBUser     string // env: DB_USER
	DBPassword string // env: DB_PASSWORD
	DBName     string // env: DB_NAME
	DBSSLMode  string // env: DB_SSLMODE

	// Optional — migration admin credentials
	MigrateDBUser     string // env: MIGRATE_DB_USER
	MigrateDBPassword string // env: MIGRATE_DB_PASSWORD

	// Required — Google OAuth
	GoogleOAuthClientID     string // env: GOOGLE_OAUTH_CLIENT_ID
	GoogleOAuthClientSecret string // env: GOOGLE_OAUTH_CLIENT_SECRET
	GoogleOAuthRedirectURL  string // env: GOOGLE_OAUTH_REDIRECT_URL

	// Optional — Resend transactional email
	ResendAPIKey    string // env: RESEND_API_KEY
	ResendFromEmail string // env: RESEND_FROM_EMAIL

	// Optional — Stripe billing
	StripePublishableKey  string // env: STRIPE_PUBLISHABLE_KEY
	StripeSecretKey       string // env: STRIPE_SECRET_KEY
	StripeWebhookSecret   string // env: STRIPE_WEBHOOK_SECRET
	StripePriceID         string // env: STRIPE_PRICE_ID
	StripePriceIDYearly   string // env: STRIPE_PRICE_ID_YEARLY
	StripeTrialPeriodDays int    // env: STRIPE_TRIAL_DAYS

	// Optional — DigitalOcean Spaces (S3-compatible object storage)
	SpacesEndpoint     string // env: SPACES_ENDPOINT
	SpacesRegion       string // env: SPACES_REGION
	SpacesBucket       string // env: SPACES_BUCKET
	SpacesAccessKey    string // env: SPACES_ACCESS_KEY
	SpacesSecretKey    string // env: SPACES_SECRET_KEY
	SpacesObjectPrefix string // env: SPACES_OBJECT_PREFIX
}
