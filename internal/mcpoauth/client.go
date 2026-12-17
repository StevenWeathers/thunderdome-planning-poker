package mcpoauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
)

const (
	// metadataMaxBytes is far more than a client metadata document needs
	metadataMaxBytes = 64 << 10
	metadataTimeout  = 5 * time.Second
	metadataCacheTTL = 5 * time.Minute
	// metadataCacheMax bounds the memory the cache takes, as anyone can name a client
	metadataCacheMax = 500
	maxClientIDBytes = 2048
	maxClientName    = 100
)

var errInvalidClient = errors.New("invalid client metadata document")

// client is an app, known by its Client ID Metadata Document or because it registered itself. It is always public,
// proving itself with PKCE rather than a secret.
type client struct {
	id           string
	name         string
	redirectURIs []string
	consentURL   func(requestID string) string
}

func (c *client) GetID() string                    { return c.id }
func (c *client) RedirectURIs() []string           { return c.redirectURIs }
func (c *client) PostLogoutRedirectURIs() []string { return nil }
func (c *client) AuthMethod() oidc.AuthMethod      { return oidc.AuthMethodNone }
func (c *client) ResponseTypes() []oidc.ResponseType {
	return []oidc.ResponseType{oidc.ResponseTypeCode}
}
func (c *client) GrantTypes() []oidc.GrantType {
	return []oidc.GrantType{oidc.GrantTypeCode, oidc.GrantTypeRefreshToken}
}
func (c *client) LoginURL(requestID string) string    { return c.consentURL(requestID) }
func (c *client) AccessTokenType() op.AccessTokenType { return op.AccessTokenTypeBearer }
func (c *client) IDTokenLifetime() time.Duration      { return 0 }
func (c *client) DevMode() bool                       { return false }
func (c *client) RestrictAdditionalIdTokenScopes() func([]string) []string {
	return func(s []string) []string { return s }
}
func (c *client) RestrictAdditionalAccessTokenScopes() func([]string) []string {
	return func(s []string) []string { return s }
}
func (c *client) IsScopeAllowed(scope string) bool     { return scope == Scope }
func (c *client) IDTokenUserinfoClaimsAssertion() bool { return false }
func (c *client) ClockSkew() time.Duration             { return 0 }

// ApplicationType tells the library whether any port will do for a loopback redirect
func (c *client) ApplicationType() op.ApplicationType {
	if slices.ContainsFunc(c.redirectURIs, isLoopbackRedirect) {
		return op.ApplicationTypeNative
	}

	return op.ApplicationTypeWeb
}

// loopbackURL parses a plain HTTP address of this device, as apps that run on it listen on (RFC 8252)
func loopbackURL(uri string) (*url.URL, bool) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "http" || u.User != nil || strings.Contains(uri, "#") {
		return nil, false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return u, true
	}

	return nil, false
}

func isLoopbackRedirect(uri string) bool {
	_, ok := loopbackURL(uri)
	return ok
}

// validRedirectURI reports whether an app may be sent back to an address
func validRedirectURI(uri string) bool {
	if len(uri) > maxClientIDBytes {
		return false
	}
	if isLoopbackRedirect(uri) {
		return true
	}
	u, err := url.Parse(uri)

	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.Contains(uri, "#")
}

// redirectAllowed reports whether a redirect URI is one of an app's: exactly, apart from the port of a loopback
// address. The library ignores the scheme and host too, so this is checked first.
func redirectAllowed(registered []string, uri string) bool {
	if slices.Contains(registered, uri) {
		return true
	}
	asked, ok := loopbackURL(uri)

	return ok && slices.ContainsFunc(registered, func(r string) bool {
		known, ok := loopbackURL(r)
		return ok && known.Hostname() == asked.Hostname() && known.EscapedPath() == asked.EscapedPath() &&
			known.RawQuery == asked.RawQuery
	})
}

// clientName is what an app calls itself, or the host it returns to when it doesn't say
func clientName(name string, fallbackURL string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		if u, err := url.Parse(fallbackURL); err == nil {
			runes = []rune(u.Hostname())
		}
	}

	return string(runes[:min(len(runes), maxClientName)])
}

