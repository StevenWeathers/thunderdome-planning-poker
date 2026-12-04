// Package forgejo connects to Forgejo and Gitea, signing in with an access token. Gogs has the same API for what is
// read here, but isn't tested against.
package forgejo

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	_ integration.Reader             = (*client)(nil)
	_ integration.Exporter           = (*client)(nil)
	_ integration.Fetcher            = (*client)(nil)
	_ integration.ContainerValidator = (*client)(nil)
)

// Provider provides Forgejo and Gitea
type Provider struct{}

// Descriptor describes Forgejo, which is only read from for now. HTTPS isn't required because an instance may be
// served over HTTP inside a private network.
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderForgejo, Name: "Forgejo / Gitea", ReadOnly: true}
}

// Open returns a client for the connection
func (Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	api, web, err := endpoints(conn.BaseURL)
	if err != nil {
		return nil, err
	}

	return &client{conn: conn, api: api, web: web, credentials: credentials, http: httpClient}, nil
}

// endpoints returns where a site's API is and where its pages are, from the address a person gave for the site. The
// address of the API itself is understood too, so that either may be typed.
func endpoints(address string) (api string, web string, err error) {
	site, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || site.Hostname() == "" {
		return "", "", thunderdome.ErrConnectionAddressInvalid
	}

	// an instance may be served under a path, with the API under it
	site.Path = strings.TrimSuffix(strings.TrimRight(site.Path, "/"), "/api/v1")
	site.RawPath = ""
	web = site.String()

	return web + "/api/v1", web, nil
}
