package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Issues returns a page of the issues matching the query, and the token of the next page
func (c *Client) Issues(ctx context.Context, jql string, maxResults int, cursor string, withDescription bool,
) ([]thunderdome.ExternalIssue, string, error) {
	fields := []string{"summary", "priority", "issuetype", "project"}
	var expand []string
	if withDescription {
		// Jira renders its document format to HTML for us
		fields = append(fields, "description")
		expand = []string{"renderedFields"}
	}

	result, res, err := c.instance.Issue.Search.SearchJQL(ctx, jql, fields, expand, maxResults, cursor)
	if err != nil {
		if errors.Is(err, models.ErrBadRequest) && res != nil {
			if message := queryMessage(res.Bytes.Bytes()); message != "" {
				return nil, "", &thunderdome.IssueQueryError{Message: message}
			}
		}
		return nil, "", err
	}

	issues := make([]thunderdome.ExternalIssue, 0, len(result.Issues))
	for _, found := range result.Issues {
		if found == nil || found.Fields == nil {
			continue
		}
		issue := thunderdome.ExternalIssue{ID: found.ID, Key: found.Key, Title: found.Fields.Summary}
		if found.Fields.IssueType != nil {
			issue.Type = found.Fields.IssueType.Name
		}
		if found.Fields.Priority != nil {
			issue.Priority = found.Fields.Priority.Name
		}
		if found.Fields.Project != nil {
			issue.ContainerKey = found.Fields.Project.Key
		}
		issue.DescriptionHTML, _ = found.RenderedFields["description"].(string)
		issues = append(issues, issue)
	}

	return issues, result.NextPageToken, nil
}

// queryMessage is Jira's explanation of a rejected query, taken only from the shape Jira uses for it
func queryMessage(body []byte) string {
	var answer struct {
		ErrorMessages []string `json:"errorMessages"`
	}
	if json.Unmarshal(body, &answer) != nil {
		return ""
	}
	message := []rune(strings.Join(answer.ErrorMessages, " "))

	return string(message[:min(len(message), 500)])
}
