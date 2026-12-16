// Package azuredevops connects to Azure DevOps Services and Azure DevOps Server, signing in with a personal access
// token. Work items are read from the organization's (or collection's) API, version 7.0.
package azuredevops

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

// defaultRateWait is how long a call turned away for being one too many waits when Azure DevOps doesn't say
const defaultRateWait = 10 * time.Second

// Provider provides Azure DevOps
type Provider struct {
	// RateWait is how long a call turned away for being one too many waits before it is made again, when Azure DevOps
	// doesn't say
	RateWait time.Duration
}

// Descriptor describes Azure DevOps, which is only read from. HTTPS isn't required because a Server may be served over
// HTTP inside a private network.
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderAzureDevOps, Name: "Azure DevOps", ReadOnly: true}
}

// Open returns a client for the connection, whose address is the organization, such as https://dev.azure.com/acme, or
// the collection of a Server, such as https://tfs.example.com/tfs/DefaultCollection
func (p Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	site, err := organization(conn.BaseURL)
	if err != nil {
		return nil, err
	}
	wait := p.RateWait
	if wait == 0 {
		wait = defaultRateWait
	}

	return &client{site: site, rateWait: wait, credentials: credentials, http: httpClient}, nil
}

// organization reads the address of an organization. It has to be a web address with a path, as the organization is
// named in it, and no more than that.
func organization(address string) (*url.URL, error) {
	site, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || site.Hostname() == "" || site.User != nil || site.RawQuery != "" || site.Fragment != "" ||
		(site.Scheme != "https" && site.Scheme != "http") {
		return nil, thunderdome.ErrConnectionAddressInvalid
	}
	// the API itself may have been typed
	site.Path = strings.TrimSuffix(site.Path, "/_apis")
	site.RawPath = ""

	return site, nil
}
