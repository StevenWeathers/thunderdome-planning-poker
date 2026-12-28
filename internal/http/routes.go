package http

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/authapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sessionlinkapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// registerSignInRoutes adds the routes of signing in the way the app is set up to, and returns the identity providers
// to register
func (s *Service) registerSignInRoutes(router *http.ServeMux, prefix string, signIn *authapi.Service) []thunderdome.AuthProviderConfig {
	authProviderConfigs := make([]thunderdome.AuthProviderConfig, 0)
	if s.Config.LdapEnabled {
		signIn.RegisterLdapRoutes(router, prefix)
	} else if s.Config.HeaderAuthEnabled {
		signIn.RegisterHeaderRoutes(router, prefix)
	} else if s.Config.OIDCAuth.Enabled {
		authProviderConfigs = append(authProviderConfigs, thunderdome.AuthProviderConfig{
			ProviderName:           s.Config.OIDCAuth.ProviderName,
			ProviderURL:            s.Config.OIDCAuth.ProviderURL,
			ClientID:               s.Config.OIDCAuth.ClientID,
			ClientSecret:           s.Config.OIDCAuth.ClientSecret,
			RequestedScopes:        s.Config.OIDCAuth.RequestedScopes,
			RequestedIDTokenClaims: s.Config.OIDCAuth.RequestedIDTokenClaims,
		})
	} else {
		if s.Config.GoogleAuth.Enabled {
			authProviderConfigs = append(authProviderConfigs, thunderdome.AuthProviderConfig{
				ProviderName:           s.Config.GoogleAuth.ProviderName,
				ProviderURL:            s.Config.GoogleAuth.ProviderURL,
				ClientID:               s.Config.GoogleAuth.ClientID,
				ClientSecret:           s.Config.GoogleAuth.ClientSecret,
				RequestedScopes:        s.Config.GoogleAuth.RequestedScopes,
				RequestedIDTokenClaims: s.Config.GoogleAuth.RequestedIDTokenClaims,
			})
		}
		signIn.RegisterAccountRoutes(router, prefix)
	}
	signIn.RegisterSessionRoutes(router, prefix)

	return authProviderConfigs
}

// registerPeopleRoutes adds the routes of accounts, organizations and teams, and of what they hold
func (s *Service) registerPeopleRoutes(router *http.ServeMux, prefix string, signIn *authapi.Service, live liveServices) {
	orgs := s.orgAPI()
	projects := s.projectAPI()
	admins := s.adminAPI()
	accounts := s.userAPI()
	accounts.RegisterRoutes(router, prefix)
	// user(s)
	// an uploaded avatar stays readable and removable when uploads are turned off
	if s.Config.FeatureUserAvatarUploads {
		accounts.RegisterAvatarUploadRoute(router, prefix)
	}
	orgs.RegisterEntityLogoRoutes(router, prefix)
	projects.RegisterScopeFeatureRoutes(router, prefix)
	rituals := s.ritualAPI()
	rituals.RegisterRoutes(router, prefix, live.checkin)
	s.reviews().RegisterRoutes(router, prefix)
	s.strategy().RegisterGoalRoutes(router, prefix)
	if s.Config.FeatureDiagram {
		var guards *diagramapi.ProjectGuards
		if s.Config.FeatureProject {
			projects := s.projectAPI()
			guards = &diagramapi.ProjectGuards{
				User: projects.ProjectUser, Admin: projects.ProjectAdmin,
				Reader: func(h http.HandlerFunc) http.HandlerFunc { return s.guard().UserOnly(s.guard().ProjectReaderOnly(h)) },
			}
		}
		s.diagramAPI().RegisterRoutes(router, prefix, guards)
	}

	if s.Config.FeatureSketchboard {
		s.sketchboardAPI().RegisterRoutes(router, prefix, s.Config.FeatureProject)
	}
	if s.Config.FeatureRisks {
		s.riskAPI().RegisterRoutes(router, prefix, s.Config.FeatureProject)
	}
	orgs.RegisterRoutes(router, prefix)
	if s.SCIMDataSvc != nil && s.Config.OrganizationsEnabled {
		s.scimAPI().RegisterRoutes(router, prefix)
	}
	if s.Config.SubscriptionsEnabled {
		admins.RegisterUserSubscriptionRoutes(router, prefix)
	}
	if s.Config.ExternalAPIEnabled {
		accounts.RegisterAPIKeyRoutes(router, prefix)
	}
	// country(s)
	if s.Config.ShowActiveCountries {
		accounts.RegisterActiveCountryRoutes(router, prefix)
	}

	// outbound webhooks telling of an organization's people, which are a paid feature
	if s.Config.FeatureProjectWebhooks && s.Config.OrganizationsEnabled {
		orgs.RegisterWebhookRoutes(router, prefix)
	}

	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		accounts.RegisterDigestRoutes(router, prefix, teamPath)
	}
	router.Handle(prefix+"/api/teams/{teamId}/checkin", live.checkin.ServeWs())
	admins.RegisterRoutes(router, prefix)
	signIn.RegisterAdminRoutes(router, prefix)
}

