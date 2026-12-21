// Package http provides restful API endpoints for Thunderdome webapp
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/unrolled/secure"
	"github.com/unrolled/secure/cspbuilder"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/oauth"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/adminapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"

	"github.com/StevenWeathers/thunderdome-planning-poker/docs/swagger"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

// New initializes the http handlers
//
//	@title						Thunderdome API
//	@description				Thunderdome Planning Poker API for both Internal and External use.
//	@description				WARNING: Currently not considered stable and is subject to change until 1.0 is released.
//	@contact.name				Steven Weathers
//	@contact.url				https://github.com/StevenWeathers/thunderdome-planning-poker
//	@license.name				Apache 2.0
//	@license.url				http://www.apache.org/licenses/LICENSE-2.0.html
//	@version					BETA
//	@query.collection.format	multi
//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						X-API-Key
//	@securityDefinitions.apikey	SCIMToken
//	@in							header
//	@name						Authorization
//	@description				"Bearer " followed by the organization's SCIM token
func New(apiService Service, FSS fs.FS, HFS http.FileSystem) *Service {
	var a = &apiService
	a.setUp()
	secureMiddleware := a.securityHeaders()
	live := a.startLiveServices()

	validate = validator.New()

	prefix := apiService.Config.PathPrefix

	router := http.NewServeMux()

	swaggerJsonPath := a.Config.PathPrefix + "/swagger/doc.json"
	swagger.SwaggerInfo.BasePath = a.Config.PathPrefix + "/api"
	// swagger docs for external API when enabled
	if a.Config.ExternalAPIEnabled {
		router.Handle(prefix+"/swagger/", httpSwagger.Handler(httpSwagger.URL(swaggerJsonPath)))
	}

	signIn := a.signIn()
	authProviderConfigs := a.registerSignInRoutes(router, prefix, signIn)
	a.registerPeopleRoutes(router, prefix, signIn, live)
	a.registerWorkRoutes(router, prefix, live)
	a.registerSessionRoutes(router, prefix, live)
	a.registerMCPRoutes(router, prefix, signIn)
	a.registerProjectRoutes(router, prefix, live)
	a.registerOtherRoutes(router, prefix)
	a.registerOauthProviderEndpoints(router, prefix, authProviderConfigs)
	a.registerStaticRoutes(router, prefix, FSS, HFS)

	var handler http.Handler = router
	handler = a.requestBodyLimit(handler, prefix)
	handler = a.panicRecovery(handler)
	handler = storyboardapi.RedactShareTokens(handler, prefix)
	handler = otelhttp.NewHandler(handler, "thunderdome")
	handler = cspMiddleware(handler, secureMiddleware, prefix, a.Config.ExternalAPIEnabled)

	a.Handler = handler

	return a
}

// baseURL is the address people reach the app at, without a trailing slash
func (s *Service) baseURL() string {
	var port string
	// with port for localhost
	if s.Config.AppDomain == "localhost" {
		port = fmt.Sprintf(":%s", s.Config.Port)
	}

	protocol := "http"
	if s.Config.SecureProtocol {
		protocol = "https"
	}

	return fmt.Sprintf("%s://%s%s%s", protocol, s.Config.AppDomain, port, s.Config.PathPrefix)
}

// workItemURL is the address of a work item's page
func (s *Service) workItemURL(projectID string, itemID string) string {
	return fmt.Sprintf("%s/projects/%s/items/%s", s.baseURL(), projectID, itemID)
}

func (s *Service) registerOauthProviderEndpoints(router *http.ServeMux, prefix string, providers []thunderdome.AuthProviderConfig) {
	ctx := context.Background()
	redirectBaseURL := s.baseURL()

	for _, c := range providers {
		providerNameUrlPath := strings.ToLower(c.ProviderName)
		oauthPathPrefix := "/oauth/"
		oauthLoginPathPrefix, _ := url.JoinPath(oauthPathPrefix, providerNameUrlPath, "/login")
		oauthCallbackPathPrefix, _ := url.JoinPath(oauthPathPrefix, providerNameUrlPath, "/callback")
		callbackRedirectURL, _ := url.JoinPath(redirectBaseURL, oauthCallbackPathPrefix)
		authProvider, err := oauth.New(oauth.Config{
			AuthProviderConfig:   c,
			CallbackRedirectURL:  callbackRedirectURL,
			UIRedirectURL:        fmt.Sprintf("%s/", s.Config.PathPrefix),
			InternalOnlyOidc:     s.Config.OIDCAuth.Enabled,
			RequireVerifiedEmail: s.Config.OIDCRequireVerifiedEmail,
		}, s.Cookie, s.Logger, s.AuthDataSvc, s.SubscriptionDataSvc, ctx)
		if err != nil {
			panic(err)
		}
		router.Handle("GET "+prefix+oauthLoginPathPrefix, authProvider.HandleOAuth2Redirect())
		router.Handle("GET "+prefix+oauthCallbackPathPrefix, authProvider.HandleOAuth2Callback())
	}
}

func (s *Service) ListenAndServe() error {
	srv := &http.Server{
		Handler:           s.Handler,
		Addr:              fmt.Sprintf(":%s", s.Config.Port),
		WriteTimeout:      time.Duration(s.Config.HttpWriteTimeout) * time.Second,
		ReadTimeout:       time.Duration(s.Config.HttpReadTimeout) * time.Second,
		IdleTimeout:       time.Duration(s.Config.HttpIdleTimeout) * time.Second,
		ReadHeaderTimeout: time.Duration(s.Config.HttpReadHeaderTimeout) * time.Second,
	}

	s.Logger.Info("Access the WebUI via 127.0.0.1:" + s.Config.Port)

	return srv.ListenAndServe()
}

