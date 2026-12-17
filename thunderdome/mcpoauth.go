package thunderdome

import (
	"context"
	"errors"
	"time"
)

// How long what is issued to apps connected over OAuth lasts
const (
	// MCPOAuthRequestTTL is how long a person has to sign in and answer a request to connect
	MCPOAuthRequestTTL = 10 * time.Minute
	// MCPOAuthCodeTTL is how long an app has to exchange an authorization code
	MCPOAuthCodeTTL = time.Minute
	// MCPOAuthAccessTokenTTL is how long an access token is good for
	MCPOAuthAccessTokenTTL = 15 * time.Minute
	// MCPOAuthRefreshTokenTTL is how long a connection lasts without being used
	MCPOAuthRefreshTokenTTL = 30 * 24 * time.Hour
	// registered apps are removed when never connected for this long, or idle for much longer after being
	MCPOAuthUnusedClientTTL = 24 * time.Hour
	MCPOAuthIdleClientTTL   = 90 * 24 * time.Hour
)

var (
	// ErrMCPOAuthNotFound is returned for a request, code or token that doesn't exist, has expired or was used
	ErrMCPOAuthNotFound = errors.New("OAUTH_NOT_FOUND")
)

// MCPOAuthRequest is an app's request to connect, from when it is made until its code is exchanged
type MCPOAuthRequest struct {
	ID          string
	ClientID    string
	ClientName  string
	RedirectURI string
	State       string
	// CodeChallenge is the PKCE S256 challenge
	CodeChallenge string
	// UserID is the person who approved it, empty until then
	UserID      string
	CreatedDate time.Time
}

// MCPOAuthGrant is a person's connection of an app
type MCPOAuthGrant struct {
	ID       string
	UserID   string
	ClientID string
}

// MCPOAuthConnection is a connected app as its person, or a global admin, sees it
type MCPOAuthConnection struct {
	ID string `json:"id"`
	// ClientName is what the app calls itself, which nothing verifies
	ClientName   string    `json:"clientName"`
	RedirectURI  string    `json:"redirectUri"`
	CreatedDate  time.Time `json:"createdDate"`
	LastUsedDate time.Time `json:"lastUsedDate"`
}

// MCPOAuthClient is an app that registered itself. Its name is whatever it says it is.
type MCPOAuthClient struct {
	ID           string
	Name         string
	RedirectURIs []string
	CreatedDate  time.Time
}

// MCPOAuthDataSvc keeps the requests, connections and tokens of apps connected to MCP with OAuth. Codes and tokens are
// given to it as they are, and it stores only their hashes.
type MCPOAuthDataSvc interface {
	// CreateClient stores a registered app and returns it with its new ID
	CreateClient(ctx context.Context, client MCPOAuthClient) (*MCPOAuthClient, error)
	GetClient(ctx context.Context, clientID string) (*MCPOAuthClient, error)
	CreateRequest(ctx context.Context, request MCPOAuthRequest) (string, error)
	// GetRequest returns a request nobody has answered
	GetRequest(ctx context.Context, requestID string) (*MCPOAuthRequest, error)
	// ApproveRequest records who approved a request and through which organization's SSO, once
	ApproveRequest(ctx context.Context, requestID string, userID string, ssoOrganizationID string) (*MCPOAuthRequest, error)
	DeleteRequest(ctx context.Context, requestID string) error
	SaveCode(ctx context.Context, requestID string, code string) error
	GetRequestByCode(ctx context.Context, code string) (*MCPOAuthRequest, error)
	// CreateGrant uses up an approved request, connecting the app and storing its first tokens
	CreateGrant(ctx context.Context, requestID string, accessTokenID string, refreshToken string) error
	// GetRefreshGrant returns the connection of a refresh token. One that was already used ends the connection, as
	// either the app or someone else holds a copy.
	GetRefreshGrant(ctx context.Context, refreshToken string) (*MCPOAuthGrant, error)
	// RotateTokens uses up a refresh token and stores those that replace it
	RotateTokens(ctx context.Context, refreshToken string, accessTokenID string, newRefreshToken string) error
	GetAccessTokenUser(ctx context.Context, accessTokenID string, userID string) (*User, error)
	RevokeGrant(ctx context.Context, grantID string, clientID string) error
	RevokeAccessToken(ctx context.Context, accessTokenID string, clientID string) error
	// ListConnections returns the apps a person has connected, the newest first
	ListConnections(ctx context.Context, userID string) ([]*MCPOAuthConnection, error)
	// Disconnect ends one of a person's connections, returning ErrMCPOAuthNotFound when it isn't theirs
	Disconnect(ctx context.Context, userID string, connectionID string) error
}
