package jiradatacenter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	jira_data_center "github.com/andygrunwald/go-jira/v2/onpremise"
)

// ErrUnauthorized is returned when Jira rejects the access token
var ErrUnauthorized = errors.New("JIRA_UNAUTHORIZED")

// QueryError is Jira's own explanation of why it rejected a search
type QueryError struct {
	Message string
	err     error
}

func (e *QueryError) Error() string { return e.err.Error() }

func (e *QueryError) Unwrap() error { return e.err }

// searchError picks out what is safe to show a user. The library's errors can hold the whole response, from whatever
// answers at the typed address.
func searchError(res *jira_data_center.Response, err error) error {
	if res == nil || res.Response == nil {
		return err
	}
	if res.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("%w: %w", ErrUnauthorized, err)
	}

	var jiraErr *jira_data_center.Error
	if res.StatusCode != http.StatusBadRequest || !errors.As(err, &jiraErr) {
		return err
	}
	messages := slices.Clone(jiraErr.ErrorMessages)
	for field, message := range jiraErr.Errors {
		messages = append(messages, field+": "+message)
	}
	if len(messages) == 0 {
		return err
	}

	return &QueryError{Message: strings.Join(messages, " "), err: err}
}

// StoriesJQLSearch searches for stories in Jira using JQL
func (c *Client) StoriesJQLSearch(ctx context.Context, jql string, fields []string, startAt int, maxResults int) (*IssuesSearchResult, error) {
	iss := IssuesSearchResult{}
	opt := &jira_data_center.SearchOptions{
		MaxResults: maxResults, // Max results can go up to 1000
		StartAt:    startAt,
	}
	issues, respo, err := c.instance.Issue.Search(ctx, jql, opt)

	if err != nil {
		return nil, searchError(respo, err)
	}

	iss.Total = respo.Total
	iss.Issues = issues

	return &iss, err
}
