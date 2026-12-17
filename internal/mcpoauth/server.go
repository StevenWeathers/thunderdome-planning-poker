// Package mcpoauth is the OAuth authorization server apps sign in to the MCP endpoint with. It follows the MCP
// authorization spec: the authorization code flow with PKCE, clients identified by Client ID Metadata Documents or
// Dynamic Client Registration, and access tokens that are only good for the MCP endpoint. github.com/zitadel/oidc does
// the protocol checks, this package gives it storage and clients, and mounts only what OAuth for MCP needs.
package mcpoauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// Scope is the one permission there is, everything the MCP tools do
	Scope = "mcp"

	// AuthorizePath, TokenPath, RevokePath and RegisterPath are where the endpoints are, under the issuer
	AuthorizePath = "/oauth2/authorize"
	TokenPath     = "/oauth2/token"
	RevokePath    = "/oauth2/revoke"
	RegisterPath  = "/oauth2/register"
	// ConsentPath is the page of the app that asks the person, followed by the request's ID
	ConsentPath = "/authorize-app/"

	maxRequestBytes = 64 << 10
	maxStateBytes   = 4096
)

// grantedScopes are those of every connection: offline_access says it has a refresh token
func grantedScopes() []string {
	return []string{Scope, oidc.ScopeOfflineAccess}
}

func cutGrantPrefix(id string) (string, bool) {
	return strings.CutPrefix(id, grantPrefix)
}

// Config is what the server needs
type Config struct {
	// Issuer is the address people reach the app at, without a trailing slash. It comes from configuration.
	Issuer string
	// Resource is the address of the MCP endpoint
	Resource string
	// Secret is the instance's secret the key that codes and access tokens are encrypted with is derived from
	Secret string
	Data   thunderdome.MCPOAuthDataSvc
	// HTTPClient fetches client metadata documents, nil for the one that only reaches public addresses
	HTTPClient *http.Client
	// OnError is told of failures that the app is only told are the server's
	OnError func(context.Context, error)
}

// Server is the authorization server
type Server struct {
	config   Config
	provider *op.Provider
	storage  *storage
}

// New returns the authorization server
func New(config Config) (*Server, error) {
	if config.HTTPClient == nil {
		config.HTTPClient = newMetadataClient()
	}
	s := &Server{config: config, storage: &storage{
		data:       config.Data,
		documents:  &clientDocuments{http: config.HTTPClient},
		consentURL: func(id string) string { return config.Issuer + ConsentPath + url.PathEscape(id) },
	}}

	mac := hmac.New(sha256.New, []byte(config.Secret))
	mac.Write([]byte("thunderdome mcp oauth"))
	provider, err := op.NewProvider(&op.Config{
		CryptoKey:             [32]byte(mac.Sum(nil)),
		CodeMethodS256:        true,
		GrantTypeRefreshToken: true,
		AuthorizationResponseIssParameterSupported: true,
	}, s.storage, func(bool) (op.IssuerFromRequest, error) {
		return func(*http.Request) string { return config.Issuer }, nil
	})
	if err != nil {
		return nil, err
	}
	s.provider = provider

	return s, nil
}

// authorizer adds what OAuth for MCP asks of an authorization request to what the library checks
type authorizer struct {
	*op.Provider
	// resources are those the request named
	resources []string
	resource  string
}

