// Package orgsso signs organization members in through their organization's own OpenID Connect identity provider.
// Every address it calls was typed by an organization admin, so it only calls them over HTTPS on public networks,
// unless the server admin allowed a private range.
package orgsso

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	// requestTimeout bounds each call to an identity provider
	requestTimeout = 10 * time.Second
	// maxResponseBytes is far more than discovery, keys or tokens need
	maxResponseBytes = 1 << 20
	// maxRedirects followed by discovery and key fetches, each to the same origin over HTTPS
	maxRedirects = 3
)

// signingAlgorithms are the only ID token signatures accepted. Symmetric and unsigned tokens never are.
var signingAlgorithms = []string{
	oidc.RS256, oidc.RS384, oidc.RS512, oidc.ES256, oidc.ES384, oidc.ES512, oidc.PS256, oidc.PS384, oidc.PS512,
	oidc.EdDSA,
}

// scopes requested of every identity provider
var scopes = []string{oidc.ScopeOpenID, "email", "profile"}

var (
	// ErrTokenInvalid is returned for an ID token that fails any check
	ErrTokenInvalid = errors.New("SSO_TOKEN_INVALID")
)

// NewClient returns the HTTP client for calling identity providers. allowed are private ranges a server admin let it
// reach, tlsConfig replaces the default TLS settings for tests.
func NewClient(allowed []netip.Prefix, tlsConfig *tls.Config) *http.Client {
	return httpx.New(httpx.Options{
		BlockPrivateAddresses: true,
		AllowedPrefixes:       allowed,
		HTTPSOnly:             true,
		MaxRedirects:          maxRedirects,
		Timeout:               requestTimeout,
		MaxResponseBytes:      maxResponseBytes,
		TLSConfig:             tlsConfig,
	})
}

// NormalizeIssuerURL returns the issuer as it must match the identity provider's, or an error for an address that
// isn't an absolute HTTPS URL of a host, without credentials, query or fragment
func NormalizeIssuerURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > thunderdome.MaxOrgSSOIssuerURLLength {
		return "", thunderdome.ErrOrgSSOIssuerInvalid
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		u.Opaque != "" || strings.Contains(raw, "#") {
		return "", thunderdome.ErrOrgSSOIssuerInvalid
	}

	return raw, nil
}

// CallbackURL is where an organization's identity provider sends people back to, registered with it as the exact
// redirect URI
func CallbackURL(baseURL string, orgID string) string {
	return baseURL + "/oauth/org/" + orgID + "/callback"
}

// Provider is an organization's identity provider, as discovered with one version of its configuration
type Provider struct {
	version  int
	expires  time.Time
	oauth2   *oauth2.Config
	verifier *oidc.IDTokenVerifier
	client   *http.Client
	clientID string
}

// Providers discovers organizations' identity providers and keeps them for a while, per configuration version, so
// a change to a configuration is used at once. A provider that can't be discovered only fails its organization.
type Providers struct {
	Client  *http.Client
	BaseURL string

	mu    sync.Mutex
	cache map[string]*Provider
}

// Get returns the identity provider of the configuration, discovering it again once the configuration changed or
// the cached one is too old
func (p *Providers) Get(ctx context.Context, cfg *thunderdome.OrgSSOProviderConfig) (*Provider, error) {
	p.mu.Lock()
	if cached, ok := p.cache[cfg.OrganizationID]; ok && cached.version == cfg.Version && time.Now().Before(cached.expires) {
		p.mu.Unlock()
		return cached, nil
	}
	p.mu.Unlock()

	provider, err := p.discover(ctx, cfg)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cache == nil {
		p.cache = make(map[string]*Provider)
	}
	p.cache[cfg.OrganizationID] = provider

	return provider, nil
}

// Forget drops the organization's cached identity provider
func (p *Providers) Forget(orgID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.cache, orgID)
}

// Discover checks that the issuer answers discovery as an identity provider should, for validating a configuration
// before it is saved
func (p *Providers) Discover(ctx context.Context, issuer string) error {
	_, err := p.newOIDCProvider(ctx, issuer)

	return err
}

