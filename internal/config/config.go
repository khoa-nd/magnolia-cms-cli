// Package config handles configuration loading, saving, and env overrides for magcli.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// DefaultFileName is the config file name inside the config directory.
	DefaultFileName = "config.json"

	// EnvPrefix is the prefix for environment variable overrides.
	EnvPrefix = "MAGCLI"
)

// Config holds all persistent CLI configuration.
type Config struct {
	BaseURL  string `json:"base_url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"` // stored only if user opts in
	Token    string `json:"token,omitempty"`
	AuthType string `json:"auth_type,omitempty"` // "basic" or "bearer"
}

// Validate checks that the minimum required config is present.
func (c *Config) Validate() error {
	if c.BaseURL == "" {
		return errors.New("base_url is required; run `magcli config set --base-url <url>` first")
	}
	return nil
}

// ValidateAuth checks that authentication credentials are configured.
func (c *Config) ValidateAuth() error {
	if err := c.Validate(); err != nil {
		return err
	}
	switch c.AuthType {
	case "bearer":
		if c.Token == "" {
			return errors.New("bearer token is empty; run `magcli login` first")
		}
	case "basic", "":
		if c.Username == "" {
			return errors.New("username is required; run `magcli config set --username <user>` or `magcli login`")
		}
	default:
		return fmt.Errorf("unknown auth_type %q", c.AuthType)
	}
	return nil
}

// DefaultDir returns the OS-appropriate config directory for magcli.
func DefaultDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine config directory: %w", err)
	}
	return filepath.Join(dir, "magcli"), nil
}

// DefaultPath returns the full path to the default config file.
func DefaultPath() (string, error) {
	dir, err := DefaultDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, DefaultFileName), nil
}

// Load reads configuration from the given file path.
// If the file does not exist, it returns a zero-value Config (no error).
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	return &cfg, nil
}

// Save writes configuration to the given file path, creating directories as needed.
func Save(path string, cfg *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating config directory %s: %w", dir, err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling config: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing config %s: %w", path, err)
	}
	return nil
}

// ApplyEnvOverrides overlays environment variables onto the config.
// Supported: MAGCLI_BASE_URL, MAGCLI_USERNAME, MAGCLI_PASSWORD, MAGCLI_TOKEN, MAGCLI_AUTH_TYPE.
func ApplyEnvOverrides(cfg *Config) {
	if v := os.Getenv(EnvPrefix + "_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv(EnvPrefix + "_USERNAME"); v != "" {
		cfg.Username = v
	}
	if v := os.Getenv(EnvPrefix + "_PASSWORD"); v != "" {
		cfg.Password = v
	}
	if v := os.Getenv(EnvPrefix + "_TOKEN"); v != "" {
		cfg.Token = v
	}
	if v := os.Getenv(EnvPrefix + "_AUTH_TYPE"); v != "" {
		cfg.AuthType = strings.ToLower(v)
	}
}