// registerWorkRoutes adds the routes of work items, connections to other tools and what sessions make
func (s *Service) registerWorkRoutes(router *http.ServeMux, prefix string, live liveServices) {
	integrations := s.integrationAPI()

	connections := s.connections
	integrations.RegisterRoutes(router, prefix, connections)
	planning := s.pokerAPI()
	planning.RegisterConnectionRoutes(router, prefix, connections)
	wikis := s.wikiAPI()
	wikis.RegisterConnectionRoutes(router, prefix, connections)

	items := s.workItems()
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
		if enabled && s.Config.FeatureProject {
			items.RegisterSessionWorkItemRoutes(router, base, record, userOnly, session)
		}
	}
	retroSession := workitems.Session{
		Kind: thunderdome.IssueTargetRetroAction, SessionID: "retroId", RecordID: "actionId", Notifier: live.retro,
		RouteTitle: "retro",
	}
	storyboardSession := workitems.Session{
		Kind: thunderdome.IssueTargetStoryboardStory, SessionID: "storyboardId", RecordID: "storyId",
		Notifier: live.storyboard, RouteTitle: "storyboard",
	}
	issueRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", s.Config.FeatureRetro, s.retroUserOnly, retroSession)
	if s.Config.FeatureRetro {
		// a completed retro published as a page of a wiki, by a facilitator
		wikis.RegisterRetroPageRoute(router, prefix, connections)
		if s.Config.FeatureWiki {
			wikis.RegisterRetroRoutes(router, prefix)
		}
	}
	issueRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", s.Config.FeatureStoryboard,
		s.storyboardUserOnly, storyboardSession)
	workItemRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", s.Config.FeatureRetro, s.retroUserOnly,
		retroSession)
	workItemRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", s.Config.FeatureStoryboard,
		s.storyboardUserOnly, storyboardSession)

	if s.Config.FeatureSprintReview {
		reviewSession := workitems.Session{
			Kind: thunderdome.IssueTargetSprintReviewFeedback, SessionID: "reviewId", RecordID: "feedbackId",
			Notifier: live.sprintReview, RouteTitle: "sprint review",
		}
		followUps := s.sprintReviewAPI(live.sprintReview).FollowUpGuard
		base := prefix + "/api/sprint-reviews/{reviewId}"
		issueRoutes(base, "/feedback/{feedbackId}", true, followUps, reviewSession)
		workItemRoutes(base, "/feedback/{feedbackId}", true, followUps, reviewSession)
		// a completed review published as a page of a wiki, by a facilitator
		wikis.RegisterSprintReviewPageRoute(router, prefix, connections)
		if s.Config.FeatureWiki {
			wikis.RegisterSprintReviewRoutes(router, prefix)
		}
	}

	if s.Config.FeaturePoker {
		items.RegisterPokerImportRoute(router, prefix, live.poker)
		planning.RegisterEstimateRoutes(router, prefix, connections, live.poker)
	}
}

