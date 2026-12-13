package orgsso

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso/orgssotest"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func providersFor(idp *orgssotest.IdP) *Providers {
	return &Providers{Client: NewClient(orgssotest.Loopback, idp.TLSConfig()), BaseURL: "https://thunderdome.test"}
}

func configFor(idp *orgssotest.IdP, version int) *thunderdome.OrgSSOProviderConfig {
	return &thunderdome.OrgSSOProviderConfig{
		OrganizationID: "org-1", IssuerURL: idp.URL(), ClientID: orgssotest.ClientID,
		ClientSecret: orgssotest.ClientSecret, Version: version,
	}
}

func TestProviderSignIn(t *testing.T) {
	idp := orgssotest.New(t)
	provider, err := providersFor(idp).Get(context.Background(), configFor(idp, 1))
	require.NoError(t, err)

	authURL, err := url.Parse(provider.AuthCodeURL("state-1", "nonce-1", "verifier-0123456789012345678901234567890123"))
	require.NoError(t, err)
	query := authURL.Query()
	assert.Equal(t, idp.URL()+"/authorize", authURL.Scheme+"://"+authURL.Host+authURL.Path)
	assert.Equal(t, "state-1", query.Get("state"))
	assert.Equal(t, "nonce-1", query.Get("nonce"))
	assert.Equal(t, "S256", query.Get("code_challenge_method"))
	challenge := sha256.Sum256([]byte("verifier-0123456789012345678901234567890123"))
	assert.Equal(t, orgssotest.B64(challenge[:]), query.Get("code_challenge"))
	assert.Equal(t, "https://thunderdome.test/oauth/org/org-1/callback", query.Get("redirect_uri"))
	assert.Contains(t, strings.Fields(query.Get("scope")), "openid")

	assertion, err := provider.Exchange(context.Background(), orgssotest.Code, "verifier-0123456789012345678901234567890123", "nonce-1")
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.OrgSSOAssertion{
		Issuer: idp.URL(), Subject: "subject-1", Email: "Person@Example.com", EmailVerified: true, Name: "Person",
	}, assertion)
	assert.Equal(t, []string{"verifier-0123456789012345678901234567890123"}, idp.Verifiers, "the PKCE verifier is sent")
}

func TestProviderRejectsTokens(t *testing.T) {
	idp := orgssotest.New(t)
	provider, err := providersFor(idp).Get(context.Background(), configFor(idp, 1))
	require.NoError(t, err)

	tests := []struct {
		name  string
		nonce string
		shape func(idp *orgssotest.IdP)
	}{
		{"wrong issuer", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["iss"] = "https://attacker.test" }},
		{"wrong audience", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["aud"] = "another-client" }},
		{"expired", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["exp"] = time.Now().Add(-time.Hour).Unix() }},
		{"wrong nonce", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["nonce"] = "nonce-2" }},
		{"no nonce", "nonce-1", func(idp *orgssotest.IdP) { delete(idp.Claims, "nonce") }},
		{"nonce expected but none kept", "", func(idp *orgssotest.IdP) { idp.Claims["nonce"] = "" }},
		{"no subject", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["sub"] = "" }},
		{"issued to another party", "nonce-1", func(idp *orgssotest.IdP) { idp.Claims["azp"] = "another-client" }},
		{"several audiences without azp", "nonce-1", func(idp *orgssotest.IdP) {
			idp.Claims["aud"] = []string{orgssotest.ClientID, "another-client"}
		}},
		{"unsigned", "nonce-1", func(idp *orgssotest.IdP) {
			idp.Header["alg"] = "none"
			idp.Sign = func(string) []byte { return nil }
		}},
		{"signed with the client secret", "nonce-1", func(idp *orgssotest.IdP) {
			idp.Header["alg"] = "HS256"
			idp.Sign = func(input string) []byte {
				mac := hmac.New(sha256.New, []byte(orgssotest.ClientSecret))
				mac.Write([]byte(input))
				return mac.Sum(nil)
			}
		}},
		{"signed by another key", "nonce-1", func(idp *orgssotest.IdP) {
			other, _ := rsa.GenerateKey(rand.Reader, 2048)
			idp.Sign = func(input string) []byte {
				digest := sha256.Sum256([]byte(input))
				signature, _ := rsa.SignPKCS1v15(rand.Reader, other, crypto.SHA256, digest[:])
				return signature
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idp.Reset("nonce-1")
			idp.Set(tt.shape)
			_, err := provider.Exchange(context.Background(), orgssotest.Code, "verifier", tt.nonce)
			assert.ErrorIs(t, err, ErrTokenInvalid)
		})
	}

	t.Run("bad code", func(t *testing.T) {
		idp.Reset("nonce-1")
		_, err := provider.Exchange(context.Background(), "bad-code", "verifier", "nonce-1")
		assert.Error(t, err)
	})
}

func TestProviderEmailVerified(t *testing.T) {
	idp := orgssotest.New(t)
	provider, err := providersFor(idp).Get(context.Background(), configFor(idp, 1))
	require.NoError(t, err)

	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{"true", true, true},
		{"string true", "true", true},
		{"false", false, false},
		{"string false", "false", false},
		{"other", "yes", false},
		{"one", 1, false},
		{"missing", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idp.Reset("nonce-1")
			idp.Set(func(idp *orgssotest.IdP) {
				if tt.value == nil {
					delete(idp.Claims, "email_verified")
				} else {
					idp.Claims["email_verified"] = tt.value
				}
			})
			assertion, err := provider.Exchange(context.Background(), orgssotest.Code, "verifier", "nonce-1")
			require.NoError(t, err)
			assert.Equal(t, tt.want, assertion.EmailVerified)
		})
	}
}

