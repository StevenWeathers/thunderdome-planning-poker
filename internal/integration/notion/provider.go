// Package notion connects to Notion, signing in with the token of an internal integration, to import its pages into a
// wiki
package notion

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var (
	_ integration.Provider        = Provider{}
	_ integration.WikiPagesReader = (*client)(nil)
)

// notionInterval is how long to wait between calls, as Notion limits them to an average of three a second
const notionInterval = 350 * time.Millisecond

// Provider provides Notion. Notion is only served from its own API address, so the address a connection is given is
// only checked to be it, and the token is never sent anywhere else.
type Provider struct {
	// APIURL is where calls are made, which is Notion's own unless a test says otherwise
	APIURL string
	// Interval is how long is waited between calls when APIURL is a test's, as Notion's own is waited for as it asks
	Interval time.Duration
}

// Descriptor describes Notion, which can only be read from
func (Provider) Descriptor() integration.Descriptor {
	return integration.Descriptor{ID: thunderdome.ProviderNotion, Name: "Notion", RequiresHTTPS: true, ReadOnly: true}
}

// Open returns a client for the connection
func (p Provider) Open(conn thunderdome.Connection, credentials integration.CredentialSource, httpClient *http.Client,
) (integration.Client, error) {
	if !strings.EqualFold(strings.TrimRight(conn.BaseURL, "/"), wikiimport.NotionAPIURL) {
		return nil, thunderdome.ErrConnectionAddressInvalid
	}
	api, wait := wikiimport.NotionAPIURL, notionInterval
	if p.APIURL != "" {
		api, wait = p.APIURL, p.Interval
	}

	return &client{api: api, interval: wait, credentials: credentials, http: httpClient}, nil
}

type client struct {
	api         string
	interval    time.Duration
	credentials integration.CredentialSource
	http        *http.Client
}

// reader is a reader of Notion's API with the connection's token
func (c *client) reader(ctx context.Context) (*wikiimport.NotionAPI, error) {
	token, err := c.credentials.Token(ctx)
	if err != nil {
		return nil, err
	}

	return wikiimport.NewNotionAPI(ctx, token, c.api, c.http, c.interval), nil
}

// refused is a token Notion won't take, as the connection's token being rejected
func refused(err error) error {
	if errors.Is(err, wikiimport.ErrNotionToken) {
		return thunderdome.ErrConnectionUnauthorized
	}

	return err
}

// Verify checks that Notion accepts the token, and says whose it is
func (c *client) Verify(ctx context.Context) (thunderdome.ExternalAccount, error) {
	api, err := c.reader(ctx)
	if err != nil {
		return thunderdome.ExternalAccount{}, err
	}
	name, id, err := api.Me()
	if err != nil {
		return thunderdome.ExternalAccount{}, refused(err)
	}

	return thunderdome.ExternalAccount{ID: id, Name: name}, nil
}

// WikiPages lists the pages the integration has been given
func (c *client) WikiPages(ctx context.Context) ([]wikiimport.NotionPage, error) {
	api, err := c.reader(ctx)
	if err != nil {
		return nil, err
	}
	pages, err := api.Search()

	return pages, refused(err)
}

// ReadWikiPages reads the pages chosen, and those under them
func (c *client) ReadWikiPages(ctx context.Context, ids []string) (wikiimport.Source, error) {
	api, err := c.reader(ctx)
	if err != nil {
		return nil, err
	}
	api.Choose(ids)

	return api, nil
}
