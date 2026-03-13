package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/khoanguyen/magcli/internal/magnolia"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModulesListTable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]magnolia.Module{
			{Name: "pages", Version: "6.2.29"},
			{Name: "dam", Version: "3.0.16"},
		})
	}))
	defer srv.Close()

	state := newTestState(t)
	cfg := &config.Config{BaseURL: srv.URL, Username: "admin", AuthType: "basic"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "modules", "list")
	require.NoError(t, err)
	assert.Contains(t, out, "pages")
	assert.Contains(t, out, "6.2.29")
	assert.Contains(t, out, "dam")
}

func TestModulesListJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]magnolia.Module{
			{Name: "pages", Version: "6.2.29"},
		})
	}))
	defer srv.Close()

	state := newTestState(t)
	cfg := &config.Config{BaseURL: srv.URL, Username: "admin", AuthType: "basic"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "modules", "list", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"name"`)
	assert.Contains(t, out, "pages")
}
