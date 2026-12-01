package datacenter

import (
	"context"
	"errors"
	"strconv"

	jira "github.com/andygrunwald/go-jira/v2/onpremise"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Issues returns a page of the issues matching the query, and the offset of the next page
func (c *Client) Issues(ctx context.Context, jql string, maxResults int, cursor string, withDescription bool,
) ([]thunderdome.ExternalIssue, string, error) {
	startAt := 0
	if cursor != "" {
		var err error
		if startAt, err = strconv.Atoi(cursor); err != nil || startAt < 0 {
			return nil, "", thunderdome.ErrIssueSelectionInvalid
		}
	}
	options := &jira.SearchOptions{
		MaxResults: maxResults, StartAt: startAt,
		Fields: []string{"summary", "priority", "issuetype", "project"},
	}
	if withDescription {
		// Jira renders its wiki markup to HTML for us
		options.Fields = append(options.Fields, "description")
		options.Expand = "renderedFields"
	}

	found, res, err := c.instance.Issue.Search(ctx, jql, options)
	if err != nil {
		err = searchError(res, err)
		var queryErr *QueryError
		if errors.As(err, &queryErr) {
			message := []rune(queryErr.Message)
			return nil, "", &thunderdome.IssueQueryError{Message: string(message[:min(len(message), 500)])}
		}
		return nil, "", err
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(found))
	for _, f := range found {
		if f.Fields == nil {
			continue
		}
		issue := thunderdome.ExternalIssue{
			ID: f.ID, Key: f.Key, Title: f.Fields.Summary, Type: f.Fields.Type.Name,
			ContainerKey: f.Fields.Project.Key,
		}
		if f.Fields.Priority != nil {
			issue.Priority = f.Fields.Priority.Name
		}
		if f.RenderedFields != nil {
			issue.DescriptionHTML = f.RenderedFields.Description
		}
		issues = append(issues, issue)
	}

	next := ""
	if end := startAt + len(found); len(found) > 0 && end < res.Total {
		next = strconv.Itoa(end)
	}

	return issues, next, nil
}
