package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mudler/LocalAI/core/config"
)

// TestPersistedSettings_BrandingFilesRoundTrip is the round-trip the
// /api/branding/asset/:kind upload handler relies on: the upload writes
// the basename to runtime_settings.json via ReadPersistedSettings +
// WritePersistedSettings, and the next reader (loadRuntimeSettings
// FromFile, the file watcher, or the next upload) must observe that
// basename. A regression here would break asset persistence.
func TestPersistedSettings_BrandingFilesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.ApplicationConfig{DynamicConfigsDir: dir}

	logo := "logo.png"
	tagline := "Private inference"
	settings := config.RuntimeSettings{
		InstanceName:    strPtr("Acme AI"),
		InstanceTagline: &tagline,
		LogoFile:        &logo,
	}
	if err := cfg.WritePersistedSettings(settings); err != nil {
		t.Fatalf("write: %v", err)
	}

	got, err := cfg.ReadPersistedSettings()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got.InstanceName == nil || *got.InstanceName != "Acme AI" {
		t.Errorf("instance_name lost; got %v", got.InstanceName)
	}
	if got.LogoFile == nil || *got.LogoFile != "logo.png" {
		t.Errorf("logo_file lost; got %v", got.LogoFile)
	}
}

// TestPersistedSettings_PreserveOnSaveDoesNotClobberAssets exercises
// exactly the user-reported regression: an admin uploads a logo, then
// clicks Save on the Settings page. The Save body still has the stale
// pre-upload logo_file (empty string) because the React state was
// loaded before the upload. UpdateSettingsEndpoint must protect the
// on-disk basename — branding asset filenames are owned by the
// /api/branding/asset/:kind endpoints, not by /api/settings.
//
// This test reproduces what UpdateSettingsEndpoint does: read the
// existing persisted settings, override the asset filename fields
// from disk, then write the merged settings. The fix lives in
// core/http/endpoints/localai/settings.go; this test pins the
// contract that ReadPersistedSettings exposes the basenames so the
// handler can preserve them.
func TestPersistedSettings_PreserveOnSaveDoesNotClobberAssets(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.ApplicationConfig{DynamicConfigsDir: dir}

	// Pre-existing state (as if /api/branding/asset/logo had just persisted).
	existingLogo := "logo.png"
	if err := cfg.WritePersistedSettings(config.RuntimeSettings{LogoFile: &existingLogo}); err != nil {
		t.Fatalf("seed write: %v", err)
	}

	// Simulate the body the React Settings page POSTs on Save: stale
	// empty-string logo_file, plus an unrelated user change (instance_name).
	emptyLogo := ""
	newName := "Acme AI"
	body := config.RuntimeSettings{
		InstanceName: &newName,
		LogoFile:     &emptyLogo,
	}

	// Apply the same preservation step UpdateSettingsEndpoint performs.
	if existing, err := cfg.ReadPersistedSettings(); err == nil {
		body.LogoFile = existing.LogoFile
		body.LogoHorizontalFile = existing.LogoHorizontalFile
		body.FaviconFile = existing.FaviconFile
	}

	if err := cfg.WritePersistedSettings(body); err != nil {
		t.Fatalf("post write: %v", err)
	}

	// On-disk runtime_settings.json must still have the uploaded
	// basename, AND the unrelated change must have landed.
	raw, err := os.ReadFile(filepath.Join(dir, "runtime_settings.json"))
	if err != nil {
		t.Fatalf("read raw: %v", err)
	}
	var ondisk config.RuntimeSettings
	if err := json.Unmarshal(raw, &ondisk); err != nil {
		t.Fatalf("parse raw: %v", err)
	}
	if ondisk.LogoFile == nil || *ondisk.LogoFile != "logo.png" {
		t.Errorf("logo_file was clobbered by Save; got %v want logo.png", ondisk.LogoFile)
	}
	if ondisk.InstanceName == nil || *ondisk.InstanceName != "Acme AI" {
		t.Errorf("instance_name was lost; got %v want Acme AI", ondisk.InstanceName)
	}
}

func strPtr(s string) *string { return &s }
