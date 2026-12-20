package authapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// mcpPath is the MCP endpoint, under the path prefix
const mcpPath = "/api/mcp"

// protectedResourceWellKnown and authServerWellKnown are where clients look for metadata (RFC 9728, RFC 8414)
const (
	protectedResourceWellKnown = "/.well-known/oauth-protected-resource"
	authServerWellKnown        = "/.well-known/oauth-authorization-server"
)

// MCPOAuthEnabled reports whether apps may sign in to MCP with OAuth, which needs MCP itself
func (s *Service) MCPOAuthEnabled() bool {
	return s.Config.FeatureMCPOAuth && s.Config.FeatureMCP && s.Config.ExternalAPIEnabled
}

// RegisterMCPOAuthRoutes adds discovery, the OAuth endpoints and the consent API
func (s *Service) RegisterMCPOAuthRoutes(router *http.ServeMux, prefix string) {
	server, err := mcpoauth.New(mcpoauth.Config{
		Issuer:     s.baseURL(),
		Resource:   s.baseURL() + mcpPath,
		Secret:     s.Config.MCPOAuthSecret,
		Data:       s.MCPOAuthDataSvc,
		HTTPClient: s.MCPOAuthHTTPClient,
		OnError: func(ctx context.Context, err error) {
			s.Logger.Ctx(ctx).Error("mcp oauth register error", zap.Error(err))
		},
	})
	if err != nil {
		s.Logger.Fatal("mcp oauth setup error", zap.Error(err))
	}
	s.mcpOAuth = server

	// Behind a path prefix, clients insert the well known part before the prefix, so both places are served
	for _, path := range uniqueStrings(
		protectedResourceWellKnown, protectedResourceWellKnown+prefix+mcpPath, prefix+protectedResourceWellKnown,
	) {
		router.Handle(path, publicMetadata(server.ResourceMetadata()))
	}
	for _, path := range uniqueStrings(authServerWellKnown+prefix, prefix+authServerWellKnown) {
		router.Handle(path, publicMetadata(server.Metadata()))
	}

	// authorization is a person's browser. Tokens come from the apps' servers, which share few addresses between
	// many people, so they are allowed far more.
	authorize := ratelimit.New(30, time.Minute)
	tokens := ratelimit.New(600, time.Minute)
	// anyone may register, so it has its own, much lower, limit
	register := ratelimit.New(20, time.Minute)
	router.Handle("POST "+prefix+mcpoauth.RegisterPath, s.ipLimited(register, server.Register))
	router.Handle("GET "+prefix+mcpoauth.AuthorizePath, s.ipLimited(authorize, server.Authorize))
	router.Handle("POST "+prefix+mcpoauth.AuthorizePath, s.ipLimited(authorize, server.Authorize))
	router.Handle("POST "+prefix+mcpoauth.TokenPath, s.ipLimited(tokens, server.Token))
	router.Handle("POST "+prefix+mcpoauth.RevokePath, s.ipLimited(tokens, server.Revoke))

	// consent is only ever given by the person signed in to the app, never by an API key or another connected app
	person := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(h)))
	}
	requests := prefix + "/api/oauth-requests/{requestId}"
	router.Handle("GET "+requests, person(s.handleGetMCPOAuthRequest()))
	router.Handle("POST "+requests+"/approve", person(s.handleApproveMCPOAuthRequest()))
	router.Handle("POST "+requests+"/deny", person(s.handleDenyMCPOAuthRequest()))

	// connected apps are listed and disconnected by their person, and for another user by a global admin
	router.Handle("GET "+prefix+"/api/oauth-apps", person(s.handleGetMCPOAuthApps()))
	router.Handle("DELETE "+prefix+"/api/oauth-apps/{appId}", person(s.handleDisconnectMCPOAuthApp()))
	admin := prefix + "/api/admin/users/{userId}/oauth-apps"
	router.Handle("GET "+admin, s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminGetMCPOAuthApps())))
	router.Handle("DELETE "+admin+"/{appId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminDisconnectMCPOAuthApp())))
}

