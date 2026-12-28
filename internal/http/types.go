package http

import (
	"context"
	"net/http"
	"net/netip"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/adminapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/authapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/availabilityapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/integrationapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/pokerapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/reportapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retroapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/reviews"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/riskapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ritualapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/scimapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sessionlinkapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/strategy"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/testapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/userapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// The context keys live in web, these names serve the code still in this package
const (
	contextKeyUserID          = web.ContextKeyUserID
	contextKeyUserType        = web.ContextKeyUserType
	apiKeyHeaderName          = access.APIKeyHeader
	contextKeyAPIKeyAuth      = web.ContextKeyAPIKeyAuth
	contextKeyInviteByCode    = web.ContextKeyInviteByCode
	contextKeyUserTeamRoles   = web.ContextKeyUserTeamRoles
	contextKeyOrgRole         = web.ContextKeyOrgRole
	contextKeyDepartmentRole  = web.ContextKeyDepartmentRole
	contextKeyUserProjectRole = web.ContextKeyUserProjectRole
)

var validate *validator.Validate

type WebsocketConfig struct {
	// Time allowed to write a message to the peer.
	WriteWaitSec int

	// Time allowed to read the next pong message from the peer.
	PongWaitSec int

	// Send pings to peer with this period. Must be less than pongWait.
	PingPeriodSec int

	// Websocket subdomain (allow websockets to be routed via a subdomain)
	WebsocketSubdomain string
}

type AuthProvider struct {
	Enabled bool
	thunderdome.AuthProviderConfig
}

// Config contains configuration values used by the APIs
type Config struct {
	// Whether calls to other tools refuse private, loopback and link local addresses
	IntegrationsBlockPrivateAddresses bool

	// OIDC hardening, off by default so existing instances keep working
	OIDCRequireVerifiedEmail bool
	Port                     string
	HttpWriteTimeout         int
	HttpReadTimeout          int
	HttpIdleTimeout          int
	HttpReadHeaderTimeout    int
	// the domain of the application for cookie securing
	AppDomain string
	// PathPrefix allows the application to be run on a shared domain
	PathPrefix string
	// SearchIndexing lets search engines index the public pages
	SearchIndexing bool
	// SecureProtocol whether the application is accessed through HTTPS
	SecureProtocol bool
	// Whether the external API is enabled
	ExternalAPIEnabled bool
	// Whether the external API requires user verified email
	ExternalAPIVerifyRequired bool
	// Number of API keys a user can create
	UserAPIKeyLimit int
	// Whether LDAP authentication is enabled for self-hosted
	LdapEnabled bool
	// Whether header authentication is enabled for self-hosted
	HeaderAuthEnabled bool
	// Whether users can log in with an emailed link, only with normal authentication
	MagicLinkEnabled bool
	// Whether the emailed link replaces password login
	MagicLinkRequired bool
	// Whether users can log in with a passkey, only with normal authentication
	PasskeyEnabled bool
	// Whether password users who registered after it was turned on must verify their email before signing in, only
	// with normal authentication
	RequireVerifiedEmail bool
	// TrustedProxies are the proxies whose X-Forwarded-For entries name the client, for per-address limits
	TrustedProxies []netip.Prefix
	// Whether organizations may sign their members in through their own identity provider, only with normal
	// authentication and organizations
	OrgSSOEnabled bool
	// OrgSSOAllowedPrefixes are private ranges identity providers may be reached at
	OrgSSOAllowedPrefixes []netip.Prefix
	// OrgSSOUnavailable is why organizations can't set up SSO, for the instance admin, empty when they can
	OrgSSOUnavailable []string
	// WebsocketBus is the driver websocket rooms are shared with, and StorageBackend where new files are kept
	WebsocketBus   string
	StorageBackend string
	// InstanceConfig is what admins are shown of the configuration, holding no secrets
	InstanceConfig []*thunderdome.ConfigSection
	// Whether email is sent, which confirming an email an identity provider didn't verify needs
	SMTPEnabled bool
	// ItemEmailNotifications emails work item notifications to the people who haven't turned them off
	ItemEmailNotifications bool
	// Feature flag for Planning Poker
	FeaturePoker bool
	// Feature flag for Retrospectives
	FeatureRetro bool
	// Feature flag for Sprint Reviews
	FeatureSprintReview bool
	// Feature flag for Storyboards
	FeatureStoryboard bool
	// Enable or Disable Team Health Checks
	FeatureHealthCheck bool
	// Whether the MCP endpoint is served, it also needs ExternalAPIEnabled. Its tools follow the other features
	FeatureMCP bool
	// FeatureMCPOAuth lets apps sign in to the MCP endpoint with OAuth
	FeatureMCPOAuth bool
	// MCPOAuthSecret is the secret the key that encrypts OAuth codes and tokens is derived from
	MCPOAuthSecret string
	// Whether images can be uploaded to projects
	FeatureProjectImageUploads bool
	// Whether people can upload a picture to be their avatar
	FeatureUserAvatarUploads bool
	// Whether projects, teams, organizations and departments can upload a logo
	FeatureLogoUploads      bool
	FeatureStoryImageImport bool
	// Whether files can be attached to work items, which needs them kept outside the database, and the most a file and
	// a project's files may be, in bytes
	FeatureProjectAttachments bool
	// FeatureStoryboardAttachments is whether files can be attached to storyboard stories, which also needs them kept
	// outside the database
	FeatureStoryboardAttachments bool
	// FeatureRiskAttachments is whether files can be attached to risks, which also needs them kept outside the database
	FeatureRiskAttachments     bool
	AttachmentMaxBytes         int64
	ProjectAttachmentsMaxBytes int64

	// FeatureProjectWebhooks lets projects have outbound webhooks
	FeatureProjectWebhooks bool
	// FeatureWiki gives projects a wiki
	FeatureWiki bool
	// FeatureStoryboardPublicLinks lets facilitators give storyboards links that are read without signing in
	FeatureStoryboardPublicLinks bool
	// FeatureSketchboard gives projects, teams, departments and organizations sketchboards
	FeatureSketchboard            bool
	FeatureSketchboardPublicLinks bool
	// FeatureRisks gives projects, teams, departments and organizations risk registers
	FeatureRisks bool
	// FeatureDiagram gives projects, teams, departments and organizations diagrams
	FeatureDiagram bool
	// FeatureDiagramPublicLinks lets admins give diagrams links that are read without signing in
	FeatureDiagramPublicLinks bool
	// FeatureWikiPublicLinks lets admins give wiki pages links that are read without signing in
	FeatureWikiPublicLinks bool
	// WikiEmbeds is what pages may embed, nothing when it is nil
	WikiEmbeds *embed.Policy
	// FeatureProjectFeedbackPortal lets project admins open a public feedback portal
	FeatureProjectFeedbackPortal bool
	// FeedbackPostLimit is how many posts one client address may send to portals in an hour, FeedbackVoteLimit how many
	// votes in a minute
	FeedbackPostLimit int
	FeedbackVoteLimit int
	// FeedbackGuard is how the portals turn bots away
	FeedbackGuard FeedbackGuardConfig
	// FeedbackRequireLogin makes every portal need an account to post and vote, whatever its own setting
	FeedbackRequireLogin bool

	// Whether issues may be imported into a project from a CSV file, and from a Jira XML export
	AllowCsvImport  bool
	AllowJiraImport bool

	// Feature flag for Projects
	FeatureProject bool
	// Whether Organizations (and Departments) feature is enabled
	OrganizationsEnabled bool
	// Which avatar service is utilized
	AvatarService string
	// ID of default template to select for Retro creation
	RetroDefaultTemplateID string
	// GzipAssets compresses the text files of the UI for clients that accept it
	GzipAssets bool
	// Whether to use the OS filesystem or embedded
	EmbedUseOS                bool
	CleanupBattlesDaysOld     int
	CleanupRetrosDaysOld      int
	CleanupStoryboardsDaysOld int
	StoryboardHistoryDays     int
	CleanupGuestsDaysOld      int
	RequireTeams              bool
	AuthLdapUrl               string
	AuthLdapUseTls            bool
	AuthLdapBindname          string
	AuthLdapBindpass          string
	AuthLdapBasedn            string
	AuthLdapFilter            string
	AuthLdapMailAttr          string
	AuthLdapCnAttr            string
	AuthHeaderUsernameHeader  string
	AuthHeaderEmailHeader     string
	AllowGuests               bool
	AllowRegistration         bool
	ShowActiveCountries       bool
	SubscriptionsEnabled      bool

	GoogleAuth AuthProvider
	OIDCAuth   AuthProvider
	WebsocketConfig
}

// Service serves the app's web pages and API. What it needs is set before New, which makes the rest.
type Service struct {
	// WsCluster shares websocket rooms and claims with the other nodes, none when this is the only one
	WsCluster *wshub.Cluster
	// WikiLiveStore keeps the changes of the wiki pages being written for every node, none when this is the only one
	WikiLiveStore wikilive.Store
	// OrgSSOProviders discovers organizations' identity providers, made by New when not set
	OrgSSOProviders *orgsso.Providers
	// OrgSSOResolver looks up domains' verification records, net.DefaultResolver when not set
	OrgSSOResolver orgsso.TXTResolver
	// WebAuthn verifies passkey ceremonies, nil when passkeys are off
	WebAuthn *webauthn.WebAuthn
	// PasskeyLoginSealer signs a passkey login's state into the token the browser holds, set with WebAuthn
	PasskeyLoginSealer PasskeyLoginSealer
	Config             *Config
	Cookie             CookieManager
	UIConfig           thunderdome.UIConfig
	Handler            http.Handler
	Email              EmailService
	Logger             *otelzap.Logger
	// Database and Jobs are how this instance is doing, told to admins
	Database           adminapi.DatabaseSvc
	Jobs               adminapi.JobStatusSvc
	mcpOAuthHTTPClient *http.Client

	// the data services, grouped by what they keep
	AccountServices
	TeamServices
	SessionServices
	ProjectServices
	ReviewServices
	built
}

// standardJsonResponse structure used for all restful APIs response body. It and pagination keep their names
// here for the Swagger annotations.
type standardJsonResponse web.Response

// pagination meta structure for query result pagination
type pagination web.Pagination //nolint:unused // the annotations name it

type CookieManager interface {
	feedbackapi.Cookie
	userapi.CookieManager
	authapi.CookieManager
	DeleteAuthStateCookie(w http.ResponseWriter) error
}

type AdminDataSvc interface {
	adminapi.AdminDataSvc
	userapi.AdminDataSvc
}

// AlertDataSvc is declared beside its handlers
type AlertDataSvc = adminapi.AlertDataSvc

// DeliveryDataSvc reads and changes what is queued and hasn't been sent
type DeliveryDataSvc = adminapi.DeliveryDataSvc

type APIKeyDataSvc interface {
	adminapi.ApiKeyDataSvc
	userapi.APIKeyDataSvc
	GetAPIKeyUser(ctx context.Context, apiKey string) (*thunderdome.User, error)
}

type AuthDataSvc interface {
	feedbackapi.AuthDataSvc
	adminapi.AuthDataSvc
	userapi.AuthDataSvc
	authapi.AuthDataSvc
	OauthCreateNonce(ctx context.Context) (string, error)
	OauthValidateNonce(ctx context.Context, nonceId string) error
	OauthAuthUser(ctx context.Context, provider string, sub string, email string, emailVerified bool, name string, pictureUrl string) (*thunderdome.User, string, error)
	OauthUpsertUser(ctx context.Context, provider string, sub string, email string, emailVerified bool, name string, pictureUrl string, requireVerifiedEmail bool) (*thunderdome.User, string, error)
	EnableSession(ctx context.Context, sessionId string) error
}

// SCIMDataSvc stores organizations' SCIM provisioning
type SCIMDataSvc interface {
	scimapi.DataSvc
	orgapi.SCIMGuard
}

// OrgSSODataSvc stores organizations' single sign-on
type OrgSSODataSvc interface {
	orgapi.OrgSSODataSvc
	authapi.OrgSSODataSvc
}

type CheckinDataSvc interface {
	ritualapi.CheckinDataSvc
	userapi.CheckinReminderDataSvc
	CheckinCreate(ctx context.Context, teamID string, userId string, checkinDate string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinUpdate(ctx context.Context, teamID string, userId string, checkinId string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinDelete(ctx context.Context, teamID string, userId string, checkinId string) error
	CheckinComment(ctx context.Context, teamID string, checkinId string, userId string, comment string, parentID string) error
	CheckinCommentReactionAdd(ctx context.Context, teamID string, commentID string, userID string, reaction string) error
	CheckinCommentReactionDelete(ctx context.Context, teamID string, userID string, reactionID string) error
	CheckinCommentEdit(ctx context.Context, teamID string, userId string, commentId string, comment string) error
	CheckinCommentDelete(ctx context.Context, teamID string, userId string, commentId string) error
	CheckinHelpOffer(ctx context.Context, teamID string, checkinID string, userID string) error
	CheckinHelpWithdraw(ctx context.Context, teamID string, checkinID string, userID string) error
	KudoCreate(ctx context.Context, teamID string, userID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoUpdate(ctx context.Context, teamID string, userID string, kudoID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoDelete(ctx context.Context, teamID string, userID string, kudoID string) error
	ParkingLotGet(ctx context.Context, teamID string, itemID string) (*thunderdome.ParkingLotItem, error)
	ParkingLotCreate(ctx context.Context, teamID string, userID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotUpdate(ctx context.Context, teamID string, userID string, itemID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotSetStatus(ctx context.Context, teamID string, userID string, itemID string, status string, resolution string) (*thunderdome.ParkingLotItem, error)
	ParkingLotDelete(ctx context.Context, teamID string, userID string, itemID string) error
}

// JiraDataSvc is declared beside its handlers
type JiraDataSvc = integrationapi.JiraDataSvc

type OrganizationDataSvc interface {
	projectapi.OrganizationDataSvc
	adminapi.OrganizationDataSvc
	orgapi.OrganizationDataSvc
	wikiapi.OrganizationDataSvc
	userapi.OrganizationDataSvc
	OrganizationPathExists(ctx context.Context, orgID string, departmentID string, teamID string) (bool, error)
	OrganizationTeamUserRole(ctx context.Context, userID string, orgID string, teamID string) (string, string, error)
	DepartmentTeamUserRole(ctx context.Context, userID string, orgID string, departmentID string, teamID string) (string, string, string, error)
}

type TeamDataSvc interface {
	projectapi.TeamDataSvc
	adminapi.TeamDataSvc
	orgapi.TeamDataSvc
	wikiapi.TeamDataSvc
	userapi.TeamDataSvc
	ritualapi.TeamDataSvc
	storyboardapi.TeamDataSvc
	ViewerSessionScope(ctx context.Context, sessionType thunderdome.SessionType, sessionID string,
		userID string) (*thunderdome.SessionScope, error)
	TeamAddPoker(ctx context.Context, teamID string, pokerID string) error
	TeamAddRetro(ctx context.Context, teamID string, retroID string) error
	TeamAddStoryboard(ctx context.Context, teamID string, storyboardID string) error
}

// EntityLogoDataSvc is declared beside its handlers
type EntityLogoDataSvc = orgapi.EntityLogoDataSvc

// PrivateFeedbackDataSvc is declared beside its handlers
type PrivateFeedbackDataSvc = reviews.PrivateFeedbackDataSvc

// ShoutoutDataSvc is declared beside its handlers
type ShoutoutDataSvc = ritualapi.ShoutoutDataSvc

// ReviewTemplateDataSvc is declared beside its handlers
type ReviewTemplateDataSvc = reviews.ReviewTemplateDataSvc

// ReviewCycleDataSvc is declared beside its handlers
type ReviewCycleDataSvc = reviews.ReviewCycleDataSvc

// ScopeFeatureDataSvc is declared beside its handlers
type ScopeFeatureDataSvc = projectapi.ScopeFeatureDataSvc

type SubscriptionDataSvc interface {
	adminapi.SubscriptionDataSvc
	wikiapi.SubscriptionDataSvc
	storyboardapi.SubscriptionDataSvc
	GetSubscriptionBySubscriptionID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error)
	ProjectIsSubscribed(ctx context.Context, projectID string) (bool, error)
}

type UserDataSvc interface {
	projectapi.UserDataSvc
	adminapi.UserDataSvc
	orgapi.UserDataSvc
	userapi.UserDataSvc
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	CreateUserGuest(ctx context.Context, userName string) (*thunderdome.User, error)
	CreateUserRegistered(ctx context.Context, userName string, email string, userPassword string, activeuserID string) (newUser *thunderdome.User, verifyID string, registerErr error)
}

type PokerDataSvc interface {
	projectapi.PokerDataSvc
	adminapi.PokerDataSvc
	pokerapi.PokerDataSvc
	storyboardapi.PokerDataSvc
	// UpdateGame updates an existing Planning Poker game
	UpdateGame(pokerID string, name string, pointValuesAllowed []string, autoFinishVoting bool, pointAverageRounding string, hideVoterIdentity bool, joinCode string, facilitatorCode string, teamID string, voteTimer thunderdome.PokerVoteTimer) error
	// OpenAsyncVoting opens an async Planning Poker game for voting from setup or review
	OpenAsyncVoting(ctx context.Context, pokerID string, deadline *time.Time) error
	// CloseAsyncVoting closes async voting and moves the game to review
	CloseAsyncVoting(ctx context.Context, pokerID string) error
	// UpdateVotingDeadline sets or removes the deadline of an async game that is voting
	UpdateVotingDeadline(ctx context.Context, pokerID string, deadline *time.Time) error
	// GetFacilitatorCode retrieves the facilitator code for a Planning Poker game
	GetFacilitatorCode(pokerID string) (string, error)
	// GetUsers retrieves a list of users in a Planning Poker game
	GetUsers(pokerID string) []*thunderdome.PokerUser
	// GetActiveUsers retrieves a list of active users in a Planning Poker game
	GetActiveUsers(pokerID string) []*thunderdome.PokerUser
	// AddUser adds a user to a Planning Poker game
	AddUser(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// RetreatUser sets a user as inactive in a Planning Poker game
	RetreatUser(pokerID string, userID string) []*thunderdome.PokerUser
	// AbandonGame sets a user as abandoned in a Planning Poker game
	AbandonGame(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// AddFacilitator adds a facilitator to a Planning Poker game
	AddFacilitator(pokerID string, userID string) ([]string, error)
	// RemoveFacilitator removes a facilitator from a Planning Poker game
	RemoveFacilitator(pokerID string, userID string) ([]string, error)
	// ToggleSpectator toggles a user's spectator status in a Planning Poker game
	ToggleSpectator(pokerID string, userID string, spectator bool) ([]*thunderdome.PokerUser, error)
	// ConfirmTeamChange returns an error unless the user may move the game to the team
	ConfirmTeamChange(pokerID string, userID string, teamID string) error
	// GetStories retrieves a list of stories in a Planning Poker game
	GetStories(pokerID string, userID string) []*thunderdome.Story
	// CreateStoryboardStory creates a story imported from a storyboard, linked to that one's work item
	CreateStoryboardStory(ctx context.Context, pokerID string, storyboardStoryID string, userID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// CreateStory creates a new story in a Planning Poker game
	AddImportedStories(ctx context.Context, pokerID string, userID string, stories []thunderdome.ImportedStory) error
	CreateStory(pokerID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// ActivateStoryVoting activates voting for a story in a Planning Poker game
	ActivateStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// SetVote sets a user's vote for a story in a Planning Poker game
	SetVote(pokerID string, userID string, storyID string, voteValue string) (stories []*thunderdome.Story, allUsersVoted bool, err error)
	// SetVoteComment gives a user's vote on a story a reason, or clears it with an empty one
	SetVoteComment(pokerID string, userID string, storyID string, comment string) ([]*thunderdome.Story, error)
	// SetStoryNotes saves the discussion notes of a story
	SetStoryNotes(pokerID string, storyID string, notes string) ([]*thunderdome.Story, error)
	// SetStoryNeedsInfo marks a story as needing more information, with a note on what is missing
	SetStoryNeedsInfo(pokerID string, storyID string, needsInfo bool, note string) ([]*thunderdome.Story, error)
	// SetFinalRationale saves why a story was given its points
	SetFinalRationale(pokerID string, storyID string, rationale string) ([]*thunderdome.Story, error)
	// RetractVote retracts a user's vote for a story in a Planning Poker game
	RetractVote(pokerID string, userID string, storyID string) ([]*thunderdome.Story, error)
	// EndStoryVoting ends voting for a story in a Planning Poker game
	EndStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ExtendVoteTime gives live voting on the open story more time
	ExtendVoteTime(pokerID string, storyID string, seconds int) ([]*thunderdome.Story, error)
	// VoteTimeExpired reports whether voting on the story should now finish because its time ran out
	VoteTimeExpired(pokerID string, storyID string) (bool, error)
	// SkipStory skips a story in a Planning Poker game
	SkipStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// UpdateStory updates an existing story in a Planning Poker game
	UpdateStory(pokerID string, storyID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// DeleteStory deletes a story from a Planning Poker game
	DeleteStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ArrangeStory sets the position of the story relative to the story it's being placed before
	ArrangeStory(pokerID string, storyID string, beforeStoryID string) ([]*thunderdome.Story, error)
	// FinalizeStory finalizes the points for a story in a Planning Poker game
	FinalizeStory(pokerID string, storyID string, points string) ([]*thunderdome.Story, error)
	// SetAffinityPhase moves an affinity game on to sorting or review, or back a step
	SetAffinityPhase(ctx context.Context, pokerID string, phase string) error
	// CheckAffinityMove returns why the user can't move the card now, or else whether the game hides who does
	CheckAffinityMove(ctx context.Context, pokerID string, userID string, storyID string) (hideIdentity bool, err error)
	// MoveAffinityCard puts a card in a column, or back among the unsized with an empty one
	MoveAffinityCard(ctx context.Context, pokerID string, userID string, storyID string, column string) (*thunderdome.AffinityCard, error)
	// ConfirmAffinityEstimates points every story from its column and returns the estimates to send on
	ConfirmAffinityEstimates(ctx context.Context, pokerID string) ([]thunderdome.AffinityEstimate, error)
	// SetAffinityStyle switches a sorting game between free sorting and turn taking
	SetAffinityStyle(ctx context.Context, pokerID string, style string) (*thunderdome.AffinityTurn, error)
	// PassAffinityTurn gives up the user's turn
	PassAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error)
	// SkipAffinityTurn moves the turn on for the facilitator
	SkipAffinityTurn(ctx context.Context, pokerID string, userID string) (*thunderdome.AffinityTurn, error)
	// SyncAffinityTurn moves the turn on when its user can no longer take it, nil for a game not sorting in turns
	SyncAffinityTurn(ctx context.Context, pokerID string) (*thunderdome.AffinityTurn, error)
	// StartAffinityVote opens a voting round on one card of an affinity game in review
	StartAffinityVote(ctx context.Context, pokerID string, storyID string) ([]*thunderdome.Story, error)
	// MoveAffinityVoteCard puts the card that was voted on in a column
	MoveAffinityVoteCard(ctx context.Context, pokerID string, storyID string, column string) (*thunderdome.AffinityCard, error)
	// GetDefaultEstimationScale retrieves the default estimation scale for an organization or team
	GetDefaultEstimationScale(ctx context.Context, organizationID, teamID string) (*thunderdome.EstimationScale, error)
	// UpdateSettings updates existing poker settings
	UpdateSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// EndGame ends a Planning Poker game with a specified reason
	EndGame(ctx context.Context, pokerID string, endReason string) (string, time.Time, error)
}

type RetroDataSvc interface {
	projectapi.RetroDataSvc
	adminapi.RetroDataSvc
	orgapi.RetroDataSvc
	wikiapi.RetroDataSvc
	retroapi.RetroDataSvc
	EditRetro(retroID string, retroName string, joinCode string, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, hideVotesDuringVoting bool, flow thunderdome.RetroFlowSettings) error
	RetroGetUsers(retroID string) []*thunderdome.RetroUser
	RetroGetCompletedEmailUsers(ctx context.Context, retroID string) ([]*thunderdome.RetroUser, error)
	GetRetroFacilitators(retroID string) []string
	RetroAddUser(retroID string, userID string) ([]*thunderdome.RetroUser, error)
	RetroFacilitatorAdd(retroID string, userID string) ([]string, error)
	RetroFacilitatorRemove(retroID string, userID string) ([]string, error)
	RetroRetreatUser(retroID string, userID string) []*thunderdome.RetroUser
	RetroAbandon(retroID string, userID string) ([]*thunderdome.RetroUser, error)
	RetroAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error)
	RetroAutoAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error)
	GetRetroView(ctx context.Context, retroID string) (thunderdome.RetroView, error)
	RetroExtendPhaseTime(ctx context.Context, retroID string, minutes int) (time.Time, error)
	RetroFocusGroup(ctx context.Context, retroID string, groupID string) (time.Time, error)
	RetroGroupDiscussed(ctx context.Context, retroID string, groupID string, discussed bool) error
	GetRetroPhaseGuard(ctx context.Context, retroID string, userID string) (thunderdome.RetroPhaseGuard, error)
	RetroDelete(retroID string) error
	GetRetroFacilitatorCode(retroID string) (string, error)
	MarkUserReady(retroID string, userID string) ([]string, error)
	UnmarkUserReady(retroID string, userID string) ([]string, error)

	CreateRetroAction(retroID string, userID string, content string, dueDate string, groupID string, assigneeIDs []string) ([]*thunderdome.RetroAction, error)
	UpdateRetroAction(retroID string, actionID string, content string, completed bool, dueDate *string) (Actions []*thunderdome.RetroAction, DeleteError error)
	DeleteRetroAction(retroID string, userID string, actionID string) ([]*thunderdome.RetroAction, error)
	GetRetroActions(retroID string) []*thunderdome.RetroAction
	CanUserAccessRetro(ctx context.Context, retroID string, userID string) (bool, error)
	RetroActionAssigneeAdd(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error)
	RetroActionAssigneeDelete(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error)

	CreateRetroItem(retroID string, userID string, itemType string, content string) ([]*thunderdome.RetroItem, error)
	RetroSubmitRoti(ctx context.Context, retroID string, userID string, score int) error
	GetRetroRoti(ctx context.Context, retroID string, userID string) (thunderdome.RetroRoti, error)
	GroupRetroItem(retroID string, itemId string, groupId string) (thunderdome.RetroGroupMove, error)
	RetroMergeGroups(retroID string, fromGroupID string, intoGroupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error)
	RetroUngroup(retroID string, groupID string) ([]*thunderdome.RetroItem, []*thunderdome.RetroGroup, error)
	DeleteRetroItem(retroID string, userID string, itemType string, itemID string) ([]*thunderdome.RetroItem, error)
	DeleteRetroItemAsFacilitator(retroID string, itemID string) ([]*thunderdome.RetroItem, error)
	UpdateRetroItem(retroID string, itemID string, userID string, anyAuthor bool, content string) ([]*thunderdome.RetroItem, error)
	GetRetroItems(retroID string) []*thunderdome.RetroItem
	GetRetroGroups(retroID string) []*thunderdome.RetroGroup
	GroupNameChange(retroID string, groupID string, name string) (thunderdome.RetroGroup, error)
	GetRetroVotes(retroID string) []*thunderdome.RetroVote
	GroupUserVote(retroID string, groupID string, userID string) ([]*thunderdome.RetroVote, error)
	GroupUserSubtractVote(retroID string, groupID string, userID string) ([]*thunderdome.RetroVote, error)
	CanModerateComments(ctx context.Context, retroID string, userID string) (bool, error)
	ItemCommentAdd(retroID string, itemID string, userID string, comment string, parentID string) ([]*thunderdome.RetroItem, error)
	ItemCommentEdit(retroID string, userID string, commentID string, comment string) ([]*thunderdome.RetroItem, error)
	ItemCommentDelete(retroID string, userID string, commentID string) ([]*thunderdome.RetroItem, error)
	ItemCommentReactionAdd(retroID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroItem, error)
	ItemCommentReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error)
	ItemReactionAdd(retroID string, itemID string, userID string, reaction string) ([]*thunderdome.RetroItem, error)
	ItemReactionDelete(retroID string, userID string, reactionID string) ([]*thunderdome.RetroItem, error)
	ItemTagAdd(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error)
	ItemTagRemove(retroID string, itemID string, tag string) ([]*thunderdome.RetroItem, error)
	GetRetroTagOptions(ctx context.Context, retroID string, subscriptionsEnabled bool) ([]string, error)
	UpdateSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
}

type RetroTemplateDataSvc interface {
	projectapi.RetroTemplateDataSvc
	retroapi.RetroTemplateDataSvc
	// GetDefaultTeamTemplate retrieves the default template for a given team
	GetDefaultTeamTemplate(ctx context.Context, teamID string) (*thunderdome.RetroTemplate, error)
	// GetDefaultOrganizationTemplate retrieves the default template for a given organization
	GetDefaultOrganizationTemplate(ctx context.Context, organizationID string) (*thunderdome.RetroTemplate, error)
}

// RetroTagDataSvc is declared beside its handlers
type RetroTagDataSvc = retroapi.RetroTagDataSvc

// StoryboardTemplateDataSvc is declared beside its handlers
type StoryboardTemplateDataSvc = storyboardapi.StoryboardTemplateDataSvc

// PersonaTemplateDataSvc is declared beside its handlers
type PersonaTemplateDataSvc = projectapi.PersonaTemplateDataSvc

// ColorLegendTemplateDataSvc is declared beside its handlers
type ColorLegendTemplateDataSvc = storyboardapi.ColorLegendTemplateDataSvc

type StoryboardDataSvc interface {
	projectapi.StoryboardDataSvc
	adminapi.StoryboardDataSvc
	storyboardapi.StoryboardDataSvc
	EditStoryboard(storyboardID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID *string) error
	GetStoryboardUsers(storyboardID string) []*thunderdome.StoryboardUser
	GetStoryboardPersonas(storyboardID string) []*thunderdome.StoryboardPersona
	AddUserToStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	RetreatStoryboardUser(storyboardID string, userID string) []*thunderdome.StoryboardUser
	CanUserAccessStoryboard(ctx context.Context, storyboardID string, userID string) (bool, error)
	AbandonStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	StoryboardFacilitatorAdd(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	StoryboardFacilitatorRemove(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	GetStoryboardFacilitatorCode(storyboardID string) (string, error)
	StoryboardReviseColorLegend(storyboardID string, userID string, colorLegend string) (*thunderdome.Storyboard, error)

	AddStoryboardPersona(storyboardID string, userID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	UpdateStoryboardPersona(storyboardID string, userID string, personaID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	DeleteStoryboardPersona(storyboardID string, userID string, personaID string) ([]*thunderdome.StoryboardPersona, error)
	AddStoryboardPersonasFromTemplate(ctx context.Context, storyboardID string, templateID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardPersona, error)

	CreateStoryboardGoal(storyboardID string, userID string, goalName string, defaultStoryColor *string, description string) (*thunderdome.StoryboardGoal, error)
	ReviseGoalName(storyboardID string, userID string, goalID string, goalName string, defaultStoryColor *string, description *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardGoal(storyboardID string, userID string, goalID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardGoal(storyboardID string, userID string, goalID string, placeBeforeID string) error
	GetStoryboardGoals(storyboardID string) []*thunderdome.StoryboardGoal
	ApplyPokerEstimate(ctx context.Context, pokerStoryID string, points string) (string, error)

	CreateStoryboardColumn(storyboardID string, goalID string, userID string, columnName string, defaultStoryColor *string) (*thunderdome.StoryboardColumn, error)
	ReviseStoryboardColumn(storyboardID string, userID string, columnID string, columnName string, defaultStoryColor *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumn(storyboardID string, userID string, columnID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumns(storyboardID string, userID string, columnIDs []string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaAdd(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaRemove(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardColumn(storyboardID string, userID string, columnID string, goalID string, placeBeforeID string) error
	CreateStoryboardActivity(ctx context.Context, storyboardID string, name string, columnIDs []string) (*thunderdome.StoryboardActivity, error)
	ReviseStoryboardActivity(ctx context.Context, storyboardID string, activityID string, name string) error
	DeleteStoryboardActivity(ctx context.Context, storyboardID string, activityID string) error
	MoveStoryboardActivity(ctx context.Context, storyboardID string, activityID string, placeBeforeID string) error
	SetStoryboardColumnActivity(ctx context.Context, storyboardID string, columnID string, activityID string) error

	CreateStoryboardStory(storyboardID string, goalID string, columnID string, userID string, storyColor *string, releaseID string) (*thunderdome.StoryboardStory, error)
	ReviseStoryName(storyboardID string, userID string, storyID string, storyName string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryContent(storyboardID string, userID string, storyID string, storyContent string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryColor(storyboardID string, userID string, storyID string, storyColor string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryPoints(storyboardID string, userID string, storyID string, points string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryClosed(storyboardID string, userID string, storyID string, closed bool) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryProjectStatus(ctx context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLink(storyboardID string, userID string, storyID string, link string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardStory(storyboardID string, userID string, storyID string, goalID string, columnID string, placeBefore string, releaseID *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStory(storyboardID string, userID string, storyID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardStories(storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	BulkReviseStories(ctx context.Context, storyboardID string, userID string, update thunderdome.StoryboardStoryBulkUpdate) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryAssignee(ctx context.Context, storyboardID string, userID string, storyID string, assigneeID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryDueDate(ctx context.Context, storyboardID string, userID string, storyID string, dueDate string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLabels(ctx context.Context, storyboardID string, userID string, storyID string, labelIDs []string) ([]*thunderdome.StoryboardGoal, error)
	GetStoryboardLabels(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardLabel, error)
	CreateStoryboardLabel(ctx context.Context, storyboardID string, userID string, name string, color string) ([]*thunderdome.StoryboardLabel, error)
	ReviseStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string, name string, color string) ([]*thunderdome.StoryboardLabel, error)
	DeleteStoryboardLabel(ctx context.Context, storyboardID string, userID string, labelID string) ([]*thunderdome.StoryboardLabel, []*thunderdome.StoryboardGoal, error)
	AddStoryNote(ctx context.Context, storyboardID string, userID string, storyID string, kind string, text string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryNote(ctx context.Context, storyboardID string, userID string, noteID string) ([]*thunderdome.StoryboardGoal, error)
	AddStoryCriterion(ctx context.Context, storyboardID string, userID string, storyID string, text string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryCriterionText(ctx context.Context, storyboardID string, userID string, criterionID string, text string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryCriterionDone(ctx context.Context, storyboardID string, userID string, criterionID string, done bool) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryCriterion(ctx context.Context, storyboardID string, userID string, criterionID string) ([]*thunderdome.StoryboardGoal, error)
	AddStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryDependency(ctx context.Context, storyboardID string, userID string, storyID string, dependsOnID string) ([]*thunderdome.StoryboardGoal, error)
	CanModerateComments(ctx context.Context, storyboardID string, userID string) (bool, error)
	AddStoryComment(storyboardID string, userID string, storyID string, comment string, parentID string) ([]*thunderdome.StoryboardGoal, error)
	EditStoryComment(storyboardID string, userID string, commentID string, comment string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryComment(storyboardID string, userID string, commentID string) ([]*thunderdome.StoryboardGoal, error)
	StoryCommentReactionAdd(storyboardID string, commentID string, userID string, reaction string) ([]*thunderdome.StoryboardGoal, error)
	StoryCommentReactionDelete(storyboardID string, userID string, reactionID string) ([]*thunderdome.StoryboardGoal, error)

	GetStoryboardWorkshop(ctx context.Context, storyboardID string, viewerID string) (*thunderdome.StoryboardWorkshop, error)
	GetStoryboardJourney(ctx context.Context, storyboardID string) (*thunderdome.StoryboardJourney, error)
	TouchStoryboard(ctx context.Context, storyboardID string) error
	RecordStoryboardEvent(ctx context.Context, storyboardID string, userID string, eventType string, storyID string, subject string, detail string) error
	PruneStoryboardEvents(ctx context.Context, storyboardID string, days int) error
	StoryboardStoryName(ctx context.Context, storyboardID string, storyID string) string
	ArchiveStoryboardStories(ctx context.Context, storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	RestoreStoryboardStories(ctx context.Context, storyboardID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	SetStoryboardJourneyEnabled(ctx context.Context, storyboardID string, enabled bool) error
	SetStoryboardStoryTemplate(ctx context.Context, storyboardID string, enabled bool) error
	ReviseStoryboardJourneyCell(ctx context.Context, storyboardID string, cell thunderdome.StoryboardJourneyCell) error
	StartStoryboardTimer(ctx context.Context, storyboardID string, seconds int) error
	StopStoryboardTimer(ctx context.Context, storyboardID string) error
	SetStoryboardEditingPaused(ctx context.Context, storyboardID string, paused bool) error
	SetStoryboardBrainstorm(ctx context.Context, storyboardID string, brainstorm bool) error
	RevealStoryboardStories(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardGoal, error)
	StartStoryboardDotVoting(ctx context.Context, storyboardID string, dots int) error
	RevealStoryboardDots(ctx context.Context, storyboardID string) error
	EndStoryboardDotVoting(ctx context.Context, storyboardID string) error
	ChangeStoryboardDot(ctx context.Context, storyboardID string, userID string, storyID string, add bool) (map[string]int, error)
	GetStoryboardReleases(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardRelease, error)
	CreateStoryboardRelease(ctx context.Context, storyboardID string, userID string, name string, description string, targetDate string) (*thunderdome.StoryboardRelease, error)
	ReviseStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, name string, description string, targetDate string) ([]*thunderdome.StoryboardRelease, error)
	DeleteStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string) ([]*thunderdome.StoryboardRelease, []*thunderdome.StoryboardGoal, error)
	MoveStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, placeBeforeID string) ([]*thunderdome.StoryboardRelease, error)
	AssignStoryRelease(ctx context.Context, storyboardID string, userID string, storyID string, releaseID string) ([]*thunderdome.StoryboardGoal, error)
	AttachmentsAvailable() bool
}

type EmailService interface {
	projectapi.Email
	adminapi.EmailSvc
	orgapi.EmailSvc
	userapi.EmailService
	ritualapi.EmailService
	authapi.EmailService
	// SendRetroOverview sends the retro overview (items, action items) email to attendees
	SendRetroOverview(retro *thunderdome.Retro, template *thunderdome.RetroTemplate, userName string, userEmail string) error
	// SendSprintReviewSummary sends the summary of a completed Sprint Review to attendees
	SendSprintReviewSummary(review *thunderdome.SprintReview, userName string, userEmail string) error
}

// WorkItemDataSvc represents the interface for work items and the values they pick from
type WorkItemDataSvc interface {
	projectapi.WorkItemDataSvc
	testapi.DataSvc
	availabilityapi.WorkItemDataSvc
	feedbackapi.WorkItemDataSvc
	reportapi.WorkItemDataSvc
	orgapi.WorkItemDataSvc
	wikiapi.WorkItemDataSvc
	ritualapi.WorkItemDataSvc
	workitems.WorkItemDataSvc
	poker.WorkItemDataSvc
}

// ProjectDataSvc represents the interface for project data operations
type ProjectDataSvc interface {
	projectapi.ProjectDataSvc
	orgapi.ProjectDataSvc
	retroapi.ProjectDataSvc
	wikiapi.ProjectDataSvc
	pokerapi.ProjectDataSvc
	userapi.ProjectDataSvc
	storyboardapi.ProjectDataSvc
	IsProjectArchived(ctx context.Context, projectID string) (bool, error)
}

// HealthCheckDataSvc is declared beside its handlers
type HealthCheckDataSvc = ritualapi.HealthCheckDataSvc

type NotificationDataSvc interface {
	projectapi.NotificationDataSvc
	userapi.NotificationDataSvc
	NotifyAddedToTeam(ctx context.Context, teamID string, userID string) error
	NotifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) error
	NotifySupportTicketSubmitter(ctx context.Context, ticketID string, notificationType string, actorID string) (string, error)
	NotifyPublicLinkLocked(ctx context.Context, linkType string, id string, actorID string) (*thunderdome.PublicLinkNotice, error)
}

// OrganizationRoleDataSvc is declared beside its handlers
type OrganizationRoleDataSvc = orgapi.OrganizationRoleDataSvc

// UserTitleDataSvc is declared beside its handlers
type UserTitleDataSvc = orgapi.UserTitleDataSvc

// InviteCodeDataSvc is declared beside its handlers
type InviteCodeDataSvc = orgapi.InviteCodeDataSvc

// PublicLinkDataSvc is declared beside its handlers
type PublicLinkDataSvc = adminapi.PublicLinkDataSvc

// SessionLinkDataSvc is declared beside its handlers
type SessionLinkDataSvc = sessionlinkapi.DataSvc

// DiagramDataSvc is declared beside its handlers
type DiagramDataSvc = diagramapi.DiagramDataSvc

// RoadmapDataSvc is declared beside its handlers
type RoadmapDataSvc = projectapi.RoadmapDataSvc

// RiskDataSvc is declared beside its handlers
type RiskDataSvc = riskapi.RiskDataSvc

// SketchboardDataSvc is declared beside its handlers
type SketchboardDataSvc = sketchboardapi.SketchboardDataSvc

// OrganizationWebhookDataSvc is declared beside its handlers
type OrganizationWebhookDataSvc = orgapi.OrganizationWebhookDataSvc

type WikiDataSvc interface {
	wikiapi.WikiDataSvc
	AddComment(ctx context.Context, wikiID string, pageID string, userID string, html string, parentID string) error
}

// SkillDataSvc is declared beside its handlers
type SkillDataSvc = orgapi.SkillDataSvc

// CredentialDataSvc is declared beside its handlers
type CredentialDataSvc = orgapi.CredentialDataSvc

// DirectoryDataSvc is declared beside its handlers
type DirectoryDataSvc = orgapi.DirectoryDataSvc

// DigestDataSvc is declared beside its handlers
type DigestDataSvc = userapi.DigestDataSvc

// CatalogDataSvc is declared beside its handlers
type CatalogDataSvc = projectapi.CatalogDataSvc

// AgreementDataSvc is declared beside its handlers
type AgreementDataSvc = ritualapi.AgreementDataSvc

// AvailabilityDataSvc is declared beside its handlers
type AvailabilityDataSvc = availabilityapi.AvailabilityDataSvc

// GrowthDataSvc is declared beside its handlers
type GrowthDataSvc = reviews.GrowthDataSvc

// CompetencyDataSvc is declared beside its handlers
type CompetencyDataSvc = reviews.CompetencyDataSvc

// OneOnOneDataSvc is declared beside its handlers
type OneOnOneDataSvc = reviews.OneOnOneDataSvc

// GoalDataSvc is declared beside its handlers
type GoalDataSvc = strategy.GoalDataSvc

// ObjectiveDataSvc is declared beside its handlers
type ObjectiveDataSvc = strategy.ObjectiveDataSvc

// OnboardingDataSvc is declared beside its handlers
type OnboardingDataSvc = orgapi.OnboardingDataSvc

// FeedbackDataSvc is declared beside its handlers
type FeedbackDataSvc = feedbackapi.FeedbackDataSvc

// InitiativeDataSvc is declared beside its handlers
type InitiativeDataSvc = strategy.InitiativeDataSvc

// PasskeyLoginSealer is declared beside the passkey handlers
type PasskeyLoginSealer = authapi.PasskeyLoginSealer
