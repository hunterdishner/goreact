package config

import (
	"strings"
	"testing"
)

func validConfig() *Config {
	return &Config{
		AppPort:                 "9000",
		UIPort:                  "5000",
		AppBaseURL:              "http://localhost:9000",
		UIBaseURL:               "http://localhost:5000",
		CORSOrigins:             "http://localhost:5000",
		DBHost:                  "localhost",
		DBPort:                  5432,
		DBUser:                  "sillplate",
		DBName:                  "sillplate",
		DBSSLMode:               "disable",
		GoogleOAuthClientID:     "client-id",
		GoogleOAuthClientSecret: "client-secret",
		GoogleOAuthRedirectURL:  "http://localhost:9000/auth/google/callback",
		SessionSecret:           "01234567890123456789012345678901",
	}
}

func TestValidateAcceptsValidConfig(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatalf("expected valid config, got: %v", err)
	}
}

func TestValidateRejectsShortSessionSecret(t *testing.T) {
	cfg := validConfig()
	cfg.SessionSecret = "too-short"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for short SESSION_SECRET")
	}
}

func TestValidateRejectsInvalidSSLMode(t *testing.T) {
	cfg := validConfig()
	cfg.DBSSLMode = "invalid"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for invalid DB_SSLMODE")
	}
}

func TestCORSAllowedOriginsTrimsWhitespace(t *testing.T) {
	cfg := validConfig()
	cfg.CORSOrigins = "http://localhost:5000, http://localhost:3000"

	origins := cfg.CORSAllowedOrigins()
	if len(origins) != 2 {
		t.Fatalf("expected 2 origins, got %d", len(origins))
	}
	if origins[1] != "http://localhost:3000" {
		t.Fatalf("expected trimmed origin, got %q", origins[1])
	}
}

func TestDatabaseURLContainsDatabaseName(t *testing.T) {
	cfg := validConfig()
	url := cfg.DatabaseURL()
	if !strings.Contains(url, "/sillplate") {
		t.Fatalf("expected database URL to contain database name, got %q", url)
	}
}

func TestMigrationDatabaseURLFallsBackToAppUser(t *testing.T) {
	cfg := validConfig()
	if cfg.MigrationDatabaseURL() != cfg.DatabaseURL() {
		t.Fatal("expected migration URL to match app URL when migrate user unset")
	}
}