// ValidateAuthRequest is the library's hook to check an authorization request
func (a authorizer) ValidateAuthRequest(
	ctx context.Context, req *oidc.AuthRequest, store op.Storage, verifier *op.IDTokenHintVerifier,
) (string, error) {
	c, err := store.GetClientByClientID(ctx, req.ClientID)
	if err != nil {
		return "", oidc.ErrInvalidRequestRedirectURI().WithDescription("unable to retrieve client by id").WithParent(err)
	}
	if registered, ok := c.(*client); !ok || !redirectAllowed(registered.redirectURIs, req.RedirectURI) {
		return "", oidc.ErrInvalidRequestRedirectURI().WithDescription("the redirect_uri isn't one of the client's")
	}
	// the redirect URI is checked first, so the errors after it can be sent to it
	userID, err := op.ValidateAuthRequestClient(ctx, req, c, verifier)
	if err != nil {
		return "", err
	}
	if req.ResponseMode != "" && req.ResponseMode != oidc.ResponseModeQuery {
		req.ResponseMode = ""
		return "", oidc.ErrInvalidRequest().WithDescription("only the query response_mode is supported")
	}
	if req.CodeChallenge == "" || req.CodeChallengeMethod != oidc.CodeChallengeMethodS256 {
		return "", oidc.ErrInvalidRequest().WithDescription("PKCE with the S256 code_challenge_method is required")
	}
	if len(req.State) > maxStateBytes {
		req.State = ""
		return "", oidc.ErrInvalidRequest().WithDescription("state is too long")
	}
	if !validResources(a.resources, a.resource) {
		return "", invalidTarget()
	}

	return userID, nil
}

func invalidTarget() *oidc.Error {
	return &oidc.Error{ErrorType: "invalid_target", Description: "the resource isn't this server's MCP endpoint"}
}

// validResources reports whether each resource asked for is the MCP endpoint. Naming none means it too, as there is
// nothing else tokens are good for.
func validResources(resources []string, resource string) bool {
	return !slices.ContainsFunc(resources, func(r string) bool { return strings.TrimSuffix(r, "/") != resource })
}

// form reads a request's parameters, within a limit
func (s *Server) form(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, oidc.ErrInvalidRequest().WithDescription("cannot parse form"))
		return nil, false
	}
	w.Header().Set("Cache-Control", "no-store")

	return r.WithContext(op.ContextWithIssuer(r.Context(), s.config.Issuer)), true
}

// Authorize takes an authorization request and sends the browser on to the page that asks the person
func (s *Server) Authorize(w http.ResponseWriter, r *http.Request) {
	r, ok := s.form(w, r)
	if !ok {
		return
	}
	// there is one permission, so whatever is asked for gets it
	r.Form.Set("scope", strings.Join(grantedScopes(), " "))

	op.Authorize(w, r, authorizer{Provider: s.provider, resources: r.Form["resource"], resource: s.config.Resource})
}

// Token exchanges a code or a refresh token for tokens
func (s *Server) Token(w http.ResponseWriter, r *http.Request) {
	r, ok := s.form(w, r)
	if !ok {
		return
	}
	if !validResources(r.Form["resource"], s.config.Resource) {
		writeError(w, http.StatusBadRequest, invalidTarget())
		return
	}

	var request op.TokenRequest
	var c op.Client
	var refreshToken string
	switch oidc.GrantType(r.PostFormValue("grant_type")) {
	case oidc.GrantTypeCode:
		tokenReq, err := op.ParseAccessTokenRequest(r, s.provider.Decoder())
		if err == nil && (tokenReq.Code == "" || tokenReq.CodeVerifier == "") {
			err = oidc.ErrInvalidRequest().WithDescription("code and code_verifier are required")
		}
		if err == nil {
			request, c, err = op.ValidateAccessTokenRequest(r.Context(), tokenReq, s.provider)
		}
		if err != nil {
			op.RequestError(w, r, err, nil)
			return
		}
	case oidc.GrantTypeRefreshToken:
		tokenReq, err := op.ParseRefreshTokenRequest(r, s.provider.Decoder())
		if err == nil {
			// there is one scope, so a request can't narrow it
			tokenReq.Scopes = nil
			request, c, err = op.ValidateRefreshTokenRequest(r.Context(), tokenReq, s.provider)
		}
		if err != nil {
			op.RequestError(w, r, err, nil)
			return
		}
		refreshToken = tokenReq.RefreshToken
	default:
		writeError(w, http.StatusBadRequest, oidc.ErrUnsupportedGrantType())
		return
	}

	// the library's own token response adds an OpenID Connect ID token, which this server has no use for
	accessToken, newRefreshToken, validity, err := op.CreateAccessToken(
		r.Context(), request, op.AccessTokenTypeBearer, s.provider, c, refreshToken)
	if err != nil {
		op.RequestError(w, r, err, nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": accessToken, "token_type": "Bearer", "expires_in": int(validity.Round(time.Second).Seconds()),
		"refresh_token": newRefreshToken, "scope": strings.Join(grantedScopes(), " "),
	})
}

