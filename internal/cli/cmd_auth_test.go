package cli

import (
	"testing"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogout(t *testing.T) {
	state := newTestState(t)
	cfg := &config.Config{
		BaseURL:  "http://localhost:8080",
		Username: "admin",
		Password: "secret",
		Token:    "abc123",
		AuthType: "bearer",
	}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "logout")
	require.NoError(t, err)
	assert.Contains(t, out, "Logged out")

	// Verify credentials cleared and persisted.
	loaded, err := config.Load(state.ConfigPath)
	require.NoError(t, err)
	assert.Empty(t, loaded.Token)
	assert.Empty(t, loaded.Password)
	assert.Empty(t, loaded.AuthType)
	// Username and base_url should be preserved.
	assert.Equal(t, "http://localhost:8080", loaded.BaseURL)
}
