package spaces

import (
	"testing"

	"github.com/hunterdishner/sillplate/config"
)

func TestConfiguredRequiresAllSpacesVars(t *testing.T) {
	full := &config.Config{
		SpacesEndpoint:  "https://nyc3.digitaloceanspaces.com",
		SpacesRegion:    "nyc3",
		SpacesBucket:    "bucket",
		SpacesAccessKey: "key",
		SpacesSecretKey: "secret",
	}
	if !Configured(full) {
		t.Fatal("expected configured when all vars set")
	}

	partial := &config.Config{
		SpacesEndpoint: "https://nyc3.digitaloceanspaces.com",
		SpacesRegion:   "nyc3",
	}
	if Configured(partial) {
		t.Fatal("expected not configured when vars missing")
	}
}

func TestNewReturnsNilWhenNotConfigured(t *testing.T) {
	client, err := New(&config.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if client != nil {
		t.Fatal("expected nil client when not configured")
	}
}

func TestExtensionForContentTypeAllowlist(t *testing.T) {
	for _, ct := range []string{"image/jpeg", "image/png", "image/webp"} {
		if _, err := ExtensionForContentType(ct); err != nil {
			t.Fatalf("content type %q: %v", ct, err)
		}
	}
	if _, err := ExtensionForContentType("image/gif"); err == nil {
		t.Fatal("expected error for image/gif")
	}
}
