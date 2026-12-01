package datacenter

import (
	"net/http"
	"net/url"

	jira_data_center "github.com/andygrunwald/go-jira/v2/onpremise"
)

// Config is the configuration for the Jira client
type Config struct {
	InstanceHost   string `json:"instance_host"`
	AccessToken    string `json:"access_token"`
	ClientMail     string `json:"client_mail"`
	JiraDataCenter bool   `json:"jira_data_center"`
	// HTTPClient sends the requests, nil takes the default safe client
	HTTPClient *http.Client `json:"-"`
}

// Client is the Jira client
type Client struct {
	instance *jira_data_center.Client
	// http is the shared client, which doesn't carry the token, so that it is only sent where it is meant to be
	http      *http.Client
	site      *url.URL
	authorize func(*http.Request)
}

// IssuesSearchResult is the result of a search for issues
type IssuesSearchResult struct {
	Total  int                      `json:"total"`
	Issues []jira_data_center.Issue `json:"issues"`
}
