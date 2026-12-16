// Package github connects to GitHub.com, GitHub Enterprise Cloud with data residency and GitHub Enterprise Server,
// signing in with a personal access token
package github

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

// Provider provides GitHub
type Provider struct{}

// Descriptor describes GitHub, whose issues are read from and given an estimate. HTTPS isn't required because Enterprise Server may be served over HTTP inside a private
// network, but github.com and ghe.com are always called over HTTPS.
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderGitHub, Name: "GitHub"}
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
	host := strings.ToLower(site.Hostname())

	switch {
	case host == "github.com" || host == "www.github.com" || host == "api.github.com":
		return "https://api.github.com", "https://github.com", nil
	case strings.HasSuffix(host, ".ghe.com"):
		// GitHub Enterprise Cloud with data residency has a site of its own, with the API on a host in front of it
		name := strings.TrimPrefix(host, "api.")

		return "https://api." + name, "https://" + name, nil
	}

	// Enterprise Server serves the API from the site, under a path
	site.Path = strings.TrimSuffix(strings.TrimRight(site.Path, "/"), "/api/v3")
	site.RawPath = ""
	web = site.String()

	return web + "/api/v3", web, nil
}
