// Package http provides restful API endpoints for Thunderdome webapp
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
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
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/adminapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"

	"github.com/StevenWeathers/thunderdome-planning-poker/docs/swagger"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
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
func New(apiService Service, FSS fs.FS, HFS http.FileSystem) *Service {
	staticHandler := http.FileServer(HFS)

	var a = &apiService
	a.outbound = newOutboundClient(a.Config)
	a.wikiSiteExportLimiter = ratelimit.New(10, 15*time.Minute)
	a.feedbackPostLimiter = ratelimit.New(max(a.Config.FeedbackPostLimit, 1), time.Hour)
	a.feedbackVoteLimiter = ratelimit.New(max(a.Config.FeedbackVoteLimit, 1), time.Minute)
	a.feedbackReadLimiter = ratelimit.New(120, time.Minute)
	a.storyboardShareLimiter = storyboardapi.NewShareLimiter()
	a.feedbackVoterLimiter = ratelimit.New(max(a.Config.FeedbackVoteLimit, 1), time.Minute)
	a.feedbackDuplicates = feedbackapi.NewDuplicateGuard(time.Duration(a.Config.FeedbackGuard.DuplicateWindowMinutes) * time.Minute)
	if a.Config.OrgSSOEnabled && a.OrgSSOProviders == nil {
		a.OrgSSOProviders = &orgsso.Providers{Client: orgsso.NewClient(a.Config.OrgSSOAllowedPrefixes, nil)}
	}
	if a.OrgSSOProviders != nil && a.OrgSSOProviders.BaseURL == "" {
		a.OrgSSOProviders.BaseURL = a.baseURL()
	}
	if a.OrgSSOResolver == nil {
		a.OrgSSOResolver = net.DefaultResolver
	}
	authProviderConfigs := make([]thunderdome.AuthProviderConfig, 0)
	connectSrcCsp := []string{
		"'self'",
		getWebsocketConnectSrc(a.Config.SecureProtocol, a.Config.WebsocketSubdomain, a.Config.AppDomain),
	}

	policy := contentSecurityPolicy(a.Config.AppDomain, connectSrcCsp, a.Config.WikiEmbeds)

	secureMiddleware := secure.New(secure.Options{
		STSSeconds:            31536000,
		STSIncludeSubdomains:  true,
		STSPreload:            true,
		ForceSTSHeader:        true,
		FrameDeny:             true,
		ContentTypeNosniff:    true,
		BrowserXssFilter:      true,
		ContentSecurityPolicy: policy,
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	})

	transport := wshub.Transport{
		Cluster:            a.WsCluster,
		WriteWaitSec:       a.Config.WebsocketConfig.WriteWaitSec,
		PongWaitSec:        a.Config.WebsocketConfig.PongWaitSec,
		PingPeriodSec:      a.Config.WebsocketConfig.PingPeriodSec,
		AppDomain:          a.Config.AppDomain,
		WebsocketSubdomain: a.Config.WebsocketConfig.WebsocketSubdomain,
	}

	pokerSvc := poker.New(poker.Config{
		Transport: transport, RequireParticipant: a.sessionParticipantCheck(thunderdome.SessionTypePoker),
	}, a.Logger, a.Cookie.ValidateSessionCookie, a.Cookie.ValidateUserCookie, a.UserDataSvc, a.AuthDataSvc, a.PokerDataSvc)
	if a.Config.FeatureProject {
		pokerSvc.EnableWorkItems(a.WorkItemDataSvc, a.workItemURL)
	}
	retroSvc := retro.New(retro.Config{
		Transport: transport, SubscriptionsEnabled: a.Config.SubscriptionsEnabled,
		RequireParticipant: a.sessionParticipantCheck(thunderdome.SessionTypeRetro),
	}, a.Logger, a.Cookie.ValidateSessionCookie, a.Cookie.ValidateUserCookie, a.UserDataSvc, a.AuthDataSvc,
		a.RetroDataSvc, a.RetroTemplateDataSvc, a.Email)
	storyboardSvc := storyboard.New(storyboard.Config{
		Transport:            transport,
		SubscriptionsEnabled: a.Config.SubscriptionsEnabled,
		HistoryDays:          a.Config.StoryboardHistoryDays,
		RequireParticipant:   a.sessionParticipantCheck(thunderdome.SessionTypeStoryboard),
	}, a.Logger, a.Cookie.ValidateSessionCookie, a.Cookie.ValidateUserCookie, a.UserDataSvc, a.AuthDataSvc, a.StoryboardDataSvc)
	checkinSvc := checkin.New(checkin.Config{Transport: transport}, a.Logger, a.Cookie.ValidateSessionCookie, a.Cookie.ValidateUserCookie, a.UserDataSvc, a.AuthDataSvc, a.CheckinDataSvc, a.TeamDataSvc)

	projectLiveSvc := projectlive.New(projectlive.Config{Transport: transport}, a.Logger, a.Cookie.ValidateSessionCookie, a.Cookie.ValidateUserCookie, a.UserDataSvc, a.AuthDataSvc, a.ProjectDataSvc)

	if a.IntegrationSvc != nil {
		pokerSvc.EnableEstimatePush(a.IntegrationSvc)
		// jobs that copy images change stories in the background
		a.IntegrationSvc.SetStoriesNotifier(pokerSvc.BroadcastStories)
	}
	if a.Config.FeatureStoryboard {
		pokerSvc.EnableStoryboardEstimates(a.StoryboardDataSvc, storyboardSvc.StoryPointsChanged)
	}

	a.userSockets = []socketRevoker{pokerSvc.Hub(), retroSvc.Hub(), storyboardSvc.Hub(), checkinSvc.Hub(), projectLiveSvc.Hub()}
	a.teamSockets = []membershipRevoker{checkinSvc.Hub(), projectLiveSvc.Hub()}
	a.projectLive = projectLiveSvc
	a.projectDrags = projectLiveSvc
	if a.Config.FeatureWiki {
		wikiLive := wikilive.New(transport.Room("").ReportingEventErrors(), a.Logger, a.WikiLiveStore)
		a.userSockets = append(a.userSockets, wikiLive)
		a.teamSockets = append(a.teamSockets, wikiLive)
		a.wikiLive = wikiLive
	}

	validate = validator.New()

	prefix := apiService.Config.PathPrefix

	router := http.NewServeMux()

	swaggerJsonPath := a.Config.PathPrefix + "/swagger/doc.json"
	swagger.SwaggerInfo.BasePath = a.Config.PathPrefix + "/api"
	// swagger docs for external API when enabled
	if a.Config.ExternalAPIEnabled {
		router.Handle(prefix+"/swagger/", httpSwagger.Handler(httpSwagger.URL(swaggerJsonPath)))
	}

	// user authentication, profile
	signIn := a.signIn()
	if a.Config.LdapEnabled {
		signIn.RegisterLdapRoutes(router, prefix)
	} else if a.Config.HeaderAuthEnabled {
		signIn.RegisterHeaderRoutes(router, prefix)
	} else if a.Config.OIDCAuth.Enabled {
		authProviderConfigs = append(authProviderConfigs, thunderdome.AuthProviderConfig{
			ProviderName:           a.Config.OIDCAuth.ProviderName,
			ProviderURL:            a.Config.OIDCAuth.ProviderURL,
			ClientID:               a.Config.OIDCAuth.ClientID,
			ClientSecret:           a.Config.OIDCAuth.ClientSecret,
			RequestedScopes:        a.Config.OIDCAuth.RequestedScopes,
			RequestedIDTokenClaims: a.Config.OIDCAuth.RequestedIDTokenClaims,
		})
	} else {
		if a.Config.GoogleAuth.Enabled {
			authProviderConfigs = append(authProviderConfigs, thunderdome.AuthProviderConfig{
				ProviderName:           a.Config.GoogleAuth.ProviderName,
				ProviderURL:            a.Config.GoogleAuth.ProviderURL,
				ClientID:               a.Config.GoogleAuth.ClientID,
				ClientSecret:           a.Config.GoogleAuth.ClientSecret,
				RequestedScopes:        a.Config.GoogleAuth.RequestedScopes,
				RequestedIDTokenClaims: a.Config.GoogleAuth.RequestedIDTokenClaims,
			})
		}
		signIn.RegisterAccountRoutes(router, prefix)
	}
	signIn.RegisterSessionRoutes(router, prefix)
	orgs := a.orgAPI()
	projects := a.projectAPI()
	admins := a.adminAPI()
	accounts := a.userAPI()
	accounts.RegisterRoutes(router, prefix)
	// user(s)
	// an uploaded avatar stays readable and removable when uploads are turned off
	if a.Config.FeatureUserAvatarUploads {
		accounts.RegisterAvatarUploadRoute(router, prefix)
	}
	orgs.RegisterEntityLogoRoutes(router, prefix)
	projects.RegisterScopeFeatureRoutes(router, prefix)
	rituals := a.ritualAPI()
	rituals.RegisterRoutes(router, prefix, checkinSvc)
	a.reviews().RegisterRoutes(router, prefix)
	a.strategy().RegisterGoalRoutes(router, prefix)
	orgs.RegisterRoutes(router, prefix)
	if a.Config.SubscriptionsEnabled {
		admins.RegisterUserSubscriptionRoutes(router, prefix)
	}
	reports := a.reportAPI()
	feedback := a.feedbackAPI()
	availability := a.availabilityAPI()
	integrations := a.integrationAPI()

	// connections to other tools hold the person's tokens, so API keys can't reach them
	connections := func(h http.HandlerFunc) http.HandlerFunc {
		return a.userOnly(a.signedInOnly(a.registeredUserOnly(h)))
	}
	integrations.RegisterRoutes(router, prefix, connections)
	planning := a.pokerAPI()
	planning.RegisterConnectionRoutes(router, prefix, connections)
	wikis := a.wikiAPI()
	wikis.RegisterConnectionRoutes(router, prefix, connections)

	items := a.workItems()
	items.RegisterConnectionRoutes(router, prefix)

	// issues made from the records of sessions: seeing them is for those who can see the session, making them for
	// those who can change it
	issueRoutes := func(base string, record string, enabled bool, userOnly func(http.HandlerFunc) http.HandlerFunc,
		session workitems.Session,
	) {
		if enabled {
			items.RegisterSessionIssueRoutes(router, base, record, userOnly, session)
		}
	}
	// work items made from the records of sessions, to be had where Projects are
	workItemRoutes := func(base string, record string, enabled bool, userOnly func(http.HandlerFunc) http.HandlerFunc,
		session workitems.Session,
	) {
		if enabled && a.Config.FeatureProject {
			items.RegisterSessionWorkItemRoutes(router, base, record, userOnly, session)
		}
	}
	retroSession := workitems.Session{
		Kind: thunderdome.IssueTargetRetroAction, SessionID: "retroId", RecordID: "actionId", Notifier: retroSvc,
		RouteTitle: "retro",
	}
	storyboardSession := workitems.Session{
		Kind: thunderdome.IssueTargetStoryboardStory, SessionID: "storyboardId", RecordID: "storyId",
		Notifier: storyboardSvc, RouteTitle: "storyboard",
	}
	issueRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", a.Config.FeatureRetro, a.retroUserOnly, retroSession)
	if a.Config.FeatureRetro {
		// a completed retro published as a page of a wiki, by a facilitator
		wikis.RegisterRetroPageRoute(router, prefix, connections)
		if a.Config.FeatureWiki {
			wikis.RegisterRetroRoutes(router, prefix)
		}
	}
	issueRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", a.Config.FeatureStoryboard,
		a.storyboardUserOnly, storyboardSession)
	workItemRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", a.Config.FeatureRetro, a.retroUserOnly,
		retroSession)
	workItemRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", a.Config.FeatureStoryboard,
		a.storyboardUserOnly, storyboardSession)

	if a.Config.FeaturePoker {
		items.RegisterPokerImportRoute(router, prefix, pokerSvc)
		planning.RegisterEstimateRoutes(router, prefix, connections, pokerSvc)
	}

	if a.Config.ExternalAPIEnabled {
		accounts.RegisterAPIKeyRoutes(router, prefix)
	}
	// country(s)
	if a.Config.ShowActiveCountries {
		accounts.RegisterActiveCountryRoutes(router, prefix)
	}

	// outbound webhooks telling of an organization's people, which are a paid feature
	if a.Config.FeatureProjectWebhooks && a.Config.OrganizationsEnabled {
		orgs.RegisterWebhookRoutes(router, prefix)
	}

	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		accounts.RegisterDigestRoutes(router, prefix, teamPath)
	}
	router.Handle(prefix+"/api/teams/{teamId}/checkin", checkinSvc.ServeWs())
	admins.RegisterRoutes(router, prefix)
	signIn.RegisterAdminRoutes(router, prefix)

	// poker games(s)
	if a.Config.FeaturePoker {
		planning.RegisterRoutes(router, prefix, pokerSvc)
		orgs.RegisterTeamPokerRoutes(router, prefix)
		admins.RegisterCleanPokerRoute(router, prefix)
		router.Handle(prefix+"/api/arena/{battleId}", pokerSvc.ServeBattleWs())
	}
	// team health checks
	if a.Config.FeatureHealthCheck {
		rituals.RegisterHealthCheckRoutes(router, prefix)
	}
	// retro(s)
	if a.Config.FeatureRetro {
		a.retroAPI().RegisterRoutes(router, prefix, retroSvc)
		orgs.RegisterTeamRetroRoutes(router, prefix)
		admins.RegisterCleanRetroRoute(router, prefix)

		// Retro websocket
		router.Handle(prefix+"/api/retro/{retroId}", retroSvc.ServeWs())
	}
	// storyboard(s)
	if a.Config.FeatureStoryboard {
		a.storyboardAPI().RegisterRoutes(router, prefix, storyboardSvc, pokerSvc)
		orgs.RegisterTeamStoryboardRoutes(router, prefix)
		admins.RegisterCleanStoryboardRoute(router, prefix)
		// Storyboard websocket
		router.Handle(""+prefix+"/api/storyboard/{storyboardId}", storyboardSvc.ServeWs())
	}

	// MCP for AI agents, its tools call the routes of the features that are on, as the API key's user. It needs a
	// subscription when subscriptions are on, as the other paid features do
	if a.Config.FeatureMCP && a.Config.ExternalAPIEnabled {
		// tool calls get the body limit and panic recovery the outer chain gives other requests
		tools := a.panicRecovery(a.requestBodyLimit(router, prefix))
		if signIn.MCPOAuthEnabled() {
			signIn.RegisterMCPOAuthRoutes(router, prefix)
		}
		a.mcpAPI().RegisterRoutes(router, prefix, tools, func(h http.HandlerFunc) http.HandlerFunc {
			mcpEndpoint := a.subscribedUserOnly(h)
			handler := a.userOnly(mcpEndpoint)
			// apps may also sign in with OAuth, for the MCP endpoint alone
			if signIn.MCPOAuthEnabled() {
				handler = signIn.MCPSignIn(handler, mcpEndpoint)
			}
			return handler
		})
	}

	// the wikis of organizations, departments and teams (on each of its paths), which don't need projects
	if a.Config.FeatureWiki {
		wikis.RegisterRoutes(router, prefix)
	}

	if a.Config.FeatureProject {
		availability.RegisterOrganizationRoutes(router, prefix)
		availability.RegisterDepartmentRoutes(router, prefix)

		// Team projects
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			availability.RegisterTeamRoutes(router, prefix, teamPath)
		}

		// A project's feedback portal is used by anyone with its address, without signing in. Its limits, and the
		// project being subscribed, are checked as it is used.
		if a.Config.FeatureProjectFeedbackPortal {
			feedback.RegisterPublicRoutes(router, prefix)
		}

		a.strategy().RegisterPlanningRoutes(router, prefix)

		items.RegisterScopeRoutes(router, prefix)

		// Project operations
		projectUser, projectAdmin := projects.ProjectUser, projects.ProjectAdmin
		// those looking at a project are told when its work items change, who may look is checked as they connect
		router.Handle(prefix+"/api/projects/{projectId}/live", projectLiveSvc.ServeWs())

		// Project work items
		items.RegisterProjectRoutes(router, prefix, workitems.ProjectRoutes{
			User: projectUser, Admin: projectAdmin, Announce: projects.AnnounceChange, Drag: projects.GuardDrag,
		})
		if a.Config.FeatureWiki {
			wikis.RegisterProjectRoutes(router, prefix, projectUser, projectAdmin)
		}
		// saved views are the person's own, so viewers keep theirs as they follow items
		// viewers and members of participating teams may send a form too, which only makes the work item it describes
		if a.Config.FeatureProjectFeedbackPortal {
			feedback.RegisterProjectRoutes(router, prefix, projectAdmin)
		}
		reports.RegisterRoutes(router, prefix, projectUser)

		orgs.RegisterProjectLogoRoutes(router, prefix, projectUser, projectAdmin)

	}

	// user avatar generation
	if a.Config.AvatarService == "goadorable" || a.Config.AvatarService == "govatar" {
		accounts.RegisterAvatarImageRoutes(router, prefix)
	}

	if a.Config.SubscriptionsEnabled {
		admins.RegisterSubscriptionRoutes(router, prefix)
		router.Handle("POST "+prefix+"/webhooks/subscriptions", a.SubscriptionSvc.HandleWebhook())
	}

	projects.RegisterRoutes(router, prefix)

	a.registerOauthProviderEndpoints(router, prefix, authProviderConfigs)

	// static assets
	router.Handle(prefix+"/assets/", http.StripPrefix(a.Config.PathPrefix, immutableCache(staticHandler)))
	router.Handle(prefix+"/img/", http.StripPrefix(a.Config.PathPrefix, staticHandler))
	router.Handle(prefix+"/content/", http.StripPrefix(a.Config.PathPrefix, staticHandler))

	// health check for load balancers, k8s, etc...
	router.Handle(prefix+"/healthz", a.handleHealthCheck())
	router.Handle(prefix+"/readyz", a.handleReadyCheck())
	router.Handle("GET "+prefix+"/api/{$}", a.handleApiIndex())
	router.Handle("GET "+prefix+"/api/version", a.handleGetAppVersion())

	router.Handle(prefix+"/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Don't return the index for API or other path prefixes
		if strings.HasPrefix(r.URL.Path, prefix+"/api") ||
			strings.HasPrefix(r.URL.Path, prefix+"/static") ||
			strings.HasPrefix(r.URL.Path, prefix+"/img") ||
			strings.HasPrefix(r.URL.Path, prefix+"/swagger") ||
			strings.HasPrefix(r.URL.Path, prefix+"/avatar") ||
			r.URL.Path == prefix+"/healthz" ||
			r.URL.Path == prefix+"/readyz" {
			http.NotFound(w, r)
			return
		}

		a.handleIndex(FSS, a.UIConfig)(w, r)
	}))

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

	adminapi.ActiveAlerts = s.AlertDataSvc.GetActiveAlerts(context.Background()) // prime the active alerts cache

	return func(w http.ResponseWriter, r *http.Request) {
		uiConfig.ActiveAlerts = adminapi.ActiveAlerts // get the latest alerts from memory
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
		}
		td := templateData{
			UIConfig: uiConfig,
			Nonce:    nonce,
			BaseURL:  s.baseURL(),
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
