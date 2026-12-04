// Package confluence connects to Confluence Cloud and Confluence Data Center, to publish pages
package confluence

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	_ integration.PagePublisher = (*client)(nil)
	_ integration.Provider      = Cloud{}
	_ integration.Provider      = DataCenter{}
)

// Cloud provides Confluence Cloud, which signs in with an email and API token
type Cloud struct{}

// Descriptor describes Confluence Cloud
func (Cloud) Descriptor() integration.Descriptor {
	return integration.Descriptor{
		ID: thunderdome.ProviderConfluenceCloud, Name: "Confluence Cloud", RequiresHTTPS: true, AccountRequired: true,
	}
}

// Open returns a client for the connection
func (Cloud) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	site, err := siteOf(conn.BaseURL)
	if err != nil {
		return nil, err
	}
	// Cloud serves Confluence under /wiki of the site
	site = strings.TrimSuffix(site, "/wiki")

	return &client{
		api: site + "/wiki/rest/api", web: site + "/wiki", account: conn.Account, credentials: credentials,
		http: httpClient,
	}, nil
}

// DataCenter provides Confluence Data Center, which signs in with a personal access token
type DataCenter struct{}

// Descriptor describes Confluence Data Center. HTTPS isn't required because it may be served over HTTP inside a
// private network.
func (DataCenter) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderConfluenceDataCenter, Name: "Confluence Data Center"}
}

// Open returns a client for the connection
func (DataCenter) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	site, err := siteOf(conn.BaseURL)
	if err != nil {
		return nil, err
	}

	return &client{api: site + "/rest/api", web: site, credentials: credentials, http: httpClient}, nil
}

// siteOf is a site's address without a trailing slash
func siteOf(address string) (string, error) {
	site, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || site.Hostname() == "" || (site.Scheme != "https" && site.Scheme != "http") {
		return "", thunderdome.ErrConnectionAddressInvalid
	}

	return site.String(), nil
}
