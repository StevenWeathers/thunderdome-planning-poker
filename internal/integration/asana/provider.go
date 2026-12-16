// Package asana connects to Asana, signing in with a personal access token
package asana

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	_ integration.ProjectLister      = (*client)(nil)
	_ integration.Exporter           = (*client)(nil)
	_ integration.Fetcher            = (*client)(nil)
	_ integration.ContainerValidator = (*client)(nil)
)

const (
	siteURL       = "https://app.asana.com"
	defaultAPIURL = siteURL + "/api/1.0"
	// Asana counts requests in a minute, so that is how long a call turned away without saying when to come back waits
	defaultRateWait = 20 * time.Second
)

// Provider provides Asana. Asana is only served from its own site, so the address a connection is given is only
// checked to be it, and the token is never sent anywhere else.
type Provider struct {
	// APIURL is where calls are made, which is Asana's own unless a test says otherwise
	APIURL string
	// RateWait is how long a call turned away for being one too many waits before it is made again, when Asana doesn't say
	RateWait time.Duration
}

// Descriptor describes Asana, which can only be imported from
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderAsana, Name: "Asana", RequiresHTTPS: true, ReadOnly: true}
}

// Open returns a client for the connection
func (p Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	// tasks are known again by the site's address, so only the one form of it is taken
	site, err := url.Parse(conn.BaseURL)
	if err != nil || !strings.EqualFold(conn.BaseURL, siteURL) {
		return nil, thunderdome.ErrConnectionAddressInvalid
	}

	api, wait := p.APIURL, p.RateWait
	if api == "" {
		api = defaultAPIURL
	}
	if wait == 0 {
		wait = defaultRateWait
	}

	return &client{site: site, api: strings.TrimRight(api, "/"), rateWait: wait, credentials: credentials, http: httpClient}, nil
}
