package datacenter

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/apierror"
)

// Call sends a request to a path of the Jira API, decoding the answer into out when there is one
func (c *Client) Call(ctx context.Context, method string, path string, body any, out any) error {
	req, err := c.instance.NewRequest(ctx, method, "rest/api/2/"+path, body)
	if err != nil {
		return err
	}
	res, err := c.instance.Do(req, out)
	if res != nil && res.Response != nil && res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}
	if err != nil {
		if res == nil || res.Response == nil {
			return err
		}
		var answer []byte
		if res.StatusCode >= http.StatusMultipleChoices {
			answer, _ = io.ReadAll(res.Body)
		}
		return apierror.From(res.StatusCode, res.Header, answer, err)
	}

	return nil
}

// EditMeta reads which fields of an issue the person may set
func (c *Client) EditMeta(ctx context.Context, issueID string, out any) error {
	return c.Call(ctx, http.MethodGet, "issue/"+url.PathEscape(issueID)+"/editmeta", nil, out)
}

// SetFields sets fields of an issue
func (c *Client) SetFields(ctx context.Context, issueID string, fields map[string]any) error {
	return c.Call(ctx, http.MethodPut, "issue/"+url.PathEscape(issueID), map[string]any{"fields": fields}, nil)
}
