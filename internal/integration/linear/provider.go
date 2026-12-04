// Package linear connects to Linear, signing in with a personal API key
package linear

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
	_ integration.EstimateWriter     = (*client)(nil)
	_ integration.ContainerValidator = (*client)(nil)
)

const (
	defaultAPIURL     = "https://api.linear.app/graphql"
	defaultUploadsURL = "https://uploads.linear.app"
	// siteURL is where Linear's pages are, which its issues' links are made absolute against
	siteURL = "https://linear.app"
)

// Provider provides Linear. Linear is only served from its own site, so the address a connection is given is only
// checked to be it, and the token is never sent anywhere else.
type Provider struct {
	// APIURL and UploadsURL are where calls and files go, which are Linear's own unless a test says otherwise
	APIURL     string
	UploadsURL string
}

// Descriptor describes Linear, which has estimates written to it where the person allows it. It is only served over
// HTTPS.
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderLinear, Name: "Linear", RequiresHTTPS: true}
}

// Open returns a client for the connection
func (p Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	site, err := url.Parse(conn.BaseURL)
	if err != nil || !linearHost(site.Hostname()) {
		return nil, thunderdome.ErrConnectionAddressInvalid
	}

	api, uploads := p.APIURL, p.UploadsURL
	if api == "" {
		api = defaultAPIURL
	}
	if uploads == "" {
		uploads = defaultUploadsURL
	}

	return &client{api: api, uploads: strings.TrimRight(uploads, "/"), credentials: credentials, http: httpClient}, nil
}

// linearHost reports whether a host is Linear's site
func linearHost(host string) bool {
	switch strings.ToLower(host) {
	case "linear.app", "www.linear.app", "api.linear.app":
		return true
	}

	return false
}
