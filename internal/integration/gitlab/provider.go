// Package gitlab connects to GitLab.com and self-managed GitLab, signing in with a personal, project or group access
// token
package gitlab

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
	_ integration.EstimateWriter     = (*client)(nil)
)

// Provider provides GitLab
type Provider struct{}

// Descriptor describes GitLab, whose issues are read from and given a weight, and where wiki pages can be made. HTTPS
// isn't required because a self-managed instance may be served over HTTP inside a private network, but gitlab.com is
// always called over HTTPS.
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderGitLab, Name: "GitLab"}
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
	if host := strings.ToLower(site.Hostname()); host == "gitlab.com" || host == "www.gitlab.com" {
		return "https://gitlab.com/api/v4", "https://gitlab.com", nil
	}

	// a self-managed instance may be served under a path, with the API under it
	site.Path = strings.TrimSuffix(strings.TrimRight(site.Path, "/"), "/api/v4")
	site.RawPath = ""
	web = site.String()

	return web + "/api/v4", web, nil
}
