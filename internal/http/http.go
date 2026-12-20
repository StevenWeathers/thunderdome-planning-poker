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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"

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
	a.passkeyLoginLimiter = newIPLimiter(30, time.Minute)
	a.reauthLimiter = newIPLimiter(5, 15*time.Minute)
	a.passwordChangeLimiter = newIPLimiter(5, 15*time.Minute)
	a.wikiSiteExportLimiter = newIPLimiter(10, 15*time.Minute)
	a.verifyResendLimiter = newIPLimiter(10, 15*time.Minute)
	a.orgSSOPublicLimiter = newIPLimiter(30, time.Minute)
	a.orgSSOAdminLimiter = newIPLimiter(20, 15*time.Minute)
	a.feedbackPostLimiter = newIPLimiter(max(a.Config.FeedbackPostLimit, 1), time.Hour)
	a.feedbackVoteLimiter = newIPLimiter(max(a.Config.FeedbackVoteLimit, 1), time.Minute)
	a.feedbackReadLimiter = newIPLimiter(120, time.Minute)
	a.storyboardShareLimiter = newIPLimiter(sharedStoryboardLimit, sharedStoryboardWindow)
	a.feedbackVoterLimiter = newIPLimiter(max(a.Config.FeedbackVoteLimit, 1), time.Minute)
	a.feedbackDuplicates = newDuplicateGuard(time.Duration(a.Config.FeedbackGuard.DuplicateWindowMinutes) * time.Minute)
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
	if a.Config.LdapEnabled {
		router.Handle("POST "+prefix+"/api/auth/ldap", a.handleLdapLogin())
	} else if a.Config.HeaderAuthEnabled {
		router.Handle("GET "+prefix+"/api/auth", a.handleHeaderLogin())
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
		if !a.Config.MagicLinkRequired {
			router.Handle("POST "+prefix+"/api/auth", a.handleLogin())
			router.Handle("POST "+prefix+"/api/auth/forgot-password", a.handleForgotPassword())
			router.Handle("PATCH "+prefix+"/api/auth/reset-password", a.handleResetPassword())
			router.Handle("PATCH "+prefix+"/api/auth/update-password", a.userOnly(a.handleUpdatePassword()))
		}
		if a.Config.MagicLinkEnabled {
			router.Handle("POST "+prefix+"/api/auth/magic-link", a.handleMagicLinkRequest())
			router.Handle("POST "+prefix+"/api/auth/magic-link/login", a.handleMagicLinkLogin())
		}
		if a.Config.PasskeyEnabled && a.WebAuthn != nil {
			router.Handle("POST "+prefix+"/api/auth/passkey/login/begin", a.handlePasskeyLoginBegin())
			router.Handle("POST "+prefix+"/api/auth/passkey/login/finish", a.handlePasskeyLoginFinish())
			router.Handle("GET "+prefix+"/api/auth/passkeys", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handlePasskeyList()))))
			router.Handle("POST "+prefix+"/api/auth/passkeys/register/begin", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handlePasskeyRegisterBegin()))))
			router.Handle("POST "+prefix+"/api/auth/passkeys/register/finish", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handlePasskeyRegisterFinish()))))
			router.Handle("DELETE "+prefix+"/api/auth/passkeys/{passkeyId}", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handlePasskeyDelete()))))
		}
		router.Handle("PATCH "+prefix+"/api/auth/verify", a.handleAccountVerification())
		if a.Config.RequireVerifiedEmail {
			router.Handle("POST "+prefix+"/api/auth/verify/resend", a.handleVerificationResend())
		}
		router.Handle("POST "+prefix+"/api/auth/register", a.handleUserRegistration())
		if a.Config.OrgSSOEnabled && a.OrgSSODataSvc != nil {
			a.registerOrgSSORoutes(router, prefix)
		}
		router.Handle("GET "+prefix+"/api/auth/invite/team/{inviteId}", a.inviteByCode(thunderdome.InviteKindTeam, true, a.handleGetTeamInviteByID()))
		router.Handle("GET "+prefix+"/api/auth/invite/department/{inviteId}", a.inviteByCode(thunderdome.InviteKindDepartment, true, a.handleGetDepartmentInviteByID()))
		router.Handle("GET "+prefix+"/api/auth/invite/organization/{inviteId}", a.inviteByCode(thunderdome.InviteKindOrganization, true, a.handleGetOrganizationInviteByID()))
	}
	router.Handle("POST "+prefix+"/api/auth/mfa", a.handleMFALogin())
	router.Handle("DELETE "+prefix+"/api/auth/mfa", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handleMFARemove()))))
	router.Handle("POST "+prefix+"/api/auth/mfa/setup/generate", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handleMFASetupGenerate()))))
	router.Handle("POST "+prefix+"/api/auth/mfa/setup/validate", a.userOnly(a.signedInOnly(a.registeredUserOnly(a.handleMFASetupValidate()))))
	router.Handle("POST "+prefix+"/api/auth/guest", a.handleCreateGuestUser())
	router.Handle("GET "+prefix+"/api/auth/user", a.userOnly(a.handleSessionUserProfile()))
	router.Handle("DELETE "+prefix+"/api/auth/logout", a.handleLogout())
	// user(s)
	router.Handle("GET "+prefix+"/api/users/{userId}", a.userOnly(a.entityUserOnly(a.handleUserProfile())))
	router.Handle("PUT "+prefix+"/api/users/{userId}", a.userOnly(a.entityUserOnly(a.handleUserProfileUpdate())))
	router.Handle("DELETE "+prefix+"/api/users/{userId}", a.userOnly(a.entityUserOnly(a.handleUserDelete())))
	// an uploaded avatar stays readable and removable when uploads are turned off
	router.Handle("GET "+prefix+"/api/users/{userId}/avatar", a.userOnly(a.handleGetUserAvatarImage()))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/avatar", a.userOnly(a.entityUserOnly(a.handleUserAvatarDelete())))
	if a.Config.FeatureUserAvatarUploads {
		router.Handle("POST "+prefix+"/api/users/{userId}/avatar", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.subscribedEntityUserOnly(a.handleUserAvatarUpload())))))
	}
	a.registerEntityLogoRoutes(router, prefix)
	a.registerScopeFeatureRoutes(router, prefix)
	a.registerShoutoutRoutes(router, prefix)
	a.registerPrivateFeedbackRoutes(router, prefix)
	a.registerReviewTemplateRoutes(router, prefix)
	a.registerReviewCycleRoutes(router, prefix)
	a.registerGoalRoutes(router, prefix)
	a.registerOneOnOneRoutes(router, prefix)
	a.registerCompetencyRoutes(router, prefix)
	a.registerGrowthRoutes(router, prefix)
	router.Handle("GET "+prefix+"/api/users/{userId}/directory-profile", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleDirectoryProfileGet()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/directory-profile", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleDirectoryProfileSave()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/credential", a.userOnly(a.entityUserOnly(a.handleUserCredential())))
	router.Handle("POST "+prefix+"/api/users/{userId}/request-verify", a.userOnly(a.entityUserOnly(a.handleVerifyRequest())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change", a.userOnly(a.entityUserOnly(a.handleChangeEmailRequest())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change/{changeId}", a.userOnly(a.entityUserOnly(a.handleChangeEmailAction())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change/{token}/confirm", a.userOnly(a.entityUserOnly(a.handleChangeEmailConfirm())))
	router.Handle("POST "+prefix+"/api/users/{userId}/support-ticket", a.userOnly(a.entityUserOnly(a.handleCreateSupportTicket())))
	ownInvites := a.ownInvitesAccess()
	router.Handle("GET "+prefix+"/api/users/{userId}/invites", a.userOnly(a.registeredUserOnly(ownInvites(a.handleGetPendingUserInvites()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/team/{inviteId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.inviteByCode(thunderdome.InviteKindTeam, false, a.handleUserTeamInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/team/{inviteId}", a.userOnly(a.registeredUserOnly(ownInvites(a.inviteByCode(thunderdome.InviteKindTeam, false, a.handleRejectUserTeamInvite())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/organization/{inviteId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.inviteByCode(thunderdome.InviteKindOrganization, false, a.handleUserOrganizationInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/organization/{inviteId}", a.userOnly(a.registeredUserOnly(ownInvites(a.inviteByCode(thunderdome.InviteKindOrganization, false, a.handleRejectUserOrganizationInvite())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/department/{inviteId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.inviteByCode(thunderdome.InviteKindDepartment, false, a.handleUserDepartmentInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/department/{inviteId}", a.userOnly(a.registeredUserOnly(ownInvites(a.inviteByCode(thunderdome.InviteKindDepartment, false, a.handleRejectUserDepartmentInvite())))))
	router.Handle("GET "+prefix+"/api/users/{userId}/invite/{inviteType}/{inviteId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.inviteByCode("", false, a.handleGetUserInvite())))))
	router.Handle("GET "+prefix+"/api/users/{userId}/notifications", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetUserNotifications()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/read", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleMarkUserNotificationsRead()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/unread", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleMarkUserNotificationsUnread()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/dismiss", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleDismissUserNotifications()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/notifications/email-preferences", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetItemEmailPreferences()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/email-preferences", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleSetItemEmailPreferences()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/organizations", a.userOnly(a.entityUserOnly(a.handleGetOrganizationsByUser())))
	router.Handle("POST "+prefix+"/api/users/{userId}/organizations", a.userOnly(a.entityUserOnly(a.handleCreateOrganization())))
	router.Handle("GET "+prefix+"/api/users/{userId}/teams", a.userOnly(a.entityUserOnly(a.handleGetTeamsByUser())))
	router.Handle("POST "+prefix+"/api/users/{userId}/teams", a.userOnly(a.entityUserOnly(a.handleCreateTeam())))
	router.Handle("GET "+prefix+"/api/users/{userId}/teams-non-org", a.userOnly(a.entityUserOnly(a.handleGetTeamsByUserNonOrg())))
	if a.Config.SubscriptionsEnabled {
		router.Handle("GET "+prefix+"/api/users/{userId}/subscriptions", a.userOnly(a.entityUserOnly(a.handleGetEntityUserActiveSubs())))
		router.Handle("PATCH "+prefix+"/api/users/{userId}/subscriptions/{subscriptionId}", a.userOnly(a.entityUserOnly(a.handleEntityUserUpdateSubscription())))
	}
	router.Handle("GET "+prefix+"/api/users/{userId}/jira-instances", a.userOnly(a.entityUserOnly(a.subscribedEntityUserOnly(a.handleGetUserJiraInstances()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/jira-instances", a.userOnly(a.entityUserOnly(a.subscribedEntityUserOnly(a.handleJiraInstanceCreate()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/jira-instances/{instanceId}", a.userOnly(a.entityUserOnly(a.subscribedEntityUserOnly(a.handleJiraInstanceUpdate()))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/jira-instances/{instanceId}", a.userOnly(a.entityUserOnly(a.subscribedEntityUserOnly(a.handleJiraInstanceDelete()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/jira-instances/{instanceId}/jql-story-search", a.userOnly(a.entityUserOnly(a.subscribedEntityUserOnly(a.handleJiraStoryJQLSearch()))))

	// connections to other tools hold the person's tokens, so API keys can't reach them
	connections := func(h http.HandlerFunc) http.HandlerFunc {
		return a.userOnly(a.signedInOnly(a.registeredUserOnly(h)))
	}
	router.Handle("GET "+prefix+"/api/integration-providers", connections(a.handleGetIntegrationProviders()))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections", connections(a.entityUserOnly(a.handleGetUserConnections())))
	router.Handle("POST "+prefix+"/api/users/{userId}/connections", connections(a.entityUserOnly(a.handleCreateUserConnection())))
	router.Handle("PUT "+prefix+"/api/users/{userId}/connections/{connectionId}/token", connections(a.entityUserOnly(a.handleReplaceUserConnectionToken())))
	router.Handle("POST "+prefix+"/api/users/{userId}/connections/{connectionId}/test", connections(a.entityUserOnly(a.handleTestUserConnection())))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/connections/{connectionId}", connections(a.entityUserOnly(a.handleDeleteUserConnection())))
	router.Handle("POST "+prefix+"/api/users/{userId}/connections/{connectionId}/search", connections(a.entityUserOnly(a.handleSearchConnectionIssues())))
	router.Handle("PUT "+prefix+"/api/users/{userId}/connections/{connectionId}/access", connections(a.entityUserOnly(a.handleSetUserConnectionAccess())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/projects", connections(a.entityUserOnly(a.handleGetConnectionProjects())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/projects/{projectKey}/issue-types", connections(a.entityUserOnly(a.handleGetConnectionProjectIssueTypes())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/containers", connections(a.entityUserOnly(a.handleGetConnectionContainers())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/containers/{containerKey}/issue-types", connections(a.entityUserOnly(a.handleGetConnectionIssueTypes())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/spaces", connections(a.entityUserOnly(a.handleGetConnectionSpaces())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/spaces/{spaceKey}/pages", connections(a.entityUserOnly(a.handleGetConnectionSpacePages())))

	// issues made from the records of sessions: seeing them is for those who can see the session, making them for
	// those who can change it
	issueRoutes := func(base string, record string, enabled bool, userOnly func(http.HandlerFunc) http.HandlerFunc,
		session issueSession,
	) {
		if !enabled {
			return
		}
		router.Handle("GET "+base+"/issue-links", a.userOnly(userOnly(a.handleGetSessionIssueLinks(session))))
		router.Handle("DELETE "+base+"/issue-links/{linkId}", connections(userOnly(a.handleDismissSessionIssueLink(session))))
		router.Handle("POST "+base+record+"/issues", connections(userOnly(a.handleCreateSessionIssue(session))))
	}
	// work items made from the records of sessions, to be had where Projects are
	workItemRoutes := func(base string, record string, enabled bool, userOnly func(http.HandlerFunc) http.HandlerFunc,
		session issueSession,
	) {
		if !enabled || !a.Config.FeatureProject {
			return
		}
		router.Handle("GET "+base+"/work-items", a.userOnly(userOnly(a.handleGetSessionWorkItems(session))))
		router.Handle("POST "+base+record+"/work-item", a.userOnly(userOnly(a.handleCreateSessionWorkItem(session))))
		router.Handle("DELETE "+base+record+"/work-item", a.userOnly(userOnly(a.handleUnlinkSessionWorkItem(session))))
	}
	retroSession := issueSession{
		kind: thunderdome.IssueTargetRetroAction, sessionID: "retroId", recordID: "actionId", notifier: retroSvc,
		routeTitle: "retro",
	}
	storyboardSession := issueSession{
		kind: thunderdome.IssueTargetStoryboardStory, sessionID: "storyboardId", recordID: "storyId",
		notifier: storyboardSvc, routeTitle: "storyboard",
	}
	issueRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", a.Config.FeatureRetro, a.retroUserOnly, retroSession)
	if a.Config.FeatureRetro {
		// a completed retro published as a page of a wiki, by a facilitator
		// the next retro of a completed one, started by a facilitator
		router.Handle("POST "+prefix+"/api/retros/{retroId}/next", a.userOnly(a.retroUserOnly(a.handleRetroNext())))
		router.Handle("POST "+prefix+"/api/retros/{retroId}/pages", connections(a.retroUserOnly(a.handlePublishRetroPage())))
		if a.Config.FeatureWiki {
			router.Handle("POST "+prefix+"/api/retros/{retroId}/wiki-page",
				a.userOnly(a.retroUserOnly(a.handlePublishRetroWikiPage())))
		}
	}
	issueRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", a.Config.FeatureStoryboard,
		a.storyboardUserOnly, storyboardSession)
	workItemRoutes(prefix+"/api/retros/{retroId}", "/actions/{actionId}", a.Config.FeatureRetro, a.retroUserOnly,
		retroSession)
	workItemRoutes(prefix+"/api/storyboards/{storyboardId}", "/stories/{storyId}", a.Config.FeatureStoryboard,
		a.storyboardUserOnly, storyboardSession)

	if a.Config.FeaturePoker {
		router.Handle("POST "+prefix+"/api/battles/{battleId}/imports", connections(a.handlePokerImport(pokerSvc)))
		// copied into stories, so shown to whoever is in the game
		router.Handle("GET "+prefix+"/api/battles/{battleId}/images/{imageId}", a.userOnly(a.handleGetPokerImage()))
		sync := prefix + "/api/battles/{battleId}/estimate-sync"
		router.Handle("GET "+sync, connections(a.handleGetPokerEstimates(pokerSvc)))
		router.Handle("PUT "+sync, connections(a.handleSetPokerEstimates(pokerSvc)))
		router.Handle("GET "+sync+"/stories/{planId}/fields", connections(a.handleGetPokerEstimateFields(pokerSvc)))
		router.Handle("PUT "+sync+"/stories/{planId}/field", connections(a.handleSetPokerEstimateField(pokerSvc)))
		router.Handle("POST "+sync+"/stories/{planId}/send", connections(a.handleSendPokerEstimate(pokerSvc)))
	}

	if a.Config.ExternalAPIEnabled {
		router.Handle("GET "+prefix+"/api/users/{userId}/apikeys", a.userOnly(a.entityUserOnly(a.handleUserAPIKeys())))
		router.Handle("POST "+prefix+"/api/users/{userId}/apikeys", a.userOnly(a.verifiedUserOnly(a.handleAPIKeyGenerate())))
		router.Handle("PUT "+prefix+"/api/users/{userId}/apikeys/{keyID}", a.userOnly(a.entityUserOnly(a.handleUserAPIKeyUpdate())))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/apikeys/{keyID}", a.userOnly(a.entityUserOnly(a.handleUserAPIKeyDelete())))
	}
	// country(s)
	if a.Config.ShowActiveCountries {
		router.Handle("GET "+prefix+"/api/active-countries", a.handleGetActiveCountries())
	}
	// org
	router.Handle("GET "+prefix+"/api/organizations/{orgId}", a.userOnly(a.orgUserOnly(a.handleGetOrganizationByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}", a.userOnly(a.orgAdminOnly(a.handleDeleteOrganization())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/metrics", a.userOnly(a.orgUserOnly(a.handleOrganizationMetrics())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/your-place", a.userOnly(a.orgUserOnly(a.handleGetOrganizationPlace())))
	// org departments(s)
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments", a.userOnly(a.orgUserOnly(a.handleGetOrganizationDepartments())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments", a.userOnly(a.orgAdminOnly(a.handleCreateDepartment())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", a.userOnly(a.orgAdminOnly(a.handleDepartmentUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}", a.userOnly(a.orgAdminOnly(a.handleDeleteDepartment())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites", a.userOnly(a.departmentAdminOnly(a.handleGetDepartmentUserInvites())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites", a.userOnly(a.departmentAdminOnly(a.handleDepartmentInviteUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}", a.userOnly(a.departmentAdminOnly(a.handleDeleteDepartmentUserInvite())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}/resend", a.userOnly(a.departmentAdminOnly(a.handleResendDepartmentUserInvite())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users", a.userOnly(a.departmentAdminOnly(a.handleDepartmentAddUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentUpdateUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentRemoveUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled", a.userOnly(a.departmentAdminOnly(a.handleDepartmentUserDisabled(true))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/disabled", a.userOnly(a.departmentAdminOnly(a.handleDepartmentUserDisabled(false))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentTeams())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams", a.userOnly(a.departmentAdminOnly(a.handleCreateDepartmentTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", a.userOnly(a.teamUserOnly(a.handleDepartmentTeamByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", a.userOnly(a.departmentAdminOnly(a.handleTeamUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}", a.userOnly(a.departmentAdminOnly(a.handleDeleteTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites/{inviteId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/invites/{inviteId}/resend", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users", a.userOnly(a.teamUserOnly(a.handleGetTeamUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDepartmentTeamAddUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(false)))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkin-timezone", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudoCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/users/{userId}/last", a.userOnly(a.teamUserOnly(a.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments", a.userOnly(a.teamUserOnly(a.handleCheckinComment(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentEdit(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionAdd(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/summary", a.userOnly(a.teamUserOnly(a.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.handleParkingLotUpdate(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}/status", a.userOnly(a.teamUserOnly(a.handleParkingLotStatus(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleParkingLotDelete(checkinSvc)))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/metrics", a.userOnly(a.teamUserOnly(a.handleTeamMetrics())))
	// org teams
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams", a.userOnly(a.orgUserOnly(a.handleGetOrganizationTeams())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams", a.userOnly(a.orgAdminOnly(a.handleCreateOrganizationTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}", a.userOnly(a.teamUserOnly(a.handleGetOrganizationTeamByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}", a.userOnly(a.orgAdminOnly(a.handleTeamUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}", a.userOnly(a.orgAdminOnly(a.handleDeleteTeam())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites/{inviteId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/invites/{inviteId}/resend", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users", a.userOnly(a.teamUserOnly(a.handleGetTeamUsers())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleOrganizationTeamAddUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(false)))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkin-timezone", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudoCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/users/{userId}/last", a.userOnly(a.teamUserOnly(a.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments", a.userOnly(a.teamUserOnly(a.handleCheckinComment(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentEdit(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionAdd(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/summary", a.userOnly(a.teamUserOnly(a.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.handleParkingLotUpdate(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}/status", a.userOnly(a.teamUserOnly(a.handleParkingLotStatus(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleParkingLotDelete(checkinSvc)))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/metrics", a.userOnly(a.teamUserOnly(a.handleTeamMetrics())))
	// member titles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/user-titles", a.userOnly(a.orgUserOnly(a.handleGetUserTitles())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/user-titles", a.userOnly(a.orgAdminOnly(a.handleUserTitleCreate())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/user-titles/{titleId}", a.userOnly(a.orgAdminOnly(a.handleUserTitleUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/user-titles/{titleId}", a.userOnly(a.orgAdminOnly(a.handleUserTitleDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/user-titles", a.userOnly(a.departmentUserOnly(a.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/user-titles", a.userOnly(a.teamUserOnly(a.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/user-titles", a.userOnly(a.teamUserOnly(a.handleGetUserTitles())))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/user-titles", a.userOnly(a.teamUserOnly(a.handleGetUserTitles())))

	// outbound webhooks telling of an organization's people, which are a paid feature
	if a.Config.FeatureProjectWebhooks && a.Config.OrganizationsEnabled {
		a.organizationWebhookRoutes(router, prefix+"/api/organizations/{orgId}",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) })
	}

	// organization roles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/roles", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationRoles()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/roles", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationRoleCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/roles/order", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationRoleReorder()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/roles/{roleId}", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationRoleUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/roles/{roleId}", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationRoleDelete()))))

	router.Handle("GET "+prefix+"/api/organizations/{orgId}/user-roles", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationUserRoles()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/roles", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationUserRolesSet()))))

	// reporting lines
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/structure", a.userOnly(a.orgUserOnly(a.handleGetOrganizationStructure())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/structure", a.userOnly(a.orgAdminOnly(a.handleSetOrganizationStructure())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/structure-log", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationStructureLog()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationReporting()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/reporting-links", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingAdd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/primary", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingPrimary()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingEnd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/review-history", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingReviewHistory()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/reporting-links/{linkId}/review-history", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingReviewHistory()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/reporting-links/import", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingImport()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links/export", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationReportingExport()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/reporting-links/suggestions", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleGetOrganizationReportingSuggestions()))))

	// department roles
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles", a.userOnly(a.departmentUserOnly(a.orgStructureEnabled(a.handleGetDepartmentRoles()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentRoleCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles/{roleId}", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentRoleUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/roles/{roleId}", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentRoleDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/user-roles", a.userOnly(a.departmentUserOnly(a.orgStructureEnabled(a.handleGetDepartmentUserRoles()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/users/{userId}/roles", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentUserRolesSet()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links", a.userOnly(a.departmentUserOnly(a.orgStructureEnabled(a.handleGetDepartmentReporting()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentReportingAdd()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId}/primary", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentReportingPrimary()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId}", a.userOnly(a.departmentAdminOnly(a.orgStructureEnabled(a.handleDepartmentReportingEnd()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/roles/merge", a.userOnly(a.orgAdminOnly(a.orgStructureEnabled(a.handleOrganizationRoleMerge()))))

	// contact details, kept when roles and reporting lines are switched off
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/contact-fields", a.userOnly(a.orgUserOnly(a.handleGetContactFields())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/contact-fields", a.userOnly(a.orgAdminOnly(a.handleContactFieldCreate())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/contact-fields/order", a.userOnly(a.orgAdminOnly(a.handleContactFieldReorder())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/contact-fields/{fieldId}", a.userOnly(a.orgAdminOnly(a.handleContactFieldUpdate())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/contact-fields/{fieldId}", a.userOnly(a.orgAdminOnly(a.handleContactFieldDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/users/{userId}/contacts", a.userOnly(a.orgUserOnly(a.handleGetMemberContacts())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/contacts", a.userOnly(a.orgUserOnly(a.handleSetMemberContacts())))

	// organization profiles
	orgPath := prefix + "/api/organizations/{orgId}"
	profilePath := orgPath + "/users/{userId}/profile"
	router.Handle("GET "+orgPath+"/profile-settings", a.userOnly(a.orgUserOnly(a.handleGetProfileSettings())))
	router.Handle("PUT "+orgPath+"/profile-settings", a.userOnly(a.orgAdminOnly(a.handleSetProfileSettings())))
	router.Handle("GET "+orgPath+"/profile-completion", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleGetProfileCompletion()))))
	// the skill catalog is behind the same switch as profiles
	router.Handle("GET "+orgPath+"/skills", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetOrganizationSkills())))))
	router.Handle("POST "+orgPath+"/skills", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleCreateOrganizationSkill())))))
	// certifications and training are behind the same switch
	router.Handle("GET "+orgPath+"/credentials", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetOrganizationCredentials())))))
	router.Handle("POST "+orgPath+"/credentials", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleCreateOrganizationCredential()))))
	router.Handle("PUT "+orgPath+"/credentials/{credentialId}", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleUpdateOrganizationCredential()))))
	router.Handle("DELETE "+orgPath+"/credentials/{credentialId}", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleDeleteOrganizationCredential()))))
	router.Handle("POST "+profilePath+"/credentials", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleAddMemberCredential())))))
	router.Handle("PUT "+profilePath+"/credentials/{recordId}", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleUpdateMemberCredential())))))
	router.Handle("DELETE "+profilePath+"/credentials/{recordId}", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleDeleteMemberCredential())))))
	router.Handle("PUT "+profilePath+"/credentials/{recordId}/verification", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleVerifyMemberCredential()))))
	router.Handle("POST "+orgPath+"/skills/import", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleImportOrganizationSkills()))))
	router.Handle("GET "+orgPath+"/skills/export", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleExportOrganizationSkills()))))
	router.Handle("GET "+orgPath+"/certification-records/expiring", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleGetExpiringCredentials()))))
	router.Handle("POST "+orgPath+"/certification-records/import", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleImportCredentialRecords()))))
	router.Handle("GET "+orgPath+"/certification-records/export", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleExportCredentialRecords()))))
	router.Handle("PUT "+orgPath+"/skill-settings", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleSetSkillSettings()))))
	router.Handle("GET "+orgPath+"/skills/{skillId}", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetOrganizationSkill())))))
	router.Handle("GET "+orgPath+"/skills/{skillId}/people", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetOrganizationSkillPeople())))))
	router.Handle("PUT "+orgPath+"/skill-categories", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleRenameSkillCategory()))))
	router.Handle("POST "+orgPath+"/skills/starter", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleAddStarterSkills()))))
	router.Handle("PUT "+orgPath+"/skills/{skillId}", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleUpdateOrganizationSkill()))))
	router.Handle("DELETE "+orgPath+"/skills/{skillId}", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleRejectOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/approve", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleApproveOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/retire", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleRetireOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/restore", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleRestoreOrganizationSkill()))))
	router.Handle("POST "+orgPath+"/skills/{skillId}/merge", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleMergeOrganizationSkill()))))
	router.Handle("GET "+profilePath, a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetMemberProfile())))))
	router.Handle("PUT "+profilePath, a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleSaveMemberProfile())))))
	router.Handle("POST "+profilePath+"/copy-account", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleCopyAccountProfile())))))
	router.Handle("PUT "+profilePath+"/start-date", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleSetProfileStartDate()))))
	router.Handle("POST "+profilePath+"/skills", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleSetMemberSkill())))))
	router.Handle("DELETE "+profilePath+"/skills/{skillId}", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleRemoveMemberSkill())))))
	router.Handle("DELETE "+profilePath+"/{section}", a.userOnly(a.orgAdminOnly(a.orgProfilesEnabled(a.handleRemoveProfileSection()))))

	// org chart
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/tree", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/tree/path", a.userOnly(a.orgUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/tree", a.userOnly(a.departmentUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/tree/path", a.userOnly(a.departmentUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/directory/tree", a.userOnly(a.teamUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/directory/tree/path", a.userOnly(a.teamUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTreePath()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/tree", a.userOnly(a.teamUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTree()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/tree/path", a.userOnly(a.teamUserOnly(a.orgStructureEnabled(a.handleGetOrganizationTreePath()))))

	// the skills matrix, exported by organization admins only
	router.Handle("GET "+prefix+"/api/organizations/{orgId}"+"/directory/matrix", a.userOnly(a.orgUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}"+"/directory/matrix/export", a.userOnly(a.orgAdminOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}"+"/directory/matrix", a.userOnly(a.departmentUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}"+"/directory/matrix/export", a.userOnly(a.orgAdminOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}"+"/directory/matrix", a.userOnly(a.teamUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}"+"/directory/matrix/export", a.userOnly(a.orgAdminOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleExportSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}"+"/directory/matrix", a.userOnly(a.teamUserOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleGetSkillMatrix())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}"+"/directory/matrix/export", a.userOnly(a.orgAdminOnly(a.registeredUserOnly(a.orgProfilesEnabled(a.handleExportSkillMatrix())))))
	// people directory
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory", a.userOnly(a.orgUserOnly(a.handleGetDirectory())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/skills", a.userOnly(a.orgUserOnly(a.handleGetDirectorySkills())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/directory/filters", a.userOnly(a.orgUserOnly(a.handleGetDirectoryFilters())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory", a.userOnly(a.departmentUserOnly(a.handleGetDirectory())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/skills", a.userOnly(a.departmentUserOnly(a.handleGetDirectorySkills())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/directory/filters", a.userOnly(a.departmentUserOnly(a.handleGetDirectoryFilters())))
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		router.Handle("GET "+prefix+teamPath+"/directory", a.userOnly(a.teamUserOnly(a.handleGetDirectory())))
		router.Handle("GET "+prefix+teamPath+"/directory/skills", a.userOnly(a.teamUserOnly(a.handleGetDirectorySkills())))
		router.Handle("GET "+prefix+teamPath+"/directory/filters", a.userOnly(a.teamUserOnly(a.handleGetDirectoryFilters())))
		router.Handle("GET "+prefix+teamPath+"/digest", a.userOnly(a.teamUserOnly(a.handleDigestGet())))
		router.Handle("GET "+prefix+teamPath+"/digest/settings", a.userOnly(a.teamUserOnly(a.handleDigestSettingGet())))
		router.Handle("PUT "+prefix+teamPath+"/digest/settings", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDigestSettingSave()))))
		router.Handle("GET "+prefix+teamPath+"/digest/me", a.userOnly(a.teamUserOnly(a.handleDigestMemberGet())))
		router.Handle("PUT "+prefix+teamPath+"/digest/me", a.userOnly(a.teamUserOnly(a.handleDigestMemberSave())))
	}
	// org users
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/users", a.userOnly(a.orgUserOnly(a.handleGetOrganizationUsers())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationUpdateUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/users/{userId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationRemoveUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/users/{userId}/disabled", a.userOnly(a.orgAdminOnly(a.handleOrganizationUserDisabled(true))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/users/{userId}/disabled", a.userOnly(a.orgAdminOnly(a.handleOrganizationUserDisabled(false))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/invites", a.userOnly(a.orgAdminOnly(a.handleGetOrganizationUserInvites())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/invites", a.userOnly(a.orgAdminOnly(a.handleOrganizationInviteUser())))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/invites/{inviteId}", a.userOnly(a.orgAdminOnly(a.handleDeleteOrganizationUserInvite())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/invites/{inviteId}/resend", a.userOnly(a.orgAdminOnly(a.handleResendOrganizationUserInvite())))
	// teams(s)
	router.Handle("GET "+prefix+"/api/teams/{teamId}", a.userOnly(a.teamUserOnly(a.handleGetTeamByUser())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUpdate()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDeleteTeam()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleGetTeamUserInvites()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/invites", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamInviteUser()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/invites/{inviteId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleDeleteTeamUserInvite()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/invites/{inviteId}/resend", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleResendTeamUserInvite()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/users", a.userOnly(a.teamUserOnly(a.handleGetTeamUsers())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUpdateUser()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/users/{userId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveUser()))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(true)))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/users/{userId}/disabled", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamUserDisabled(false)))))
	router.Handle(prefix+"/api/teams/{teamId}/checkin", checkinSvc.ServeWs())
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkin-timezone", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCheckinTimezoneUpdate()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins", a.userOnly(a.teamUserOnly(a.handleCheckinCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/kudos", a.userOnly(a.teamUserOnly(a.handleTeamKudoCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", a.userOnly(a.teamUserOnly(a.handleTeamKudoDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/users/{userId}/last", a.userOnly(a.teamUserOnly(a.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinUpdate(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}", a.userOnly(a.teamUserOnly(a.handleCheckinDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments", a.userOnly(a.teamUserOnly(a.handleCheckinComment(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentEdit(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentDelete(checkinSvc))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionAdd(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", a.userOnly(a.teamUserOnly(a.handleCheckinCommentReactionDelete(checkinSvc))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/parking-lot", a.userOnly(a.teamUserOnly(a.handleParkingLotCreate(checkinSvc))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/parking-lot/summary", a.userOnly(a.teamUserOnly(a.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.handleParkingLotUpdate(checkinSvc))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}/status", a.userOnly(a.teamUserOnly(a.handleParkingLotStatus(checkinSvc))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleParkingLotDelete(checkinSvc)))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/metrics", a.userOnly(a.teamUserOnly(a.handleTeamMetrics())))
	// working agreements, which members write together and admins choose the review settings of
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath + "/agreement"
		router.Handle("GET "+path, a.userOnly(a.teamUserOnly(a.handleGetTeamAgreement())))
		router.Handle("PUT "+path, a.userOnly(a.teamUserOnly(a.handleTeamAgreementSave())))
		router.Handle("GET "+path+"/versions", a.userOnly(a.teamUserOnly(a.handleGetTeamAgreementVersions())))
		router.Handle("POST "+path+"/acknowledge", a.userOnly(a.teamUserOnly(a.handleTeamAgreementAcknowledge())))
		router.Handle("POST "+path+"/review", a.userOnly(a.teamUserOnly(a.handleTeamAgreementReview())))
		router.Handle("PUT "+path+"/settings", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamAgreementSettings()))))
	}
	// onboarding checklists. Templates belong to an organization, department or team and their admins change them,
	// those started for a member of a team are followed by the member, their buddy and the team's admins.
	onboardingTemplateRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
		write func(http.HandlerFunc) http.HandlerFunc,
	) {
		router.Handle("GET "+path, read(a.handleGetOnboardingTemplates(pathName)))
		router.Handle("POST "+path, write(a.handleOnboardingTemplateCreate(pathName)))
		router.Handle("PUT "+path+"/{templateId}", write(a.handleOnboardingTemplateUpdate(pathName)))
		router.Handle("DELETE "+path+"/{templateId}", write(a.handleOnboardingTemplateDelete(pathName)))
	}
	onboardingTemplateRoutes(prefix+"/api/organizations/{orgId}/onboarding/templates", "orgId",
		func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) })
	onboardingTemplateRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/onboarding/templates",
		"departmentId",
		func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) })
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		onboardingTemplateRoutes(prefix+teamPath+"/onboarding/templates", "teamId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) })
		path := prefix + teamPath + "/onboarding"
		router.Handle("GET "+path, a.userOnly(a.teamUserOnly(a.handleGetOnboardings())))
		router.Handle("POST "+path, a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleOnboardingStart()))))
		router.Handle("PUT "+path+"/{onboardingId}/steps/{stepId}", a.userOnly(a.teamUserOnly(a.handleOnboardingStepDone())))
		router.Handle("DELETE "+path+"/{onboardingId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleOnboardingDelete()))))
	}
	router.Handle("GET "+prefix+"/api/users/{userId}/onboarding", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetUserOnboardings()))))
	// admin
	router.Handle("GET "+prefix+"/api/admin/stats", a.userOnly(a.adminOnly(a.handleAppStats())))
	router.Handle("GET "+prefix+"/api/admin/admin-users", a.userOnly(a.adminOnly(a.handleListAdminUsers())))
	router.Handle("GET "+prefix+"/api/admin/users", a.userOnly(a.adminOnly(a.handleGetRegisteredUsers())))
	router.Handle("POST "+prefix+"/api/admin/users", a.userOnly(a.adminOnly(a.handleUserCreate())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/promote", a.userOnly(a.adminOnly(a.handleUserPromote())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/demote", a.userOnly(a.adminOnly(a.handleUserDemote())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/disable", a.userOnly(a.adminOnly(a.handleUserDisable())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/enable", a.userOnly(a.adminOnly(a.handleUserEnable())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/verify", a.userOnly(a.adminOnly(a.handleAdminVerifyUser())))
	if a.Config.PasskeyEnabled && a.WebAuthn != nil {
		router.Handle("GET "+prefix+"/api/admin/users/{userId}/passkeys", a.userOnly(a.adminOnly(a.handleAdminPasskeyList())))
		router.Handle("DELETE "+prefix+"/api/admin/users/{userId}/passkeys/{passkeyId}", a.userOnly(a.adminOnly(a.handleAdminPasskeyDelete())))
	}
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/password", a.userOnly(a.adminOnly(a.handleAdminUpdateUserPassword())))
	router.Handle("GET "+prefix+"/api/admin/organizations", a.userOnly(a.adminOnly(a.handleGetOrganizations())))
	// they change how an organization's members sign in, so need a signed in session, not an API key
	router.Handle("GET "+prefix+"/api/admin/organization-sso", a.userOnly(a.signedInOnly(a.adminOnly(a.handleAdminGetOrgSSO()))))
	router.Handle("POST "+prefix+"/api/admin/organizations/{orgId}/sso/unenforce", a.userOnly(a.signedInOnly(a.adminOnly(a.handleAdminOrgSSOUnenforce()))))
	router.Handle("POST "+prefix+"/api/admin/organizations/{orgId}/sso/disable", a.userOnly(a.signedInOnly(a.adminOnly(a.handleAdminOrgSSODisable()))))
	router.Handle("GET "+prefix+"/api/admin/teams", a.userOnly(a.adminOnly(a.handleGetTeams())))
	router.Handle("GET "+prefix+"/api/admin/apikeys", a.userOnly(a.adminOnly(a.handleGetAPIKeys())))
	router.Handle("GET "+prefix+"/api/admin/search/users/email", a.userOnly(a.adminOnly(a.handleSearchRegisteredUsersByEmail())))

	// Admin support ticket routes
	router.Handle("GET "+prefix+"/api/admin/support-tickets", a.userOnly(a.adminOnly(a.handleListSupportTickets())))
	router.Handle("GET "+prefix+"/api/admin/support-tickets/{ticketId}", a.userOnly(a.adminOnly(a.handleGetSupportTicketByID())))
	router.Handle("PUT "+prefix+"/api/admin/support-tickets/{ticketId}", a.userOnly(a.adminOnly(a.handleUpdateSupportTicket())))
	router.Handle("DELETE "+prefix+"/api/admin/support-tickets/{ticketId}", a.userOnly(a.adminOnly(a.handleDeleteSupportTicket())))
	// alert
	router.Handle("GET "+prefix+"/api/alerts", a.userOnly(a.adminOnly(a.handleGetAlerts())))
	router.Handle("POST "+prefix+"/api/alerts", a.userOnly(a.adminOnly(a.handleAlertCreate())))
	router.Handle("PUT "+prefix+"/api/alerts/{alertId}", a.userOnly(a.adminOnly(a.handleAlertUpdate())))
	router.Handle("DELETE "+prefix+"/api/alerts/{alertId}", a.userOnly(a.adminOnly(a.handleAlertDelete())))
	// maintenance
	router.Handle("DELETE "+prefix+"/api/maintenance/clean-guests", a.userOnly(a.adminOnly(a.handleCleanGuests())))
	// poker games(s)
	if a.Config.FeaturePoker {
		router.Handle("POST "+prefix+"/api/users/{userId}/battles", a.userOnly(a.entityUserOnly(a.handlePokerCreate())))
		router.Handle("GET "+prefix+"/api/users/{userId}/battles", a.userOnly(a.entityUserOnly(a.handleGetUserGames())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/battles", a.userOnly(a.teamUserOnly(a.handleGetTeamPokerGames())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/battles/{battleId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemovePokerGame()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/battles", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handlePokerCreate()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/battles", a.userOnly(a.teamUserOnly(a.handleGetTeamPokerGames())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/battles/{battleId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemovePokerGame()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/battles", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handlePokerCreate()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/battles", a.userOnly(a.teamUserOnly(a.handleGetTeamPokerGames())))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/battles/{battleId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemovePokerGame()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/users/{userId}/battles", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handlePokerCreate()))))
		router.Handle("DELETE "+prefix+"/api/maintenance/clean-battles", a.userOnly(a.adminOnly(a.handleCleanPokerGames())))
		router.Handle("GET "+prefix+"/api/battles", a.userOnly(a.adminOnly(a.handleGetPokerGames())))
		router.Handle("GET "+prefix+"/api/battles/{battleId}", a.userOnly(a.handleGetPokerGame()))
		router.Handle("PATCH "+prefix+"/api/battles/{battleId}/end", a.userOnly(a.handlePokerEndGame(pokerSvc)))
		router.Handle("POST "+prefix+"/api/battles/{battleId}/copy", a.userOnly(a.handlePokerCopy()))
		router.Handle("DELETE "+prefix+"/api/battles/{battleId}", a.userOnly(a.handlePokerDelete(pokerSvc)))
		router.Handle("POST "+prefix+"/api/battles/{battleId}/plans", a.userOnly(a.handlePokerStoryAdd(pokerSvc)))
		router.Handle("PUT "+prefix+"/api/battles/{battleId}/plans/{planId}", a.userOnly(a.handlePokerStoryUpdate(pokerSvc)))
		router.Handle("DELETE "+prefix+"/api/battles/{battleId}/plans/{planId}", a.userOnly(a.handlePokerStoryDelete(pokerSvc)))
		router.Handle(prefix+"/api/arena/{battleId}", pokerSvc.ServeBattleWs())

		// estimation scales
		// Public estimation scale routes
		router.Handle("GET "+prefix+"/api/estimation-scales/public", a.userOnly(a.handleGetPublicEstimationScales()))
		router.Handle("GET "+prefix+"/api/estimation-scales/public/{scaleId}", a.userOnly(a.handleGetPublicEstimationScale()))

		// Organization-specific estimation scale routes
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/estimation-scales", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationEstimationScales()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/estimation-scales", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationEstimationScaleCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationEstimationScaleUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationEstimationScaleDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamEstimationScales()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamEstimationScales()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleDelete())))))

		// Team-specific estimation scale routes
		router.Handle("GET "+prefix+"/api/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamEstimationScales()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/estimation-scales", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/estimation-scales/{scaleId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamEstimationScaleDelete())))))

		// Admin estimation scale routes
		router.Handle("GET "+prefix+"/api/admin/estimation-scales", a.userOnly(a.adminOnly(a.handleGetEstimationScales())))
		router.Handle("POST "+prefix+"/api/admin/estimation-scales", a.userOnly(a.adminOnly(a.handleEstimationScaleCreate())))
		router.Handle("PUT "+prefix+"/api/admin/estimation-scales/{scaleId}", a.userOnly(a.adminOnly(a.handleEstimationScaleUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/estimation-scales/{scaleId}", a.userOnly(a.adminOnly(a.handleEstimationScaleDelete())))

		// Organization-specific poker settings routes
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationPokerSettings()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleCreateOrganizationPokerSettings()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationPokerSettingsUpdate()))))

		// Department-specific poker settings routes
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.departmentUserOnly(a.handleGetDepartmentPokerSettings()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleCreateDepartmentPokerSettings()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentPokerSettingsUpdate()))))

		// Team-specific poker settings routes
		router.Handle("GET "+prefix+"/api/teams/{teamId}/poker-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamPokerSettings()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/poker-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleCreateTeamPokerSettings())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/poker-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPokerSettingsUpdate())))))

		// Admin poker settings routes
		router.Handle("GET "+prefix+"/api/admin/poker-settings/{id}", a.userOnly(a.adminOnly(a.handleGetPokerSettingsByID())))
		router.Handle("DELETE "+prefix+"/api/admin/poker-settings/{id}", a.userOnly(a.adminOnly(a.handleDeletePokerSettings())))
	}
	// team health checks
	if a.Config.FeatureHealthCheck {
		router.Handle("GET "+prefix+"/api/admin/health-check-templates", a.userOnly(a.adminOnly(a.handleGetAdminHealthCheckTemplates())))
		router.Handle("POST "+prefix+"/api/admin/health-check-templates", a.userOnly(a.adminOnly(a.handleAdminHealthCheckTemplateCreate())))
		router.Handle("PUT "+prefix+"/api/admin/health-check-templates/{templateId}", a.userOnly(a.adminOnly(a.handleAdminHealthCheckTemplateUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/health-check-templates/{templateId}", a.userOnly(a.adminOnly(a.handleAdminHealthCheckTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/health-check-templates", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationHealthCheckTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/health-check-templates", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationHealthCheckTemplateCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/health-check-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationHealthCheckTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/health-check-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationHealthCheckTemplateDelete()))))

		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthChecks()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckCreate()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheck()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckDelete()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}/close", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckClose()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}/response", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckRespond()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/available", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetAvailableHealthCheckTemplates()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheckTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateDelete())))))

		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthChecks()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckCreate()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheck()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckDelete()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}/close", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckClose()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}/response", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckRespond()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/available", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetAvailableHealthCheckTemplates()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheckTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateDelete())))))

		router.Handle("GET "+prefix+"/api/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthChecks()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/health-checks", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckCreate()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheck()))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckUpdate()))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckDelete()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}/close", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckClose()))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}/response", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamHealthCheckRespond()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/health-check-templates/available", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetAvailableHealthCheckTemplates()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamHealthCheckTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/health-check-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/health-check-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHealthCheckTemplateDelete())))))
	}
	// retro(s)
	if a.Config.FeatureRetro {
		router.Handle("POST "+prefix+"/api/users/{userId}/retros", a.userOnly(a.entityUserOnly(a.handleRetroCreate())))
		router.Handle("GET "+prefix+"/api/users/{userId}/retros", a.userOnly(a.entityUserOnly(a.handleRetrosGetByUser())))
		router.Handle("GET "+prefix+"/api/users/{userId}/retro-actions", a.userOnly(a.entityUserOnly(a.handleGetUserRetroActions())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retros", a.userOnly(a.teamUserOnly(a.handleGetTeamRetros())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retros/{retroId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveRetro()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-actions", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroActions())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-trends", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroTrends())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-follow-through", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroFollowThrough())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/retros", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleRetroCreate()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retros", a.userOnly(a.teamUserOnly(a.handleGetTeamRetros())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-actions", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroActions())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-trends", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroTrends())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-follow-through", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroFollowThrough())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retros/{retroId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveRetro()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/retros", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleRetroCreate()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retros", a.userOnly(a.teamUserOnly(a.handleGetTeamRetros())))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/retros/{retroId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveRetro()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-actions", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroActions())))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-trends", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroTrends())))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-follow-through", a.userOnly(a.teamUserOnly(a.handleGetTeamRetroFollowThrough())))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/users/{userId}/retros", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleRetroCreate()))))
		router.Handle("DELETE "+prefix+"/api/maintenance/clean-retros", a.userOnly(a.adminOnly(a.handleCleanRetros())))
		router.Handle("GET "+prefix+"/api/retros", a.userOnly(a.adminOnly(a.handleGetRetros())))
		router.Handle("GET "+prefix+"/api/retros/{retroId}", a.userOnly(a.handleRetroGet()))
		router.Handle("GET "+prefix+"/api/retros/{retroId}/mentionable", a.userOnly(a.retroUserOnly(a.handleRetroMentionable())))
		router.Handle("DELETE "+prefix+"/api/retros/{retroId}", a.userOnly(a.handleRetroDelete(retroSvc)))
		router.Handle("PUT "+prefix+"/api/retros/{retroId}/actions/{actionId}", a.userOnly(a.retroUserOnly(a.handleRetroActionUpdate(retroSvc))))
		router.Handle("DELETE "+prefix+"/api/retros/{retroId}/actions/{actionId}", a.userOnly(a.retroUserOnly(a.handleRetroActionDelete(retroSvc))))
		router.Handle("POST "+prefix+"/api/retros/{retroId}/actions/{actionId}/assignees", a.userOnly(a.retroUserOnly(a.handleRetroActionAssigneeAdd(retroSvc))))
		router.Handle("DELETE "+prefix+"/api/retros/{retroId}/actions/{actionId}/assignees", a.userOnly(a.retroUserOnly(a.handleRetroActionAssigneeRemove(retroSvc))))
		router.Handle("POST "+prefix+"/api/retros/{retroId}/actions/{actionId}/comments", a.userOnly(a.retroUserOnly(a.handleRetroActionCommentAdd(retroSvc))))
		router.Handle("PUT "+prefix+"/api/retros/{retroId}/actions/{actionId}/comments/{commentId}", a.userOnly(a.retroUserOnly(a.handleRetroActionCommentEdit(retroSvc))))
		router.Handle("DELETE "+prefix+"/api/retros/{retroId}/actions/{actionId}/comments/{commentId}", a.userOnly(a.retroUserOnly(a.handleRetroActionCommentDelete(retroSvc))))
		router.Handle("POST "+prefix+"/api/retros/{retroId}/actions/{actionId}/comments/{commentId}/reactions", a.userOnly(a.retroUserOnly(a.handleRetroActionCommentReactionAdd(retroSvc))))
		router.Handle("DELETE "+prefix+"/api/retros/{retroId}/actions/{actionId}/comments/{commentId}/reactions/{reactionId}", a.userOnly(a.retroUserOnly(a.handleRetroActionCommentReactionDelete(retroSvc))))

		// Retro Templates
		router.Handle("GET "+prefix+"/api/retro-templates/public", a.userOnly(a.handleGetPublicRetroTemplates()))
		// Organization templates
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/retro-templates", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationRetroTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/retro-templates", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTemplateCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/retro-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/retro-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTemplateDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateDelete())))))

		// Team templates
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/retro-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/retro-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTemplateDelete())))))

		// General template operations
		router.Handle("GET "+prefix+"/api/admin/retro-templates", a.userOnly(a.adminOnly(a.handleGetRetroTemplates())))
		router.Handle("GET "+prefix+"/api/admin/retro-templates/{templateId}", a.userOnly(a.adminOnly(a.handleGetRetroTemplateByID())))
		router.Handle("POST "+prefix+"/api/admin/retro-templates", a.userOnly(a.adminOnly(a.handleRetroTemplateCreate())))
		router.Handle("PUT "+prefix+"/api/admin/retro-templates/{templateId}", a.userOnly(a.adminOnly(a.handleRetroTemplateUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/retro-templates/{templateId}", a.userOnly(a.adminOnly(a.handleRetroTemplateDelete())))

		// Organization-specific retro settings routes
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationRetroSettings()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleCreateOrganizationRetroSettings()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroSettingsUpdate()))))

		// Department-specific retro settings routes
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.departmentUserOnly(a.handleGetDepartmentRetroSettings()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleCreateDepartmentRetroSettings()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/retro-settings", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentRetroSettingsUpdate()))))

		// Team-specific retro settings routes
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroSettings()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/retro-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleCreateTeamRetroSettings())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/retro-settings", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroSettingsUpdate())))))

		// Admin retro settings routes
		router.Handle("GET "+prefix+"/api/admin/retro-settings/{id}", a.userOnly(a.adminOnly(a.handleGetRetroSettingsByID())))
		router.Handle("DELETE "+prefix+"/api/admin/retro-settings/{id}", a.userOnly(a.adminOnly(a.handleDeleteRetroSettings())))

		// Retro Tags (preset tags for retro items)
		router.Handle("GET "+prefix+"/api/admin/retro-tags", a.userOnly(a.adminOnly(a.handleGetAdminRetroTags())))
		router.Handle("POST "+prefix+"/api/admin/retro-tags", a.userOnly(a.adminOnly(a.handleAdminRetroTagCreate())))
		router.Handle("PUT "+prefix+"/api/admin/retro-tags/{tagId}", a.userOnly(a.adminOnly(a.handleAdminRetroTagUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/retro-tags/{tagId}", a.userOnly(a.adminOnly(a.handleAdminRetroTagDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/retro-tags", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationRetroTags()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/retro-tags", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTagCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/retro-tags/{tagId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTagUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/retro-tags/{tagId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationRetroTagDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTags()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTags()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagDelete())))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamRetroTags()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/retro-tags", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/retro-tags/{tagId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRetroTagDelete())))))

		// Retro websocket
		router.Handle(prefix+"/api/retro/{retroId}", retroSvc.ServeWs())
	}
	// storyboard(s)
	if a.Config.FeatureStoryboard {
		router.Handle("POST "+prefix+"/api/users/{userId}/storyboards", a.userOnly(a.entityUserOnly(a.handleStoryboardCreate())))
		router.Handle("GET "+prefix+"/api/users/{userId}/storyboards", a.userOnly(a.entityUserOnly(a.handleGetUserStoryboards())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboards", a.userOnly(a.teamUserOnly(a.handleGetTeamStoryboards())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboards/{storyboardId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveStoryboard()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/storyboards", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleStoryboardCreate()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboards", a.userOnly(a.teamUserOnly(a.handleGetTeamStoryboards())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboards/{storyboardId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveStoryboard()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/storyboards", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleStoryboardCreate()))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboards", a.userOnly(a.teamUserOnly(a.handleGetTeamStoryboards())))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/storyboards/{storyboardId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamRemoveStoryboard()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/users/{userId}/storyboards", a.userOnly(a.teamUserOnly(a.entityUserOnly(a.handleStoryboardCreate()))))
		router.Handle("DELETE "+prefix+"/api/maintenance/clean-storyboards", a.userOnly(a.adminOnly(a.handleCleanStoryboards())))
		router.Handle("GET "+prefix+"/api/storyboards", a.userOnly(a.adminOnly(a.handleGetStoryboards())))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}", a.userOnly(a.handleStoryboardGet()))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/estimation-scales", a.userOnly(a.handleGetStoryboardEstimationScales()))

		// Storyboard color legend templates
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/color-legend-templates", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationColorLegendTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/color-legend-templates", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationColorLegendTemplateCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationColorLegendTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationColorLegendTemplateDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamColorLegendTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamColorLegendTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamColorLegendTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/color-legend-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/color-legend-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamColorLegendTemplateDelete())))))

		// Persona Templates
		router.Handle("GET "+prefix+"/api/admin/persona-templates", a.userOnly(a.adminOnly(a.handleGetAdminPersonaTemplates())))
		router.Handle("POST "+prefix+"/api/admin/persona-templates", a.userOnly(a.adminOnly(a.handleAdminPersonaTemplateCreate())))
		router.Handle("PUT "+prefix+"/api/admin/persona-templates/{templateId}", a.userOnly(a.adminOnly(a.handleAdminPersonaTemplateUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/persona-templates/{templateId}", a.userOnly(a.adminOnly(a.handleAdminPersonaTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/persona-templates", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/persona-templates", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationPersonaTemplateCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/persona-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationPersonaTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/persona-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationPersonaTemplateDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/persona-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/persona-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/persona-templates", a.userOnly(a.handleGetStoryboardPersonaTemplates()))
		router.Handle("GET "+prefix+"/api/storyboard-templates", a.userOnly(a.handleGetPublicStoryboardTemplates()))
		router.Handle("GET "+prefix+"/api/admin/storyboard-templates", a.userOnly(a.adminOnly(a.handleGetAdminStoryboardTemplates())))
		router.Handle("POST "+prefix+"/api/admin/storyboard-templates", a.userOnly(a.adminOnly(a.handleAdminStoryboardTemplateCreate())))
		router.Handle("DELETE "+prefix+"/api/admin/storyboard-templates/{templateId}", a.userOnly(a.adminOnly(a.handleAdminStoryboardTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/storyboard-templates", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationStoryboardTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/storyboard-templates", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationStoryboardTemplateCreate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/storyboard-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationStoryboardTemplateDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamStoryboardTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateCreate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/available", a.userOnly(a.teamUserOnly(a.handleGetAvailableTeamStoryboardTemplates())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamStoryboardTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateCreate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates/available", a.userOnly(a.teamUserOnly(a.handleGetAvailableTeamStoryboardTemplates())))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamStoryboardTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/storyboard-templates", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateCreate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/storyboard-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamStoryboardTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboard-templates/available", a.userOnly(a.teamUserOnly(a.handleGetAvailableTeamStoryboardTemplates())))

		// A storyboard's view only link. The shared page is read by anyone with it, the token being the secret; with the
		// setting off none can be made or read, though they can still be removed.
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/share", a.userOnly(a.handleGetStoryboardShare()))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/share", a.userOnly(a.handleStoryboardShareCreate(storyboardSvc)))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/share", a.userOnly(a.handleStoryboardShareDelete(storyboardSvc)))
		router.Handle("GET "+prefix+"/api/shared/storyboards/{token}", a.handleGetSharedStoryboard())
		// Storyboard operations
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}", a.userOnly(a.handleStoryboardDelete(storyboardSvc)))
		// Storyboard goal operations
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/goals", a.userOnly(a.storyboardUserOnly(a.handleStoryboardGoalAdd(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/goals/{goalId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardGoalUpdate(storyboardSvc))))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/goals/{goalId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardGoalDelete(storyboardSvc))))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/releases", a.userOnly(a.storyboardUserOnly(a.handleStoryboardReleaseAdd(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/releases/{releaseId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardReleaseUpdate(storyboardSvc))))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/releases/{releaseId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardReleaseDelete(storyboardSvc))))
		// Storyboard column operations
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/columns", a.userOnly(a.storyboardUserOnly(a.handleStoryboardColumnAdd(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/columns/{columnId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardColumnUpdate(storyboardSvc))))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/columns/{columnId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardColumnDelete(storyboardSvc))))
		// Storyboard story operations
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryAdd(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/name", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryNameUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/content", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryContentUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/color", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryColorUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/points", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryPointsUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/closed", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryClosedUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/status", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryStatusUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/link", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryLinkUpdate(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/move", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryMove(storyboardSvc))))
		router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/release", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryReleaseUpdate(storyboardSvc))))
		// files attached to stories stay readable and removable when the feature is turned off
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments", a.userOnly(a.storyboardUserOnly(a.handleGetStoryboardStoryAttachments())))
		if a.Config.FeatureStoryboardAttachments {
			router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryAttachmentUpload(storyboardSvc))))
		}
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId}", a.userOnly(a.storyboardUserOnly(a.handleGetStoryboardStoryAttachment())))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryAttachmentDelete(storyboardSvc))))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoryDelete(storyboardSvc))))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/history", a.userOnly(a.storyboardUserOnly(a.handleStoryboardHistory())))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/mentionable", a.userOnly(a.storyboardUserOnly(a.handleStoryboardMentionable())))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/import", a.userOnly(a.storyboardUserOnly(a.handleStoryboardImport(storyboardSvc))))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/duplicate", a.userOnly(a.storyboardUserOnly(a.handleStoryboardDuplicate())))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories/transfer", a.userOnly(a.storyboardUserOnly(a.handleStoryboardStoriesTransfer(storyboardSvc))))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/transfer-targets", a.userOnly(a.storyboardUserOnly(a.handleStoryboardTransferTargets())))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/archive", a.userOnly(a.storyboardUserOnly(a.handleStoryboardArchive())))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/snapshots", a.userOnly(a.storyboardUserOnly(a.handleStoryboardSnapshots())))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/snapshots", a.userOnly(a.storyboardUserOnly(a.handleStoryboardSnapshotCreate(storyboardSvc))))
		router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/snapshots/{snapshotId}", a.userOnly(a.storyboardUserOnly(a.handleStoryboardSnapshotDelete())))
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/snapshots/{snapshotId}/restore", a.userOnly(a.storyboardUserOnly(a.handleStoryboardSnapshotRestore(storyboardSvc))))
		if a.Config.FeaturePoker {
			router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/poker", a.userOnly(a.storyboardUserOnly(a.handleStoryboardPokerSend(pokerSvc, storyboardSvc))))
		}
		// Storyboard websocket
		router.Handle(""+prefix+"/api/storyboard/{storyboardId}", storyboardSvc.ServeWs())
	}

	// MCP for AI agents, its tools call the routes of the features that are on, as the API key's user. It needs a
	// subscription when subscriptions are on, as the other paid features do
	if a.Config.FeatureMCP && a.Config.ExternalAPIEnabled {
		mcpEndpoint := a.subscribedUserOnly(a.handleMCP(router))
		handler := a.userOnly(mcpEndpoint)
		// apps may also sign in with OAuth, for the MCP endpoint alone
		if a.mcpOAuthEnabled() {
			a.registerMCPOAuthRoutes(router, prefix)
			handler = a.mcpSignIn(handler, mcpEndpoint)
		}
		router.Handle(prefix+"/api/mcp", handler)
	}

	// the wikis of organizations, departments and teams (on each of its paths), which don't need projects
	if a.Config.FeatureWiki {
		router.Handle("GET "+prefix+"/api/link-targets", a.userOnly(a.handleGetLinkTargets()))
		router.Handle("GET "+prefix+"/api/wiki-embeds/resolve", a.userOnly(a.handleResolveWikiEmbed()))
		router.Handle("GET "+prefix+"/api/users/{userId}/wiki-search",
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleSearchUserWikiPages()))))
		// A shared page is read by anyone with its link, the token being the secret. Turning the setting off stops
		// every link.
		if a.Config.FeatureWikiPublicLinks {
			shared := prefix + "/api/shared/wiki-pages/{token}"
			router.Handle("GET "+shared, a.handleGetSharedWikiPage())
			router.Handle("GET "+shared+"/files/{fileId}", a.handleGetSharedWikiFile())
			router.Handle("GET "+shared+"/pages/{pageId}", a.handleGetSharedWikiPage())
			router.Handle("GET "+shared+"/pages/{pageId}/files/{fileId}", a.handleGetSharedWikiFile())
		}
		favorites := prefix + "/api/users/{userId}/wiki-favorites"
		router.Handle("GET "+favorites,
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetUserWikiFavorites()))))
		router.Handle("PUT "+favorites+"/{pageId}",
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiFavorite(true)))))
		router.Handle("DELETE "+favorites+"/{pageId}",
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiFavorite(false)))))
		watches := prefix + "/api/users/{userId}/wiki-watches"
		router.Handle("GET "+watches,
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetUserWikiWatches()))))
		router.Handle("PUT "+watches+"/{pageId}",
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiWatch(true)))))
		router.Handle("DELETE "+watches+"/{pageId}",
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiWatch(false)))))
		questionWatches := prefix + "/api/users/{userId}/wiki-question-watches/{questionId}"
		router.Handle("PUT "+questionWatches,
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiQuestionWatch(true)))))
		router.Handle("DELETE "+questionWatches,
			a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleUserWikiQuestionWatch(false)))))
		// outbound webhooks for the wikis, which are paid features as a project's are
		if a.Config.FeatureProjectWebhooks {
			orgAdmin := func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) }
			a.wikiWebhookRoutes(router, prefix+"/api/organizations/{orgId}/wiki", "orgId", orgAdmin)
			a.wikiWebhookRoutes(router, prefix+"/api/organizations/{orgId}/departments/{departmentId}/wiki", "departmentId",
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) })
			for _, teamPath := range []string{
				"/api/teams/{teamId}",
				"/api/organizations/{orgId}/teams/{teamId}",
				"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
			} {
				a.wikiWebhookRoutes(router, prefix+teamPath+"/wiki", "teamId",
					func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) })
			}
		}
		a.wikiRoutes(router, prefix+"/api/organizations/{orgId}/wiki", "orgId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) })
		a.wikiRoutes(router, prefix+"/api/organizations/{orgId}/departments/{departmentId}/wiki", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) })
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			a.wikiRoutes(router, prefix+teamPath+"/wiki", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(h)) },
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) })
		}
	}

	if a.Config.FeatureProject {
		// Projects
		// Organization projects
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/projects", a.userOnly(a.orgUserOnly(a.handleGetOrganizationProjects())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/projects", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectCreate())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/projects/{projectId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/projects/{projectId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/workload", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleGetOrganizationWorkload()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/holidays", a.userOnly(a.orgUserOnly(a.handleGetOrganizationHolidays())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/holidays", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationHolidayCreate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/holidays/{holidayId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationHolidayDelete())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/projects/{projectId}/archive", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectArchive())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/projects/{projectId}/archive", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectRestore())))

		// Department projects (nested under organization)
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentProjects())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectCreate())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/workload", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleGetDepartmentWorkload()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentHolidays())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentHolidayCreate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays/{holidayId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentHolidayDelete())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectArchive())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectRestore())))

		// Team projects
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			path := prefix + teamPath + "/projects"
			router.Handle("GET "+path, a.userOnly(a.teamUserOnly(a.handleGetTeamProjects())))
			router.Handle("POST "+path, a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectCreate()))))
			router.Handle("PUT "+path+"/{projectId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectUpdate()))))
			router.Handle("DELETE "+path+"/{projectId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectDelete()))))
			router.Handle("GET "+prefix+teamPath+"/workload", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleGetTeamWorkload())))))
			// Availability and time off feed the capacity of sprints. Reading stays open to the team so that what a
			// subscription made is still seen after it ends, changing is premium.
			router.Handle("GET "+prefix+teamPath+"/availability", a.userOnly(a.teamUserOnly(a.handleGetTeamAvailability())))
			router.Handle("PUT "+prefix+teamPath+"/users/{userId}/availability", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamAvailabilitySet()))))
			router.Handle("GET "+prefix+teamPath+"/time-off", a.userOnly(a.teamUserOnly(a.handleGetTeamTimeOff())))
			router.Handle("POST "+prefix+teamPath+"/users/{userId}/time-off", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleTeamTimeOffCreate()))))
			router.Handle("DELETE "+prefix+teamPath+"/time-off/{timeOffId}", a.userOnly(a.teamUserOnly(a.handleTeamTimeOffDelete())))
			router.Handle("GET "+prefix+teamPath+"/holidays", a.userOnly(a.teamUserOnly(a.handleGetTeamHolidays())))
			router.Handle("POST "+prefix+teamPath+"/holidays", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHolidayCreate())))))
			router.Handle("DELETE "+prefix+teamPath+"/holidays/{holidayId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamHolidayDelete()))))
			router.Handle("PUT "+path+"/{projectId}/archive", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectArchive()))))
			router.Handle("DELETE "+path+"/{projectId}/archive", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectRestore()))))
			router.Handle("GET "+prefix+teamPath+"/project-templates", a.userOnly(a.teamUserOnly(a.handleGetTeamProjectTemplates())))
			router.Handle("PUT "+prefix+teamPath+"/project-templates/{templateId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectTemplateUpdate())))))
			router.Handle("DELETE "+prefix+teamPath+"/project-templates/{templateId}", a.userOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamProjectTemplateDelete()))))
		}

		// Project templates are saved from a project, kept by the organization, department or team that owns it. Using
		// and removing one is not a premium feature, so that what a subscription made stays after it ends.
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/project-templates", a.userOnly(a.orgUserOnly(a.handleGetOrganizationProjectTemplates())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/project-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationProjectTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/project-templates/{templateId}", a.userOnly(a.orgAdminOnly(a.handleOrganizationProjectTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates", a.userOnly(a.departmentUserOnly(a.handleGetDepartmentProjectTemplates())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId}", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentProjectTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId}", a.userOnly(a.departmentAdminOnly(a.handleDepartmentProjectTemplateDelete())))

		// A shared roadmap is read by anyone with its link, the token being the secret
		router.Handle("GET "+prefix+"/api/shared/roadmaps/{token}", a.handleGetSharedRoadmap())

		// A project's feedback portal is used by anyone with its address, without signing in. Its limits, and the
		// project being subscribed, are checked as it is used.
		if a.Config.FeatureProjectFeedbackPortal {
			router.Handle("GET "+prefix+"/api/shared/feedback/{slug}", a.handleGetPublicFeedbackPortal())
			router.Handle("GET "+prefix+"/api/shared/feedback/{slug}/posts", a.handleGetPublicFeedbackPosts())
			router.Handle("POST "+prefix+"/api/shared/feedback/{slug}/posts", a.handlePublicFeedbackPostCreate())
			router.Handle("PUT "+prefix+"/api/shared/feedback/{slug}/posts/{postId}/vote", a.handlePublicFeedbackVote(true))
			router.Handle("DELETE "+prefix+"/api/shared/feedback/{slug}/posts/{postId}/vote", a.handlePublicFeedbackVote(false))
			router.Handle("POST "+prefix+"/api/shared/feedback-unsubscribe", a.handleFeedbackUnsubscribe())
		}

		// Roadmaps of an organization, department, team (on each of its paths) or project. Everyone who can see the
		// owner reads them, its admins change them.
		roadmapRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			write func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(a.handleGetRoadmaps(pathName)))
			router.Handle("POST "+path, write(a.handleRoadmapCreate(pathName)))
			router.Handle("GET "+path+"/{roadmapId}", read(a.handleGetRoadmap(pathName)))
			router.Handle("PUT "+path+"/{roadmapId}", write(a.announceRoadmapChange(a.handleRoadmapUpdate(pathName))))
			router.Handle("DELETE "+path+"/{roadmapId}", write(a.announceRoadmapChange(a.handleRoadmapDelete(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/items", read(a.handleGetRoadmapItems(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/items", write(a.announceRoadmapChange(a.handleRoadmapItemAdd(pathName))))
			router.Handle("PUT "+path+"/{roadmapId}/items/order", write(a.announceRoadmapChange(a.handleRoadmapItemsReorder(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/candidates", write(a.handleGetRoadmapCandidates(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/items/{roadmapItemId}", write(a.announceRoadmapChange(a.handleRoadmapItemRemove(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/watch", read(a.handleGetRoadmapWatch(pathName)))
			router.Handle("PUT "+path+"/{roadmapId}/watch", read(a.handleRoadmapWatch(pathName, true)))
			router.Handle("DELETE "+path+"/{roadmapId}/watch", read(a.handleRoadmapWatch(pathName, false)))
			router.Handle("GET "+path+"/{roadmapId}/events", read(a.handleGetRoadmapEvents(pathName)))
			router.Handle("GET "+path+"/{roadmapId}/updates", read(a.handleGetRoadmapUpdates(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/updates", write(a.announceRoadmapChange(a.handleRoadmapUpdatePost(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/share", write(a.handleGetRoadmapShare(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/share", write(a.handleRoadmapShareCreate(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/share", write(a.handleRoadmapShareDelete(pathName)))
			router.Handle("GET "+path+"/{roadmapId}/views", read(a.handleGetRoadmapViews(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/views", read(a.handleRoadmapViewCreate(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/views/{viewId}", read(a.handleRoadmapViewDelete(pathName)))
		}
		roadmapRoutes(prefix+"/api/organizations/{orgId}/roadmaps", "orgId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) })
		roadmapRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/roadmaps", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) })
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			roadmapRoutes(prefix+teamPath+"/roadmaps", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(h)) },
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) })
		}
		roadmapRoutes(prefix+"/api/projects/{projectId}/roadmaps", "projectId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.projectReaderOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.projectAdminOnly(h)) })

		// The service catalogs of an organization, department and team (on each of its paths). Everyone who can see the
		// owner reads them and its admins change them, which needs a subscription where the instance asks for one, as
		// using what a subscription made does not.
		catalogRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(a.handleGetCatalogServices(pathName)))
			router.Handle("POST "+path, paid(a.handleCatalogServiceCreate(pathName)))
			router.Handle("GET "+path+"/{serviceId}", read(a.handleGetCatalogService(pathName)))
			router.Handle("PUT "+path+"/{serviceId}", paid(a.handleCatalogServiceUpdate(pathName)))
			router.Handle("DELETE "+path+"/{serviceId}", admin(a.handleCatalogServiceDelete(pathName)))
			router.Handle("GET "+path+"/{serviceId}/candidates/{kind}", admin(a.handleGetCatalogCandidates(pathName)))
			router.Handle("POST "+path+"/{serviceId}/related/{kind}", paid(a.handleCatalogRelatedAdd(pathName)))
			router.Handle("DELETE "+path+"/{serviceId}/related/{kind}/{targetId}", admin(a.handleCatalogRelatedRemove(pathName)))
		}
		catalogRoutes(prefix+"/api/organizations/{orgId}/services", "orgId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(h))) })
		catalogRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/services", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(h)))
			})
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			catalogRoutes(prefix+teamPath+"/services", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(h)) },
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) },
				func(h http.HandlerFunc) http.HandlerFunc {
					return a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(h))))
				})
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/services",
			a.userOnly(a.projectReaderOnly(a.handleGetProjectCatalogServices())))

		// The objectives of an organization, department and team (on each of its paths). Everyone who can see the owner
		// reads them, its admins change them and the objective's owner or those admins check in, which needs a
		// subscription where the instance asks for one, as reading what a subscription made does not.
		objectiveRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
			paidMember func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(a.handleGetObjectives(pathName)))
			router.Handle("POST "+path, paid(a.handleObjectiveCreate(pathName)))
			router.Handle("GET "+path+"/{objectiveId}", read(a.handleGetObjective(pathName)))
			router.Handle("PUT "+path+"/{objectiveId}", paid(a.handleObjectiveUpdate(pathName)))
			router.Handle("DELETE "+path+"/{objectiveId}", admin(a.handleObjectiveDelete(pathName)))
			router.Handle("POST "+path+"/{objectiveId}/updates", paidMember(a.handleObjectiveCheckIn(pathName)))
			router.Handle("POST "+path+"/{objectiveId}/key-results", paid(a.handleKeyResultCreate(pathName)))
			router.Handle("PUT "+path+"/{objectiveId}/key-results/{keyResultId}", paid(a.handleKeyResultUpdate(pathName)))
			router.Handle("DELETE "+path+"/{objectiveId}/key-results/{keyResultId}", admin(a.handleKeyResultDelete(pathName)))
			router.Handle("GET "+path+"/{objectiveId}/key-results/{keyResultId}/candidates", admin(a.handleGetKeyResultCandidates(pathName)))
			router.Handle("POST "+path+"/{objectiveId}/key-results/{keyResultId}/related", paid(a.handleKeyResultRelatedAdd(pathName)))
			router.Handle("DELETE "+path+"/{objectiveId}/key-results/{keyResultId}/related/{targetId}", admin(a.handleKeyResultRelatedRemove(pathName)))
		}
		objectiveParentRoute := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc) {
			router.Handle("GET "+path, read(a.handleGetObjectiveParents(pathName)))
		}
		orgObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgUserOnly(h)) }
		objectiveRoutes(prefix+"/api/organizations/{orgId}/objectives", "orgId", orgObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(h))) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(h))) })
		objectiveParentRoute(prefix+"/api/organizations/{orgId}/objective-parents", "orgId", orgObjectiveRead)
		departmentObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentUserOnly(h)) }
		objectiveRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/objectives", "departmentId",
			departmentObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(h)))
			},
			func(h http.HandlerFunc) http.HandlerFunc {
				return a.userOnly(a.subscribedOrgOnly(a.departmentUserOnly(h)))
			})
		objectiveParentRoute(prefix+"/api/organizations/{orgId}/departments/{departmentId}/objective-parents",
			"departmentId", departmentObjectiveRead)
		teamObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(h)) }
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			objectiveRoutes(prefix+teamPath+"/objectives", "teamId", teamObjectiveRead,
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) },
				func(h http.HandlerFunc) http.HandlerFunc {
					return a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(h))))
				},
				func(h http.HandlerFunc) http.HandlerFunc {
					return a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(h)))
				})
			objectiveParentRoute(prefix+teamPath+"/objective-parents", "teamId", teamObjectiveRead)
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/objectives",
			a.userOnly(a.projectReaderOnly(a.handleGetProjectItemObjectives())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/initiatives",
			a.userOnly(a.projectReaderOnly(a.handleGetProjectItemInitiatives())))

		// The initiatives and planning board of an organization, department and team (on each of its paths). Everyone who
		// can see the owner reads them and its admins change them, which needs a subscription where the instance asks for
		// one, as reading what a subscription made does not.
		initiativeRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(a.handleGetInitiatives(pathName)))
			router.Handle("POST "+path, paid(a.handleInitiativeCreate(pathName)))
			router.Handle("GET "+path+"/{initiativeId}", read(a.handleGetInitiative(pathName)))
			router.Handle("PUT "+path+"/{initiativeId}", paid(a.handleInitiativeUpdate(pathName)))
			router.Handle("DELETE "+path+"/{initiativeId}", admin(a.handleInitiativeDelete(pathName)))
			router.Handle("GET "+path+"/{initiativeId}/candidates", admin(a.handleGetInitiativeCandidates(pathName)))
			router.Handle("POST "+path+"/{initiativeId}/items", paid(a.handleInitiativeItemAdd(pathName)))
			router.Handle("PUT "+path+"/{initiativeId}/items/{itemId}", paid(a.handleInitiativeItemPlace(pathName)))
			router.Handle("DELETE "+path+"/{initiativeId}/items/{itemId}", admin(a.handleInitiativeItemRemove(pathName)))
			router.Handle("PUT "+path+"/{initiativeId}/teams/{planTeamId}", paid(a.handleInitiativeTeamPlace(pathName)))
			router.Handle("DELETE "+path+"/{initiativeId}/teams/{planTeamId}", admin(a.handleInitiativeTeamRemove(pathName)))
		}
		initiativePlanRoute := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc) {
			router.Handle("GET "+path, read(a.handleGetInitiativePlan(pathName)))
		}
		initiativeRoutes(prefix+"/api/organizations/{orgId}/initiatives", "orgId", orgObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.orgAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(h))) })
		initiativePlanRoute(prefix+"/api/organizations/{orgId}/initiative-plan", "orgId", orgObjectiveRead)
		initiativeRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/initiatives", "departmentId",
			departmentObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.departmentAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(h)))
			})
		initiativePlanRoute(prefix+"/api/organizations/{orgId}/departments/{departmentId}/initiative-plan",
			"departmentId", departmentObjectiveRead)
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			initiativeRoutes(prefix+teamPath+"/initiatives", "teamId", teamObjectiveRead,
				func(h http.HandlerFunc) http.HandlerFunc { return a.userOnly(a.teamUserOnly(a.teamAdminOnly(h))) },
				func(h http.HandlerFunc) http.HandlerFunc {
					return a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(h))))
				})
			initiativePlanRoute(prefix+teamPath+"/initiative-plan", "teamId", teamObjectiveRead)
		}

		// Work item types, statuses and priorities
		orgPath := prefix + "/api/organizations/{orgId}"
		deptPath := orgPath + "/departments/{departmentId}"
		router.Handle("GET "+orgPath+"/item-lookups", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationItemLookups()))))
		router.Handle("GET "+orgPath+"/custom-fields", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationCustomFields()))))
		router.Handle("POST "+orgPath+"/custom-fields", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationCustomFieldCreate()))))
		router.Handle("PUT "+orgPath+"/custom-fields/{fieldId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationCustomFieldUpdate()))))
		router.Handle("DELETE "+orgPath+"/custom-fields/{fieldId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationCustomFieldDelete()))))
		router.Handle("POST "+orgPath+"/item-lookups/{kind}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationItemLookupCreate()))))
		router.Handle("PUT "+orgPath+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationItemLookupUpdate()))))
		router.Handle("DELETE "+orgPath+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationItemLookupDelete()))))
		router.Handle("PUT "+orgPath+"/item-lookups/{kind}/{lookupId}/hidden", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationItemLookupHidden()))))
		router.Handle("GET "+deptPath+"/item-lookups", a.userOnly(a.subscribedOrgOnly(a.departmentUserOnly(a.handleGetDepartmentItemLookups()))))
		router.Handle("POST "+deptPath+"/item-lookups/{kind}", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentItemLookupCreate()))))
		router.Handle("PUT "+deptPath+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentItemLookupUpdate()))))
		router.Handle("DELETE "+deptPath+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentItemLookupDelete()))))
		router.Handle("PUT "+deptPath+"/item-lookups/{kind}/{lookupId}/hidden", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentItemLookupHidden()))))
		// Work item workflow rules, which are a premium feature like custom lookups
		router.Handle("GET "+orgPath+"/item-workflow", a.userOnly(a.subscribedOrgOnly(a.orgUserOnly(a.handleGetOrganizationItemWorkflows()))))
		router.Handle("PUT "+orgPath+"/item-workflow/{typeId}", a.userOnly(a.subscribedOrgOnly(a.orgAdminOnly(a.handleOrganizationItemWorkflowSave()))))
		router.Handle("GET "+deptPath+"/item-workflow", a.userOnly(a.subscribedOrgOnly(a.departmentUserOnly(a.handleGetDepartmentItemWorkflows()))))
		router.Handle("PUT "+deptPath+"/item-workflow/{typeId}", a.userOnly(a.subscribedOrgOnly(a.departmentAdminOnly(a.handleDepartmentItemWorkflowSave()))))
		// a team's own subscription counts as well as its organization's, as it does for the team's projects
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			path := prefix + teamPath
			router.Handle("GET "+path+"/item-workflow", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamItemWorkflows()))))
			router.Handle("PUT "+path+"/item-workflow/{typeId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamItemWorkflowSave())))))
			router.Handle("GET "+path+"/custom-fields", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamCustomFields()))))
			router.Handle("POST "+path+"/custom-fields", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCustomFieldCreate())))))
			router.Handle("PUT "+path+"/custom-fields/{fieldId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCustomFieldUpdate())))))
			router.Handle("DELETE "+path+"/custom-fields/{fieldId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamCustomFieldDelete())))))
			router.Handle("GET "+path+"/item-lookups", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.handleGetTeamItemLookups()))))
			router.Handle("POST "+path+"/item-lookups/{kind}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamItemLookupCreate())))))
			router.Handle("PUT "+path+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamItemLookupUpdate())))))
			router.Handle("DELETE "+path+"/item-lookups/{kind}/{lookupId}", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamItemLookupDelete())))))
			router.Handle("PUT "+path+"/item-lookups/{kind}/{lookupId}/hidden", a.userOnly(a.subscribedTeamOnly(a.teamUserOnly(a.teamAdminOnly(a.handleTeamItemLookupHidden())))))
		}

		// Project operations
		projectUser := func(h http.HandlerFunc) http.HandlerFunc {
			return a.userOnly(a.projectUserOnly(a.definitionOverride(a.announceChange(h))))
		}
		projectAdmin := func(h http.HandlerFunc) http.HandlerFunc {
			return a.userOnly(a.projectAdminOnly(a.announceChange(h)))
		}
		// archiving and restoring work on a project in either state
		projectAdminAnyState := func(h http.HandlerFunc) http.HandlerFunc {
			return a.userOnly(a.projectAdminOnlyAnyState(a.announceChange(h)))
		}
		// reading everything a project holds works in either state, and tells nobody who looks at the project
		router.Handle("GET "+prefix+"/api/projects/{projectId}/export", a.userOnly(a.projectAdminOnlyAnyState(a.handleProjectExport())))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/archive", projectAdminAnyState(a.handleProjectArchive()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/archive", projectAdminAnyState(a.handleProjectRestore()))
		// those looking at a project are told when its work items change, who may look is checked as they connect
		router.Handle(prefix+"/api/projects/{projectId}/live", projectLiveSvc.ServeWs())
		router.Handle("GET "+prefix+"/api/projects/{projectId}", projectUser(a.handleGetProjectByID()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/updates", projectUser(a.handleGetProjectUpdates()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/updates", projectAdmin(a.handleProjectUpdatePost()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/updates/{updateId}", projectAdmin(a.handleProjectUpdateDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/watch", projectUser(a.handleGetProjectWatch()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/watch", a.userOnly(a.projectReaderOnly(a.handleProjectWatch(true))))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/watch", a.userOnly(a.projectReaderOnly(a.handleProjectWatch(false))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/favorite", projectUser(a.handleGetProjectFavorite()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/favorite", a.userOnly(a.projectReaderOnly(a.handleProjectFavorite(true))))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/favorite", a.userOnly(a.projectReaderOnly(a.handleProjectFavorite(false))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/estimation-scales", projectUser(a.handleGetProjectEstimationScales()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/retro-templates", projectUser(a.handleGetProjectRetroTemplates()))

		// Project teams
		router.Handle("GET "+prefix+"/api/projects/{projectId}/teams", projectUser(a.handleGetProjectTeams()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/available-teams", projectAdmin(a.handleGetAvailableProjectTeams()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/teams/{teamId}", projectAdmin(a.handleProjectAddTeam()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/teams/{teamId}", projectAdmin(a.handleProjectRemoveTeam()))

		// Project work items
		router.Handle("GET "+prefix+"/api/projects/{projectId}/work-summary", projectUser(a.handleGetProjectWorkSummary()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/epic-timeline", projectUser(a.handleGetProjectEpicTimeline()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-options", projectUser(a.handleGetProjectItemOptions()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-workflow", projectUser(a.handleGetProjectItemWorkflows()))
		// the lookups and workflow rules a project sets for itself, below those of its owner
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-workflow/{typeId}", projectAdmin(a.handleProjectItemWorkflowSave()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/project-templates", projectAdmin(a.handleProjectTemplateCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/project-templates/{templateId}", projectAdmin(a.handleProjectTemplateReplace()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-lookups", projectAdmin(a.handleGetProjectItemLookups()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/item-lookups/{kind}", projectAdmin(a.handleProjectItemLookupCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}", projectAdmin(a.handleProjectItemLookupUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}", projectAdmin(a.handleProjectItemLookupDelete()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}/hidden", projectAdmin(a.handleProjectItemLookupHidden()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/assignable-users", projectUser(a.handleGetProjectAssignableUsers()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-labels", projectUser(a.handleGetProjectItemLabels()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-skills", projectUser(a.handleGetProjectItemSkills()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/labels", projectUser(a.handleGetProjectLabels()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/labels", projectAdmin(a.handleProjectLabelCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/labels/{labelId}", projectAdmin(a.handleProjectLabelUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/labels/{labelId}", projectAdmin(a.handleProjectLabelDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/labels/{labelId}/merge", projectAdmin(a.handleProjectLabelMerge()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/board-limits", projectUser(a.handleGetBoardLimits()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/board-limits", projectAdmin(a.handleSetBoardLimits()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/board-settings", projectUser(a.handleGetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/board-settings", projectAdmin(a.handleSetBoardSettings()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards", projectUser(a.handleGetProjectBoards()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/boards", projectAdmin(a.handleProjectBoardCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}", projectUser(a.handleGetProjectBoard()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}", projectAdmin(a.handleProjectBoardUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/boards/{boardId}", projectAdmin(a.handleProjectBoardDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/boards/{boardId}/default", projectAdmin(a.handleProjectBoardDefault()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}/limits", projectUser(a.handleGetBoardLimits()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}/limits", projectAdmin(a.handleSetBoardLimits()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}/settings", projectUser(a.handleGetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}/settings", projectAdmin(a.handleSetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/features", projectAdmin(a.handleSetProjectFeatures()))
		if a.Config.FeatureWiki {
			// viewers read, and an archived project's pages can't be changed
			a.wikiRoutes(router, prefix+"/api/projects/{projectId}/wiki", "projectId", projectUser, projectAdmin)
			router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/wiki-pages", projectUser(a.handleGetItemWikiPages()))
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/automation", projectUser(a.handleGetProjectAutomation()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/automation", projectAdmin(a.handleSetProjectAutomation()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/requirement-approval", projectAdmin(a.handleSetRequirementApproval()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/approval", projectUser(a.handleGetItemApproval()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/approval", projectUser(a.handleItemApprovalSet()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/approval/request", projectUser(a.handleItemApprovalRequest()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/approval/decision", projectUser(a.handleItemApprovalDecide()))
		// saved views are the person's own, so viewers keep theirs as they follow items
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-views", a.userOnly(a.projectReaderOnly(a.handleGetItemViews())))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/item-views", a.userOnly(a.projectReaderOnly(a.handleItemViewCreate())))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-views/{viewId}", a.userOnly(a.projectReaderOnly(a.handleItemViewUpdate())))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-views/{viewId}", a.userOnly(a.projectReaderOnly(a.handleItemViewDelete())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-templates", projectUser(a.handleGetItemTemplates()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/item-templates", projectAdmin(a.handleItemTemplateCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-templates/{templateId}", projectAdmin(a.handleItemTemplateUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-templates/{templateId}", projectAdmin(a.handleItemTemplateDelete()))
		// viewers and members of participating teams may send a form too, which only makes the work item it describes
		router.Handle("POST "+prefix+"/api/projects/{projectId}/item-forms/{templateId}", a.userOnly(a.projectReaderOnly(a.announceChange(a.handleItemFormSubmit()))))
		if a.Config.FeatureProjectFeedbackPortal {
			// the admins of a project set up and moderate its feedback portal, those who read the project see how much a
			// work item was asked for
			router.Handle("GET "+prefix+"/api/projects/{projectId}/feedback/portal", a.userOnly(a.projectAdminOnly(a.handleGetFeedbackPortalSettings())))
			router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/portal", projectAdmin(a.handleSaveFeedbackPortal()))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/categories", projectAdmin(a.handleFeedbackCategoryCreate()))
			router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/categories/{categoryId}", projectAdmin(a.handleFeedbackCategoryUpdate()))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/feedback/categories/{categoryId}", projectAdmin(a.handleFeedbackCategoryDelete()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/feedback/posts", a.userOnly(a.projectAdminOnly(a.handleGetFeedbackPosts())))
			router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}", projectAdmin(a.handleFeedbackPostUpdate()))
			router.Handle("PUT "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/link", projectAdmin(a.handleFeedbackPostLink()))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/work-item", projectAdmin(a.handleFeedbackPostWorkItem()))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}/merge", projectAdmin(a.handleFeedbackPostMerge()))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/feedback/posts/{postId}", projectAdmin(a.handleFeedbackPostDelete()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/feedback", a.userOnly(a.projectReaderOnly(a.handleGetItemFeedback())))
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/reporter-candidates", projectUser(a.handleGetProjectReporterCandidates()))
		// importing holds the person's token for a while, so API keys can't start one
		projectImport := func(h http.HandlerFunc) http.HandlerFunc {
			return a.userOnly(a.signedInOnly(a.registeredUserOnly(a.projectAdminOnly(h))))
		}
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports", projectImport(a.handleProjectImportStart()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports/file", projectImport(a.handleProjectImportFileStart()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/current", projectImport(a.handleProjectImportCurrent()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/{importId}", projectImport(a.handleProjectImportGet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/imports/{importId}", projectImport(a.handleProjectImportCancel()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/{importId}/mapping", projectImport(a.handleProjectImportMappingGet()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/imports/{importId}/mapping", projectImport(a.handleProjectImportMappingSave()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports/{importId}/run", projectImport(a.handleProjectImportRun()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items", projectUser(a.handleGetProjectItems()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items", projectUser(a.handleProjectItemCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-bulk", projectUser(a.handleProjectItemBulk()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/item-export", a.userOnly(a.projectReaderOnly(a.handleProjectItemExport())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}", projectUser(a.handleGetProjectItem()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/skill-holders", projectUser(a.handleGetItemSkillHolders()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}", projectUser(a.handleProjectItemUpdate()))
		router.Handle("PATCH "+prefix+"/api/projects/{projectId}/items/{itemId}", projectUser(a.handleProjectItemPatch()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}", projectUser(a.handleProjectItemDelete()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/rank", projectUser(a.guardDrag(a.handleProjectItemRank())))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/move", projectUser(a.guardDrag(a.handleProjectItemMove())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/history", projectUser(a.handleGetProjectItemHistory()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/archive", projectUser(a.handleProjectItemArchive()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/restore", projectUser(a.handleProjectItemRestore()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/links", projectUser(a.handleGetProjectItemLinks()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/links", projectUser(a.handleProjectItemLinkCreate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/links/{linkId}", projectUser(a.handleProjectItemLinkDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/link-candidates", projectUser(a.handleGetProjectItemLinkCandidates()))
		router.Handle("GET "+prefix+"/api/users/{userId}/work-items", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetUserWorkItems()))))
		router.Handle("GET "+prefix+"/api/users/{userId}/item-search", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleSearchUserWorkItems()))))
		router.Handle("GET "+prefix+"/api/users/{userId}/item-query", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleQueryUserItems()))))
		router.Handle("GET "+prefix+"/api/users/{userId}/item-query-views", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleGetQueryViews()))))
		router.Handle("POST "+prefix+"/api/users/{userId}/item-query-views", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleQueryViewCreate()))))
		router.Handle("PUT "+prefix+"/api/users/{userId}/item-query-views/{viewId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleQueryViewUpdate()))))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/item-query-views/{viewId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.handleQueryViewDelete()))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases", projectUser(a.handleGetProjectReleases()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases", projectAdmin(a.handleProjectReleaseCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}", projectUser(a.handleGetProjectRelease()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/skill-gaps", projectUser(a.handleGetProjectReleaseSkillGaps()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/releases/{releaseId}", projectAdmin(a.handleProjectReleaseUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/releases/{releaseId}", projectAdmin(a.handleProjectReleaseDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases/{releaseId}/release", projectAdmin(a.handleProjectReleaseShip()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases/{releaseId}/reopen", projectAdmin(a.handleProjectReleaseReopen()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-release", projectUser(a.handleProjectItemRelease()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints", projectUser(a.handleGetProjectSprints()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints", projectUser(a.handleProjectSprintCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", projectUser(a.handleGetProjectSprint()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/skill-gaps", projectUser(a.handleGetProjectSprintSkillGaps()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", projectUser(a.handleProjectSprintUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", projectAdmin(a.handleProjectSprintDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/start", projectUser(a.handleProjectSprintStart()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/complete", projectUser(a.handleProjectSprintComplete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/reopen", projectUser(a.handleProjectSprintReopen()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/drop-preview", projectUser(a.handleGetProjectSprintDropPreview()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/report", projectUser(a.handleGetProjectSprintReport()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/burndown", projectUser(a.handleGetProjectSprintBurndown()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity", projectUser(a.handleGetProjectSprintCapacity()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity/{userId}", projectUser(a.handleProjectSprintCapacitySet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity/{userId}", projectUser(a.handleProjectSprintCapacityClear()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/velocity", projectUser(a.handleGetProjectVelocity()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/cycle-time", projectUser(a.handleGetProjectCycleTime()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/card-ages", projectUser(a.handleGetProjectCardAges()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/cumulative-flow", projectUser(a.handleGetProjectCumulativeFlow()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/created-resolved", projectUser(a.handleGetProjectCreatedResolved()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/tech-debt", projectUser(a.handleGetProjectTechDebt()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/forecast", projectUser(a.handleGetProjectForecast()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/burnup", projectUser(a.handleGetProjectReleaseBurnup()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/timesheet", projectUser(a.handleGetProjectTimesheet()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-sprint", projectUser(a.guardDrag(a.handleProjectItemSprint())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/blocked-items", projectUser(a.handleGetProjectBlockedItems()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/traceability", projectUser(a.handleGetProjectTraceability()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/incident-services", projectUser(a.handleGetIncidentServices()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/runbooks", projectUser(a.handleGetIncidentRunbooks()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/incidents/report", projectUser(a.handleGetProjectIncidentReport()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident", projectUser(a.handleGetItemIncident()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/incident", projectUser(a.handleItemIncidentUpdate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events", projectUser(a.handleGetIncidentEvents()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events", projectUser(a.handleIncidentEventAdd()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events/{eventId}", projectUser(a.handleIncidentEventUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events/{eventId}", projectUser(a.handleIncidentEventDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/actions", projectUser(a.handleGetIncidentActions()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/actions", projectUser(a.handleIncidentActionAdd()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/traceability/export", projectUser(a.handleProjectTraceabilityExport()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-blockers", projectUser(a.handleGetProjectItemBlockers()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/dependency-graph", projectUser(a.handleGetProjectDependencyGraph()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", projectUser(a.handleGetProjectItemWatch()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", a.userOnly(a.projectReaderOnly(a.handleProjectItemWatch(true))))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", a.userOnly(a.projectReaderOnly(a.handleProjectItemWatch(false))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/comments", projectUser(a.handleGetItemComments()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/comments", projectUser(a.handleItemCommentCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}", projectUser(a.handleItemCommentUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}", projectUser(a.handleItemCommentDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions", projectUser(a.handleItemCommentReactionAdd()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions/{reactionId}", projectUser(a.handleItemCommentReactionDelete()))
		// images already uploaded stay readable when uploads are turned off
		if a.Config.FeatureProjectImageUploads {
			router.Handle("POST "+prefix+"/api/projects/{projectId}/images", projectUser(a.handleProjectImageUpload()))
		}
		// a logo already uploaded stays readable and removable when uploads are turned off or the subscription ends
		router.Handle("GET "+prefix+"/api/projects/{projectId}/logo", projectUser(a.handleGetEntityLogoImage(thunderdome.EntityLogoProject)))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/logo", projectAdmin(a.handleEntityLogoDelete(thunderdome.EntityLogoProject)))
		if a.Config.FeatureLogoUploads {
			router.Handle("POST "+prefix+"/api/projects/{projectId}/logo", projectAdmin(a.handleEntityLogoUpload(thunderdome.EntityLogoProject)))
		}
		// attachments already uploaded stay readable and removable when files go back into the database
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments", projectUser(a.handleGetItemAttachments()))
		if a.Config.FeatureProjectAttachments {
			router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments", projectUser(a.handleItemAttachmentUpload()))
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments/{attachmentId}", projectUser(a.handleGetItemAttachment()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments/{attachmentId}", projectUser(a.handleItemAttachmentDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/clone", projectUser(a.handleProjectItemClone()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/move-preview", projectUser(a.handleGetProjectItemMovePreview()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/project", projectAdmin(a.handleProjectItemMoveToProject()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/item-keys/{itemKey}", a.userOnly(a.handleGetProjectItemByKey()))
		router.Handle("GET "+prefix+"/api/work-items/{itemId}/location", a.userOnly(a.handleGetItemLocation()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/flag", projectUser(a.handleItemFlagSet()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/custom-fields", projectUser(a.handleGetProjectCustomFields()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/custom-fields", projectAdmin(a.handleProjectCustomFieldCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/custom-fields/{fieldId}", projectAdmin(a.handleProjectCustomFieldUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/custom-fields/{fieldId}", projectAdmin(a.handleProjectCustomFieldDelete()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/custom-fields", projectUser(a.handleItemCustomFieldsSet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/flag", projectUser(a.handleItemFlagClear()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links", projectUser(a.handleGetItemWebLinks()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links", projectUser(a.handleItemWebLinkCreate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links/{webLinkId}", projectUser(a.handleItemWebLinkDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/definition", projectUser(a.handleGetProjectDefinition()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/definition/criteria", projectAdmin(a.handleDefinitionCriterionCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/definition/criteria/{criterionId}", projectAdmin(a.handleDefinitionCriterionUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/definition/criteria/{criterionId}", projectAdmin(a.handleDefinitionCriterionDelete()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/definition/rules", projectAdmin(a.handleDefinitionRulesSave()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/scoring", projectUser(a.handleGetProjectScoring()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/scoring", projectAdmin(a.handleProjectScoringSet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/scoring", projectAdmin(a.handleProjectScoringDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/scoring/rank", projectAdmin(a.handleProjectScoringRank()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist", projectUser(a.handleGetItemChecklist()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist", projectUser(a.handleItemChecklistAdd()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}", projectUser(a.handleItemChecklistUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}", projectUser(a.handleItemChecklistDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}/convert", projectUser(a.handleItemChecklistConvert()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria", projectUser(a.handleGetItemAcceptanceCriteria()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria", projectUser(a.handleItemAcceptanceAdd()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId}", projectUser(a.handleItemAcceptanceUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId}", projectUser(a.handleItemAcceptanceDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/code-links", projectUser(a.handleGetItemCodeLinks()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/code-webhook", projectAdmin(a.handleGetCodeWebhook()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/code-webhook", projectAdmin(a.handleCodeWebhookRotate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/code-webhook", projectAdmin(a.handleCodeWebhookDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/code-webhook/status-rules", projectAdmin(a.handleGetCodeStatusRules()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/code-webhook/status-rules", projectAdmin(a.handleSetCodeStatusRules()))
		if a.Config.FeatureProjectWebhooks {
			webhooks := prefix + "/api/projects/{projectId}/outbound-webhooks"
			router.Handle("GET "+webhooks, projectAdmin(a.handleGetProjectWebhooks()))
			router.Handle("POST "+webhooks, projectAdmin(a.handleProjectWebhookCreate()))
			router.Handle("PUT "+webhooks+"/{webhookId}", projectAdmin(a.handleProjectWebhookUpdate()))
			router.Handle("DELETE "+webhooks+"/{webhookId}", projectAdmin(a.handleProjectWebhookDelete()))
			router.Handle("POST "+webhooks+"/{webhookId}/secret", projectAdmin(a.handleProjectWebhookRotate()))
			router.Handle("POST "+webhooks+"/{webhookId}/ping", projectAdmin(a.handleProjectWebhookPing()))
			router.Handle("GET "+webhooks+"/{webhookId}/deliveries", projectAdmin(a.handleGetProjectWebhookDeliveries()))
			router.Handle("POST "+webhooks+"/{webhookId}/deliveries/{deliveryId}/redeliver", projectAdmin(a.handleProjectWebhookRedeliver()))
		}
		// code hosts prove they know the project's secret instead of signing in
		router.Handle("POST "+prefix+"/api/projects/{projectId}/webhooks/code", a.handleCodeWebhook())
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog", projectUser(a.handleGetItemWorklog()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog", projectUser(a.handleItemWorklogCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog/{worklogId}", projectUser(a.handleItemWorklogUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog/{worklogId}", projectUser(a.handleItemWorklogDelete()))
		// stories made from work items show these to whoever joins the game, those without access are told so
		router.Handle("GET "+prefix+"/api/projects/{projectId}/images/{imageId}",
			a.userOnly(withImageNotice(a.projectUserOnly(a.handleGetProjectImage()))))

		// Project members and invites
		router.Handle("GET "+prefix+"/api/projects/{projectId}/available-users", projectAdmin(a.handleGetProjectAvailableUsers()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/users", projectUser(a.handleGetProjectUsers()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/users", projectAdmin(a.handleProjectAddUser()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/users/{userId}", projectAdmin(a.handleProjectUpdateUser()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/users/{userId}", projectAdmin(a.handleProjectRemoveUser()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/invites", projectAdmin(a.handleGetProjectUserInvites()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/invites", projectAdmin(a.handleProjectInviteUser()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/invites/{inviteId}", projectAdmin(a.handleDeleteProjectUserInvite()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/invites/{inviteId}/resend", projectAdmin(a.handleResendProjectUserInvite()))
		router.Handle("GET "+prefix+"/api/auth/invite/project/{inviteId}", a.inviteByCode(thunderdome.InviteKindProject, true, a.handleGetProjectInviteByID()))
		router.Handle("GET "+prefix+"/api/users/{userId}/projects", a.userOnly(a.entityUserOnly(a.handleGetUserProjects())))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/projects/{projectId}", a.userOnly(a.entityUserOnly(a.handleLeaveProject())))
		router.Handle("POST "+prefix+"/api/users/{userId}/invite/project/{inviteId}", a.userOnly(a.entityUserOnly(a.registeredUserOnly(a.inviteByCode(thunderdome.InviteKindProject, false, a.handleUserProjectInvite())))))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/project/{inviteId}", a.userOnly(a.registeredUserOnly(ownInvites(a.inviteByCode(thunderdome.InviteKindProject, false, a.handleRejectUserProjectInvite())))))

		// Project storyboards
		if a.Config.FeatureStoryboard {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/storyboards", a.userOnly(a.projectUserOnly(a.handleGetProjectStoryboards())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/storyboards", a.userOnly(a.projectUserOnly(a.handleCreateProjectStoryboard())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/storyboards/{storyboardId}", a.userOnly(a.projectAdminOnly(a.handleProjectStoryboardRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/storyboards/{storyboardId}", projectUser(a.handleLinkProjectStoryboard()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-storyboards", projectUser(a.handleGetLinkableProjectStoryboards()))
		}

		// Project retros
		if a.Config.FeatureRetro {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/retros", a.userOnly(a.projectUserOnly(a.handleGetProjectRetros())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/retros", a.userOnly(a.projectUserOnly(a.handleCreateProjectRetro())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/retros/{retroId}", a.userOnly(a.projectAdminOnly(a.handleProjectRetroRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/retros/{retroId}", projectUser(a.handleLinkProjectRetro()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-retros", projectUser(a.handleGetLinkableProjectRetros()))
		}

		// Project poker games
		if a.Config.FeaturePoker {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/poker", a.userOnly(a.projectUserOnly(a.handleGetProjectPokerGames())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/poker", a.userOnly(a.projectUserOnly(a.handleCreateProjectPokerGame())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/poker/{gameId}", a.userOnly(a.projectAdminOnly(a.handleProjectPokerGameRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/poker/{gameId}", projectUser(a.handleLinkProjectPokerGame()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-poker", projectUser(a.handleGetLinkableProjectPoker()))
		}

		// General project operations (admin)
		router.Handle("GET "+prefix+"/api/admin/projects", a.userOnly(a.adminOnly(a.handleAdminGetProjects())))
		router.Handle("GET "+prefix+"/api/admin/projects/{projectId}", a.userOnly(a.adminOnly(a.handleAdminGetProjectByID())))
		router.Handle("POST "+prefix+"/api/admin/projects", a.userOnly(a.adminOnly(a.handleAdminProjectCreate())))
		router.Handle("PUT "+prefix+"/api/admin/projects/{projectId}", a.userOnly(a.adminOnly(a.handleAdminProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/projects/{projectId}", a.userOnly(a.adminOnly(a.handleAdminProjectDelete())))
	}

	// user avatar generation
	if a.Config.AvatarService == "goadorable" || a.Config.AvatarService == "govatar" {
		router.Handle("GET "+prefix+"/avatar/{width}/{id}/{avatar}", a.handleUserAvatar())
		router.Handle("GET "+prefix+"/avatar/{width}/{id}", a.handleUserAvatar())
	}

	if a.Config.SubscriptionsEnabled {
		router.Handle("GET "+prefix+"/api/subscriptions/{subscriptionId}", a.userOnly(a.adminOnly(a.handleSubscriptionGetByID())))
		router.Handle("PUT "+prefix+"/api/subscriptions/{subscriptionId}", a.userOnly(a.adminOnly(a.handleSubscriptionUpdate())))
		router.Handle("DELETE "+prefix+"/api/subscriptions/{subscriptionId}", a.userOnly(a.adminOnly(a.handleSubscriptionDelete())))
		router.Handle("GET "+prefix+"/api/subscriptions", a.userOnly(a.adminOnly(a.handleGetSubscriptions())))
		router.Handle("POST "+prefix+"/api/subscriptions", a.userOnly(a.adminOnly(a.handleSubscriptionCreate())))
		router.Handle("POST "+prefix+"/webhooks/subscriptions", a.SubscriptionSvc.HandleWebhook())
	}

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
	handler = redactShareTokens(handler, prefix)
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

// registerOrgSSORoutes serves organizations' single sign-on. Its admin routes need an organization admin's signed in
// session, as they change how the organization's members sign in.
func (s *Service) registerOrgSSORoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/auth/sso/discover", s.handleOrgSSODiscover())
	router.Handle("POST "+prefix+"/api/auth/sso/confirm", s.handleOrgSSOConfirm())
	router.Handle("POST "+prefix+"/api/auth/sso/link-pass/mfa", s.handleOrgSSOLinkPassMFA())
	router.Handle("POST "+prefix+"/api/auth/sso/link-pass/start", s.handleOrgSSOLinkPassStart())
	router.Handle("GET "+prefix+"/oauth/org/{orgId}/login", s.handleOrgSSOLogin())
	router.Handle("GET "+prefix+"/oauth/org/{orgId}/callback", s.handleOrgSSOCallback())

	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return s.userOnly(s.signedInOnly(s.orgAdminOnly(s.subscribedOrgOnly(h))))
	}
	sso := prefix + "/api/organizations/{orgId}/sso"
	router.Handle("GET "+sso, admin(s.handleGetOrgSSO()))
	router.Handle("PUT "+sso, admin(s.handleSaveOrgSSO()))
	router.Handle("DELETE "+sso, admin(s.handleDeleteOrgSSO()))
	router.Handle("PATCH "+sso+"/status", admin(s.handleOrgSSOStatus()))
	router.Handle("POST "+sso+"/test", admin(s.handleOrgSSOTest()))
	router.Handle("GET "+sso+"/audit", admin(s.handleGetOrgSSOAudit()))
	router.Handle("POST "+sso+"/domains", admin(s.handleOrgSSODomainAdd()))
	router.Handle("POST "+sso+"/domains/{domainId}/verify", admin(s.handleOrgSSODomainVerify()))
	router.Handle("DELETE "+sso+"/domains/{domainId}", admin(s.handleOrgSSODomainDelete()))

	router.Handle("GET "+prefix+"/api/users/{userId}/sso",
		s.userOnly(s.signedInOnly(s.entityUserOnly(s.registeredUserOnly(s.handleGetUserOrgSSO())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/sso/{orgId}/link",
		s.userOnly(s.signedInOnly(s.registeredUserOnly(s.handleOrgSSOLinkStart()))))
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

	ActiveAlerts = s.AlertDataSvc.GetActiveAlerts(context.Background()) // prime the active alerts cache

	return func(w http.ResponseWriter, r *http.Request) {
		uiConfig.ActiveAlerts = ActiveAlerts // get the latest alerts from memory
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
