// Package jira provides JIRA cloud integration
package jira

import (
	jira "github.com/ctreminiom/go-atlassian/v2/jira/v3"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
)

// New creates a new JIRA client
func New(config Config) (*Client, error) {

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = httpx.New(httpx.Options{})
	}
	instance, err := jira.New(httpClient, config.InstanceHost)

	if err != nil {
		return nil, err
	}
	instance.Auth.SetBasicAuth(config.ClientMail, config.AccessToken)

	return &Client{
		instance: instance,
	}, nil
}