// handleIndex parses the index html file, injecting any relevant data
func (s *Service) handleIndex(filesystem fs.FS, uiConfig thunderdome.UIConfig) http.HandlerFunc {
	tmpl := s.getIndexTemplate(filesystem)

	// prime the active alerts cache
	if err := adminapi.ActiveAlerts.Refresh(context.Background(), s.AlertDataSvc); err != nil {
		s.Logger.Error("active alerts refresh error", zap.Error(err))
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// a copy, as requests are served side by side
		uiConfig := uiConfig
		uiConfig.ActiveAlerts = adminapi.ActiveAlerts.Live(time.Now())
		nonce := secure.CSPNonce(r.Context())

		// revalidate so deploys are picked up and a page with its nonce is never reused
		w.Header().Set("Cache-Control", "no-cache")

		if s.Config.EmbedUseOS {
			tmpl = s.getIndexTemplate(filesystem)
		}

		type templateData struct {
			UIConfig thunderdome.UIConfig
			Nonce    string
			// the address of this instance, so shared links and previews name it and not thunderdome.dev
			BaseURL string
			// what the page says about itself to search engines and link previews
			Page pageMeta
		}
		td := templateData{
			UIConfig: uiConfig,
			Nonce:    nonce,
			BaseURL:  s.baseURL(),
			Page:     pageMetaFor(uiConfig.AppConfig, s.baseURL(), s.Config.PathPrefix, r.URL.Path),
		}
		// an instance that keeps search engines out does so for every page
		if !s.Config.SearchIndexing {
			td.Page.Robots = robotsUnlisted
		}

		err := tmpl.Execute(w, td)
		if err != nil {
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
	}
}

func (s *Service) handleHealthCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}
}

type appVersionResponse struct {
	Version string `json:"version"`
}

// handleGetAppVersion returns the running app version so open tabs can tell they're outdated
//
//	@Summary		Get App Version
//	@Description	Gets the version of the running application
//	@Tags			app
//	@Produce		json
//	@Success		200	object	standardJsonResponse{data=appVersionResponse}
//	@Router			/version [get]
func (s *Service) handleGetAppVersion() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		s.Success(w, r, http.StatusOK, appVersionResponse{Version: s.UIConfig.AppConfig.AppVersion}, nil)
	}
}

// handleApiIndex returns a handler for the API index route
func (s *Service) handleApiIndex() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}
}

func cspMiddleware(next http.Handler, secureMiddleware *secure.Secure, prefix string, externalAPIEnabled bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if externalAPIEnabled && strings.HasPrefix(r.URL.Path, prefix+"/swagger") {
			// Skip CSP for swagger docs
			next.ServeHTTP(w, r)
			return
		}

		// For all other requests, apply CSP
		secureMiddleware.Handler(next).ServeHTTP(w, r)
	})
}

// contentSecurityPolicy is what pages are served under. A frame loads only from the app or from the services the
// instance lets pages embed, never from more.
func contentSecurityPolicy(appDomain string, connectSrc []string, embeds *embed.Policy) string {
	own := []string{"'self'", fmt.Sprintf("*.%s", appDomain)}
	cspBuilder := cspbuilder.Builder{
		Directives: map[string][]string{
			cspbuilder.DefaultSrc: own,
			cspbuilder.FrameSrc:   append(slices.Clone(own), embeds.FrameOrigins()...),
			//	@TODO	- remove inline styles in svelte components to improve security by using nonce
			cspbuilder.StyleSrc:    {"'self'", "'unsafe-inline'", "https://fonts.googleapis.com"},
			cspbuilder.ScriptSrc:   {"$NONCE"},
			cspbuilder.FontSrc:     {"'self'", "https://fonts.gstatic.com"},
			cspbuilder.ImgSrc:      {"data:", "*"},
			cspbuilder.ConnectSrc:  connectSrc,
			cspbuilder.ManifestSrc: {"'self'"},
			// the next three limit what injected HTML can do, default-src doesn't cover base-uri or form-action
			cspbuilder.ObjectSrc:  {"'none'"},
			cspbuilder.BaseURI:    {"'self'"},
			cspbuilder.FormAction: {"'self'"},
		},
	}

	return cspBuilder.MustBuild()
}

// readyTimeout is how long the readiness check waits for the websocket bus
const readyTimeout = 2 * time.Second

// handleReadyCheck tells load balancers and orchestrators whether this node can take traffic, which it can't while the
// websocket bus is down: its rooms would be cut off from those of the other nodes. Unlike the health check it is not
// for restarting the node, which doesn't fix the bus.
func (s *Service) handleReadyCheck() http.HandlerFunc {
	type response struct {
		Status string       `json:"status"`
		Bus    string       `json:"bus,omitempty"`
		Stats  *wshub.Stats `json:"websocket,omitempty"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if s.WsCluster == nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status": "ok"}`))
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		defer cancel()
		stats := s.WsCluster.Stats()
		out := response{Status: "ok", Bus: "ok", Stats: &stats}
		code := http.StatusOK
		if err := s.WsCluster.Ping(ctx); err != nil {
			s.Logger.Ctx(r.Context()).Warn("websocket bus is not ready", zap.Error(err))
			out.Status, out.Bus, code = "unavailable", "unavailable", http.StatusServiceUnavailable
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(out)
	}
}
