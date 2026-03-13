package magnolia

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		c, err := NewClient("http://localhost:8080", nil)
		require.NoError(t, err)
		assert.Equal(t, "http://localhost:8080", c.baseURL)
	})

	t.Run("trims trailing slash", func(t *testing.T) {
		c, err := NewClient("http://localhost:8080/", nil)
		require.NoError(t, err)
		assert.Equal(t, "http://localhost:8080", c.baseURL)
	})

	t.Run("empty base URL", func(t *testing.T) {
		_, err := NewClient("", nil)
		assert.Error(t, err)
	})
}

func TestBasicAuth(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://example.com", nil)
	BasicAuth("admin", "secret")(req)

	user, pass, ok := req.BasicAuth()
	assert.True(t, ok)
	assert.Equal(t, "admin", user)
	assert.Equal(t, "secret", pass)
}

func TestBearerAuth(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://example.com", nil)
	BearerAuth("mytoken")(req)
	assert.Equal(t, "Bearer mytoken", req.Header.Get("Authorization"))
}

func TestListPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/.rest/nodes/v1/website", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(PageListResponse{
			Results: []Page{
				{Path: "/home", Name: "home", Title: "Home Page"},
				{Path: "/about", Name: "about", Title: "About"},
			},
			Total: 2,
		})
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, nil)
	require.NoError(t, err)

	pages, err := c.ListPages(context.Background())
	require.NoError(t, err)
	assert.Len(t, pages, 2)
	assert.Equal(t, "/home", pages[0].Path)
}

func TestGetPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/.rest/nodes/v1/website/home", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Page{Path: "/home", Name: "home", Title: "Home Page"})
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, nil)
	require.NoError(t, err)

	page, err := c.GetPage(context.Background(), "/home")
	require.NoError(t, err)
	assert.Equal(t, "Home Page", page.Title)
}

func TestListModules(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/.rest/modules/v1", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]Module{
			{Name: "pages", Version: "6.2"},
			{Name: "dam", Version: "3.0"},
		})
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, nil)
	require.NoError(t, err)

	modules, err := c.ListModules(context.Background())
	require.NoError(t, err)
	assert.Len(t, modules, 2)
	assert.Equal(t, "pages", modules[0].Name)
}

func TestAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, nil)
	require.NoError(t, err)

	_, err = c.ListPages(context.Background())
	require.Error(t, err)

	var apiErr *APIError
	assert.ErrorAs(t, err, &apiErr)
	assert.Equal(t, 403, apiErr.StatusCode)
}
