// Package trello connects to Trello, signing in with a person's own API key and token
package trello

import (
	"net/http"
	"net/url"
	"regexp"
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
	defaultAPIURL = "https://api.trello.com/1"
	// Trello lets a token make 100 requests in 10 seconds
	defaultRateWait = 10 * time.Second
)

// what the key and token have to be to go in a header. A token is longer than a key, and Trello has changed its form
// before, so only what would end the value it is put in is refused.
var (
	apiKey   = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)
	apiToken = regexp.MustCompile(`^[^"\\\s]+$`)
)

// Provider provides Trello. Trello is only served from its own site, so the address a connection is given is only
// checked to be it, and the key and token are never sent anywhere else. A connection's account is the person's API key,
// which Trello doesn't keep secret, and its token is what is.
type Provider struct {
	// APIURL is where calls and files are asked for, which is Trello's own unless a test says otherwise
	APIURL string
	// RateWait is how long a call turned away for being one too many waits before it is made again
	RateWait time.Duration
}

// Descriptor describes Trello, which can only be imported from
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{
		ID: thunderdome.ProviderTrello, Name: "Trello", RequiresHTTPS: true, AccountRequired: true, ReadOnly: true,
	}
}

// Open returns a client for the connection
func (p Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	// cards are known again by the site's address, so only the one form of it is taken
	site, err := url.Parse(conn.BaseURL)
	if err != nil || !strings.EqualFold(conn.BaseURL, thunderdome.ImportTrelloBaseURL) {
		return nil, thunderdome.ErrConnectionAddressInvalid
	}
	if !apiKey.MatchString(conn.Account) {
		return nil, thunderdome.ErrConnectionUnauthorized
	}

	api, wait := p.APIURL, p.RateWait
	if api == "" {
		api = defaultAPIURL
	}
	if wait == 0 {
		wait = defaultRateWait
	}

	return &client{
		site: site, api: strings.TrimRight(api, "/"), key: conn.Account, rateWait: wait, credentials: credentials,
		http: httpClient,
	}, nil
}