func uniqueStrings(values ...string) []string {
	seen := make(map[string]bool, len(values))
	unique := make([]string, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			unique = append(unique, v)
		}
	}

	return unique
}

// publicMetadata serves a discovery document, which pages of any origin may read
func publicMetadata(document map[string]any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Mcp-Protocol-Version")
		switch r.Method {
		case http.MethodOptions:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet, http.MethodHead:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(document)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

func (s *Service) ipLimited(limiter *ratelimit.Limiter, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow(ratelimit.ClientAddr(r, s.Config.TrustedProxies), time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		h(w, r)
	}
}

// mcpChallenge tells a client refused by the MCP endpoint where to find out how to sign in
type mcpChallenge struct {
	http.ResponseWriter
	challenge string
}

func (c mcpChallenge) WriteHeader(code int) {
	if code == http.StatusUnauthorized {
		c.Header().Set("WWW-Authenticate", c.challenge)
	}
	c.ResponseWriter.WriteHeader(code)
}

// MCPSignIn accepts an OAuth access token on the MCP endpoint, beside the API keys that withAPIKey checks. It is the
// only place tokens are accepted, so they are good for nothing else.
func (s *Service) MCPSignIn(withAPIKey http.HandlerFunc, next http.HandlerFunc) http.HandlerFunc {
	challenge := `Bearer resource_metadata="` + s.baseURL() + protectedResourceWellKnown + `", scope="` +
		mcpoauth.Scope + `"`

	return func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(r.Header.Get(access.APIKeyHeader)) != "" {
			withAPIKey(mcpChallenge{ResponseWriter: w, challenge: challenge}, r)
			return
		}

		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
			w.Header().Set("WWW-Authenticate", challenge)
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EUNAUTHORIZED, "SIGN_IN_REQUIRED"))
			return
		}

		ctx := r.Context()
		user, err := s.mcpOAuth.User(ctx, strings.TrimSpace(token))
		if mcpoauth.IsNotFound(err) {
			w.Header().Set("WWW-Authenticate", challenge+`, error="invalid_token"`)
			web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EUNAUTHORIZED, "INVALID_TOKEN"))
			return
		} else if err != nil {
			s.Logger.Ctx(ctx).Error("mcp oauth get token user error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		// checked on every use, as with API keys
		if s.Config.ExternalAPIVerifyRequired && !user.Verified {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_VERIFIED_USER"))
			return
		}

		next(w, r.WithContext(access.WithDelegatedUser(ctx, user)))
	}
}

// mcpOAuthBlocked returns why a person may not connect an app, or an empty string when they may. The same rules hold
// for API keys on the MCP endpoint.
func (s *Service) mcpOAuthBlocked(ctx context.Context, userID string) (string, error) {
	user, err := s.UserDataSvc.GetUserByID(ctx, userID)
	if err != nil {
		return "", err
	}
	switch {
	case user.Type == thunderdome.GuestUserType:
		return "REGISTERED_USER_REQUIRED", nil
	case user.Type == thunderdome.AdminUserType:
		return "ADMIN_NOT_ALLOWED", nil
	case s.Config.ExternalAPIVerifyRequired && !user.Verified:
		return "REQUIRES_VERIFIED_USER", nil
	case s.Config.SubscriptionsEnabled && s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, userID) != nil:
		return "REQUIRES_SUBSCRIBED_USER", nil
	}

	return "", nil
}

type mcpOAuthRequestResponse struct {
	// ClientName is what the app calls itself, which nothing verifies
	ClientName string `json:"clientName"`
	// ClientHost is the site that publishes the app's details
	ClientHost   string `json:"clientHost"`
	RedirectURI  string `json:"redirectUri"`
	RedirectHost string `json:"redirectHost"`
	// BlockedReason is why the person may not approve, empty when they may
	BlockedReason string `json:"blockedReason"`
} //	@name	http.mcpOAuthRequestResponse

