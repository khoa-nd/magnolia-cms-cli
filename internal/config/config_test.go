package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	original := &Config{
		BaseURL:  "http://localhost:8080",
		Username: "admin",
		AuthType: "basic",
	}

	err := Save(path, original)
	require.NoError(t, err)

	loaded, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, original, loaded)
}

func TestLoadMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nonexistent.json"))
	require.NoError(t, err)
	assert.Equal(t, &Config{}, cfg)
}

func TestLoadInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(path, []byte("{invalid"), 0o600))

	_, err := Load(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parsing config")
}

func TestSaveCreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "deep", "config.json")

	err := Save(path, &Config{BaseURL: "http://example.com"})
	require.NoError(t, err)

	_, err = os.Stat(path)
	assert.NoError(t, err)
}

func TestSaveFilePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	require.NoError(t, Save(path, &Config{BaseURL: "http://example.com"}))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"valid", Config{BaseURL: "http://localhost"}, false},
		{"missing base_url", Config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateAuth(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"basic with username", Config{BaseURL: "http://x", Username: "admin", AuthType: "basic"}, false},
		{"basic no username", Config{BaseURL: "http://x", AuthType: "basic"}, true},
		{"bearer with token", Config{BaseURL: "http://x", Token: "abc", AuthType: "bearer"}, false},
		{"bearer no token", Config{BaseURL: "http://x", AuthType: "bearer"}, true},
		{"no base_url", Config{Username: "admin"}, true},
		{"unknown auth_type", Config{BaseURL: "http://x", AuthType: "oauth"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.ValidateAuth()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestApplyEnvOverrides(t *testing.T) {
	t.Setenv("MAGCLI_BASE_URL", "http://env-host:9090")
	t.Setenv("MAGCLI_USERNAME", "envuser")
	t.Setenv("MAGCLI_TOKEN", "envtoken")
	t.Setenv("MAGCLI_AUTH_TYPE", "Bearer")

	cfg := &Config{BaseURL: "http://original"}
	ApplyEnvOverrides(cfg)

	assert.Equal(t, "http://env-host:9090", cfg.BaseURL)
	assert.Equal(t, "envuser", cfg.Username)
	assert.Equal(t, "envtoken", cfg.Token)
	assert.Equal(t, "bearer", cfg.AuthType)
}