func (p *Providers) newOIDCProvider(ctx context.Context, issuer string) (*oidc.Provider, error) {
	ctx, cancel := context.WithTimeout(oidc.ClientContext(ctx, p.Client), requestTimeout)
	defer cancel()
	// discovery fails unless the document names exactly this issuer
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", thunderdome.ErrOrgSSOIssuerInvalid, err)
	}
	endpoint := provider.Endpoint()
	for _, address := range []string{endpoint.AuthURL, endpoint.TokenURL} {
		if u, err := url.Parse(address); err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, fmt.Errorf("%w: endpoint is not https", thunderdome.ErrOrgSSOIssuerInvalid)
		}
	}

	return provider, nil
}

func (p *Providers) discover(ctx context.Context, cfg *thunderdome.OrgSSOProviderConfig) (*Provider, error) {
	provider, err := p.newOIDCProvider(ctx, cfg.IssuerURL)
	if err != nil {
		return nil, err
	}

	// the key set outlives this request, so it gets a context of its own that only carries the client
	keyCtx := oidc.ClientContext(context.Background(), p.Client)

	return &Provider{
		version:  cfg.Version,
		expires:  time.Now().Add(thunderdome.OrgSSOProviderCacheTTL),
		client:   p.Client,
		clientID: cfg.ClientID,
		oauth2: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  CallbackURL(p.BaseURL, cfg.OrganizationID),
			Endpoint:     provider.Endpoint(),
			Scopes:       scopes,
		},
		verifier: provider.VerifierContext(keyCtx, &oidc.Config{
			ClientID:             cfg.ClientID,
			SupportedSigningAlgs: signingAlgorithms,
		}),
	}, nil
}

// AuthCodeURL is where the browser signs in, with PKCE (S256) and the nonce the ID token must carry
func (p *Provider) AuthCodeURL(state string, nonce string, verifier string) string {
	return p.oauth2.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
}

// Exchange trades the authorization code for tokens and returns who signed in, from the ID token once it passes
// every check: its signature by one of the provider's keys with an allowed algorithm, its issuer, audience, expiry
// and nonce
func (p *Provider) Exchange(ctx context.Context, code string, verifier string, nonce string) (*thunderdome.OrgSSOAssertion, error) {
	ctx, cancel := context.WithTimeout(context.WithValue(ctx, oauth2.HTTPClient, p.client), requestTimeout)
	defer cancel()

	token, err := p.oauth2.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, fmt.Errorf("%w: no id_token", ErrTokenInvalid)
	}

	return p.verify(ctx, rawIDToken, nonce)
}

func (p *Provider) verify(ctx context.Context, rawIDToken string, nonce string) (*thunderdome.OrgSSOAssertion, error) {
	idToken, err := p.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	if nonce == "" || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return nil, fmt.Errorf("%w: nonce", ErrTokenInvalid)
	}
	if idToken.Subject == "" {
		return nil, fmt.Errorf("%w: no subject", ErrTokenInvalid)
	}

	var claims struct {
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Name          string          `json:"name"`
		AuthorizedFor string          `json:"azp"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("%w: claims: %v", ErrTokenInvalid, err)
	}
	// a token for several audiences must say it was issued to this client
	if len(idToken.Audience) > 1 && claims.AuthorizedFor != p.clientID {
		return nil, fmt.Errorf("%w: azp", ErrTokenInvalid)
	}
	if claims.AuthorizedFor != "" && claims.AuthorizedFor != p.clientID {
		return nil, fmt.Errorf("%w: azp", ErrTokenInvalid)
	}

	return &thunderdome.OrgSSOAssertion{
		Issuer:        idToken.Issuer,
		Subject:       idToken.Subject,
		Email:         strings.TrimSpace(claims.Email),
		EmailVerified: emailVerified(claims.EmailVerified),
		Name:          claims.Name,
	}, nil
}

// emailVerified is true only for a claim of true. Some providers send it as the string "true"; a missing, false or
// any other value is unverified.
func emailVerified(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))

	return slices.Contains([]string{`true`, `"true"`}, value)
}
