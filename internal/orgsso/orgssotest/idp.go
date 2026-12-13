// Package orgssotest is a fake OpenID Connect identity provider over TLS, for tests of organization SSO
package orgssotest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"testing"
	"time"
)

const (
	// ClientID is the client the provider issues tokens to
	ClientID = "thunderdome-test"
	// ClientSecret is the client's secret
	ClientSecret = "client-secret"
	// Code is the only authorization code the token endpoint accepts
	Code = "good-code"
)

// Loopback is the private range the provider listens on, to allow in the client that calls it
var Loopback = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}

// IdP is an OpenID Connect provider whose ID tokens a test shapes. Change its fields through Set.
type IdP struct {
	Server *httptest.Server
	key    *rsa.PrivateKey

	mu sync.Mutex
	// Claims are those of the next ID token, Header its JOSE header
	Claims map[string]any
	Header map[string]any
	// Sign replaces RS256 signing by the provider's key, for tokens signed another way
	Sign func(signingInput string) []byte
	// Discovery overrides fields of the discovery document
	Discovery map[string]any
	// Verifiers are the PKCE verifiers the token endpoint was sent
	Verifiers []string
}

// New starts a provider that is stopped when the test ends
func New(t *testing.T) *IdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	idp := &IdP{key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		doc := map[string]any{
			"issuer":                                idp.Server.URL,
			"authorization_endpoint":                idp.Server.URL + "/authorize",
			"token_endpoint":                        idp.Server.URL + "/token",
			"jwks_uri":                              idp.Server.URL + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		}
		idp.mu.Lock()
		for k, v := range idp.Discovery {
			doc[k] = v
		}
		idp.mu.Unlock()
		_ = json.NewEncoder(w).Encode(doc)
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
			"n": B64(key.N.Bytes()), "e": B64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.PostForm.Get("code") != Code {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		idp.mu.Lock()
		idp.Verifiers = append(idp.Verifiers, r.PostForm.Get("code_verifier"))
		token := idp.token()
		idp.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "access", "token_type": "Bearer", "expires_in": 60, "id_token": token,
		})
	})
	idp.Server = httptest.NewTLSServer(mux)
	t.Cleanup(idp.Server.Close)
	idp.Reset("nonce-1")

	return idp
}

// URL is the provider's issuer
func (idp *IdP) URL() string {
	return idp.Server.URL
}

// Reset makes the next ID token a valid one with the nonce
func (idp *IdP) Reset(nonce string) {
	idp.mu.Lock()
	defer idp.mu.Unlock()
	now := time.Now()
	idp.Claims = map[string]any{
		"iss": idp.Server.URL, "aud": ClientID, "sub": "subject-1", "nonce": nonce,
		"iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
		"email": "Person@Example.com", "email_verified": true, "name": "Person",
	}
	idp.Header = map[string]any{"alg": "RS256", "kid": "test", "typ": "JWT"}
	idp.Sign = nil
	idp.Discovery = nil
}

// Set changes the provider while no request reads it
func (idp *IdP) Set(f func(idp *IdP)) {
	idp.mu.Lock()
	defer idp.mu.Unlock()
	f(idp)
}

func (idp *IdP) token() string {
	header, _ := json.Marshal(idp.Header)
	claims, _ := json.Marshal(idp.Claims)
	input := B64(header) + "." + B64(claims)
	var signature []byte
	if idp.Sign != nil {
		signature = idp.Sign(input)
	} else {
		digest := sha256.Sum256([]byte(input))
		signature, _ = rsa.SignPKCS1v15(rand.Reader, idp.key, crypto.SHA256, digest[:])
	}

	return input + "." + B64(signature)
}

// TLSConfig trusts the provider's certificate
func (idp *IdP) TLSConfig() *tls.Config {
	return Trusting(idp.Server)
}

// Trusting is a TLS config that trusts a test server's certificate
func Trusting(server *httptest.Server) *tls.Config {
	pool := x509.NewCertPool()
	pool.AddCert(server.Certificate())

	return &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
}

// B64 is unpadded base64url, as JOSE encodes
func B64(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}
