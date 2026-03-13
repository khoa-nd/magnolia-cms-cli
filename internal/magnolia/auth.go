package magnolia

import (
	"context"
	"fmt"
	"net/http"
)

// LoginResponse holds the result of a login operation.
type LoginResponse struct {
	Token string `json:"token,omitempty"`
}

// Login authenticates against Magnolia and returns a session or token.
// TODO: implement against the actual Magnolia auth endpoint.
func (c *Client) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	resp, err := c.do(ctx, http.MethodPost, "/.rest/auth/v1/login", nil)
	if err != nil {
		return nil, err
	}
	var result LoginResponse
	if err := decodeJSON(resp, &result); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	return &result, nil
}

// Logout invalidates the current session or token.
// TODO: implement against the actual Magnolia auth endpoint.
func (c *Client) Logout(ctx context.Context) error {
	resp, err := c.do(ctx, http.MethodPost, "/.rest/auth/v1/logout", nil)
	if err != nil {
		return err
	}
	if err := decodeJSON(resp, nil); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}