// registerSessionRoutes adds the routes of the sessions teams hold
func (s *Service) registerSessionRoutes(router *http.ServeMux, prefix string, live liveServices) {
	orgs := s.orgAPI()
	admins := s.adminAPI()
	rituals := s.ritualAPI()
	planning := s.pokerAPI()
	s.registerLinkUses(router, prefix)
	// Planning Poker games(s)
	if s.Config.FeaturePoker {
		planning.RegisterRoutes(router, prefix, live.poker)
		s.linkAPI().RegisterListRoute(router, prefix+"/api/battles/{battleId}",
			s.linkGuards(nil),
			sessionlinkapi.Session{
				Type: thunderdome.SessionTypePoker, IDParam: "battleId",
				ConfirmReader: s.linkReader(thunderdome.SessionTypePoker),
			})
		s.linkAPI().RegisterRoutes(router, prefix+"/api/battles/{battleId}/plans/{planId}",
			// every change is checked to be a facilitator's, so games need no check of their players
			s.linkGuards(func(h http.HandlerFunc) http.HandlerFunc { return h }),
			sessionlinkapi.Session{
				Type: thunderdome.SessionTypePoker, IDParam: "battleId", StoryParam: "planId",
				ConfirmReader:      s.linkReader(thunderdome.SessionTypePoker),
				ConfirmFacilitator: s.PokerDataSvc.ConfirmFacilitator,
				Changed:            live.poker.LinksChanged,
			})
		orgs.RegisterTeamPokerRoutes(router, prefix)
		admins.RegisterCleanPokerRoute(router, prefix)
		router.Handle(prefix+"/api/arena/{battleId}", live.poker.ServeBattleWs())
	}
	// team health checks
	if s.Config.FeatureHealthCheck {
		rituals.RegisterHealthCheckRoutes(router, prefix)
	}
	// retro(s)
	if s.Config.FeatureRetro {
		s.retroAPI().RegisterRoutes(router, prefix, live.retro)
		s.linkAPI().RegisterRoutes(router, prefix+"/api/retros/{retroId}", s.linkGuards(s.retroUserOnly),
			sessionlinkapi.Session{
				Type: thunderdome.SessionTypeRetro, IDParam: "retroId",
				ConfirmReader:      s.linkReader(thunderdome.SessionTypeRetro),
				ConfirmFacilitator: s.RetroDataSvc.RetroConfirmFacilitator, Changed: live.retro.LinksChanged,
			})
		orgs.RegisterTeamRetroRoutes(router, prefix)
		admins.RegisterCleanRetroRoute(router, prefix)

		// Retro websocket
		router.Handle(prefix+"/api/retro/{retroId}", live.retro.ServeWs())
	}
	// Sprint Review(s)
	if s.Config.FeatureSprintReview {
		var projectUser func(http.HandlerFunc) http.HandlerFunc
		if s.Config.FeatureProject {
			projectUser = s.projectAPI().ProjectUser
		}
		s.sprintReviewAPI(live.sprintReview).RegisterRoutes(router, prefix, projectUser)
		s.workItems().RegisterSprintReviewImportRoute(router, prefix, live.sprintReview)
		router.Handle(prefix+"/api/sprint-review/{reviewId}", live.sprintReview.ServeWs())
	}
	// storyboard(s)
	if s.Config.FeatureStoryboard {
		s.storyboardAPI().RegisterRoutes(router, prefix, live.storyboard, live.poker)
		s.linkAPI().RegisterRoutes(router, prefix+"/api/storyboards/{storyboardId}",
			s.linkGuards(s.storyboardUserOnly),
			sessionlinkapi.Session{
				Type: thunderdome.SessionTypeStoryboard, IDParam: "storyboardId",
				ConfirmReader:      s.linkReader(thunderdome.SessionTypeStoryboard),
				ConfirmFacilitator: s.StoryboardDataSvc.ConfirmStoryboardFacilitator,
				Changed:            live.storyboard.LinksChanged,
			})
		// a story's links are managed by whoever may edit it
		storyLinks := sessionlinkapi.Session{
			Type: thunderdome.SessionTypeStoryboard, IDParam: "storyboardId",
			ConfirmReader: s.linkReader(thunderdome.SessionTypeStoryboard),
			ConfirmEditor: s.confirmStoryEditor, Changed: live.storyboard.LinksChanged,
		}
		s.linkAPI().RegisterStoryCountsRoute(router, prefix+"/api/storyboards/{storyboardId}",
			s.linkGuards(nil), storyLinks)
		storyLinks.StoryParam, storyLinks.ConfirmStory = "storyId", s.confirmStoryShown
		s.linkAPI().RegisterRoutes(router, prefix+"/api/storyboards/{storyboardId}/stories/{storyId}",
			s.linkGuards(s.storyboardUserOnly), storyLinks)
		orgs.RegisterTeamStoryboardRoutes(router, prefix)
		admins.RegisterCleanStoryboardRoute(router, prefix)
		// Storyboard websocket
		router.Handle(""+prefix+"/api/storyboard/{storyboardId}", live.storyboard.ServeWs())
	}
}

// registerMCPRoutes adds the Model Context Protocol endpoint, when it is on
func (s *Service) registerMCPRoutes(router *http.ServeMux, prefix string, signIn *authapi.Service) {
	// MCP for AI agents, its tools call the routes of the features that are on, as the API key's user. It needs a
	// subscription when subscriptions are on, as the other paid features do
	if s.Config.FeatureMCP && s.Config.ExternalAPIEnabled {
		// tool calls get the body limit and panic recovery the outer chain gives other requests
		tools := s.panicRecovery(s.requestBodyLimit(router, prefix))
		if signIn.MCPOAuthEnabled() {
			signIn.RegisterMCPOAuthRoutes(router, prefix)
		}
		s.mcpAPI().RegisterRoutes(router, prefix, tools, func(h http.HandlerFunc) http.HandlerFunc {
			mcpEndpoint := s.subscribedUserOnly(h)
			handler := s.userOnly(mcpEndpoint)
			// apps may also sign in with OAuth, for the MCP endpoint alone
			if signIn.MCPOAuthEnabled() {
				handler = signIn.MCPSignIn(handler, mcpEndpoint)
			}
			return handler
		})
	}
}