// Revoke ends a token at the app's request (RFC 7009)
func (s *Server) Revoke(w http.ResponseWriter, r *http.Request) {
	r, ok := s.form(w, r)
	if !ok {
		return
	}
	op.Revoke(w, r, s.provider)
}

// Request returns a request waiting for the person's answer
func (s *Server) Request(ctx context.Context, requestID string) (*thunderdome.MCPOAuthRequest, error) {
	return s.config.Data.GetRequest(ctx, requestID)
}

// Approve records the person's consent and returns where to send their browser, with the authorization code
func (s *Server) Approve(ctx context.Context, requestID string, userID string, ssoOrgID string) (string, error) {
	req, err := s.config.Data.ApproveRequest(ctx, requestID, userID, ssoOrgID)
	if err != nil {
		return "", err
	}

	return op.BuildAuthResponseCallbackURL(
		op.ContextWithIssuer(ctx, s.config.Issuer), authRequest{req}, authorizer{Provider: s.provider})
}

// Deny forgets a request the person refused and returns where to send their browser, to tell the app
func (s *Server) Deny(ctx context.Context, requestID string) (string, error) {
	req, err := s.config.Data.GetRequest(ctx, requestID)
	if err != nil {
		return "", err
	}
	if err := s.config.Data.DeleteRequest(ctx, requestID); err != nil {
		return "", err
	}
	denied := oidc.ErrAccessDenied().WithDescription("the request was denied")
	denied.State = req.State

	return op.AuthResponseURLWithIssuer(
		req.RedirectURI, oidc.ResponseTypeCode, "", denied, s.provider.Encoder(), s.config.Issuer)
}

// User returns the person an access token acts for
func (s *Server) User(ctx context.Context, accessToken string) (*thunderdome.User, error) {
	decrypted, err := s.provider.Crypto().Decrypt(accessToken)
	if err != nil {
		return nil, thunderdome.ErrMCPOAuthNotFound
	}
	tokenID, userID, ok := strings.Cut(decrypted, ":")
	if !ok {
		return nil, thunderdome.ErrMCPOAuthNotFound
	}

	return s.config.Data.GetAccessTokenUser(ctx, tokenID, userID)
}

// Metadata is the authorization server metadata (RFC 8414)
func (s *Server) Metadata() map[string]any {
	return map[string]any{
		"issuer":                                         s.config.Issuer,
		"authorization_endpoint":                         s.config.Issuer + AuthorizePath,
		"token_endpoint":                                 s.config.Issuer + TokenPath,
		"revocation_endpoint":                            s.config.Issuer + RevokePath,
		"registration_endpoint":                          s.config.Issuer + RegisterPath,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"revocation_endpoint_auth_methods_supported":     []string{"none"},
		"code_challenge_methods_supported":               []string{"S256"},
		"scopes_supported":                               grantedScopes(),
		"authorization_response_iss_parameter_supported": true,
		"client_id_metadata_document_supported":          true,
	}
}

// ResourceMetadata is the protected resource metadata of the MCP endpoint (RFC 9728)
func (s *Server) ResourceMetadata() map[string]any {
	return map[string]any{
		"resource":                 s.config.Resource,
		"authorization_servers":    []string{s.config.Issuer},
		"scopes_supported":         []string{Scope},
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "Thunderdome",
	}
}

// IsNotFound reports whether an error is for a request or token that doesn't exist or has run out
func IsNotFound(err error) bool {
	return errors.Is(err, thunderdome.ErrMCPOAuthNotFound)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, err *oidc.Error) {
	writeJSON(w, status, err)
}
