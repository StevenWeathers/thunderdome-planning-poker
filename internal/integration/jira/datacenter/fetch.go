package datacenter

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/download"
)

// Fetch gets a file from the Jira site, such as an attachment
func (c *Client) Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error) {
	return download.Get(ctx, c.http, c.authorize, c.site, fileURL, maxBytes)
}