type mcpOAuthRedirectResponse struct {
	RedirectURL string `json:"redirectUrl"`
} //	@name	http.mcpOAuthRedirectResponse

func urlHost(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}

	return u.Host
}

// mcpOAuthFailure writes the response for an error reading or answering a request
func (s *Service) mcpOAuthFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	if errors.Is(err, thunderdome.ErrMCPOAuthNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "OAUTH_REQUEST_NOT_FOUND"))
		return
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err))
	web.Failure(w, http.StatusInternalServerError, err)
}

// mcpOAuthRequestID returns the path's request ID, writing the failure when it isn't one
func (s *Service) mcpOAuthRequestID(w http.ResponseWriter, r *http.Request) (string, bool) {
	requestID := r.PathValue("requestId")
	if err := validate.Var(requestID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}

	return requestID, true
}

// handleGetMCPOAuthRequest returns an app's request to connect, for the consent page
//
//	@Summary		Get OAuth Request
//	@Description	Get an app's request to connect to MCP. Only for the signed in app, API keys are refused.
//	@Description	Needs feature.mcp_oauth.
//	@Tags			mcp
//	@Produce		json
//	@Param			requestId	path		string	true	"the request ID"
//	@Success		200			{object}	http.standardJsonResponse{data=mcpOAuthRequestResponse}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/oauth-requests/{requestId} [get]
func (s *Service) handleGetMCPOAuthRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		requestID, ok := s.mcpOAuthRequestID(w, r)
		if !ok {
			return
		}
		req, err := s.mcpOAuth.Request(ctx, requestID)
		if err != nil {
			s.mcpOAuthFailure(w, r, "handleGetMCPOAuthRequest", err)
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		blocked, err := s.mcpOAuthBlocked(ctx, userID)
		if err != nil {
			s.mcpOAuthFailure(w, r, "handleGetMCPOAuthRequest", err)
			return
		}

		web.Success(w, http.StatusOK, mcpOAuthRequestResponse{
			ClientName: req.ClientName, ClientHost: urlHost(req.ClientID), RedirectURI: req.RedirectURI,
			RedirectHost: urlHost(req.RedirectURI), BlockedReason: blocked,
		}, nil)
	}
}

// handleApproveMCPOAuthRequest connects an app
//
//	@Summary		Approve OAuth Request
//	@Description	Approve an app's request to connect to MCP, returning where to send the browser. Only for the signed
//	@Description	in app, API keys are refused. Guests, global admins and, with subscriptions enabled, people without one
//	@Description	are refused.
//	@Tags			mcp
//	@Produce		json
//	@Param			requestId	path		string	true	"the request ID"
//	@Success		200			{object}	http.standardJsonResponse{data=mcpOAuthRedirectResponse}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/oauth-requests/{requestId}/approve [post]
func (s *Service) handleApproveMCPOAuthRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		requestID, ok := s.mcpOAuthRequestID(w, r)
		if !ok {
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		blocked, err := s.mcpOAuthBlocked(ctx, userID)
		if err != nil {
			s.mcpOAuthFailure(w, r, "handleApproveMCPOAuthRequest", err)
			return
		}
		if blocked != "" {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, blocked))
			return
		}
		ssoOrgID, _ := ctx.Value(web.ContextKeySSOOrganizationID).(string)
		redirect, err := s.mcpOAuth.Approve(ctx, requestID, userID, ssoOrgID)
		if err != nil {
			s.mcpOAuthFailure(w, r, "handleApproveMCPOAuthRequest", err)
			return
		}

		web.Success(w, http.StatusOK, mcpOAuthRedirectResponse{RedirectURL: redirect}, nil)
	}
}

