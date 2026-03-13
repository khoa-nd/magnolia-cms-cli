// Package magnolia provides an HTTP client for the Magnolia CMS REST APIs.
package magnolia

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
)

// Client talks to a Magnolia CMS instance over HTTP.
type Client struct {
	baseURL    string
	httpClient *http.Client
	authFunc   AuthFunc
}

// AuthFunc decorates an HTTP request with authentication headers.
type AuthFunc func(req *http.Request)

// BasicAuth returns an AuthFunc for HTTP Basic Authentication.
func BasicAuth(username, password string) AuthFunc {
	return func(req *http.Request) {
		req.SetBasicAuth(username, password)
	}
}

// BearerAuth returns an AuthFunc for Bearer token authentication.
func BearerAuth(token string) AuthFunc {
	return func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithTimeout overrides the default HTTP timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// NewClient creates a Magnolia CMS client.
// baseURL must include scheme and host (e.g., "http://localhost:8080").
func NewClient(baseURL string, auth AuthFunc, opts ...Option) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("magnolia: base URL is required")
	}
	baseURL = strings.TrimRight(baseURL, "/")

	c := &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
		authFunc:   auth,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// do executes an HTTP request with authentication and returns the response.
func (c *Client) do(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("magnolia: creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.authFunc != nil {
		c.authFunc(req)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("magnolia: request failed: %w", err)
	}
	return resp, nil
}

// decodeJSON reads and decodes the response body into v, closing the body.
func decodeJSON(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	if v == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// APIError represents a non-2xx response from Magnolia.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("magnolia API error (HTTP %d): %s", e.StatusCode, e.Body)
}