// registerProjectRoutes adds the routes of wikis and projects
func (s *Service) registerProjectRoutes(router *http.ServeMux, prefix string, live liveServices) {
	orgs := s.orgAPI()
	projects := s.projectAPI()
	reports := s.reportAPI()
	feedback := s.feedbackAPI()
	availability := s.availabilityAPI()
	wikis := s.wikiAPI()
	items := s.workItems()
	// the wikis of organizations, departments and teams (on each of its paths), which don't need projects
	if s.Config.FeatureWiki {
		wikis.RegisterRoutes(router, prefix)
	}

	if s.Config.FeatureProject {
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
		if s.Config.FeatureProjectFeedbackPortal {
			feedback.RegisterPublicRoutes(router, prefix)
		}

		s.strategy().RegisterPlanningRoutes(router, prefix)

		items.RegisterScopeRoutes(router, prefix)

		// Project operations
		projectUser, projectAdmin := projects.ProjectUser, projects.ProjectAdmin
		// those looking at a project are told when its work items change, who may look is checked as they connect
		router.Handle(prefix+"/api/projects/{projectId}/live", live.projectLive.ServeWs())

		// Project work items
		items.RegisterProjectRoutes(router, prefix, workitems.ProjectRoutes{
			User: projectUser, Admin: projectAdmin, Announce: projects.AnnounceChange, Drag: projects.GuardDrag,
		})
		if s.Config.FeatureWiki {
			wikis.RegisterProjectRoutes(router, prefix, projectUser, projectAdmin)
		}
		// saved views are the person's own, so viewers keep theirs as they follow items
		// viewers and members of participating teams may send a form too, which only makes the work item it describes
		if s.Config.FeatureProjectFeedbackPortal {
			feedback.RegisterProjectRoutes(router, prefix, projectAdmin)
		}
		reports.RegisterRoutes(router, prefix, projectUser)
		s.testAPI().RegisterRoutes(router, prefix, projectUser)

		orgs.RegisterProjectLogoRoutes(router, prefix, projectUser, projectAdmin)

	}
}

// registerOtherRoutes adds the routes of avatar images and subscriptions, and those of the projects themselves
func (s *Service) registerOtherRoutes(router *http.ServeMux, prefix string) {
	projects := s.projectAPI()
	admins := s.adminAPI()
	accounts := s.userAPI()
	// user avatar generation
	if s.Config.AvatarService == "goadorable" || s.Config.AvatarService == "govatar" {
		accounts.RegisterAvatarImageRoutes(router, prefix)
	}

	if s.Config.SubscriptionsEnabled {
		admins.RegisterSubscriptionRoutes(router, prefix)
		router.Handle("POST "+prefix+"/webhooks/subscriptions", s.SubscriptionSvc.HandleWebhook())
	}

	projects.RegisterRoutes(router, prefix)
}

// registerStaticRoutes adds the health checks, the static files and the page of the app
func (s *Service) registerStaticRoutes(router *http.ServeMux, prefix string, FSS fs.FS, HFS http.FileSystem) {
	staticHandler := http.FileServer(HFS)
	if s.Config.GzipAssets {
		staticHandler = gzipAssets(HFS, staticHandler)
	}

	// static assets
	router.Handle(prefix+"/assets/", http.StripPrefix(s.Config.PathPrefix, immutableCache(staticHandler)))
	router.Handle(prefix+"/img/", http.StripPrefix(s.Config.PathPrefix, staticHandler))
	router.Handle(prefix+"/content/", http.StripPrefix(s.Config.PathPrefix, staticHandler))

	// health check for load balancers, k8s, etc...
	router.Handle(prefix+"/healthz", s.handleHealthCheck())
	router.Handle(prefix+"/readyz", s.handleReadyCheck())
	router.Handle("GET "+prefix+"/robots.txt", s.handleRobots())
	router.Handle("GET "+prefix+"/sitemap.xml", s.handleSitemap())
	router.Handle("GET "+prefix+"/api/{$}", s.handleApiIndex())
	router.Handle("GET "+prefix+"/api/version", s.handleGetAppVersion())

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

		s.handleIndex(FSS, s.UIConfig)(w, r)
	}))
}

// connections lets a person reach their connections to other tools, which hold their tokens, so API keys can't
func (s *Service) connections(h http.HandlerFunc) http.HandlerFunc {
	return s.userOnly(s.signedInOnly(s.registeredUserOnly(h)))
}
