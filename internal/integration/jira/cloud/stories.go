package cloud

import (
	"context"
)

// StoriesJQLSearch searches for a page of stories in Jira using JQL.
// Jira Cloud pages by token rather than offset: pass an empty token for the first page,
// then the previous result's NextPageToken, which is empty on the last page.
func (c *Client) StoriesJQLSearch(ctx context.Context, jql string, fields []string, maxResults int, nextPageToken string) (*IssuesSearchResult, error) {
	iss := IssuesSearchResult{}

	issues, _, err := c.instance.Issue.Search.SearchJQL(ctx, jql, fields, nil, maxResults, nextPageToken)
	if err != nil {
		return nil, err
	}

	iss.Total = issues.Total
	iss.Issues = issues.Issues
	iss.NextPageToken = issues.NextPageToken

	return &iss, err
}
