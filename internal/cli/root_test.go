package cli

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// executeCmd is a test helper that runs a cobra command and captures output.
func executeCmd(t *testing.T, state *State, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	state.Out = &out
	state.ErrOut = &out

	root := NewRootCmd(state)
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)

	err := root.Execute()
	return out.String(), err
}

// newTestState creates a State pointing at a temp config.
func newTestState(t *testing.T) *State {
	t.Helper()
	dir := t.TempDir()
	state := NewState()
	state.ConfigPath = filepath.Join(dir, "config.json")
	return state
}

func TestRootHelp(t *testing.T) {
	state := newTestState(t)
	out, err := executeCmd(t, state, "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "magcli")
	assert.Contains(t, out, "config")
	assert.Contains(t, out, "login")
	assert.Contains(t, out, "pages")
	assert.Contains(t, out, "modules")
	assert.Contains(t, out, "versions")
}

func TestRootLoadsConfig(t *testing.T) {
	state := newTestState(t)

	// Pre-create a config file.
	cfg := &config.Config{BaseURL: "http://test:8080"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	_, err := executeCmd(t, state, "config", "show")
	require.NoError(t, err)
	assert.Equal(t, "http://test:8080", state.Config.BaseURL)
}

func TestRootVersion(t *testing.T) {
	state := newTestState(t)
	out, err := executeCmd(t, state, "--version")
	require.NoError(t, err)
	assert.Contains(t, out, "magcli version")
}
