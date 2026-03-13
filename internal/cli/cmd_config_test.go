package cli

import (
	"testing"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigShow(t *testing.T) {
	state := newTestState(t)
	cfg := &config.Config{BaseURL: "http://localhost:8080", Username: "admin", AuthType: "basic"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "config", "show")
	require.NoError(t, err)
	assert.Contains(t, out, "http://localhost:8080")
	assert.Contains(t, out, "admin")
}

func TestConfigShowJSON(t *testing.T) {
	state := newTestState(t)
	cfg := &config.Config{BaseURL: "http://localhost:8080"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "config", "show", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"base_url"`)
	assert.Contains(t, out, "http://localhost:8080")
}

func TestConfigSet(t *testing.T) {
	state := newTestState(t)

	out, err := executeCmd(t, state, "config", "set", "--base-url", "http://new:9090", "--username", "newuser")
	require.NoError(t, err)
	assert.Contains(t, out, "Configuration updated")

	// Verify persisted.
	loaded, err := config.Load(state.ConfigPath)
	require.NoError(t, err)
	assert.Equal(t, "http://new:9090", loaded.BaseURL)
	assert.Equal(t, "newuser", loaded.Username)
}

func TestConfigSetNoFlags(t *testing.T) {
	state := newTestState(t)
	_, err := executeCmd(t, state, "config", "set")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no flags provided")
}
