package magnolia

import (
	"context"
	"fmt"
	"net/http"
)

// Module represents a Magnolia module descriptor.
type Module struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Class   string `json:"class,omitempty"`
}

// ListModules retrieves installed Magnolia modules.
// TODO: use the actual modules REST endpoint when available.
func (c *Client) ListModules(ctx context.Context) ([]Module, error) {
	resp, err := c.do(ctx, http.MethodGet, "/.rest/modules/v1", nil)
	if err != nil {
		return nil, err
	}
	var modules []Module
	if err := decodeJSON(resp, &modules); err != nil {
		return nil, fmt.Errorf("listing modules: %w", err)
	}
	return modules, nil
}
