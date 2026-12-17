package mcpoauth

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// errUnsupported is returned for what the library asks of an OpenID provider that this server doesn't do
var errUnsupported = errors.New("not supported")

// authRequest is a stored request as the library sees it
type authRequest struct {
	*thunderdome.MCPOAuthRequest
}

func (a authRequest) GetID() string                      { return a.ID }
func (a authRequest) GetACR() string                     { return "" }
func (a authRequest) GetAMR() []string                   { return nil }
func (a authRequest) GetAudience() []string              { return []string{a.ClientID} }
func (a authRequest) GetAuthTime() time.Time             { return a.CreatedDate }
func (a authRequest) GetClientID() string                { return a.ClientID }
func (a authRequest) GetNonce() string                   { return "" }
func (a authRequest) GetRedirectURI() string             { return a.RedirectURI }
func (a authRequest) GetResponseType() oidc.ResponseType { return oidc.ResponseTypeCode }
func (a authRequest) GetResponseMode() oidc.ResponseMode { return "" }
func (a authRequest) GetScopes() []string                { return grantedScopes() }
func (a authRequest) GetState() string                   { return a.State }
func (a authRequest) GetSubject() string                 { return a.UserID }
func (a authRequest) Done() bool                         { return a.UserID != "" }
func (a authRequest) GetCodeChallenge() *oidc.CodeChallenge {
	return &oidc.CodeChallenge{Challenge: a.CodeChallenge, Method: oidc.CodeChallengeMethodS256}
}

// refreshRequest is the connection a refresh token belongs to, as the library sees it
type refreshRequest struct {
	grant *thunderdome.MCPOAuthGrant
}

func (r refreshRequest) GetAMR() []string          { return nil }
func (r refreshRequest) GetAudience() []string     { return []string{r.grant.ClientID} }
func (r refreshRequest) GetAuthTime() time.Time    { return time.Time{} }
func (r refreshRequest) GetClientID() string       { return r.grant.ClientID }
func (r refreshRequest) GetScopes() []string       { return grantedScopes() }
func (r refreshRequest) GetSubject() string        { return r.grant.UserID }
func (r refreshRequest) SetCurrentScopes([]string) {}

// storage adapts the data service and client documents to what the library asks for
type storage struct {
	data       thunderdome.MCPOAuthDataSvc
	documents  *clientDocuments
	consentURL func(requestID string) string
}

// client returns an app: one that registered itself, or one whose ID is the address of its metadata document
func (s *storage) client(ctx context.Context, clientID string) (client, error) {
	if strings.HasPrefix(clientID, "https://") {
		return s.documents.get(ctx, clientID)
	}
	registered, err := s.data.GetClient(ctx, clientID)
	if err != nil {
		return client{}, err
	}

	return client{id: registered.ID, name: registered.Name, redirectURIs: registered.RedirectURIs}, nil
}

func (s *storage) GetClientByClientID(ctx context.Context, clientID string) (op.Client, error) {
	c, err := s.client(ctx, clientID)
	if err != nil {
		return nil, err
	}
	c.consentURL = s.consentURL

	return &c, nil
}

func (s *storage) CreateAuthRequest(ctx context.Context, req *oidc.AuthRequest, _ string) (op.AuthRequest, error) {
	c, err := s.client(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}
	r := thunderdome.MCPOAuthRequest{
		ClientID: req.ClientID, ClientName: c.name, RedirectURI: req.RedirectURI, State: req.State,
		CodeChallenge: req.CodeChallenge,
	}
	r.ID, err = s.data.CreateRequest(ctx, r)
	if err != nil {
		return nil, err
	}

	return authRequest{&r}, nil
}

func (s *storage) AuthRequestByCode(ctx context.Context, code string) (op.AuthRequest, error) {
	r, err := s.data.GetRequestByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	return authRequest{r}, nil
}

func (s *storage) SaveAuthCode(ctx context.Context, requestID string, code string) error {
	return s.data.SaveCode(ctx, requestID, code)
}

func (s *storage) DeleteAuthRequest(ctx context.Context, requestID string) error {
	return s.data.DeleteRequest(ctx, requestID)
}