func TestProvidersCache(t *testing.T) {
	idp := orgssotest.New(t)
	providers := providersFor(idp)
	ctx := context.Background()

	first, err := providers.Get(ctx, configFor(idp, 1))
	require.NoError(t, err)
	again, err := providers.Get(ctx, configFor(idp, 1))
	require.NoError(t, err)
	assert.Same(t, first, again, "kept while the configuration is unchanged")

	changed, err := providers.Get(ctx, configFor(idp, 2))
	require.NoError(t, err)
	assert.NotSame(t, first, changed, "discovered again once it changes")

	providers.Forget("org-1")
	forgotten, err := providers.Get(ctx, configFor(idp, 2))
	require.NoError(t, err)
	assert.NotSame(t, changed, forgotten)

	// one organization's provider failing doesn't touch another's
	broken := configFor(idp, 1)
	broken.OrganizationID = "org-2"
	broken.IssuerURL = idp.URL() + "/missing"
	_, err = providers.Get(ctx, broken)
	assert.Error(t, err)
	kept, err := providers.Get(ctx, configFor(idp, 2))
	require.NoError(t, err)
	assert.Same(t, forgotten, kept)
}

func TestDiscover(t *testing.T) {
	idp := orgssotest.New(t)
	ctx := context.Background()

	t.Run("valid", func(t *testing.T) {
		idp.Reset("")
		assert.NoError(t, providersFor(idp).Discover(ctx, idp.URL()))
	})

	t.Run("issuer must match exactly", func(t *testing.T) {
		idp.Reset("")
		idp.Set(func(idp *orgssotest.IdP) { idp.Discovery = map[string]any{"issuer": idp.URL() + "/"} })
		assert.ErrorIs(t, providersFor(idp).Discover(ctx, idp.URL()), thunderdome.ErrOrgSSOIssuerInvalid)
	})

	t.Run("endpoints must be https", func(t *testing.T) {
		idp.Reset("")
		idp.Set(func(idp *orgssotest.IdP) {
			idp.Discovery = map[string]any{"token_endpoint": "http://" + strings.TrimPrefix(idp.URL(), "https://") + "/token"}
		})
		assert.ErrorIs(t, providersFor(idp).Discover(ctx, idp.URL()), thunderdome.ErrOrgSSOIssuerInvalid)
	})

	t.Run("orgssotest.Loopback is refused unless allowed", func(t *testing.T) {
		idp.Reset("")
		providers := &Providers{Client: NewClient(nil, idp.TLSConfig())}
		err := providers.Discover(ctx, idp.URL())
		assert.ErrorIs(t, err, httpx.ErrAddressNotAllowed)
	})

	t.Run("a name for orgssotest.Loopback is refused by its address", func(t *testing.T) {
		idp.Reset("")
		providers := &Providers{Client: NewClient(nil, idp.TLSConfig())}
		err := providers.Discover(ctx, strings.Replace(idp.URL(), "127.0.0.1", "localhost", 1))
		assert.ErrorIs(t, err, httpx.ErrAddressNotAllowed)
	})

	t.Run("plain http is refused", func(t *testing.T) {
		plain := httptest.NewServer(http.NotFoundHandler())
		defer plain.Close()
		err := providersFor(idp).Discover(ctx, plain.URL)
		assert.ErrorIs(t, err, httpx.ErrSchemeNotAllowed)
	})
}

func TestDiscoverRedirects(t *testing.T) {
	ctx := context.Background()

	for name, target := range map[string]string{
		"to cloud metadata":       "https://169.254.169.254/latest/meta-data/",
		"to another private host": "https://10.0.0.1/.well-known/openid-configuration",
		"down to http":            "http://127.0.0.1/.well-known/openid-configuration",
	} {
		t.Run(name, func(t *testing.T) {
			redirecting := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, target, http.StatusFound)
			}))
			defer redirecting.Close()
			providers := &Providers{Client: NewClient(orgssotest.Loopback, orgssotest.Trusting(redirecting))}

			err := providers.Discover(ctx, redirecting.URL)
			assert.Error(t, err)
		})
	}

	t.Run("too many redirects", func(t *testing.T) {
		var redirecting *httptest.Server
		redirecting = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, redirecting.URL+r.URL.Path+"x", http.StatusFound)
		}))
		defer redirecting.Close()
		providers := &Providers{Client: NewClient(orgssotest.Loopback, orgssotest.Trusting(redirecting))}

		err := providers.Discover(ctx, redirecting.URL)
		assert.ErrorIs(t, err, httpx.ErrRedirectNotAllowed)
	})
}

func TestNormalizeIssuerURL(t *testing.T) {
	tests := []struct {
		raw  string
		want string
		ok   bool
	}{
		{"https://idp.example.com", "https://idp.example.com", true},
		{" https://idp.example.com/tenant/ ", "https://idp.example.com/tenant/", true},
		{"http://idp.example.com", "", false},
		{"https://user:pass@idp.example.com", "", false},
		{"https://idp.example.com?x=1", "", false},
		{"https://idp.example.com#x", "", false},
		{"https:idp.example.com", "", false},
		{"idp.example.com", "", false},
		{"", "", false},
		{"https://" + strings.Repeat("a", thunderdome.MaxOrgSSOIssuerURLLength), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := NormalizeIssuerURL(tt.raw)
			if !tt.ok {
				assert.ErrorIs(t, err, thunderdome.ErrOrgSSOIssuerInvalid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
