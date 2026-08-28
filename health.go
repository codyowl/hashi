package hashi

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) Ping(ctx context.Context) error {
	healthURL := c.baseURL.ResolveReference(&url.URL{
		Path: "/api/v2/heartbeat",
	})

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		healthURL.String(),
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to create heartbeat request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("heartbeat request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Chroma heartbeat returned status %d", resp.StatusCode)
	}

	return nil
}