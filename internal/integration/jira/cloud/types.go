package cloud

import (
	"net/http"
	"net/url"

	jira "github.com/ctreminiom/go-atlassian/v2/jira/v3"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
)

// Config is the configuration for the Jira client
type Config struct {
	InstanceHost   string `json:"instance_host"`
	JiraDataCenter bool   `json:"jira_data_center"`
	AccessToken    string `json:"access_token"`
	ClientMail     string `json:"client_mail"`
	// HTTPClient sends the requests, nil takes the default safe client
	HTTPClient *http.Client `json:"-"`
}

// Client is the Jira client
type Client struct {
	instance *jira.Client
	// http is the shared client, which doesn't carry the token, so that it is only sent where it is meant to be
	http      *http.Client
	site      *url.URL
	authorize func(*http.Request)
}

// IssuesSearchResult is the result of a search for issues
type IssuesSearchResult struct {
	Total         int                   `json:"total"`
	Issues        []*models.IssueScheme `json:"issues"`
	NextPageToken string                `json:"nextPageToken,omitempty"`
}