// clientDocuments fetches and remembers client metadata documents
type clientDocuments struct {
	http *http.Client

	mu    sync.Mutex
	cache map[string]cachedClient
}

type cachedClient struct {
	client  client
	expires time.Time
}

// newMetadataClient fetches from addresses strangers choose: HTTPS only, never to a private, loopback or link local
// address, no redirects, and with little time and size to work with
func newMetadataClient() *http.Client {
	return httpx.New(httpx.Options{
		BlockPrivateAddresses: true,
		HTTPSOnly:             true,
		MaxRedirects:          -1,
		Timeout:               metadataTimeout,
		MaxResponseBytes:      metadataMaxBytes,
	})
}

// validClientID reports whether an ID may be the address of a client metadata document
func validClientID(id string) bool {
	if len(id) > maxClientIDBytes {
		return false
	}
	u, err := url.Parse(id)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Contains(id, "#") {
		return false
	}

	// a path is required, without dot segments that would make two IDs name one document
	return u.Path != "" && u.Path != "/" && path.Clean(u.Path) == strings.TrimSuffix(u.Path, "/")
}

func (d *clientDocuments) get(ctx context.Context, id string) (client, error) {
	d.mu.Lock()
	cached, ok := d.cache[id]
	d.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.client, nil
	}

	c, err := d.fetch(ctx, id)
	if err != nil {
		return client{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cache == nil || len(d.cache) >= metadataCacheMax {
		d.cache = make(map[string]cachedClient)
	}
	d.cache[id] = cachedClient{client: c, expires: time.Now().Add(metadataCacheTTL)}

	return c, nil
}

func (d *clientDocuments) fetch(ctx context.Context, id string) (client, error) {
	if !validClientID(id) {
		return client{}, fmt.Errorf("%w: the client_id must be an HTTPS URL with a path", errInvalidClient)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, id, nil)
	if err != nil {
		return client{}, fmt.Errorf("create client metadata request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	res, err := d.http.Do(req)
	if err != nil {
		return client{}, fmt.Errorf("fetch client metadata: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return client{}, fmt.Errorf("%w: fetching it returned HTTP %d", errInvalidClient, res.StatusCode)
	}
	// the client's transport limits the size, this also holds for the clients tests use
	body, err := io.ReadAll(io.LimitReader(res.Body, metadataMaxBytes+1))
	if err != nil {
		return client{}, fmt.Errorf("read client metadata: %w", err)
	}
	if len(body) > metadataMaxBytes {
		return client{}, fmt.Errorf("%w: too large", errInvalidClient)
	}

	return parseClient(id, body)
}

func parseClient(id string, body []byte) (client, error) {
	var doc struct {
		ClientID     string   `json:"client_id"`
		ClientName   string   `json:"client_name"`
		RedirectURIs []string `json:"redirect_uris"`
		AuthMethod   string   `json:"token_endpoint_auth_method"`
		// ChatGPT lists every method it can use here, and the one it prefers above
		AuthMethods []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return client{}, fmt.Errorf("%w: not JSON", errInvalidClient)
	}
	if doc.ClientID != id {
		return client{}, fmt.Errorf("%w: its client_id isn't its own address", errInvalidClient)
	}
	if doc.AuthMethod != "" && doc.AuthMethod != string(oidc.AuthMethodNone) &&
		!slices.Contains(doc.AuthMethods, string(oidc.AuthMethodNone)) {
		return client{}, fmt.Errorf("%w: only clients without a secret or key are supported", errInvalidClient)
	}

	redirects := make([]string, 0, len(doc.RedirectURIs))
	for _, uri := range doc.RedirectURIs {
		if validRedirectURI(uri) {
			redirects = append(redirects, uri)
		}
	}
	if len(redirects) == 0 {
		return client{}, fmt.Errorf("%w: it has no HTTPS or loopback redirect_uri", errInvalidClient)
	}

	return client{id: id, name: clientName(doc.ClientName, id), redirectURIs: redirects}, nil
}