// handleDenyMCPOAuthRequest refuses an app
//
//	@Summary		Deny OAuth Request
//	@Description	Refuse an app's request to connect to MCP, returning where to send the browser
//	@Tags			mcp
//	@Produce		json
//	@Param			requestId	path		string	true	"the request ID"
//	@Success		200			{object}	http.standardJsonResponse{data=mcpOAuthRedirectResponse}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/oauth-requests/{requestId}/deny [post]
func (s *Service) handleDenyMCPOAuthRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID, ok := s.mcpOAuthRequestID(w, r)
		if !ok {
			return
		}
		redirect, err := s.mcpOAuth.Deny(r.Context(), requestID)
		if err != nil {
			s.mcpOAuthFailure(w, r, "handleDenyMCPOAuthRequest", err)
			return
		}

		web.Success(w, http.StatusOK, mcpOAuthRedirectResponse{RedirectURL: redirect}, nil)
	}
}

// writeMCPOAuthApps responds with the apps a user has connected
func (s *Service) writeMCPOAuthApps(w http.ResponseWriter, r *http.Request, userID string) {
	ctx := r.Context()
	if err := validate.Var(userID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}
	apps, err := s.MCPOAuthDataSvc.ListConnections(ctx, userID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("list mcp oauth apps error", zap.Error(err), zap.String("entity_user_id", userID))
		web.Failure(w, http.StatusInternalServerError, err)
		return
	}

	web.Success(w, http.StatusOK, apps, nil)
}

// disconnectMCPOAuthApp ends a user's connection of the path's app
func (s *Service) disconnectMCPOAuthApp(w http.ResponseWriter, r *http.Request, userID string) {
	ctx := r.Context()
	appID := r.PathValue("appId")
	for _, id := range []string{userID, appID} {
		if err := validate.Var(id, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
	}
	sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)

	err := s.MCPOAuthDataSvc.Disconnect(ctx, userID, appID)
	if errors.Is(err, thunderdome.ErrMCPOAuthNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "OAUTH_APP_NOT_FOUND"))
		return
	} else if err != nil {
		s.Logger.Ctx(ctx).Error("disconnect mcp oauth app error", zap.Error(err),
			zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
		web.Failure(w, http.StatusInternalServerError, err)
		return
	}

	web.Success(w, http.StatusOK, nil, nil)
}

// handleGetMCPOAuthApps lists the apps the person has connected
//
//	@Summary		Get Connected Apps
//	@Description	Get the apps you connected to MCP with OAuth. Only for the signed in app, API keys are refused.
//	@Description	Needs feature.mcp_oauth.
//	@Tags			mcp
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.MCPOAuthConnection}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Router			/oauth-apps [get]
func (s *Service) handleGetMCPOAuthApps() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		s.writeMCPOAuthApps(w, r, userID)
	}
}

// handleDisconnectMCPOAuthApp disconnects one of the person's apps
//
//	@Summary		Disconnect App
//	@Description	Disconnect one of your apps, ending its access and refresh tokens. Only for the signed in app, API
//	@Description	keys are refused. Needs feature.mcp_oauth.
//	@Tags			mcp
//	@Produce		json
//	@Param			appId	path		string	true	"the connected app ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/oauth-apps/{appId} [delete]
func (s *Service) handleDisconnectMCPOAuthApp() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		s.disconnectMCPOAuthApp(w, r, userID)
	}
}

// handleAdminGetMCPOAuthApps lists the apps any user has connected
//
//	@Summary		Get User Connected Apps
//	@Description	Get the apps a user connected to MCP with OAuth. Needs feature.mcp_oauth.
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.MCPOAuthConnection}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/oauth-apps [get]
func (s *Service) handleAdminGetMCPOAuthApps() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.writeMCPOAuthApps(w, r, r.PathValue("userId"))
	}
}

// handleAdminDisconnectMCPOAuthApp disconnects an app of any user
//
//	@Summary		Disconnect User App
//	@Description	Disconnect a user's app, ending its access and refresh tokens. Needs feature.mcp_oauth.
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Param			appId	path		string	true	"the connected app ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/oauth-apps/{appId} [delete]
func (s *Service) handleAdminDisconnectMCPOAuthApp() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.disconnectMCPOAuthApp(w, r, r.PathValue("userId"))
	}
}
