package magnolia

import (
	"context"
	"fmt"
	"net/http"
)

// Page represents a Magnolia CMS page node.
type Page struct {
	Path       string            `json:"path"`
	Name       string            `json:"name"`
	Title      string            `json:"title,omitempty"`
	Template   string            `json:"mgnl:template,omitempty"`
	Status     string            `json:"status,omitempty"`
	Properties map[string]string `json:"properties,omitempty"`
}

// PageListResponse wraps the paginated page list from the Magnolia Nodes API.
type PageListResponse struct {
	Results []Page `json:"results"`
	Total   int    `json:"total,omitempty"`
}

// ListPages returns pages under the website workspace.
// TODO: add query parameters for path prefix, depth, pagination.
func (c *Client) ListPages(ctx context.Context) ([]Page, error) {
	resp, err := c.do(ctx, http.MethodGet, "/.rest/nodes/v1/website", nil)
	if err != nil {
		return nil, err
	}
	var result PageListResponse
	if err := decodeJSON(resp, &result); err != nil {
		return nil, fmt.Errorf("listing pages: %w", err)
	}
	return result.Results, nil
}

// GetPage retrieves a single page by path.
// TODO: support depth parameter for nested content.
func (c *Client) GetPage(ctx context.Context, path string) (*Page, error) {
	resp, err := c.do(ctx, http.MethodGet, "/.rest/nodes/v1/website"+path, nil)
	if err != nil {
		return nil, err
	}
	var page Page
	if err := decodeJSON(resp, &page); err != nil {
		return nil, fmt.Errorf("getting page %s: %w", path, err)
	}
	return &page, nil
}

// PublishPage triggers publication of a page at the given path.
// TODO: implement actual publish command endpoint.
func (c *Client) PublishPage(ctx context.Context, path string) error {
	resp, err := c.do(ctx, http.MethodPut, "/.rest/commands/v2/website/activate", nil)
	if err != nil {
		return err
	}
	if err := decodeJSON(resp, nil); err != nil {
		return fmt.Errorf("publishing page %s: %w", path, err)
	}
	return nil
}
