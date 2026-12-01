// Package jira connects to Jira Cloud and Jira Data Center
package jira

import (
	"context"
	"errors"
	"net/http"

	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/cloud"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira/datacenter"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Cloud provides Jira Cloud, which signs in with an email and API token
type Cloud struct{}

// Descriptor describes Jira Cloud
func (Cloud) Descriptor() integration.Descriptor {
	return integration.Descriptor{
		ID: thunderdome.ProviderJiraCloud, Name: "Jira Cloud", RequiresHTTPS: true, AccountRequired: true,
	}
}

// Open returns a client for the connection
func (Cloud) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	return &client{conn: conn, open: func(ctx context.Context) (api, error) {
		token, err := credentials.Token(ctx)
		if err != nil {
			return nil, err
		}
		c, err := cloud.New(cloud.Config{
			InstanceHost: conn.APIURL, ClientMail: conn.Account, AccessToken: token, HTTPClient: httpClient,
		})
		if err != nil {
			return nil, err
		}
		return c, nil
	}}, nil
}

// DataCenter provides Jira Data Center, which signs in with a personal access token
type DataCenter struct{}

// Descriptor describes Jira Data Center
func (DataCenter) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderJiraDataCenter, Name: "Jira Data Center"}
}

// Open returns a client for the connection
func (DataCenter) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	return &client{conn: conn, open: func(ctx context.Context) (api, error) {
		token, err := credentials.Token(ctx)
		if err != nil {
			return nil, err
		}
		c, err := datacenter.New(datacenter.Config{
			InstanceHost: conn.APIURL, AccessToken: token, HTTPClient: httpClient,
		})
		if err != nil {
			return nil, err
		}
		return c, nil
	}}, nil
}

// api is what both kinds of Jira offer, however differently they do it
type api interface {
	Myself(ctx context.Context) (id string, name string, err error)
	Issues(ctx context.Context, jql string, maxResults int, cursor string, withDescription bool,
	) ([]thunderdome.ExternalIssue, string, error)
	// Call sends a request to a path of the Jira API, decoding the answer into out when there is one
	Call(ctx context.Context, method string, path string, body any, out any) error
	// Fetch gets a file from Jira's own site, such as an attachment
	Fetch(ctx context.Context, fileURL string, maxBytes int64) ([]byte, error)
	EditMeta(ctx context.Context, issueID string, out any) error
	SetFields(ctx context.Context, issueID string, fields map[string]any) error
}

type client struct {
	conn thunderdome.Connection
	// open is called for each use, so that the token is the current one
	open func(ctx context.Context) (api, error)
}

// Verify checks the credentials by asking who they belong to
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	jira, err := c.open(ctx)
	if err != nil {
		return thunderdome.ExternalAccount{}, err
	}
	id, name, err := jira.Myself(ctx)

	return thunderdome.ExternalAccount{ID: id, Name: name}, translate(err)
}

// translate turns what either library says into the errors common to every tool
func translate(err error) error {
	if errors.Is(err, models.ErrUnauthorized) || errors.Is(err, datacenter.ErrUnauthorized) {
		return errors.Join(thunderdome.ErrConnectionUnauthorized, err)
	}

	return err
}
