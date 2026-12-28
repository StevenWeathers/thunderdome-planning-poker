package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/webhook/subscription"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AccountServices keep people, how they sign in and what is theirs alone
type AccountServices struct {
	UserDataSvc   UserDataSvc
	ApiKeyDataSvc APIKeyDataSvc
	// apps signed in with OAuth, mcpOAuthHTTPClient fetching their details is nil outside tests
	MCPOAuthDataSvc thunderdome.MCPOAuthDataSvc
	AuthDataSvc     AuthDataSvc
	// OrgSSODataSvc stores organizations' SSO, nil when it is off
	OrgSSODataSvc       OrgSSODataSvc
	AdminDataSvc        AdminDataSvc
	AlertDataSvc        AlertDataSvc
	SubscriptionDataSvc SubscriptionDataSvc
	SubscriptionSvc     *subscription.Service
	NotificationDataSvc NotificationDataSvc
	PublicLinkDataSvc   PublicLinkDataSvc
	InviteCodeDataSvc   InviteCodeDataSvc
	DeliveryDataSvc     DeliveryDataSvc
}

// TeamServices keep organizations, departments and teams, and what belongs to them
type TeamServices struct {
	TeamDataSvc             TeamDataSvc
	OrganizationDataSvc     OrganizationDataSvc
	UserTitleDataSvc        UserTitleDataSvc
	OrganizationRoleDataSvc OrganizationRoleDataSvc
	DirectoryDataSvc        DirectoryDataSvc
	SkillDataSvc            SkillDataSvc
	CredentialDataSvc       CredentialDataSvc
	DigestDataSvc           DigestDataSvc
	AgreementDataSvc        AgreementDataSvc
	OnboardingDataSvc       OnboardingDataSvc
	// EntityLogoDataSvc keeps the logos of projects, teams, organizations and departments
	EntityLogoDataSvc EntityLogoDataSvc
	// ScopeFeatureDataSvc keeps the features organizations, departments and teams hide
	ScopeFeatureDataSvc        ScopeFeatureDataSvc
	OrganizationWebhookDataSvc OrganizationWebhookDataSvc
	// SCIM applies what organizations' identity providers send, it and SCIMDataSvc are nil when it is off
	SCIM                *scim.Reconciler
	SCIMDataSvc         SCIMDataSvc
	AvailabilityDataSvc AvailabilityDataSvc
	// ShoutoutDataSvc keeps shoutouts and their feed
	ShoutoutDataSvc ShoutoutDataSvc
}

// SessionServices keep the sessions teams hold and the templates for them
type SessionServices struct {
	PokerDataSvc               PokerDataSvc
	RetroDataSvc               RetroDataSvc
	StoryboardDataSvc          StoryboardDataSvc
	CheckinDataSvc             CheckinDataSvc
	HealthCheckDataSvc         HealthCheckDataSvc
	RetroTemplateDataSvc       RetroTemplateDataSvc
	RetroTagDataSvc            RetroTagDataSvc
	ColorLegendTemplateDataSvc ColorLegendTemplateDataSvc
	PersonaTemplateDataSvc     PersonaTemplateDataSvc
	StoryboardTemplateDataSvc  StoryboardTemplateDataSvc
	SessionLinkDataSvc         SessionLinkDataSvc
	SprintReviewDataSvc        SprintReviewDataSvc
}

// ProjectServices keep projects and what is planned, tracked and written for them
type ProjectServices struct {
	ProjectDataSvc     ProjectDataSvc
	WorkItemDataSvc    WorkItemDataSvc
	DiagramDataSvc     DiagramDataSvc
	RoadmapDataSvc     RoadmapDataSvc
	SketchboardDataSvc SketchboardDataSvc
	RiskDataSvc        RiskDataSvc
	CatalogDataSvc     CatalogDataSvc
	FeedbackDataSvc    FeedbackDataSvc
	JiraDataSvc        JiraDataSvc
	IntegrationSvc     IntegrationSvc
	ObjectiveDataSvc   ObjectiveDataSvc
	GoalDataSvc        GoalDataSvc
	InitiativeDataSvc  InitiativeDataSvc
	WikiDataSvc        WikiDataSvc
}

// ReviewServices keep what people's reviews and growth are made of
type ReviewServices struct {
	GrowthDataSvc     GrowthDataSvc
	CompetencyDataSvc CompetencyDataSvc
	OneOnOneDataSvc   OneOnOneDataSvc
	// ReviewTemplateDataSvc keeps the question templates reviews are written from
	ReviewTemplateDataSvc ReviewTemplateDataSvc
	// ReviewCycleDataSvc keeps review cycles and who reviews whom in them
	ReviewCycleDataSvc ReviewCycleDataSvc
	// PrivateFeedbackDataSvc keeps the notes people send each other
	PrivateFeedbackDataSvc PrivateFeedbackDataSvc
}

// built is what New makes for a Service to run
type built struct {
	// userSockets and teamSockets revoke websocket access, set by New
	userSockets []socketRevoker
	teamSockets []membershipRevoker
	// projectLive tells those looking at a project when it changes, set by New
	projectLive projectapi.Broadcaster
	// diagramLive tells those with a diagram open when it is changed through the API, set by New
	diagramLive diagramapi.DiagramReloader
	// sketchboardLive lets those with a sketchboard open work on it together, set by New when there are sketchboards
	sketchboardLive sketchboardapi.Live
	// projectDrags holds the work items people are dragging, set by New
	projectDrags projectapi.DragLocks
	// wikiLive relays what people writing a wiki page together type, set by New when there are wikis
	wikiLive wikiapi.LiveSvc
	// outbound calls other tools, set by New
	outbound *http.Client
	// wikiSiteExportLimiter bounds how often a person renders a wiki as a static site, by user, set by New
	wikiSiteExportLimiter *ratelimit.Limiter
	// feedbackPostLimiter, feedbackVoteLimiter and feedbackReadLimiter bound what the public sends to feedback portals,
	// by client address, set by New
	feedbackPostLimiter    *ratelimit.Limiter
	feedbackVoteLimiter    *ratelimit.Limiter
	feedbackReadLimiter    *ratelimit.Limiter
	feedbackImageLimiter   *ratelimit.Limiter
	storyboardShareLimiter *ratelimit.Limiter
	diagramShareLimiters   *diagramapi.SharedDiagramLimiters
	// feedbackVoterLimiter counts votes by who casts them, feedbackDuplicates remembers what clients posted
	feedbackVoterLimiter *ratelimit.Limiter
	feedbackDuplicates   *feedbackapi.DuplicateGuard
}
