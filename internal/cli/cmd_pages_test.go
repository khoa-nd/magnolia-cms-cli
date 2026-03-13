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

func TestPagesListTable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(magnolia.PageListResponse{
			Results: []magnolia.Page{
				{Path: "/home", Title: "Home", Template: "pages:basic", Status: "published"},
			},
		})
	}))
	defer srv.Close()

	state := newTestState(t)
	cfg := &config.Config{BaseURL: srv.URL, Username: "admin", AuthType: "basic"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "pages", "list")
	require.NoError(t, err)
	assert.Contains(t, out, "/home")
	assert.Contains(t, out, "Home")
	assert.Contains(t, out, "published")
}

func TestPagesListJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(magnolia.PageListResponse{
			Results: []magnolia.Page{{Path: "/home", Title: "Home"}},
		})
	}))
	defer srv.Close()

	state := newTestState(t)
	cfg := &config.Config{BaseURL: srv.URL, Username: "admin", AuthType: "basic"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	out, err := executeCmd(t, state, "pages", "list", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"path"`)
	assert.Contains(t, out, "/home")
}

func TestPagesGetRequiresArg(t *testing.T) {
	state := newTestState(t)
	cfg := &config.Config{BaseURL: "http://localhost", Username: "admin"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	_, err := executeCmd(t, state, "pages", "get")
	assert.Error(t, err)
}

func TestPagesPublishRequiresArg(t *testing.T) {
	state := newTestState(t)
	cfg := &config.Config{BaseURL: "http://localhost", Username: "admin"}
	require.NoError(t, config.Save(state.ConfigPath, cfg))

	_, err := executeCmd(t, state, "pages", "publish")
	assert.Error(t, err)
}