func (s *storage) CreateAccessAndRefreshTokens(
	ctx context.Context, request op.TokenRequest, currentRefreshToken string,
) (string, string, time.Time, error) {
	accessTokenID, refreshToken := rand.Text(), rand.Text()
	expires := time.Now().Add(thunderdome.MCPOAuthAccessTokenTTL)

	var err error
	switch r := request.(type) {
	case authRequest:
		err = s.data.CreateGrant(ctx, r.ID, accessTokenID, refreshToken)
	case refreshRequest:
		err = s.data.RotateTokens(ctx, currentRefreshToken, accessTokenID, refreshToken)
	default:
		err = errUnsupported
	}
	if errors.Is(err, thunderdome.ErrMCPOAuthNotFound) {
		err = oidc.ErrInvalidGrant()
	}
	if err != nil {
		return "", "", time.Time{}, err
	}

	return accessTokenID, refreshToken, expires, nil
}

func (s *storage) TokenRequestByRefreshToken(ctx context.Context, refreshToken string) (op.RefreshTokenRequest, error) {
	grant, err := s.data.GetRefreshGrant(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	return refreshRequest{grant}, nil
}

// grantPrefix marks the ID of a connection, to tell it from an access token's when revoking
const grantPrefix = "grant:"

func (s *storage) GetRefreshTokenInfo(ctx context.Context, clientID string, token string) (string, string, error) {
	grant, err := s.data.GetRefreshGrant(ctx, token)
	if errors.Is(err, thunderdome.ErrMCPOAuthNotFound) {
		return "", "", op.ErrInvalidRefreshToken
	} else if err != nil {
		return "", "", err
	}
	if grant.ClientID != clientID {
		return "", "", op.ErrInvalidRefreshToken
	}

	return grant.UserID, grantPrefix + grant.ID, nil
}

// RevokeToken ends the whole connection for a refresh token, and only the token itself for an access token. userID
// is empty when the library couldn't tell what the token is, which there is then nothing to revoke of.
func (s *storage) RevokeToken(ctx context.Context, tokenOrTokenID string, userID string, clientID string) *oidc.Error {
	if userID == "" {
		return nil
	}
	var err error
	if grantID, ok := cutGrantPrefix(tokenOrTokenID); ok {
		err = s.data.RevokeGrant(ctx, grantID, clientID)
	} else {
		err = s.data.RevokeAccessToken(ctx, tokenOrTokenID, clientID)
	}
	if err != nil {
		return oidc.ErrServerError().WithParent(err)
	}

	return nil
}

// what follows is asked of an OpenID provider, this server only issues access tokens for its MCP endpoint

func (s *storage) CreateAccessToken(context.Context, op.TokenRequest) (string, time.Time, error) {
	return "", time.Time{}, errUnsupported
}
func (s *storage) AuthRequestByID(context.Context, string) (op.AuthRequest, error) {
	return nil, errUnsupported
}
func (s *storage) TerminateSession(context.Context, string, string) error { return errUnsupported }
func (s *storage) SigningKey(context.Context) (op.SigningKey, error)      { return nil, errUnsupported }
func (s *storage) SignatureAlgorithms(context.Context) ([]jose.SignatureAlgorithm, error) {
	return nil, errUnsupported
}
func (s *storage) KeySet(context.Context) ([]op.Key, error) { return nil, errUnsupported }
func (s *storage) AuthorizeClientIDSecret(context.Context, string, string) error {
	return errUnsupported
}
func (s *storage) SetUserinfoFromScopes(context.Context, *oidc.UserInfo, string, string, []string) error {
	return errUnsupported
}
func (s *storage) SetUserinfoFromToken(context.Context, *oidc.UserInfo, string, string, string) error {
	return errUnsupported
}
func (s *storage) SetIntrospectionFromToken(context.Context, *oidc.IntrospectionResponse, string, string, string) error {
	return errUnsupported
}
func (s *storage) GetPrivateClaimsFromScopes(context.Context, string, string, []string) (map[string]any, error) {
	return nil, errUnsupported
}
func (s *storage) GetKeyByIDAndClientID(context.Context, string, string) (*jose.JSONWebKey, error) {
	return nil, errUnsupported
}
func (s *storage) ValidateJWTProfileScopes(context.Context, string, []string) ([]string, error) {
	return nil, errUnsupported
}
func (s *storage) Health(context.Context) error { return nil }
