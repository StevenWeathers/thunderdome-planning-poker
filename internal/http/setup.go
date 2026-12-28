package http

import (
	"net"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sprintreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/unrolled/secure"
)

// setUp makes what the handlers need of their own, and fills in what was left unset
func (s *Service) setUp() {
	s.outbound = newOutboundClient(s.Config)
	s.wikiSiteExportLimiter = ratelimit.New(10, 15*time.Minute)
	s.feedbackPostLimiter = ratelimit.New(max(s.Config.FeedbackPostLimit, 1), time.Hour)
	s.feedbackVoteLimiter = ratelimit.New(max(s.Config.FeedbackVoteLimit, 1), time.Minute)
	s.feedbackReadLimiter = ratelimit.New(120, time.Minute)
	// a page of release notes can show many images, each a request
	s.feedbackImageLimiter = ratelimit.New(600, time.Minute)
	s.storyboardShareLimiter = storyboardapi.NewShareLimiter()
	s.diagramShareLimiters = diagramapi.NewSharedDiagramLimiters()
	s.feedbackVoterLimiter = ratelimit.New(max(s.Config.FeedbackVoteLimit, 1), time.Minute)
	s.feedbackDuplicates = feedbackapi.NewDuplicateGuard(time.Duration(s.Config.FeedbackGuard.DuplicateWindowMinutes) * time.Minute)
	if s.Config.OrgSSOEnabled && s.OrgSSOProviders == nil {
		s.OrgSSOProviders = &orgsso.Providers{Client: orgsso.NewClient(s.Config.OrgSSOAllowedPrefixes, nil)}
	}
	if s.OrgSSOProviders != nil && s.OrgSSOProviders.BaseURL == "" {
		s.OrgSSOProviders.BaseURL = s.baseURL()
	}
	if s.OrgSSOResolver == nil {
		s.OrgSSOResolver = net.DefaultResolver
	}
}

// securityHeaders sets the headers and content security policy responses are served with
func (s *Service) securityHeaders() *secure.Secure {
	connectSrcCsp := []string{
		"'self'",
		getWebsocketConnectSrc(s.Config.SecureProtocol, s.Config.WebsocketSubdomain, s.Config.AppDomain),
	}

	policy := contentSecurityPolicy(s.Config.AppDomain, connectSrcCsp, s.Config.WikiEmbeds)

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

	return secureMiddleware
}

// liveServices are the websocket services
type liveServices struct {
	poker      *poker.Service
	retro      *retro.Service
	storyboard *storyboard.Service
	// sprintReview is nil when Sprint Reviews are turned off
	sprintReview *sprintreview.Service
	checkin      *checkin.Service
	projectLive  *projectlive.Service
}

// startLiveServices makes the websocket services, and notes whose sockets to close when access ends
func (s *Service) startLiveServices() liveServices {
	transport := wshub.Transport{
		Cluster:            s.WsCluster,
		WriteWaitSec:       s.Config.WebsocketConfig.WriteWaitSec,
		PongWaitSec:        s.Config.WebsocketConfig.PongWaitSec,
		PingPeriodSec:      s.Config.WebsocketConfig.PingPeriodSec,
		AppDomain:          s.Config.AppDomain,
		WebsocketSubdomain: s.Config.WebsocketConfig.WebsocketSubdomain,
	}

	pokerSvc := poker.New(poker.Config{
		Transport: transport, RequireParticipant: s.sessionParticipantCheck(thunderdome.SessionTypePoker),
	}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc, s.PokerDataSvc)
	if s.Config.FeatureProject {
		pokerSvc.EnableWorkItems(s.WorkItemDataSvc, s.workItemURL)
	}
	retroSvc := retro.New(retro.Config{
		Transport: transport, SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		RequireParticipant: s.sessionParticipantCheck(thunderdome.SessionTypeRetro),
	}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc,
		s.RetroDataSvc, s.RetroTemplateDataSvc, s.Email)
	storyboardSvc := storyboard.New(storyboard.Config{
		Transport:            transport,
		SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		HistoryDays:          s.Config.StoryboardHistoryDays,
		RequireParticipant:   s.sessionParticipantCheck(thunderdome.SessionTypeStoryboard),
	}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc, s.StoryboardDataSvc)
	checkinSvc := checkin.New(checkin.Config{Transport: transport}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc, s.CheckinDataSvc, s.TeamDataSvc)

	projectLiveSvc := projectlive.New(projectlive.Config{Transport: transport}, s.Logger, s.Cookie.ValidateSessionCookie, s.Cookie.ValidateUserCookie, s.UserDataSvc, s.AuthDataSvc, s.ProjectDataSvc)

	if s.IntegrationSvc != nil {
		pokerSvc.EnableEstimatePush(s.IntegrationSvc)
		// jobs that copy images change stories in the background
		s.IntegrationSvc.SetStoriesNotifier(pokerSvc.BroadcastStories)
	}
	if s.Config.FeatureStoryboard {
		pokerSvc.EnableStoryboardEstimates(s.StoryboardDataSvc, storyboardSvc.StoryPointsChanged)
	}

	s.userSockets = []socketRevoker{
		pokerSvc.Hub(), retroSvc.Hub(), storyboardSvc.Hub(), checkinSvc.Hub(), projectLiveSvc.Hub(),
	}
	s.teamSockets = []membershipRevoker{checkinSvc.Hub(), projectLiveSvc.Hub()}
	var sprintReviewSvc *sprintreview.Service
	if s.Config.FeatureSprintReview {
		sprintReviewSvc = s.newSprintReviews(transport)
		s.userSockets = append(s.userSockets, sprintReviewSvc.Hub())
	}
	s.projectLive = projectLiveSvc
	s.projectDrags = projectLiveSvc
	if s.Config.FeatureWiki {
		wikiLive := wikilive.New(transport.Room("").ReportingEventErrors(), s.Logger, s.WikiLiveStore)
		s.userSockets = append(s.userSockets, wikiLive)
		s.teamSockets = append(s.teamSockets, wikiLive)
		s.wikiLive = wikiLive
	}

	if s.Config.FeatureDiagram {
		diagramLive := diagramlive.New(diagramlive.Config{Transport: transport}, s.Logger, s.UserDataSvc, s.DiagramDataSvc)
		s.userSockets = append(s.userSockets, diagramLive.Hub())
		s.teamSockets = append(s.teamSockets, diagramLive.Hub())
		s.diagramLive = diagramLive
	}

	if s.Config.FeatureSketchboard {
		sketchboardLive := sketchboardlive.New(transport, s.Logger, s.UserDataSvc)
		s.userSockets = append(s.userSockets, sketchboardLive.Hub())
		s.teamSockets = append(s.teamSockets, sketchboardLive.Hub())
		s.sketchboardLive = sketchboardLive
	}

	return liveServices{
		poker: pokerSvc, retro: retroSvc, storyboard: storyboardSvc, checkin: checkinSvc, projectLive: projectLiveSvc,
		sprintReview: sprintReviewSvc,
	}
}
