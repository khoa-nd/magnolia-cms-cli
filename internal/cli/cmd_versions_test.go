package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionsCmd(t *testing.T) {
	state := newTestState(t)
	out, err := executeCmd(t, state, "versions")
	require.NoError(t, err)
	assert.Contains(t, out, "magcli")
	assert.Contains(t, out, "not connected")
}

func TestVersionsCmdJSON(t *testing.T) {
	state := newTestState(t)
	out, err := executeCmd(t, state, "versions", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"cli_version"`)
}
