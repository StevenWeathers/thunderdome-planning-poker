package http

import (
	"context"
	"io"
	"net/http"
	"net/netip"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/webhook/subscription"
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
	contextKeyDelegatedUser   = web.ContextKeyDelegatedUser
	contextKeyInviteByCode    = web.ContextKeyInviteByCode
	contextKeyUserTeamRoles   = web.ContextKeyUserTeamRoles
	contextKeyOrgRole         = web.ContextKeyOrgRole
	contextKeyDepartmentRole  = web.ContextKeyDepartmentRole
	contextKeyUserProjectRole = web.ContextKeyUserProjectRole
	// contextKeySSOOrganizationID is the organization whose SSO the session or API key in use came through
	contextKeySSOOrganizationID = web.ContextKeySSOOrganizationID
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
	// Whether email is sent, which confirming an email an identity provider didn't verify needs
	SMTPEnabled bool
	// Feature flag for Poker Planning
	FeaturePoker bool
	// Feature flag for Retrospectives
	FeatureRetro bool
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
	AttachmentMaxBytes           int64
	ProjectAttachmentsMaxBytes   int64

	// FeatureProjectWebhooks lets projects have outbound webhooks
	FeatureProjectWebhooks bool
	// FeatureWiki gives projects a wiki
	FeatureWiki bool
	// FeatureStoryboardPublicLinks lets facilitators give storyboards links that are read without signing in
	FeatureStoryboardPublicLinks bool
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

type Service struct {
	// WsCluster shares websocket rooms and claims with the other nodes, none when this is the only one
	WsCluster *wshub.Cluster
	// WikiLiveStore keeps the changes of the wiki pages being written for every node, none when this is the only one
	WikiLiveStore wikilive.Store
	// userSockets and teamSockets revoke websocket access, set by New
	userSockets []socketRevoker
	teamSockets []membershipRevoker
	// projectLive tells those looking at a project when it changes, set by New
	projectLive projectBroadcaster
	// projectDrags holds the work items people are dragging, set by New
	projectDrags projectDragLocks
	// wikiLive relays what people writing a wiki page together type, set by New when there are wikis
	wikiLive wikiLiveSvc
	// outbound calls other tools, set by New
	outbound *http.Client
	// passkeyLoginLimiter bounds the public requests that start a passkey login, set by New
	passkeyLoginLimiter *ipLimiter
	// reauthLimiter bounds password guesses made with a session to add a passkey or remove 2FA, by user, set by New
	reauthLimiter *ipLimiter
	// passwordChangeLimiter bounds guesses of the current password made with a session, by user, set by New
	passwordChangeLimiter *ipLimiter
	// wikiSiteExportLimiter bounds how often a person renders a wiki as a static site, by user, set by New
	wikiSiteExportLimiter *ipLimiter
	// verifyResendLimiter bounds the public requests for a verification email, by client address, set by New
	verifyResendLimiter *ipLimiter
	// orgSSOPublicLimiter bounds the public requests of organization SSO sign ins, by client address, set by New
	orgSSOPublicLimiter *ipLimiter
	// orgSSOAdminLimiter bounds the requests an organization admin makes the server send to an identity provider or
	// DNS, by user, set by New
	orgSSOAdminLimiter *ipLimiter
	// feedbackPostLimiter, feedbackVoteLimiter and feedbackReadLimiter bound what the public sends to feedback portals,
	// by client address, set by New
	feedbackPostLimiter    *ipLimiter
	feedbackVoteLimiter    *ipLimiter
	feedbackReadLimiter    *ipLimiter
	storyboardShareLimiter *ipLimiter
	// feedbackVoterLimiter counts votes by who casts them, feedbackDuplicates remembers what clients posted
	feedbackVoterLimiter *ipLimiter
	feedbackDuplicates   *duplicateGuard

	// OrgSSODataSvc stores organizations' SSO, nil when it is off
	OrgSSODataSvc OrgSSODataSvc
	// OrgSSOProviders discovers organizations' identity providers, made by New when not set
	OrgSSOProviders *orgsso.Providers
	// OrgSSOResolver looks up domains' verification records, net.DefaultResolver when not set
	OrgSSOResolver orgsso.TXTResolver

	// WebAuthn verifies passkey ceremonies, nil when passkeys are off
	WebAuthn *webauthn.WebAuthn
	// PasskeyLoginSealer signs a passkey login's state into the token the browser holds, set with WebAuthn
	PasskeyLoginSealer PasskeyLoginSealer

	Config        *Config
	Cookie        CookieManager
	UIConfig      thunderdome.UIConfig
	Handler       http.Handler
	Email         EmailService
	Logger        *otelzap.Logger
	UserDataSvc   UserDataSvc
	ApiKeyDataSvc APIKeyDataSvc

	// apps signed in with OAuth, mcpOAuthHTTPClient fetching their details is nil outside tests
	MCPOAuthDataSvc    thunderdome.MCPOAuthDataSvc
	mcpOAuth           *mcpoauth.Server
	mcpOAuthHTTPClient *http.Client

	AlertDataSvc               AlertDataSvc
	AuthDataSvc                AuthDataSvc
	PokerDataSvc               PokerDataSvc
	CheckinDataSvc             CheckinDataSvc
	RetroDataSvc               RetroDataSvc
	StoryboardDataSvc          StoryboardDataSvc
	TeamDataSvc                TeamDataSvc
	OrganizationDataSvc        OrganizationDataSvc
	AdminDataSvc               AdminDataSvc
	JiraDataSvc                JiraDataSvc
	IntegrationSvc             IntegrationSvc
	SubscriptionDataSvc        SubscriptionDataSvc
	RetroTemplateDataSvc       RetroTemplateDataSvc
	RetroTagDataSvc            RetroTagDataSvc
	UserTitleDataSvc           UserTitleDataSvc
	OrganizationRoleDataSvc    OrganizationRoleDataSvc
	DirectoryDataSvc           DirectoryDataSvc
	SkillDataSvc               SkillDataSvc
	CredentialDataSvc          CredentialDataSvc
	DigestDataSvc              DigestDataSvc
	AgreementDataSvc           AgreementDataSvc
	OnboardingDataSvc          OnboardingDataSvc
	ColorLegendTemplateDataSvc ColorLegendTemplateDataSvc
	PersonaTemplateDataSvc     PersonaTemplateDataSvc
	StoryboardTemplateDataSvc  StoryboardTemplateDataSvc
	SubscriptionSvc            *subscription.Service
	ProjectDataSvc             ProjectDataSvc
	WikiDataSvc                WikiDataSvc
	OrganizationWebhookDataSvc OrganizationWebhookDataSvc
	HealthCheckDataSvc         HealthCheckDataSvc
	NotificationDataSvc        NotificationDataSvc
	InviteCodeDataSvc          InviteCodeDataSvc
	WorkItemDataSvc            WorkItemDataSvc
	AvailabilityDataSvc        AvailabilityDataSvc
	RoadmapDataSvc             RoadmapDataSvc
	CatalogDataSvc             CatalogDataSvc
	ObjectiveDataSvc           ObjectiveDataSvc
	GoalDataSvc                GoalDataSvc
	GrowthDataSvc              GrowthDataSvc
	CompetencyDataSvc          CompetencyDataSvc
	OneOnOneDataSvc            OneOnOneDataSvc
	InitiativeDataSvc          InitiativeDataSvc
	FeedbackDataSvc            FeedbackDataSvc
	// EntityLogoDataSvc keeps the logos of projects, teams, organizations and departments
	EntityLogoDataSvc EntityLogoDataSvc
	// ScopeFeatureDataSvc keeps the features organizations, departments and teams hide
	ScopeFeatureDataSvc ScopeFeatureDataSvc
	// ShoutoutDataSvc keeps shoutouts and their feed
	ShoutoutDataSvc ShoutoutDataSvc
	// ReviewTemplateDataSvc keeps the question templates reviews are written from
	ReviewTemplateDataSvc ReviewTemplateDataSvc
	// ReviewCycleDataSvc keeps review cycles and who reviews whom in them
	ReviewCycleDataSvc ReviewCycleDataSvc
	// PrivateFeedbackDataSvc keeps the notes people send each other
	PrivateFeedbackDataSvc PrivateFeedbackDataSvc
}

// standardJsonResponse structure used for all restful APIs response body. It and pagination keep their names
// here for the Swagger annotations.
type standardJsonResponse web.Response

// pagination meta structure for query result pagination
type pagination web.Pagination

type CookieManager interface {
	CreateUserCookie(w http.ResponseWriter, userID string) error
	CreateSessionCookie(w http.ResponseWriter, sessionID string) error
	CreateUserUICookie(w http.ResponseWriter, userUiCookie thunderdome.UserUICookie) error
	ClearUserCookies(w http.ResponseWriter)
	ValidateUserCookie(w http.ResponseWriter, r *http.Request) (string, error)
	ValidateSessionCookie(w http.ResponseWriter, r *http.Request) (string, error)
	CreateCookie(w http.ResponseWriter, cookieName string, value string, maxAge int) error
	GetCookie(w http.ResponseWriter, r *http.Request, cookieName string) (string, error)
	DeleteCookie(w http.ResponseWriter, cookieName string)
	CreateAuthStateCookie(w http.ResponseWriter, state string) error
	ValidateAuthStateCookie(w http.ResponseWriter, r *http.Request, state string) error
	DeleteAuthStateCookie(w http.ResponseWriter) error
}

type AdminDataSvc interface {
	GetAppStats(ctx context.Context) (*thunderdome.ApplicationStats, error)
	ListSupportTickets(ctx context.Context, limit, offset int) ([]*thunderdome.SupportTicket, int, error)
	GetSupportTicketByID(ctx context.Context, ticketID string) (*thunderdome.SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, ticket *thunderdome.SupportTicket) error
	DeleteSupportTicket(ctx context.Context, ticketID string) error
	ListAdminUsers(ctx context.Context, limit int, offset int) ([]*thunderdome.User, int, error)
}

type AlertDataSvc interface {
	GetActiveAlerts(ctx context.Context) []any
	AlertsList(ctx context.Context, limit int, offset int) ([]*thunderdome.Alert, int, error)
	AlertsCreate(ctx context.Context, name string, alertType string, content string, active bool, allowDismiss bool, registeredOnly bool) error
	AlertsUpdate(ctx context.Context, alertID string, name string, alertType string, content string, active bool, allowDismiss bool, registeredOnly bool) error
	AlertDelete(ctx context.Context, alertID string) error
}

type APIKeyDataSvc interface {
	GenerateAPIKey(ctx context.Context, userID string, keyName string, ssoOrgID string) (*thunderdome.APIKey, error)
	GetUserAPIKeys(ctx context.Context, userID string) ([]*thunderdome.APIKey, error)
	GetAPIKeyUser(ctx context.Context, apiKey string) (*thunderdome.User, error)
	GetAPIKeys(ctx context.Context, limit int, offset int) []*thunderdome.UserAPIKey
	UpdateUserAPIKey(ctx context.Context, userID string, keyID string, active bool) ([]*thunderdome.APIKey, error)
	DeleteUserAPIKey(ctx context.Context, userID string, keyID string) ([]*thunderdome.APIKey, error)
}

type AuthDataSvc interface {
	AuthUser(ctx context.Context, email string, password string) (*thunderdome.User, *thunderdome.Credential, string, error)
	OauthCreateNonce(ctx context.Context) (string, error)
	OauthValidateNonce(ctx context.Context, nonceId string) error
	OauthAuthUser(ctx context.Context, provider string, sub string, email string, emailVerified bool, name string, pictureUrl string) (*thunderdome.User, string, error)
	OauthUpsertUser(ctx context.Context, provider string, sub string, email string, emailVerified bool, name string, pictureUrl string, requireVerifiedEmail bool) (*thunderdome.User, string, error)
	UserResetRequest(ctx context.Context, email string) (resetID string, userName string, resetErr error)
	UserResetPassword(ctx context.Context, resetID string, password string) (userName string, email string, resetErr error)
	UserUpdatePassword(ctx context.Context, userID string, currentPassword string, password string) (name string, email string, err error)
	UserVerifyRequest(ctx context.Context, userId string) (*thunderdome.User, string, error)
	VerifyUserAccount(ctx context.Context, verifyID string) error
	ResendVerification(ctx context.Context, email string) (*thunderdome.User, string, error)
	AdminVerifyUser(ctx context.Context, userID string) error
	MFASetupGenerate(email string) (string, string, error)
	MFASetupValidate(ctx context.Context, userID string, secret string, passcode string) error
	MFARemove(ctx context.Context, userID string) error
	MFATokenValidate(ctx context.Context, sessionId string, passcode string) error
	CheckMFAPasscode(ctx context.Context, userID string, passcode string) error
	CreateSession(ctx context.Context, userId string, enabled bool) (string, error)
	EnableSession(ctx context.Context, sessionId string) error
	GetSessionUserByID(ctx context.Context, sessionId string) (*thunderdome.User, error)
	DeleteSession(ctx context.Context, sessionId string) error
	CreateMagicLink(ctx context.Context, email string, includeGoogle bool) (*thunderdome.MagicLinkRequest, error)
	HasGoogleAccount(ctx context.Context, email string) (bool, error)
	CreateRegistrationMagicLink(ctx context.Context, userID string, email string) (string, error)
	AuthUserMagicLink(ctx context.Context, token string) (*thunderdome.User, *thunderdome.Credential, string, error)
	CreatePasskeyChallenge(ctx context.Context, userID string, sessionData []byte) (string, error)
	ConsumePasskeyChallenge(ctx context.Context, token string, userID string) ([]byte, error)
	UsePasskeyLoginChallenge(ctx context.Context, challenge string) error
	UserRecoverPassword(ctx context.Context, userID string, password string) (name string, email string, err error)
	GetUserPasskeys(ctx context.Context, userID string) ([]*thunderdome.Passkey, error)
	HasPasskeyAccount(ctx context.Context, userID string) (bool, error)
	ReauthUser(ctx context.Context, userID string, password string, passcode string) error
	DeleteUserSessionsExcept(ctx context.Context, userID string, keepSessionID string) error
	AddUserPasskey(ctx context.Context, userID string, name string, credentialID []byte, credential []byte) (*thunderdome.Passkey, error)
	DeleteUserPasskey(ctx context.Context, userID string, passkeyID string) error
	AuthUserPasskey(ctx context.Context, userID string, credentialID []byte, credential []byte) (*thunderdome.User, *thunderdome.Credential, string, error)
}

// OrgSSODataSvc stores organizations' single sign-on
type OrgSSODataSvc interface {
	GetConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOConfig, error)
	GetProviderConfig(ctx context.Context, orgID string) (*thunderdome.OrgSSOProviderConfig, error)
	SaveConfig(ctx context.Context, orgID string, actorID string, issuerURL string, clientID string, clientSecret string) (*thunderdome.OrgSSOConfig, error)
	DeleteConfig(ctx context.Context, orgID string, actorID string) ([]string, error)
	SetStatus(ctx context.Context, orgID string, actorID string, enabled bool, enforced bool, breakGlassID string, revokeKeys bool) ([]string, error)
	RecordTest(ctx context.Context, orgID string, actorID string, version int) error
	RevokeMemberAccess(ctx context.Context, orgID string, userID string, actorID string) (bool, error)
	Audit(ctx context.Context, orgID string, userID string, event string, detail map[string]string) error
	ListAudit(ctx context.Context, orgID string, limit int, offset int) ([]*thunderdome.OrgSSOAuditEvent, int, error)
	ListDomains(ctx context.Context, orgID string) ([]*thunderdome.OrgSSODomain, error)
	GetDomain(ctx context.Context, orgID string, domainID string) (*thunderdome.OrgSSODomain, string, error)
	AddDomain(ctx context.Context, orgID string, actorID string, domain string) (*thunderdome.OrgSSODomain, error)
	MarkDomainVerified(ctx context.Context, orgID string, domainID string, actorID string) ([]string, error)
	DeleteDomain(ctx context.Context, orgID string, domainID string, actorID string) error
	RouteEmail(ctx context.Context, email string) (*thunderdome.OrgSSORoute, error)
	LinkOptions(ctx context.Context, userID string) ([]*thunderdome.OrgSSOLinkOption, error)
	EmailHasIdentity(ctx context.Context, email string) (bool, error)
	CreateFlow(ctx context.Context, state string, flow thunderdome.OrgSSOFlow) error
	ConsumeFlow(ctx context.Context, state string) (*thunderdome.OrgSSOFlow, error)
	Login(ctx context.Context, orgID string, version int, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailboxConfirmed bool) (*thunderdome.User, string, bool, error)
	Link(ctx context.Context, orgID string, version int, userID string, a thunderdome.OrgSSOAssertion, emailConfirmed bool, mailbox string) error
	CreatePending(ctx context.Context, token string, browserSecret string, p thunderdome.OrgSSOPending) (bool, error)
	ConsumePending(ctx context.Context, token string, browserSecret string) (*thunderdome.OrgSSOPending, error)
	CreateLinkPass(ctx context.Context, token string, userID string, orgID string, mfaPending bool) (bool, error)
	GetLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error)
	ClearLinkPassMFA(ctx context.Context, token string) error
	ConsumeLinkPass(ctx context.Context, token string) (*thunderdome.OrgSSOLinkPass, error)
	CountUnlinked(ctx context.Context, orgID string) (int, error)
	ListOverview(ctx context.Context, limit int, offset int) ([]*thunderdome.OrgSSOOverview, int, error)
}

type CheckinDataSvc interface {
	CheckinList(ctx context.Context, teamID string, Date string) ([]*thunderdome.TeamCheckin, error)
	CheckinCreate(ctx context.Context, teamID string, userId string, checkinDate string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinUpdate(ctx context.Context, teamID string, userId string, checkinId string, yesterday string, today string, blockers string, discuss string, goalsMet bool, workItems *thunderdome.CheckinWorkItemRefs) error
	CheckinDelete(ctx context.Context, teamID string, userId string, checkinId string) error
	CheckinComment(ctx context.Context, teamID string, checkinId string, userId string, comment string, parentID string) error
	CheckinCommentReactionAdd(ctx context.Context, teamID string, commentID string, userID string, reaction string) error
	CheckinCommentReactionDelete(ctx context.Context, teamID string, userID string, reactionID string) error
	CheckinCommentEdit(ctx context.Context, teamID string, userId string, commentId string, comment string) error
	CheckinCommentDelete(ctx context.Context, teamID string, userId string, commentId string) error
	CheckinLastByUser(ctx context.Context, teamID string, userId string, date string) (*thunderdome.TeamCheckin, error)
	KudoList(ctx context.Context, teamID string, date string) ([]*thunderdome.TeamKudo, error)
	KudoGet(ctx context.Context, teamID string, kudoID string) (*thunderdome.TeamKudo, error)
	KudoCreate(ctx context.Context, teamID string, userID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoUpdate(ctx context.Context, teamID string, userID string, kudoID string, targetUserID string, kudosDate string, comment string) (*thunderdome.TeamKudo, error)
	KudoDelete(ctx context.Context, teamID string, userID string, kudoID string) error
	ParkingLotList(ctx context.Context, teamID string, history bool, limit int, offset int) ([]*thunderdome.ParkingLotItem, int, error)
	ParkingLotGet(ctx context.Context, teamID string, itemID string) (*thunderdome.ParkingLotItem, error)
	ParkingLotSummary(ctx context.Context, teamID string) (*thunderdome.ParkingLotSummary, error)
	ParkingLotCreate(ctx context.Context, teamID string, userID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotUpdate(ctx context.Context, teamID string, userID string, itemID string, in thunderdome.ParkingLotItemInput) (*thunderdome.ParkingLotItem, error)
	ParkingLotSetStatus(ctx context.Context, teamID string, userID string, itemID string, status string, resolution string) (*thunderdome.ParkingLotItem, error)
	ParkingLotDelete(ctx context.Context, teamID string, userID string, itemID string) error
}

type JiraDataSvc interface {
	FindInstancesByUserID(ctx context.Context, userId string) ([]thunderdome.JiraInstance, error)
	GetInstanceByID(ctx context.Context, instanceId string) (thunderdome.JiraInstance, error)
	CreateInstance(ctx context.Context, userId string, host string, clientMail string, accessToken string, jiraDataCenter bool) (thunderdome.JiraInstance, error)
	UpdateInstance(ctx context.Context, userID string, instanceId string, host string, clientMail string, accessToken string) (thunderdome.JiraInstance, error)
	DeleteInstance(ctx context.Context, userID string, instanceId string) error
}

type OrganizationDataSvc interface {
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	OrganizationPathExists(ctx context.Context, orgID string, departmentID string, teamID string) (bool, error)
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
	OrganizationListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserOrganization
	OrganizationCreate(ctx context.Context, userID string, orgName string, color string) (*thunderdome.Organization, error)
	OrganizationUpdate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Organization, error)
	OrganizationUserList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.OrganizationUser
	OrganizationAddUser(ctx context.Context, orgID string, userID string, Role string) (string, error)
	OrganizationSetUserDisabled(ctx context.Context, actorID string, orgID string, userID string, disabled bool) error
	DepartmentSetUserDisabled(ctx context.Context, actorID string, departmentID string, userID string, disabled bool) error
	OrganizationUpsertUser(ctx context.Context, orgID string, userID string, Role string) (string, error)
	OrganizationUpdateUser(ctx context.Context, orgID string, userID string, Role string, title *string, notes *string) (string, error)
	OrganizationRemoveUser(ctx context.Context, organizationID string, userID string) error
	OrganizationInviteUser(ctx context.Context, orgID string, Email string, Role string) (string, error)
	OrganizationUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationDeleteUserInvite(ctx context.Context, orgID string, inviteID string) error
	OrganizationGetUserInvites(ctx context.Context, orgID string) ([]thunderdome.OrganizationUserInvite, error)
	OrganizationRenewUserInvite(ctx context.Context, orgID string, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.OrganizationUserInvite, error)
	OrganizationTeamList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Team
	OrganizationTeamListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Team
	OrganizationTeamCreate(ctx context.Context, orgID string, teamName string, color string) (*thunderdome.Team, error)
	OrganizationTeamUserRole(ctx context.Context, userID string, orgID string, teamID string) (string, string, error)
	OrganizationDelete(ctx context.Context, orgID string) error
	OrganizationList(ctx context.Context, limit int, offset int) []*thunderdome.Organization
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)
	GetOrganizationMetrics(ctx context.Context, organizationID string) (*thunderdome.OrganizationMetrics, error)
	OrganizationPlace(ctx context.Context, organizationID string, userID string) (*thunderdome.OrganizationPlace, error)

	DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error)
	DepartmentGetByID(ctx context.Context, departmentID string) (*thunderdome.Department, error)
	OrganizationDepartmentList(ctx context.Context, orgID string, limit int, offset int) []*thunderdome.Department
	OrganizationDepartmentListByUser(ctx context.Context, orgID string, userID string, limit int, offset int) []*thunderdome.Department
	DepartmentCreate(ctx context.Context, orgID string, orgName string, color string) (*thunderdome.Department, error)
	DepartmentUpdate(ctx context.Context, deptID string, deptName string, color string) (*thunderdome.Department, error)
	DepartmentTeamList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.Team
	DepartmentTeamListByUser(ctx context.Context, departmentID string, userID string, limit int, offset int) []*thunderdome.Team
	DepartmentTeamCreate(ctx context.Context, departmentID string, teamName string, color string) (*thunderdome.Team, error)
	DepartmentUserList(ctx context.Context, departmentID string, limit int, offset int) []*thunderdome.DepartmentUser
	DepartmentAddUser(ctx context.Context, departmentID string, userID string, Role string) (string, error)
	DepartmentUpsertUser(ctx context.Context, departmentID string, userID string, Role string) (string, error)
	DepartmentUpdateUser(ctx context.Context, departmentID string, userID string, Role string, title *string, notes *string) (string, error)
	DepartmentRemoveUser(ctx context.Context, departmentID string, userID string) error
	DepartmentTeamUserRole(ctx context.Context, userID string, orgID string, departmentID string, teamID string) (string, string, string, error)
	DepartmentDelete(ctx context.Context, departmentID string) error
	DepartmentInviteUser(ctx context.Context, deptID string, email string, role string) (string, error)
	DepartmentUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error)
	DepartmentDeleteUserInvite(ctx context.Context, departmentID string, inviteID string) error
	DepartmentGetUserInvites(ctx context.Context, deptID string) ([]thunderdome.DepartmentUserInvite, error)
	DepartmentRenewUserInvite(ctx context.Context, deptID string, inviteID string) (thunderdome.DepartmentUserInvite, error)
	DepartmentGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.DepartmentUserInvite, error)
}

type TeamDataSvc interface {
	ViewerSessionScope(ctx context.Context, sessionType thunderdome.SessionType, sessionID string,
		userID string) (*thunderdome.SessionScope, error)
	TeamUserRoleByUserID(ctx context.Context, userID string, teamID string) (string, error)
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
	TeamListByUser(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam
	TeamListByUserNonOrg(ctx context.Context, userID string, limit int, offset int) []*thunderdome.UserTeam
	TeamCreate(ctx context.Context, userID string, teamName string, color string) (*thunderdome.Team, error)
	TeamUpdate(ctx context.Context, teamID string, teamName string, color string) (*thunderdome.Team, error)
	TeamUpdateCheckinTimezone(ctx context.Context, teamID string, timezone string) error
	TeamAddUser(ctx context.Context, teamID string, userID string, role string) (string, error)
	TeamUserList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.TeamUser, int, error)
	TeamActiveUserList(ctx context.Context, teamID string, limit int) ([]*thunderdome.TeamUser, error)
	TeamUpdateUser(ctx context.Context, teamID string, userID string, role string, title *string, notes *string) (string, error)
	TeamSetUserDisabled(ctx context.Context, actorID string, teamID string, userID string, disabled bool) error
	TeamRemoveUser(ctx context.Context, teamID string, userID string) error
	TeamInviteUser(ctx context.Context, teamID string, Email string, role string) (string, error)
	TeamUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.TeamUserInvite, error)
	TeamDeleteUserInvite(ctx context.Context, teamID string, inviteID string) error
	TeamGetUserInvites(ctx context.Context, teamId string) ([]thunderdome.TeamUserInvite, error)
	TeamRenewUserInvite(ctx context.Context, teamID string, inviteID string) (thunderdome.TeamUserInvite, error)
	TeamGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.TeamUserInvite, error)
	TeamPokerList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Poker, int)
	TeamAddPoker(ctx context.Context, teamID string, pokerID string) error
	TeamRemovePoker(ctx context.Context, teamID string, pokerID string) error
	TeamDelete(ctx context.Context, teamID string) error
	TeamRetroList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Retro, int)
	TeamAddRetro(ctx context.Context, teamID string, retroID string) error
	TeamRemoveRetro(ctx context.Context, teamID string, retroID string) error
	TeamStoryboardList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.Storyboard, int)
	TeamAddStoryboard(ctx context.Context, teamID string, storyboardID string) error
	TeamRemoveStoryboard(ctx context.Context, teamID string, storyboardID string) error
	TeamList(ctx context.Context, limit int, offset int) ([]*thunderdome.Team, int)
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
	GetTeamMetrics(ctx context.Context, teamID string) (*thunderdome.TeamMetrics, error)
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}

// EntityLogoDataSvc keeps the logos of projects, teams, organizations and departments
type EntityLogoDataSvc interface {
	SetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string, logo thunderdome.EntityLogo) (int64, error)
	GetLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) (*thunderdome.EntityLogo, error)
	DeleteLogo(ctx context.Context, kind thunderdome.EntityLogoKind, ownerID string) error
}

// PrivateFeedbackDataSvc keeps private feedback and requests for it, and checks who may send and see them
type PrivateFeedbackDataSvc interface {
	PrivateFeedbackPeople(ctx context.Context, userID string) ([]*thunderdome.PrivateFeedbackUser, error)
	PrivateFeedbackSubjects(ctx context.Context, userID string) ([]*thunderdome.PrivateFeedbackSubject, error)
	PrivateFeedbackSend(ctx context.Context, userID string, recipientID string, message string, requestID string, share bool) (string, error)
	PrivateFeedbackList(ctx context.Context, userID string, box string, limit int, offset int) ([]*thunderdome.PrivateFeedback, int, error)
	PrivateFeedbackRead(ctx context.Context, userID string, feedbackID string) (*thunderdome.PrivateFeedback, error)
	PrivateFeedbackWithdraw(ctx context.Context, userID string, feedbackID string) error
	PrivateFeedbackRequestCreate(ctx context.Context, userID string, responderIDs []string, message string, aboutID string, organizationID string) error
	PrivateFeedbackRequests(ctx context.Context, userID string) (*thunderdome.PrivateFeedbackRequests, error)
	PrivateFeedbackRequestRemove(ctx context.Context, userID string, requestID string) error
}

// ShoutoutDataSvc keeps public praise, and checks who may see and change it
type ShoutoutDataSvc interface {
	ShoutoutAudiences(ctx context.Context, userID string) ([]*thunderdome.ShoutoutAudience, error)
	ShoutoutPeople(ctx context.Context, userID string, audienceType string, audienceID string) ([]*thunderdome.ShoutoutUser, error)
	ShoutoutFeed(ctx context.Context, userID string, audienceType string, audienceID string, valueID string, limit int, offset int) ([]*thunderdome.Shoutout, int, error)
	ShoutoutCreate(ctx context.Context, userID string, audienceType string, audienceID string, recipientIDs []string, message string, valueIDs []string) (string, error)
	CompanyValues(ctx context.Context, orgID string) ([]*thunderdome.CompanyValue, error)
	CompanyValueCreate(ctx context.Context, orgID string, name string) (*thunderdome.CompanyValue, error)
	CompanyValueUpdate(ctx context.Context, orgID string, valueID string, name string) error
	CompanyValueDelete(ctx context.Context, orgID string, valueID string) error
	ShoutoutDelete(ctx context.Context, userID string, shoutoutID string) error
	ShoutoutSetHidden(ctx context.Context, userID string, shoutoutID string, hidden bool) error
	ShoutoutReact(ctx context.Context, userID string, shoutoutID string, reaction string) error
	ShoutoutUnreact(ctx context.Context, userID string, shoutoutID string, reactionID string) error
}

// ReviewTemplateDataSvc keeps the review templates of organizations, departments and teams
type ReviewTemplateDataSvc interface {
	ReviewTemplates(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string) ([]*thunderdome.ReviewTemplate, error)
	ReviewTemplateCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, content thunderdome.ReviewTemplateContent) (string, error)
	ReviewTemplateUpdate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string, userID string, content thunderdome.ReviewTemplateContent) error
	ReviewTemplateDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, templateID string) error
}

// ReviewCycleDataSvc keeps review cycles, and checks who they may pair
type ReviewCycleDataSvc interface {
	ReviewCycles(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, readerID string) ([]*thunderdome.ReviewCycle, error)
	ReviewCycle(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, readerID string) (*thunderdome.ReviewCycleDetail, error)
	ReviewCycleCreate(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, userID string, settings thunderdome.ReviewCycleSettings, content thunderdome.ReviewTemplateContent, templateID string, templateVersion int) (string, error)
	ReviewCycleDelete(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error
	ReviewCycleAddPairings(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error
	ReviewCycleRemovePairing(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error
	ReviewParticipations(ctx context.Context, userID string) ([]*thunderdome.ReviewParticipation, error)
	ReviewCycleSetClosed(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, closed bool) error
	ReviewCycleReassign(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string, reviewerID string) error
	Review(ctx context.Context, userID string, pairingID string) (*thunderdome.ReviewForm, error)
	ReviewSave(ctx context.Context, userID string, pairingID string, answers thunderdome.ReviewAnswers, submit bool, revision int) (int, error)
	ReviewPeers(ctx context.Context, userID string, cycleID string) (*thunderdome.ReviewPeers, error)
	ReviewPeerName(ctx context.Context, userID string, cycleID string, peerID string) error
	ReviewPeersApprove(ctx context.Context, userID string, cycleID string, subjectID string, peerIDs []string) error
	ReviewPeerWithdraw(ctx context.Context, userID string, cycleID string, subjectID string, peerID string) error
	ReviewResultsList(ctx context.Context, userID string) ([]*thunderdome.ReviewResultCycle, error)
	ReviewExport(ctx context.Context, userID string) ([]*thunderdome.ReviewExport, error)
	ReviewRatings(ctx context.Context, readerID string, cycleID string) (*thunderdome.ReviewRatings, error)
	ReviewResults(ctx context.Context, readerID string, cycleID string, subjectID string) (*thunderdome.ReviewResults, error)
	ReviewShare(ctx context.Context, userID string, cycleID string, subjectID string) error
	ReviewAcknowledge(ctx context.Context, userID string, cycleID string, response string) error
	ReviewCycleRelease(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string) error
	ReviewCycleReopen(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, cycleID string, actorID string, pairingID string) error
	ProjectReviewParticipants(ctx context.Context, projectID string) (int, error)
	ProjectReviews(ctx context.Context, projectID string, readerID string) ([]*thunderdome.ReviewCycle, error)
	ProjectReview(ctx context.Context, projectID string, cycleID string, readerID string) (*thunderdome.ReviewCycleDetail, error)
	ProjectReviewCreate(ctx context.Context, projectID string, userID string, settings thunderdome.ReviewCycleSettings, anonymous bool, content thunderdome.ReviewTemplateContent, templateID string, templateVersion int) (string, error)
	ProjectReviewAddPairings(ctx context.Context, projectID string, cycleID string, actorID string, keys []thunderdome.ReviewPairingKey) error
	ReviewCycleSetHRReviewers(ctx context.Context, organizationID string, cycleID string, userIDs []string) error
}

// ScopeFeatureDataSvc keeps the features organizations, departments and teams hide
type ScopeFeatureDataSvc interface {
	GetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string) (thunderdome.ScopeFeatureSettings, error)
	SetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, hidden []string) error
}

type SubscriptionDataSvc interface {
	CheckActiveSubscriber(ctx context.Context, userID string) error
	GetSubscriptionByID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error)
	GetSubscriptionBySubscriptionID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error)
	GetActiveSubscriptionsByUserID(ctx context.Context, userID string) ([]thunderdome.Subscription, error)
	CreateSubscription(ctx context.Context, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
	UpdateSubscription(ctx context.Context, subscriptionID string, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
	GetSubscriptions(ctx context.Context, limit int, offset int) ([]thunderdome.Subscription, int, error)
	DeleteSubscription(ctx context.Context, subscriptionID string) error
	ProjectIsSubscribed(ctx context.Context, projectID string) (bool, error)
}

type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	GetGuestUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	GetUserByEmail(ctx context.Context, email string) (*thunderdome.User, error)
	GetRegisteredUsers(ctx context.Context, limit int, offset int) ([]*thunderdome.User, int, error)
	SearchRegisteredUsersByEmail(ctx context.Context, email string, limit int, offset int) ([]*thunderdome.User, int, error)
	CreateUser(ctx context.Context, userName string, email string, userPassword string) (newUser *thunderdome.User, verifyID string, registerErr error)
	CreateUserGuest(ctx context.Context, userName string) (*thunderdome.User, error)
	CreateUserRegistered(ctx context.Context, userName string, email string, userPassword string, activeuserID string) (newUser *thunderdome.User, verifyID string, registerErr error)
	UpdateUserAccount(ctx context.Context, userID string, userName string, email string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	UpdateUserProfile(ctx context.Context, userID string, userName string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	UpdateUserProfileLdap(ctx context.Context, userID string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	SetUserAvatar(ctx context.Context, userID string, avatar thunderdome.UserAvatar) (string, error)
	SetSingleKeyShortcutsDisabled(ctx context.Context, userID string, disabled bool) error
	GetUserAvatar(ctx context.Context, userID string) (*thunderdome.UserAvatar, error)
	DeleteUserAvatar(ctx context.Context, userID string) error
	PromoteUser(ctx context.Context, userID string) error
	DemoteUser(ctx context.Context, userID string) error
	DisableUser(ctx context.Context, userID string) error
	EnableUser(ctx context.Context, userID string) error
	DeleteUser(ctx context.Context, userID string) error
	CleanGuests(ctx context.Context, daysOld int) error
	GetActiveCountries(ctx context.Context) ([]string, error)
	GetUserCredentialByUserID(ctx context.Context, userID string) (*thunderdome.Credential, error)
	RequestEmailChange(ctx context.Context, userId string) (string, error)
	StartNewEmailVerification(ctx context.Context, userID string, changeID string, newEmail string) (string, error)
	ConfirmEmailChange(ctx context.Context, userID string, token string) (string, error)
	CreateSupportTicket(ctx context.Context, userId, fullName, email, inquiry string) (thunderdome.SupportTicket, error)
}

type PokerDataSvc interface {
	// GetImportedImage returns an image copied into a game
	GetImportedImage(ctx context.Context, pokerID string, imageID string) (*thunderdome.ProjectImage, error)
	// CreateGame creates a new poker game
	CreateGame(ctx context.Context, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// TeamCreateGame creates a new poker game for a team
	TeamCreateGame(ctx context.Context, teamID string, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// CopyGame creates a game for the user from an existing one, with its stories without points or all of them
	CopyGame(ctx context.Context, sourceID string, userID string, name string, allStories bool) (*thunderdome.Poker, error)
	// UpdateGame updates an existing poker game
	UpdateGame(pokerID string, name string, pointValuesAllowed []string, autoFinishVoting bool, pointAverageRounding string, hideVoterIdentity bool, joinCode string, facilitatorCode string, teamID string, voteTimer thunderdome.PokerVoteTimer) error
	// OpenAsyncVoting opens an async poker game for voting from setup or review
	OpenAsyncVoting(ctx context.Context, pokerID string, deadline *time.Time) error
	// CloseAsyncVoting closes async voting and moves the game to review
	CloseAsyncVoting(ctx context.Context, pokerID string) error
	// UpdateVotingDeadline sets or removes the deadline of an async game that is voting
	UpdateVotingDeadline(ctx context.Context, pokerID string, deadline *time.Time) error
	// GetFacilitatorCode retrieves the facilitator code for a poker game
	GetFacilitatorCode(pokerID string) (string, error)
	// GetGameByID retrieves a poker game by its ID
	GetGameByID(pokerID string, userID string) (*thunderdome.Poker, error)
	// GetGamesByUser retrieves a list of poker games for a user
	GetGamesByUser(userID string, limit int, offset int) ([]*thunderdome.Poker, int, error)
	// ConfirmFacilitator confirms a user as a facilitator for a poker game
	ConfirmFacilitator(pokerID string, userID string) error
	// GetUserActiveStatus retrieves the active status of a user in a poker game
	GetUserActiveStatus(pokerID string, userID string) error
	// GetUsers retrieves a list of users in a poker game
	GetUsers(pokerID string) []*thunderdome.PokerUser
	// GetActiveUsers retrieves a list of active users in a poker game
	GetActiveUsers(pokerID string) []*thunderdome.PokerUser
	// AddUser adds a user to a poker game
	AddUser(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// RetreatUser sets a user as inactive in a poker game
	RetreatUser(pokerID string, userID string) []*thunderdome.PokerUser
	// AbandonGame sets a user as abandoned in a poker game
	AbandonGame(pokerID string, userID string) ([]*thunderdome.PokerUser, error)
	// AddFacilitator adds a facilitator to a poker game
	AddFacilitator(pokerID string, userID string) ([]string, error)
	// RemoveFacilitator removes a facilitator from a poker game
	RemoveFacilitator(pokerID string, userID string) ([]string, error)
	// ToggleSpectator toggles a user's spectator status in a poker game
	ToggleSpectator(pokerID string, userID string, spectator bool) ([]*thunderdome.PokerUser, error)
	// ConfirmTeamChange returns an error unless the user may move the game to the team
	ConfirmTeamChange(pokerID string, userID string, teamID string) error
	// DeleteGame deletes a poker game
	DeleteGame(pokerID string) error
	// AddFacilitatorsByEmail adds facilitators to a poker game by email
	AddFacilitatorsByEmail(ctx context.Context, pokerID string, facilitatorEmails []string) ([]string, error)
	// GetGames retrieves a list of poker games
	GetGames(limit int, offset int) ([]*thunderdome.Poker, int, error)
	// GetActiveGames retrieves a list of active poker games
	GetActiveGames(limit int, offset int) ([]*thunderdome.Poker, int, error)
	// PurgeOldGames purges poker games older than a specified number of days
	PurgeOldGames(ctx context.Context, daysOld int) error
	// GetStories retrieves a list of stories in a poker game
	GetStories(pokerID string, userID string) []*thunderdome.Story
	// CreateStory creates a new story in a poker game
	AddImportedStories(ctx context.Context, pokerID string, userID string, stories []thunderdome.ImportedStory) error
	CreateStory(pokerID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// ActivateStoryVoting activates voting for a story in a poker game
	ActivateStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// SetVote sets a user's vote for a story in a poker game
	SetVote(pokerID string, userID string, storyID string, voteValue string) (stories []*thunderdome.Story, allUsersVoted bool, err error)
	// SetVoteComment gives a user's vote on a story a reason, or clears it with an empty one
	SetVoteComment(pokerID string, userID string, storyID string, comment string) ([]*thunderdome.Story, error)
	// SetStoryNotes saves the discussion notes of a story
	SetStoryNotes(pokerID string, storyID string, notes string) ([]*thunderdome.Story, error)
	// SetStoryNeedsInfo marks a story as needing more information, with a note on what is missing
	SetStoryNeedsInfo(pokerID string, storyID string, needsInfo bool, note string) ([]*thunderdome.Story, error)
	// SetFinalRationale saves why a story was given its points
	SetFinalRationale(pokerID string, storyID string, rationale string) ([]*thunderdome.Story, error)
	// RetractVote retracts a user's vote for a story in a poker game
	RetractVote(pokerID string, userID string, storyID string) ([]*thunderdome.Story, error)
	// EndStoryVoting ends voting for a story in a poker game
	EndStoryVoting(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ExtendVoteTime gives live voting on the open story more time
	ExtendVoteTime(pokerID string, storyID string, seconds int) ([]*thunderdome.Story, error)
	// VoteTimeExpired reports whether voting on the story should now finish because its time ran out
	VoteTimeExpired(pokerID string, storyID string) (bool, error)
	// SkipStory skips a story in a poker game
	SkipStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// UpdateStory updates an existing story in a poker game
	UpdateStory(pokerID string, storyID string, name string, storyType string, referenceID string, link string, description string, acceptanceCriteria string, priority int32) ([]*thunderdome.Story, error)
	// DeleteStory deletes a story from a poker game
	DeleteStory(pokerID string, storyID string) ([]*thunderdome.Story, error)
	// ArrangeStory sets the position of the story relative to the story it's being placed before
	ArrangeStory(pokerID string, storyID string, beforeStoryID string) ([]*thunderdome.Story, error)
	// FinalizeStory finalizes the points for a story in a poker game
	FinalizeStory(pokerID string, storyID string, points string) ([]*thunderdome.Story, error)
	// GetEstimationScales retrieves a list of estimation scales
	GetEstimationScales(ctx context.Context, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetPublicEstimationScales retrieves a list of public estimation scales
	GetPublicEstimationScales(ctx context.Context, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// CreateEstimationScale creates a new estimation scale
	CreateEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// UpdateEstimationScale updates an existing estimation scale
	UpdateEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// DeleteEstimationScale deletes an estimation scale by its ID
	DeleteEstimationScale(ctx context.Context, scaleID string) error
	// GetDefaultEstimationScale retrieves the default estimation scale for an organization or team
	GetDefaultEstimationScale(ctx context.Context, organizationID, teamID string) (*thunderdome.EstimationScale, error)
	// GetDefaultPublicEstimationScale retrieves the default public estimation scale
	GetDefaultPublicEstimationScale(ctx context.Context) (*thunderdome.EstimationScale, error)
	// GetPublicEstimationScale retrieves a public estimation scale by its ID
	GetPublicEstimationScale(ctx context.Context, id string) (*thunderdome.EstimationScale, error)
	// GetOrganizationEstimationScales retrieves a list of estimation scales for an organization
	GetOrganizationEstimationScales(ctx context.Context, orgID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetTeamEstimationScales retrieves a list of estimation scales for a team
	GetTeamEstimationScales(ctx context.Context, teamID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetEstimationScale retrieves an estimation scale by its ID
	GetEstimationScale(ctx context.Context, scaleID string) (*thunderdome.EstimationScale, error)
	// DeleteOrganizationEstimationScale deletes an organization's estimation scale by its ID
	DeleteOrganizationEstimationScale(ctx context.Context, orgID string, scaleID string) error
	// DeleteTeamEstimationScale deletes a team's estimation scale by its ID
	DeleteTeamEstimationScale(ctx context.Context, teamID string, scaleID string) error
	// UpdateOrganizationEstimationScale updates an existing organization estimation scale
	UpdateOrganizationEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// UpdateTeamEstimationScale updates an existing team estimation scale
	UpdateTeamEstimationScale(ctx context.Context, scale *thunderdome.EstimationScale) (*thunderdome.EstimationScale, error)
	// GetSettingsByOrganization retrieves poker settings for an organization
	GetSettingsByOrganization(ctx context.Context, orgID string) (*thunderdome.PokerSettings, error)
	// GetSettingsByDepartment retrieves poker settings for a department
	GetSettingsByDepartment(ctx context.Context, deptID string) (*thunderdome.PokerSettings, error)
	// GetSettingsByTeam retrieves poker settings for a team
	GetSettingsByTeam(ctx context.Context, teamID string) (*thunderdome.PokerSettings, error)
	// CreateSettings creates poker settings for an organization or department or team
	CreateSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateSettings updates existing poker settings
	UpdateSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateOrganizationSettings updates existing organization poker settings
	UpdateOrganizationSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateDepartmentSettings updates existing department poker settings
	UpdateDepartmentSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// UpdateTeamSettings updates existing team poker settings
	UpdateTeamSettings(ctx context.Context, settings *thunderdome.PokerSettings) (*thunderdome.PokerSettings, error)
	// DeleteSettings deletes poker settings by its ID
	DeleteSettings(ctx context.Context, id string) error
	// GetSettingsByID retrieves poker settings by its ID
	GetSettingsByID(ctx context.Context, id string) (*thunderdome.PokerSettings, error)
	// EndGame ends a poker game with a specified reason
	EndGame(ctx context.Context, pokerID string, endReason string) (string, time.Time, error)
}

type RetroDataSvc interface {
	CreateRetro(ctx context.Context, ownerID, teamID string, retroName, joinCode, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, allowCumulativeVoting bool, hideVotesDuringVoting bool, skipPrimeDirective bool, templateID string, flow thunderdome.RetroFlowSettings) (*thunderdome.Retro, error)
	EditRetro(retroID string, retroName string, joinCode string, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, hideVotesDuringVoting bool, flow thunderdome.RetroFlowSettings) error
	RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error)
	RetroGetByUser(userID string, limit int, offset int) ([]*thunderdome.Retro, int, error)
	RetroConfirmFacilitator(retroID string, userID string) error
	RetroGetUsers(retroID string) []*thunderdome.RetroUser
	GetRetroMentionable(ctx context.Context, retroID string) ([]*thunderdome.RetroMentionable, error)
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
	GetRetroUserActiveStatus(retroID string, userID string) error
	GetRetros(limit int, offset int) ([]*thunderdome.Retro, int, error)
	GetActiveRetros(limit int, offset int) ([]*thunderdome.Retro, int, error)
	GetRetroFacilitatorCode(retroID string) (string, error)
	CleanRetros(ctx context.Context, daysOld int) error
	MarkUserReady(retroID string, userID string) ([]string, error)
	UnmarkUserReady(retroID string, userID string) ([]string, error)

	CreateRetroAction(retroID string, userID string, content string, dueDate string, groupID string, assigneeIDs []string) ([]*thunderdome.RetroAction, error)
	UpdateRetroAction(retroID string, actionID string, content string, completed bool, dueDate *string) (Actions []*thunderdome.RetroAction, DeleteError error)
	DeleteRetroAction(retroID string, userID string, actionID string) ([]*thunderdome.RetroAction, error)
	GetRetroActions(retroID string) []*thunderdome.RetroAction
	GetTeamRetroActions(teamID string, limit int, offset int, completed bool, excludeRetroID string) ([]*thunderdome.RetroAction, int, error)
	GetTeamRetroTrends(ctx context.Context, teamID string, limit int) (thunderdome.RetroTrends, error)
	GetTeamRetroFollowThrough(ctx context.Context, teamID string, query thunderdome.RetroFollowThroughQuery) (thunderdome.RetroFollowThrough, error)
	GetUserRetroActions(userID string, teamID string, limit int, offset int, completed bool) ([]*thunderdome.RetroAction, int, error)
	RetroActionCommentAdd(retroID string, actionID string, userID string, comment string, parentID string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentEdit(retroID string, actionID string, commentID string, userID string, comment string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentDelete(retroID string, actionID string, commentID string, userID string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentReactionAdd(retroID string, actionID string, commentID string, userID string, reaction string) ([]*thunderdome.RetroAction, error)
	RetroActionCommentReactionDelete(retroID string, actionID string, commentID string, reactionID string, userID string) ([]*thunderdome.RetroAction, error)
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

	GetSettingsByOrganization(ctx context.Context, orgID string) (*thunderdome.RetroSettings, error)
	GetSettingsByDepartment(ctx context.Context, deptID string) (*thunderdome.RetroSettings, error)
	GetSettingsByTeam(ctx context.Context, teamID string) (*thunderdome.RetroSettings, error)
	CreateSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateOrganizationSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateDepartmentSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	UpdateTeamSettings(ctx context.Context, settings *thunderdome.RetroSettings) (*thunderdome.RetroSettings, error)
	DeleteSettings(ctx context.Context, id string) error
	GetSettingsByID(ctx context.Context, id string) (*thunderdome.RetroSettings, error)
}

type RetroTemplateDataSvc interface {
	// GetPublicTemplates retrieves all public retro templates
	GetPublicTemplates(ctx context.Context) ([]*thunderdome.RetroTemplate, error)
	// GetTemplatesByOrganization retrieves all templates for a specific organization
	GetTemplatesByOrganization(ctx context.Context, organizationID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplatesByTeam retrieves all templates for a specific team
	GetTemplatesByTeam(ctx context.Context, teamID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplateByID retrieves a specific template by its ID
	GetTemplateByID(ctx context.Context, templateID string) (*thunderdome.RetroTemplate, error)
	// CreateTemplate creates a new retro template
	CreateTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// UpdateTemplate updates an existing retro template
	UpdateTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// DeleteTemplate deletes a retro template by its ID
	DeleteTemplate(ctx context.Context, templateID string) error
	// ListTemplates retrieves a paginated list of templates
	ListTemplates(ctx context.Context, limit int, offset int) ([]*thunderdome.RetroTemplate, int, error)
	// GetDefaultPublicTemplate retrieves the default public template
	GetDefaultPublicTemplate(ctx context.Context) (*thunderdome.RetroTemplate, error)
	// GetDefaultTeamTemplate retrieves the default template for a given team
	GetDefaultTeamTemplate(ctx context.Context, teamID string) (*thunderdome.RetroTemplate, error)
	// GetDefaultOrganizationTemplate retrieves the default template for a given organization
	GetDefaultOrganizationTemplate(ctx context.Context, organizationID string) (*thunderdome.RetroTemplate, error)
	// UpdateTeamTemplate updates an existing team retro template
	UpdateTeamTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// UpdateOrganizationTemplate updates an existing organization retro template
	UpdateOrganizationTemplate(ctx context.Context, template *thunderdome.RetroTemplate) error
	// DeleteOrganizationTemplate deletes an organization retro template by its ID
	DeleteOrganizationTemplate(ctx context.Context, orgID string, templateID string) error
	// DeleteTeamTemplate deletes a team retro template by its ID
	DeleteTeamTemplate(ctx context.Context, teamID string, templateID string) error
}

type RetroTagDataSvc interface {
	GetRetroTags(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.RetroTag, error)
	CreateRetroTag(ctx context.Context, tag *thunderdome.RetroTag) error
	UpdateRetroTag(ctx context.Context, tag *thunderdome.RetroTag) error
	DeleteRetroTag(ctx context.Context, organizationID string, teamID string, tagID string) error
}

// StoryboardTemplateDataSvc is the storyboard templates people start storyboards from
type StoryboardTemplateDataSvc interface {
	GetStoryboardTemplates(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.StoryboardTemplate, error)
	GetAvailableStoryboardTemplates(ctx context.Context, teamID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardTemplate, error)
	CreateStoryboardTemplateFromStoryboard(ctx context.Context, storyboardID string, template *thunderdome.StoryboardTemplate) error
	DeleteStoryboardTemplate(ctx context.Context, organizationID string, teamID string, templateID string) error
	ApplyStoryboardTemplate(ctx context.Context, storyboardID string, teamID string, templateID string, subscriptionsEnabled bool, useLegend bool) error
}

type PersonaTemplateDataSvc interface {
	GetPersonaTemplates(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.PersonaTemplate, error)
	GetStoryboardPersonaTemplates(ctx context.Context, storyboardID string, subscriptionsEnabled bool) ([]*thunderdome.PersonaTemplate, error)
	CreatePersonaTemplate(ctx context.Context, template *thunderdome.PersonaTemplate) error
	UpdatePersonaTemplate(ctx context.Context, template *thunderdome.PersonaTemplate) error
	DeletePersonaTemplate(ctx context.Context, organizationID string, teamID string, templateID string) error
}

type ColorLegendTemplateDataSvc interface {
	GetColorLegendTemplatesByOrganization(ctx context.Context, organizationID string) ([]*thunderdome.ColorLegendTemplate, error)
	GetColorLegendTemplatesByTeam(ctx context.Context, teamID string) ([]*thunderdome.ColorLegendTemplate, error)
	CreateColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	UpdateOrganizationColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	UpdateTeamColorLegendTemplate(ctx context.Context, template *thunderdome.ColorLegendTemplate) (*thunderdome.ColorLegendTemplate, error)
	DeleteOrganizationColorLegendTemplate(ctx context.Context, organizationID string, templateID string) error
	DeleteTeamColorLegendTemplate(ctx context.Context, teamID string, templateID string) error
}

type StoryboardDataSvc interface {
	GetStoryboardShare(ctx context.Context, storyboardID string) (string, error)
	CreateStoryboardShare(ctx context.Context, storyboardID string) (token string, replaced bool, err error)
	DeleteStoryboardShare(ctx context.Context, storyboardID string) (bool, error)
	GetSharedStoryboard(ctx context.Context, token string) (*thunderdome.SharedStoryboard, error)
	CreateStoryboard(ctx context.Context, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	TeamCreateStoryboard(ctx context.Context, TeamID string, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	EditStoryboard(storyboardID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID *string) error
	GetStoryboardEstimationScales(ctx context.Context, storyboardID string, subscriptionsEnabled bool) ([]*thunderdome.EstimationScale, error)
	ConfirmStoryboardEstimationScale(ctx context.Context, teamID string, organizationID string, scaleID string, subscriptionsEnabled bool) error
	GetStoryboardByID(storyboardID string, userID string) (*thunderdome.Storyboard, error)
	GetStoryboardsByUser(userID string, limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	ConfirmStoryboardFacilitator(storyboardID string, userID string) error
	GetStoryboardUsers(storyboardID string) []*thunderdome.StoryboardUser
	GetStoryboardPersonas(storyboardID string) []*thunderdome.StoryboardPersona
	GetStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	GetActiveStoryboards(limit int, offset int) ([]*thunderdome.Storyboard, int, error)
	AddUserToStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	RetreatStoryboardUser(storyboardID string, userID string) []*thunderdome.StoryboardUser
	GetStoryboardUserActiveStatus(storyboardID string, userID string) error
	CanUserAccessStoryboard(ctx context.Context, storyboardID string, userID string) (bool, error)
	AbandonStoryboard(storyboardID string, userID string) ([]*thunderdome.StoryboardUser, error)
	StoryboardFacilitatorAdd(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	StoryboardFacilitatorRemove(StoryboardId string, userID string) (*thunderdome.Storyboard, error)
	GetStoryboardFacilitatorCode(storyboardID string) (string, error)
	StoryboardReviseColorLegend(storyboardID string, userID string, colorLegend string) (*thunderdome.Storyboard, error)
	DeleteStoryboard(storyboardID string, userID string) error
	CleanStoryboards(ctx context.Context, daysOld int) error

	AddStoryboardPersona(storyboardID string, userID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	UpdateStoryboardPersona(storyboardID string, userID string, personaID string, name string, role string, description string) ([]*thunderdome.StoryboardPersona, error)
	DeleteStoryboardPersona(storyboardID string, userID string, personaID string) ([]*thunderdome.StoryboardPersona, error)
	AddStoryboardPersonasFromTemplate(ctx context.Context, storyboardID string, templateID string, subscriptionsEnabled bool) ([]*thunderdome.StoryboardPersona, error)

	CreateStoryboardGoal(storyboardID string, userID string, goalName string, defaultStoryColor *string, description string) (*thunderdome.StoryboardGoal, error)
	ReviseGoalName(storyboardID string, userID string, goalID string, goalName string, defaultStoryColor *string, description *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardGoal(storyboardID string, userID string, goalID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardGoal(storyboardID string, userID string, goalID string, placeBeforeID string) error
	GetStoryboardGoals(storyboardID string) []*thunderdome.StoryboardGoal
	AddStoriesToGame(ctx context.Context, storyboardID string, pokerID string, storyIDs []string, link string) (int, error)
	ApplyPokerEstimate(ctx context.Context, pokerStoryID string, points string) (string, error)

	CreateStoryboardColumn(storyboardID string, goalID string, userID string, columnName string, defaultStoryColor *string) (*thunderdome.StoryboardColumn, error)
	ReviseStoryboardColumn(storyboardID string, userID string, columnID string, columnName string, defaultStoryColor *string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumn(storyboardID string, userID string, columnID string) ([]*thunderdome.StoryboardGoal, error)
	DeleteStoryboardColumns(storyboardID string, userID string, columnIDs []string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaAdd(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	ColumnPersonaRemove(storyboardID string, columnID string, personaID string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardColumn(storyboardID string, userID string, columnID string, goalID string, placeBeforeID string) error

	CreateStoryboardStory(storyboardID string, goalID string, columnID string, userID string, storyColor *string) (*thunderdome.StoryboardStory, error)
	ReviseStoryName(storyboardID string, userID string, storyID string, storyName string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryContent(storyboardID string, userID string, storyID string, storyContent string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryColor(storyboardID string, userID string, storyID string, storyColor string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryPoints(storyboardID string, userID string, storyID string, points string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryClosed(storyboardID string, userID string, storyID string, closed bool) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryStatus(storyboardID string, userID string, storyID string, status string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryProjectStatus(ctx context.Context, storyboardID string, userID string, storyID string, statusID string) ([]*thunderdome.StoryboardGoal, error)
	ReviseStoryLink(storyboardID string, userID string, storyID string, link string) ([]*thunderdome.StoryboardGoal, error)
	MoveStoryboardStory(storyboardID string, userID string, storyID string, goalID string, columnID string, placeBefore string) ([]*thunderdome.StoryboardGoal, error)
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
	RecordStoryboardEvent(ctx context.Context, storyboardID string, userID string, eventType string, storyID string, subject string, detail string) error
	PruneStoryboardEvents(ctx context.Context, storyboardID string, days int) error
	StoryboardStoryName(ctx context.Context, storyboardID string, storyID string) string
	ArchiveStoryboardStories(ctx context.Context, storyboardID string, userID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	RestoreStoryboardStories(ctx context.Context, storyboardID string, storyIDs []string) ([]*thunderdome.StoryboardGoal, error)
	GetStoryboardEvents(ctx context.Context, storyboardID string, viewerID string, limit int, offset int) ([]*thunderdome.StoryboardEvent, error)
	GetStoryboardMentionable(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardMentionable, error)
	ImportStoryboardRows(ctx context.Context, storyboardID string, userID string, rows []thunderdome.StoryboardImportRow, dryRun bool) (*thunderdome.StoryboardImportResult, error)
	DuplicateStoryboard(ctx context.Context, sourceID string, ownerID string, name string, teamID string) (*thunderdome.Storyboard, error)
	GetStoryboardTransferTargets(ctx context.Context, userID string) ([]*thunderdome.StoryboardTransferTarget, error)
	TransferStoryboardStories(ctx context.Context, sourceID string, targetID string, goalID string, columnID string, storyIDs []string, move bool, userID string) (*thunderdome.StoryboardTransferResult, error)
	GetStoryboardArchive(ctx context.Context, storyboardID string, viewerID string) ([]*thunderdome.StoryboardArchivedStory, error)
	CreateStoryboardSnapshot(ctx context.Context, storyboardID string, userID string, name string) (*thunderdome.StoryboardSnapshot, error)
	GetStoryboardSnapshots(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardSnapshot, error)
	DeleteStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) error
	RestoreStoryboardSnapshot(ctx context.Context, storyboardID string, snapshotID string) (string, error)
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
	StoryHiddenFrom(ctx context.Context, storyboardID string, storyID string, userID string) (bool, error)
	GetStoryboardReleases(ctx context.Context, storyboardID string) ([]*thunderdome.StoryboardRelease, error)
	CreateStoryboardRelease(ctx context.Context, storyboardID string, userID string, name string, description string, targetDate string) (*thunderdome.StoryboardRelease, error)
	ReviseStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, name string, description string, targetDate string) ([]*thunderdome.StoryboardRelease, error)
	DeleteStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string) ([]*thunderdome.StoryboardRelease, []*thunderdome.StoryboardGoal, error)
	MoveStoryboardRelease(ctx context.Context, storyboardID string, userID string, releaseID string, placeBeforeID string) ([]*thunderdome.StoryboardRelease, error)
	AssignStoryRelease(ctx context.Context, storyboardID string, userID string, storyID string, releaseID string) ([]*thunderdome.StoryboardGoal, error)
	GetStoryboardOwnership(ctx context.Context, storyboardID string) (string, string, error)
	AttachmentsAvailable() bool
	ListStoryAttachments(ctx context.Context, storyboardID string, storyID string) ([]*thunderdome.ItemAttachment, int64, error)
	CreateStoryAttachment(ctx context.Context, storyboardID string, storyID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteStoryAttachment(ctx context.Context, storyboardID string, storyID string, attachmentID string, userID string, isFacilitator bool) error
}

type EmailService interface {
	SendWelcome(userName string, userEmail string, verifyID string) error
	SendEmailVerification(userName string, userEmail string, verifyID string) error
	SendForgotPassword(userName string, userEmail string, resetID string) error
	SendPasswordReset(userName string, userEmail string) error
	SendPasswordUpdate(userName string, userEmail string) error
	SendPasskeyAdded(userName string, userEmail string, passkeyName string, addedAt time.Time) error
	SendPasskeyCloneWarning(userName string, userEmail string, passkeyName string) error
	SendMagicLink(userName string, userEmail string, token string) error
	SendOrgSSOConfirmation(userName string, userEmail string, organizationName string, token string) error
	SendOrgSSOLinkConfirmation(userName string, userEmail string, organizationName string, identityEmail string, token string) error
	SendMagicLinkNoAccount(userEmail string, allowRegistration bool) error
	SendRegistrationLink(userName string, userEmail string, token string) error
	SendMFALockout(userName string, userEmail string, minutes int, passwordLogin bool, magicLinkLogin bool) error
	SendMFARemoved(userName string, userEmail string, when time.Time) error
	SendDeleteConfirmation(userName string, userEmail string) error
	SendTeamInvite(TeamName string, userEmail string, code string) error
	SendProjectInvite(projectName string, userEmail string, code string) error
	SendProjectAdded(projectName string, userEmail string, projectID string) error
	SendOrganizationInvite(organizationName string, userEmail string, code string) error
	SendDepartmentInvite(organizationName string, departmentName string, userEmail string, code string) error
	// SendRetroOverview sends the retro overview (items, action items) email to attendees
	SendRetroOverview(retro *thunderdome.Retro, template *thunderdome.RetroTemplate, userName string, userEmail string) error
	SendEmailChangeRequest(userName string, userEmail string, changeId string) error
	SendEmailChangeConfirmation(userName string, userEmail string, newEmail string) error
	SendNewEmailVerification(userName string, newEmail string, token string) error
	SendNewTicketToAdmins(adminUser thunderdome.User, ticketID string) error
	SendHealthCheckInvite(userName string, userEmail string, teamName string, healthCheckName string, deadline time.Time, teamID string, healthCheckID string) error
}

// WorkItemDataSvc represents the interface for work items and the values they pick from
type WorkItemDataSvc interface {
	poker.WorkItemDataSvc
	CheckGameItems(ctx context.Context, projectID string, userID string, itemIDs []string) error

	GetItemLookups(ctx context.Context, scope thunderdome.ItemScope) (*thunderdome.ItemLookups, error)
	CreateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup) error
	UpdateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup) error
	DeleteItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, id string) error
	SetItemLookupHidden(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, id string, hidden bool) error

	GetItemWorkflows(ctx context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ItemWorkflow, error)
	SetItemWorkflow(ctx context.Context, scope thunderdome.ItemScope, workflow thunderdome.ItemWorkflow) error
	GetProjectItemWorkflows(ctx context.Context, projectID string) ([]*thunderdome.ItemWorkflow, error)

	ListProjectTemplates(ctx context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ProjectTemplate, error)
	CreateProjectTemplate(ctx context.Context, projectID string, userID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error)
	ReplaceProjectTemplate(ctx context.Context, projectID string, templateID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error)
	UpdateProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string, name string) (*thunderdome.ProjectTemplate, error)
	DeleteProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string) error
	CreateProjectFromTemplate(ctx context.Context, project *thunderdome.Project, templateID string, userID string, waiveSubscription bool) error

	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
	GetItemAssignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error)
	ListItems(ctx context.Context, projectID string, filter thunderdome.ItemFilter, limit int, offset int) ([]*thunderdome.Item, int, error)
	GetItem(ctx context.Context, projectID string, itemID string) (*thunderdome.Item, error)
	ExportItems(ctx context.Context, projectID string, itemIDs []string) ([]*thunderdome.ExportedItem, error)
	ExportProject(ctx context.Context, projectID string, w io.Writer) error
	CreateItem(ctx context.Context, projectID string, userID string, input thunderdome.ItemInput) (*thunderdome.Item, error)
	CreateItemForFeedbackPost(ctx context.Context, projectID string, postID string, userID string, input thunderdome.ItemInput) (string, error)
	UpdateItem(ctx context.Context, projectID string, itemID string, input thunderdome.ItemInput) (*thunderdome.Item, error)
	PatchItem(ctx context.Context, projectID string, itemID string, patch thunderdome.ItemPatch) (*thunderdome.Item, error)
	ChangeItems(ctx context.Context, projectID string, itemIDs []string, change thunderdome.ItemBulkChange) error
	GetWorkSummary(ctx context.Context, projectID string) (*thunderdome.ItemProgress, error)
	GetEpicTimeline(ctx context.Context, projectID string) (*thunderdome.EpicTimeline, error)
	DeleteItem(ctx context.Context, projectID string, itemID string, userID string, isAdmin bool) error
	RankItem(ctx context.Context, projectID string, itemID string, afterID string, beforeID string) error
	MoveItem(ctx context.Context, projectID string, itemID string, userID string, statusID string, afterID string, beforeID string) error
	ArchiveItem(ctx context.Context, projectID string, itemID string, userID string) error
	RestoreItem(ctx context.Context, projectID string, itemID string, userID string) error
	ListItemHistory(ctx context.Context, projectID string, itemID string, limit int, offset int) ([]*thunderdome.ItemHistoryEntry, int, error)

	ListItemRelations(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.ItemRelation, error)
	SearchItemRelationCandidates(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, search string) ([]*thunderdome.LinkedItem, error)
	AddItemRelation(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, relation string, otherID string) error
	RemoveItemRelation(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, relationID string) error
	ListBlockedItems(ctx context.Context, projectID string) ([]string, error)
	GetTraceability(ctx context.Context, projectID string, releaseID string, viewer thunderdome.ItemViewer) (*thunderdome.Traceability, error)
	GetItemIncident(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) (*thunderdome.Incident, error)
	UpdateItemIncident(ctx context.Context, projectID string, itemID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.IncidentInput) (*thunderdome.Incident, error)
	ListIncidentServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) ([]thunderdome.IncidentService, error)
	ListIncidentRunbooks(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]thunderdome.IncidentRunbook, error)
	ListIncidentEvents(ctx context.Context, projectID string, itemID string) ([]*thunderdome.IncidentEvent, error)
	AddIncidentEvent(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.IncidentEventInput) (*thunderdome.IncidentEvent, error)
	UpdateIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string, patch thunderdome.IncidentEventPatch) (*thunderdome.IncidentEvent, error)
	DeleteIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string) error
	ListIncidentActions(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.IncidentAction, error)
	CreateIncidentAction(ctx context.Context, projectID string, itemID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.IncidentActionInput) (*thunderdome.IncidentAction, error)
	GetIncidentReport(ctx context.Context, projectID string, days int, viewer thunderdome.ItemViewer) (*thunderdome.IncidentReport, error)
	ListItemBlockers(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) (map[string][]*thunderdome.LinkedItem, error)
	GetDependencyGraph(ctx context.Context, projectID string, scope thunderdome.DependencyScope, viewer thunderdome.ItemViewer) (*thunderdome.DependencyGraph, error)

	ListReleases(ctx context.Context, projectID string) ([]*thunderdome.Release, error)
	GetRelease(ctx context.Context, projectID string, releaseID string) (*thunderdome.Release, error)
	CreateRelease(ctx context.Context, projectID string, userID string, input thunderdome.ReleaseInput) (*thunderdome.Release, error)
	UpdateRelease(ctx context.Context, projectID string, releaseID string, input thunderdome.ReleaseInput) (*thunderdome.Release, error)
	DeleteRelease(ctx context.Context, projectID string, releaseID string, userID string) error
	ShipRelease(ctx context.Context, projectID string, releaseID string, userID string, unfinished string, targetID string) error
	ReopenRelease(ctx context.Context, projectID string, releaseID string) error
	SetItemsRelease(ctx context.Context, projectID string, userID string, itemIDs []string, releaseID string, includeChildren bool, isAdmin bool) error

	ListSprints(ctx context.Context, projectID string, teamID string) ([]*thunderdome.Sprint, error)
	GetSprint(ctx context.Context, projectID string, sprintID string) (*thunderdome.Sprint, error)
	CreateSprint(ctx context.Context, projectID string, userID string, input thunderdome.SprintInput) (*thunderdome.Sprint, error)
	UpdateSprint(ctx context.Context, projectID string, sprintID string, input thunderdome.SprintInput) (*thunderdome.Sprint, error)
	DeleteSprint(ctx context.Context, projectID string, sprintID string, userID string) error
	StartSprint(ctx context.Context, projectID string, sprintID string, startDate string, endDate string) error
	CompleteSprint(ctx context.Context, projectID string, sprintID string, userID string, unfinished string, targetID string) error
	DropSprint(ctx context.Context, projectID string, sprintID string, userID string, statusID string) ([]*thunderdome.SprintDropItem, error)
	GetSprintDropPreview(ctx context.Context, projectID string, sprintID string) (*thunderdome.SprintDropPreview, error)
	ListSprintReport(ctx context.Context, projectID string, sprintID string) ([]*thunderdome.SprintReportItem, error)
	ReopenSprint(ctx context.Context, projectID string, sprintID string, userID string) error
	GetSprintSkillGaps(ctx context.Context, projectID string, sprintID string, viewerID string, globalAdmin bool) (*thunderdome.SkillGaps, error)
	GetReleaseSkillGaps(ctx context.Context, projectID string, releaseID string, viewerID string, globalAdmin bool) (*thunderdome.SkillGaps, error)
	GetSprintCapacity(ctx context.Context, projectID string, sprintID string) (*thunderdome.SprintCapacity, error)
	GetWorkload(ctx context.Context, owner thunderdome.ProjectOwnerFilter, viewerID string, r *thunderdome.WorkloadRange) (*thunderdome.Workload, error)
	SetSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string, input thunderdome.SprintCapacityInput) error
	ClearSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string) error
	SetItemsSprint(ctx context.Context, projectID string, userID string, itemIDs []string, sprintID string, includeChildren bool, afterID string, beforeID string) error

	GetSprintBurndown(ctx context.Context, projectID string, sprintID string, offsetMinutes int) (*thunderdome.SprintBurndown, error)
	ListVelocity(ctx context.Context, projectID string, teamID string) ([]*thunderdome.SprintVelocity, error)
	ListCycleTimes(ctx context.Context, projectID string, filter thunderdome.ReportFilter) ([]*thunderdome.CycleTimeItem, error)
	GetCardAges(ctx context.Context, projectID string) (*thunderdome.CardAges, error)
	GetCumulativeFlow(ctx context.Context, projectID string, filter thunderdome.ReportFilter, offsetMinutes int) (*thunderdome.CumulativeFlow, error)
	GetForecast(ctx context.Context, projectID string, input thunderdome.ForecastInput) (*thunderdome.Forecast, error)
	GetCreatedResolved(ctx context.Context, projectID string, filter thunderdome.ReportFilter, offsetMinutes int) (*thunderdome.CreatedResolved, error)
	GetTechDebtReport(ctx context.Context, projectID string, filter thunderdome.TechDebtReportFilter) (*thunderdome.TechDebtReport, error)
	GetReleaseBurnup(ctx context.Context, projectID string, releaseID string, offsetMinutes int) (*thunderdome.ReleaseBurnup, error)
	ListTimesheet(ctx context.Context, projectID string, from time.Time, to time.Time, offsetMinutes int, userID string) (*thunderdome.Timesheet, error)

	ListWork(ctx context.Context, viewer thunderdome.ItemViewer, view string, includeDone bool, limit int, offset int) ([]*thunderdome.FoundItem, int, error)
	SearchItems(ctx context.Context, viewer thunderdome.ItemViewer, search string, limit int, offset int) ([]*thunderdome.ItemSearchResult, int, error)
	QueryItems(ctx context.Context, viewer thunderdome.ItemViewer, input thunderdome.CrossItemQuery, limit int, offset int) ([]*thunderdome.CrossItem, int, error)
	ListQueryViews(ctx context.Context, userID string) ([]*thunderdome.QueryView, error)
	CreateQueryView(ctx context.Context, userID string, input thunderdome.QueryViewInput) (*thunderdome.QueryView, error)
	UpdateQueryView(ctx context.Context, userID string, viewID string, input thunderdome.QueryViewInput) (*thunderdome.QueryView, error)
	DeleteQueryView(ctx context.Context, userID string, viewID string) error

	IsItemWatched(ctx context.Context, projectID string, itemID string, userID string) (bool, error)
	SetItemWatch(ctx context.Context, projectID string, itemID string, userID string, watching bool) error

	ListItemLabels(ctx context.Context, projectID string) ([]string, error)
	GetProjectItemSkillCatalog(ctx context.Context, projectID string) (*thunderdome.ItemSkillCatalog, error)
	GetItemSkillHolders(ctx context.Context, projectID string, itemID string, viewerID string, globalAdmin bool) ([]*thunderdome.ItemSkillHolder, error)
	ListProjectLabels(ctx context.Context, projectID string) ([]*thunderdome.ProjectLabel, error)
	CreateProjectLabel(ctx context.Context, projectID string, input thunderdome.ProjectLabelInput) (*thunderdome.ProjectLabel, error)
	UpdateProjectLabel(ctx context.Context, projectID string, labelID string, userID string, input thunderdome.ProjectLabelInput) (*thunderdome.ProjectLabel, error)
	DeleteProjectLabel(ctx context.Context, projectID string, labelID string, userID string) error
	MergeProjectLabels(ctx context.Context, projectID string, targetID string, sourceIDs []string, userID string) (*thunderdome.ProjectLabel, error)
	ListBoards(ctx context.Context, projectID string) ([]*thunderdome.Board, error)
	GetBoard(ctx context.Context, projectID string, boardID string) (*thunderdome.Board, error)
	CreateBoard(ctx context.Context, projectID string, input thunderdome.BoardInput) (*thunderdome.Board, error)
	UpdateBoard(ctx context.Context, projectID string, boardID string, input thunderdome.BoardInput) (*thunderdome.Board, error)
	SetDefaultBoard(ctx context.Context, projectID string, boardID string) error
	DeleteBoard(ctx context.Context, projectID string, boardID string) error
	GetBoardLimits(ctx context.Context, projectID string, boardID string) (thunderdome.BoardLimits, error)
	SetBoardLimits(ctx context.Context, projectID string, boardID string, limits thunderdome.BoardLimits) error
	GetBoardSettings(ctx context.Context, projectID string, boardID string) (thunderdome.BoardSettings, error)
	SetBoardSettings(ctx context.Context, projectID string, boardID string, settings thunderdome.BoardSettings) error
	GetProjectAutomation(ctx context.Context, projectID string) (thunderdome.ProjectAutomation, error)
	SetProjectAutomation(ctx context.Context, projectID string, automation thunderdome.ProjectAutomation) error
	GetItemApproval(ctx context.Context, projectID string, itemID string) (*thunderdome.ItemApproval, error)
	SetItemApproval(ctx context.Context, projectID string, itemID string, userID string, settings thunderdome.ItemApprovalSettings) error
	RequestItemApproval(ctx context.Context, projectID string, itemID string, userID string) error
	DecideItemApproval(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemApprovalDecisionInput) error
	SetRequirementApproval(ctx context.Context, projectID string, enabled bool) error
	ListItemViews(ctx context.Context, projectID string, userID string) ([]*thunderdome.ItemView, error)
	CreateItemView(ctx context.Context, projectID string, userID string, isAdmin bool, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error)
	UpdateItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error)
	DeleteItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string) error
	SearchItemReporters(ctx context.Context, projectID string, userID string, isAdmin bool, search string) ([]*thunderdome.ItemAssignee, error)

	CreateImage(ctx context.Context, projectID string, userID string, image thunderdome.ProjectImage,
		maxTotalBytes int64) (string, error)
	GetImage(ctx context.Context, projectID string, imageID string) (*thunderdome.ProjectImage, error)

	ListItemAttachments(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemAttachment, int64, error)
	CreateItemAttachment(ctx context.Context, projectID string, itemID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string, userID string, isAdmin bool) error

	CloneItem(ctx context.Context, projectID string, itemID string, userID string, title string) (*thunderdome.Item, error)
	PreviewItemMove(ctx context.Context, projectID string, itemID string, targetProjectID string) (*thunderdome.ItemMovePreview, error)
	MoveItemToProject(ctx context.Context, projectID string, itemID string, userID string, targetProjectID string, mapping thunderdome.ItemMoveMapping, allowCreate bool) (*thunderdome.Item, error)
	GetItemLocation(ctx context.Context, viewer thunderdome.ItemViewer, itemID string) (*thunderdome.ItemLocation, error)
	FindItemByKey(ctx context.Context, viewer thunderdome.ItemViewer, projectID string, key string) (*thunderdome.ItemLocation, error)
	GetLinkedItems(ctx context.Context, viewer thunderdome.ItemViewer, itemIDs []string) (map[string]*thunderdome.LinkedItem, error)
	CreateSessionWorkItem(ctx context.Context, projectID string, userID string, target thunderdome.IssueTarget, pathPrefix string) (*thunderdome.SessionWorkItem, error)
	SessionWorkItems(ctx context.Context, kind string, sessionID string, viewer thunderdome.ItemViewer) ([]*thunderdome.SessionWorkItem, error)
	UnlinkSessionWorkItem(ctx context.Context, target thunderdome.IssueTarget) error
	SetItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string) (*thunderdome.ItemFlag, error)
	ClearItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string) error
	ListOrganizationCustomFields(ctx context.Context, organizationID string) ([]*thunderdome.CustomField, error)
	CreateOrganizationCustomField(ctx context.Context, organizationID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateOrganizationCustomField(ctx context.Context, organizationID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteOrganizationCustomField(ctx context.Context, organizationID string, fieldID string) error
	ListTeamCustomFields(ctx context.Context, teamID string) ([]*thunderdome.CustomField, error)
	CreateTeamCustomField(ctx context.Context, teamID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateTeamCustomField(ctx context.Context, teamID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteTeamCustomField(ctx context.Context, teamID string, fieldID string) error
	GetProjectCustomFields(ctx context.Context, projectID string) ([]*thunderdome.CustomField, error)
	CreateProjectCustomField(ctx context.Context, projectID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateProjectCustomField(ctx context.Context, projectID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteProjectCustomField(ctx context.Context, projectID string, fieldID string) error
	SetItemCustomFields(ctx context.Context, projectID string, itemID string, userID string,
		values map[string]any) (map[string]any, error)

	ListItemWebLinks(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemWebLink, error)
	CreateItemWebLink(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemWebLinkInput) (*thunderdome.ItemWebLink, error)
	DeleteItemWebLink(ctx context.Context, projectID string, itemID string, webLinkID string, userID string) error

	ListItemChecklist(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemChecklistEntry, error)
	AddItemChecklistEntries(ctx context.Context, projectID string, itemID string, userID string, texts []string) ([]*thunderdome.ItemChecklistEntry, error)
	UpdateItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string, patch thunderdome.ItemChecklistEntryPatch) (*thunderdome.ItemChecklistEntry, error)
	DeleteItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string) error
	ConvertItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string) (*thunderdome.Item, error)
	ListItemAcceptanceCriteria(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemAcceptanceCriterion, error)
	AddItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemAcceptanceCriterionInput) (*thunderdome.ItemAcceptanceCriterion, error)
	UpdateItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string, userID string, patch thunderdome.ItemAcceptanceCriterionPatch) (*thunderdome.ItemAcceptanceCriterion, error)
	DeleteItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string, userID string) error

	GetProjectDefinition(ctx context.Context, projectID string) (*thunderdome.ProjectDefinition, error)
	CreateDefinitionCriterion(ctx context.Context, projectID string, userID string, input thunderdome.DefinitionCriterionInput) (*thunderdome.DefinitionCriterion, error)
	UpdateDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string, text string) (*thunderdome.DefinitionCriterion, error)
	DeleteDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string) error
	SetDefinitionRules(ctx context.Context, projectID string, rules []*thunderdome.DefinitionRule) error

	GetProjectScoring(ctx context.Context, projectID string) (*thunderdome.ScoringModel, error)
	SetProjectScoring(ctx context.Context, projectID string, input thunderdome.ScoringModelInput) (*thunderdome.ScoringModel, error)
	DeleteProjectScoring(ctx context.Context, projectID string) error
	RankItemsByScore(ctx context.Context, projectID string) (int, error)

	ListItemCodeLinks(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemCodeLink, error)
	RecordCodeEvent(ctx context.Context, projectID string, event thunderdome.CodeEvent) (thunderdome.CodeEventResult, error)
	GetCodeStatusRules(ctx context.Context, projectID string) (thunderdome.CodeStatusRules, error)
	SetCodeStatusRules(ctx context.Context, projectID string, rules thunderdome.CodeStatusRules) error
	GetCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error)
	RotateCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error)
	DeleteCodeWebhook(ctx context.Context, projectID string) error
	GetCodeWebhookSecret(ctx context.Context, projectID string) (string, error)
	ListItemTemplates(ctx context.Context, projectID string) ([]*thunderdome.ItemTemplate, error)
	CreateItemTemplate(ctx context.Context, projectID string, input thunderdome.ItemTemplateInput) (*thunderdome.ItemTemplate, error)
	UpdateItemTemplate(ctx context.Context, projectID string, templateID string, input thunderdome.ItemTemplateInput) (*thunderdome.ItemTemplate, error)
	DeleteItemTemplate(ctx context.Context, projectID string, templateID string) error
	SubmitItemForm(ctx context.Context, projectID string, templateID string, userID string, submission thunderdome.ItemFormSubmission) (*thunderdome.Item, error)
	ListProjectWebhooks(ctx context.Context, projectID string) ([]*thunderdome.ProjectWebhook, error)
	CreateProjectWebhook(ctx context.Context, projectID string, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateProjectWebhook(ctx context.Context, projectID string, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteProjectWebhook(ctx context.Context, projectID string, webhookID string) error
	RotateProjectWebhookSecret(ctx context.Context, projectID string, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingProjectWebhook(ctx context.Context, projectID string, webhookID string) error
	ListWebhookDeliveries(ctx context.Context, projectID string, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverWebhook(ctx context.Context, projectID string, webhookID string, deliveryID string) error

	ListItemComments(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemComment, error)
	CreateItemComment(ctx context.Context, projectID string, itemID string, userID string, parentID string, content string) (*thunderdome.ItemComment, error)
	UpdateItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, content string) (*thunderdome.ItemComment, error)
	DeleteItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, isAdmin bool) error
	ReactToItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, reaction string) error
	RemoveItemCommentReaction(ctx context.Context, projectID string, itemID string, commentID string, userID string, reactionID string) error

	ListItemWorklog(ctx context.Context, projectID string, itemID string) (*thunderdome.ItemWorklog, error)
	CreateItemWorklog(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemWorklogInput) (*thunderdome.ItemWorklogEntry, error)
	UpdateItemWorklog(ctx context.Context, projectID string, itemID string, entryID string, userID string, input thunderdome.ItemWorklogInput) (*thunderdome.ItemWorklogEntry, error)
	DeleteItemWorklog(ctx context.Context, projectID string, itemID string, entryID string, userID string, isAdmin bool) error
}

// ProjectDataSvc represents the interface for project data operations
type ProjectDataSvc interface {
	// Basic CRUD operations
	CreateProject(ctx context.Context, project *thunderdome.Project) error
	GetProjectByID(ctx context.Context, projectID string) (*thunderdome.Project, error)
	UpdateProject(ctx context.Context, project *thunderdome.Project) error
	DeleteProject(ctx context.Context, projectID string) error
	ListProjects(ctx context.Context, limit int, offset int) ([]*thunderdome.Project, int, error)
	// Status updates say how a project is going, the latest being its health. Those who follow them are told of each.
	ListProjectUpdates(ctx context.Context, projectID string) ([]*thunderdome.ProjectUpdate, error)
	CreateProjectUpdate(ctx context.Context, projectID string, userID string, input thunderdome.ProjectUpdateInput) (*thunderdome.ProjectUpdate, error)
	DeleteProjectUpdate(ctx context.Context, projectID string, updateID string) error
	IsProjectWatched(ctx context.Context, projectID string, userID string) (bool, error)
	SetProjectWatch(ctx context.Context, projectID string, userID string, watching bool) error
	IsProjectFavorite(ctx context.Context, projectID string, userID string) (bool, error)
	SetProjectFavorite(ctx context.Context, projectID string, userID string, favorite bool) error
	ProjectUpdateAudience(ctx context.Context, projectID string, admins bool) ([]string, error)
	// An archived project is read only, and left out of lists and the work across projects, until it is restored
	ArchiveProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string, userID string) error
	RestoreProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string) error
	IsProjectArchived(ctx context.Context, projectID string) (bool, error)

	// Member-related operations
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
	GetProjectScope(ctx context.Context, projectID string) (*thunderdome.ProjectScope, error)
	GetProjectContext(ctx context.Context, projectID string, userID string) (*thunderdome.ProjectContext, error)
	SetProjectFeatures(ctx context.Context, projectID string, disabled []string) error
	GetUserProjects(ctx context.Context, userID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.UserProject, int, error)
	GetProjectUsers(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.ProjectUser, int, error)
	ProjectAddUser(ctx context.Context, projectID string, userID string, role string) error
	ProjectUpdateUser(ctx context.Context, projectID string, userID string, role string) error
	ProjectRemoveUser(ctx context.Context, projectID string, userID string) error
	ProjectRefuseDisabled(ctx context.Context, projectID string, userID string, email string) error
	ProjectInviteUser(ctx context.Context, projectID string, email string, role string) (string, error)
	ProjectGetUserInvites(ctx context.Context, projectID string) ([]thunderdome.ProjectUserInvite, error)
	ProjectGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.ProjectUserInvite, error)
	ProjectUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.ProjectUserInvite, error)
	ProjectDeleteUserInvite(ctx context.Context, projectID string, inviteID string) error
	ProjectRenewUserInvite(ctx context.Context, projectID string, inviteID string) (thunderdome.ProjectUserInvite, error)

	GetLinkableSessions(ctx context.Context, kind thunderdome.ProjectSessionKind, projectID string, userID string, search string, limit int, offset int) ([]*thunderdome.ProjectSession, int, error)

	// Teams taking part in organization and department projects
	GetProjectTeams(ctx context.Context, projectID string, userID string) ([]*thunderdome.ProjectTeam, error)
	GetAvailableProjectTeams(ctx context.Context, projectID string) ([]*thunderdome.ProjectTeam, error)
	ProjectAddTeam(ctx context.Context, projectID string, teamID string) error
	ProjectRemoveTeam(ctx context.Context, projectID string, teamID string) error
	GetProjectAvailableUsers(ctx context.Context, projectID string) ([]*thunderdome.ProjectUser, error)

	// Organization-scoped operations
	GetProjectsByOrganization(ctx context.Context, organizationID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateOrganizationProject(ctx context.Context, project *thunderdome.Project) error
	DeleteOrganizationProject(ctx context.Context, orgID string, projectID string) error

	// Department-scoped operations
	GetProjectsByDepartment(ctx context.Context, departmentID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateDepartmentProject(ctx context.Context, project *thunderdome.Project) error
	DeleteDepartmentProject(ctx context.Context, deptID string, projectID string) error

	// Team-scoped operations
	GetProjectsByTeam(ctx context.Context, teamID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateTeamProject(ctx context.Context, project *thunderdome.Project) error
	DeleteTeamProject(ctx context.Context, teamID string, projectID string) error

	// Project associated Storyboards
	AssociateStoryboard(ctx context.Context, projectID string, storyboardID string) error
	ListStoryboards(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Storyboard, error)
	RemoveStoryboard(ctx context.Context, projectID string, storyboardID string) error

	// Project associated Retros
	AssociateRetro(ctx context.Context, projectID string, retroID string) error
	ListRetros(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Retro, error)
	RemoveRetro(ctx context.Context, projectID string, retroID string) error

	// Project associated Poker Games
	AssociatePoker(ctx context.Context, projectID string, pokerID string) error
	ListPokerGames(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Poker, error)
	RemovePokerGame(ctx context.Context, projectID string, pokerID string) error
}

type HealthCheckDataSvc interface {
	HealthCheckList(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.HealthCheck, int, error)
	HealthCheckGet(ctx context.Context, teamID string, healthCheckID string) (*thunderdome.HealthCheck, error)
	HealthCheckCreate(ctx context.Context, teamID string, templateID string, name string, deadline time.Time, createdBy string) (string, error)
	HealthCheckUpdate(ctx context.Context, teamID string, healthCheckID string, name string, deadline time.Time) error
	HealthCheckClose(ctx context.Context, teamID string, healthCheckID string) error
	HealthCheckDelete(ctx context.Context, teamID string, healthCheckID string) error
	HealthCheckResponseSubmit(ctx context.Context, teamID string, healthCheckID string, userID string, answers []*thunderdome.HealthCheckAnswer) error
	HealthCheckUserResponse(ctx context.Context, healthCheckID string, userID string) ([]*thunderdome.HealthCheckAnswer, error)
	HealthCheckResponses(ctx context.Context, healthCheckID string) ([][]*thunderdome.HealthCheckAnswer, error)
	HealthCheckPendingUsers(ctx context.Context, teamID string, healthCheckID string) ([]*thunderdome.HealthCheckParticipant, error)
	HealthCheckTemplateList(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.HealthCheckTemplate, error)
	HealthCheckTemplatesAvailable(ctx context.Context, teamID string) ([]*thunderdome.HealthCheckTemplate, error)
	HealthCheckTemplateCreate(ctx context.Context, template *thunderdome.HealthCheckTemplate) error
	HealthCheckTemplateUpdate(ctx context.Context, template *thunderdome.HealthCheckTemplate) error
	HealthCheckTemplateDelete(ctx context.Context, organizationID string, teamID string, templateID string) error
}

type NotificationDataSvc interface {
	GetUserNotifications(ctx context.Context, userID string, includeInvites bool, includeProjects bool) ([]*thunderdome.Notification, error)
	MarkNotificationsRead(ctx context.Context, userID string, notificationIDs []string) error
	MarkNotificationsUnread(ctx context.Context, userID string, notificationIDs []string) error
	DismissNotifications(ctx context.Context, userID string, notificationIDs []string) error
	NotifyAddedToTeam(ctx context.Context, teamID string, userID string) error
	NotifyNewSupportTicket(ctx context.Context, ticketID string) error
	NotifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) error
	NotifyRoadmapUpdate(ctx context.Context, roadmapID string, actorID string, health string, admins bool) error
	NotifyProjectUpdate(ctx context.Context, projectID string, actorID string, health string, userIDs []string) error
	GetItemEmailPreferences(ctx context.Context, userID string) (thunderdome.ItemEmailPreferences, error)
	SetItemEmailPreferences(ctx context.Context, userID string, prefs thunderdome.ItemEmailPreferences) error
}

type OrganizationRoleDataSvc interface {
	OrganizationRoleList(ctx context.Context, organizationID string, filter ...thunderdome.OrganizationRoleFilter) ([]*thunderdome.OrganizationRole, error)
	OrganizationRoleMerge(ctx context.Context, actorID string, role *thunderdome.OrganizationRole, preview bool) (*thunderdome.OrganizationRoleMergeResult, error)
	DepartmentUserRoleSet(ctx context.Context, actorID string, organizationID string, departmentID string, userID string, roleIDs []string) error
	OrganizationRoleCreate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error
	OrganizationRoleUpdate(ctx context.Context, actorID string, role *thunderdome.OrganizationRole) error
	OrganizationRoleDelete(ctx context.Context, actorID string, organizationID string, roleID string, replacementRoleID string, scope ...string) error
	OrganizationRoleReorder(ctx context.Context, actorID string, organizationID string, roleIDs []string) error
	OrganizationStructureSettings(ctx context.Context, organizationID string) (*thunderdome.OrganizationStructureSettings, error)
	OrganizationStructureSet(ctx context.Context, actorID string, organizationID string, settings thunderdome.OrganizationStructureSettings) error
	OrganizationReportingImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.OrganizationReportingRow, preview bool) (*thunderdome.OrganizationImportResult, error)
	OrganizationReportingExport(ctx context.Context, organizationID string) ([]string, []thunderdome.OrganizationReportingRow, error)
	OrganizationContactFieldList(ctx context.Context, organizationID string) ([]*thunderdome.ContactField, error)
	OrganizationContactFieldSave(ctx context.Context, field *thunderdome.ContactField) error
	OrganizationContactFieldDelete(ctx context.Context, organizationID string, fieldID string) error
	OrganizationContactFieldReorder(ctx context.Context, organizationID string, fieldIDs []string) error
	OrganizationMemberContacts(ctx context.Context, organizationID string, userID string, admin bool) (*thunderdome.MemberContacts, error)
	OrganizationMemberContactsSave(ctx context.Context, actorID string, organizationID string, userID string, admin bool, update thunderdome.MemberContactUpdate) error
	OrganizationReportingSuggestions(ctx context.Context, organizationID string) ([]*thunderdome.OrganizationReportingSuggestion, error)
	OrganizationStructureLog(ctx context.Context, organizationID string, viewerID string, admin bool) ([]*thunderdome.OrganizationStructureLogEntry, error)
	OrganizationReportingList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) ([]*thunderdome.OrganizationReportingLink, error)
	OrganizationReportingAdd(ctx context.Context, actorID string, organizationID string, userIDs []string, leadID string, roleID string, primary bool, scope ...string) error
	OrganizationReportingSetPrimary(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error
	OrganizationReportingSetReviewHistory(ctx context.Context, actorID string, organizationID string, linkID string, granted bool) error
	OrganizationReportingEnd(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error
	OrganizationUserRoleList(ctx context.Context, organizationID string, scope ...string) ([]*thunderdome.OrganizationUserRole, error)
	OrganizationUserRoleSet(ctx context.Context, actorID string, organizationID string, userID string, roleIDs []string, primaryRoleID string, fillTitle bool) error
}

type UserTitleDataSvc interface {
	UserTitleList(ctx context.Context, organizationID string, departmentID string, teamID string) ([]*thunderdome.UserTitle, error)
	UserTitleCreate(ctx context.Context, title *thunderdome.UserTitle) error
	UserTitleUpdate(ctx context.Context, title *thunderdome.UserTitle) error
	UserTitleDelete(ctx context.Context, organizationID string, titleID string) error
}

// InviteCodeDataSvc holds the codes in emailed invite links
type InviteCodeDataSvc interface {
	InviteCodeIssue(ctx context.Context, kind string, inviteID string) (string, error)
	InviteCodeResolve(ctx context.Context, kind string, code string) (string, error)
	InviteCodeVerifyEmail(ctx context.Context, userID string, email string) error
}

// RoadmapDataSvc represents the interface for roadmaps and their items
type RoadmapDataSvc interface {
	ListRoadmaps(ctx context.Context, scope thunderdome.RoadmapScope) ([]*thunderdome.Roadmap, error)
	GetRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (*thunderdome.Roadmap, error)
	CreateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, userID string, input thunderdome.RoadmapInput) (*thunderdome.Roadmap, error)
	UpdateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, input thunderdome.RoadmapInput) (*thunderdome.Roadmap, error)
	DeleteRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error
	ListRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, viewer thunderdome.ItemViewer) ([]*thunderdome.RoadmapItem, error)
	AddRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.RoadmapItemInput) (*thunderdome.RoadmapItem, error)
	RemoveRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, roadmapItemID string) error
	ReorderRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, ids []string) error
	ListRoadmapProjectIDs(ctx context.Context, roadmapID string) ([]string, error)
	ListRoadmapCandidates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, viewer thunderdome.ItemViewer, text string, limit int) ([]*thunderdome.RoadmapItem, error)
	RecordRoadmapEvent(ctx context.Context, roadmapID string, userID string, kind string, subject string) error
	IsRoadmapWatched(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string) (bool, error)
	SetRoadmapWatch(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, watching bool) error
	ListRoadmapEvents(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) ([]*thunderdome.RoadmapEvent, error)
	ListRoadmapUpdates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) ([]*thunderdome.RoadmapUpdate, error)
	CreateRoadmapUpdate(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, input thunderdome.RoadmapUpdateInput) (*thunderdome.RoadmapUpdate, error)
	GetRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (string, error)
	CreateRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (string, error)
	DeleteRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error
	GetSharedRoadmap(ctx context.Context, token string) (*thunderdome.SharedRoadmap, error)
	ListRoadmapViews(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string) ([]*thunderdome.RoadmapSavedView, error)
	CreateRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, input thunderdome.RoadmapSavedViewInput) (*thunderdome.RoadmapSavedView, error)
	DeleteRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, viewID string) error
}

type OrganizationWebhookDataSvc interface {
	ListOrganizationWebhooks(ctx context.Context, organizationID string) ([]*thunderdome.ProjectWebhook, error)
	CreateOrganizationWebhook(ctx context.Context, organizationID string, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateOrganizationWebhook(ctx context.Context, organizationID string, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error
	RotateOrganizationWebhookSecret(ctx context.Context, organizationID string, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingOrganizationWebhook(ctx context.Context, organizationID string, webhookID string) error
	ListOrganizationWebhookDeliveries(ctx context.Context, organizationID string, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverOrganizationWebhook(ctx context.Context, organizationID string, webhookID string, deliveryID string) error
}

type WikiDataSvc interface {
	// the outbound webhooks of a team, department or organization, which tell of what happens in its wiki
	ListWikiWebhooks(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.ProjectWebhook, error)
	CreateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error
	RotateWikiWebhookSecret(ctx context.Context, scope thunderdome.WikiScope, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error
	ListWikiWebhookDeliveries(ctx context.Context, scope thunderdome.WikiScope, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string, deliveryID string) error
	// WikiID gets the ID of the owner's wiki, empty when nothing has been written in it yet
	WikiID(ctx context.Context, scope thunderdome.WikiScope) (string, error)
	// EnsureWiki gets the ID of the owner's wiki, making it if there is none
	EnsureWiki(ctx context.Context, scope thunderdome.WikiScope) (string, error)
	// LinkedItems gets the work items a page names that the viewer can open, an empty viewer being a global admin
	LinkedItems(ctx context.Context, pageID string, viewerID string) ([]*thunderdome.WikiLinkedItem, error)
	// EmbeddedItems lists the work items a table in a page asks for that the viewer can open, ErrWikiEmbedProject when the
	// project it names is not one of the owner's or can't be opened
	EmbeddedItems(ctx context.Context, wikiID string, viewerID string, query thunderdome.WikiEmbedQuery,
	) ([]*thunderdome.WikiEmbeddedItem, error)
	// EmbedOptions lists the projects of the wiki's owner the viewer can open, and the names of what a project of them has
	// to filter a table by
	EmbedOptions(ctx context.Context, wikiID string, viewerID string, projectKey string,
	) (*thunderdome.WikiEmbedOptions, error)
	// ReportPages lists the pages of the wiki a properties report in a page asks for
	ReportPages(ctx context.Context, wikiID string, query thunderdome.WikiReportQuery,
	) ([]*thunderdome.WikiReportRow, error)
	GetPageShare(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiShare, error)
	CreatePageShare(ctx context.Context, wikiID string, pageID string, subpages bool) (string, error)
	DeletePageShare(ctx context.Context, wikiID string, pageID string) error
	// GetShareSettings and SetShareSettings are whether only admins may add pages under one whose public link covers its
	// sub pages
	GetShareSettings(ctx context.Context, wikiID string) (*thunderdome.WikiShareSettings, error)
	SetShareSettings(ctx context.Context, wikiID string, settings thunderdome.WikiShareSettings) error
	GetSharedPage(ctx context.Context, token string, pageID string) (*thunderdome.SharedWikiPage, error)
	ListComments(ctx context.Context, wikiID string, pageID string) ([]*thunderdome.WikiComment, error)
	AddComment(ctx context.Context, wikiID string, pageID string, userID string, html string, parentID string) error
	AddAnchoredComment(ctx context.Context, wikiID string, pageID string, userID string, html string, parentID string, anchor *thunderdome.WikiCommentAnchor) error
	ResolveComment(ctx context.Context, wikiID string, userID string, commentID string, resolved bool) error
	EditComment(ctx context.Context, wikiID string, userID string, commentID string, html string, moderator bool) error
	DeleteComment(ctx context.Context, wikiID string, userID string, commentID string, moderator bool) error
	AddCommentReaction(ctx context.Context, wikiID string, userID string, commentID string, reaction string) error
	DeleteCommentReaction(ctx context.Context, wikiID string, userID string, reactionID string) error
	ListTemplates(ctx context.Context, wikiID string) ([]*thunderdome.WikiTemplateSummary, error)
	GetTemplate(ctx context.Context, wikiID string, templateID string) (*thunderdome.WikiTemplate, error)
	CreateTemplate(ctx context.Context, wikiID string, pageID string, name string) (string, error)
	// UpdateTemplate changes a template to the name and body, rendered as a page's is
	UpdateTemplate(ctx context.Context, wikiID string, templateID string, name string, input thunderdome.WikiPageInput) error
	DeleteTemplate(ctx context.Context, wikiID string, templateID string) error
	// ListWatchedPages and SetPageWatch are the pages a person is told of changes to, with those under them when chosen
	ListWatchedPages(ctx context.Context, userID string, viewerID string) ([]*thunderdome.WikiPageWatchEntry, error)
	ListLabels(ctx context.Context, wikiID string) ([]*thunderdome.WikiLabel, error)
	CreateLabel(ctx context.Context, wikiID string, name string) (*thunderdome.WikiLabel, error)
	RenameLabel(ctx context.Context, wikiID string, labelID string, name string) error
	DeleteLabel(ctx context.Context, wikiID string, labelID string) error
	SetPageLabels(ctx context.Context, wikiID string, pageID string, labelIDs []string) error
	SetPageOwner(ctx context.Context, wikiID string, pageID string, ownerID string) error
	SetPageReviewDate(ctx context.Context, wikiID string, pageID string, date string) error
	// SetPageVerification marks a page as checked by the user for a number of days, 0 for no end, and
	// ClearPageVerification takes it away. VerifyReport lists the pages that are unverified, expired or soon to expire.
	SetPageVerification(ctx context.Context, wikiID string, pageID string, userID string, days int) error
	ClearPageVerification(ctx context.Context, wikiID string, pageID string) error
	GetVerifySettings(ctx context.Context, wikiID string) (*thunderdome.WikiVerifySettings, error)
	SetVerifySettings(ctx context.Context, wikiID string, settings thunderdome.WikiVerifySettings) error
	VerifyReport(ctx context.Context, wikiID string, status string, label string) ([]*thunderdome.WikiVerifyReportRow, error)
	// GetDecision, SetDecision and RemoveDecision are what makes a page a decision record, and DecisionLog lists them
	GetDecision(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiDecision, error)
	SetDecision(ctx context.Context, wikiID string, pageID string, input thunderdome.WikiDecisionInput) error
	RemoveDecision(ctx context.Context, wikiID string, pageID string) error
	DecisionLog(ctx context.Context, wikiID string, query thunderdome.WikiDecisionQuery) ([]*thunderdome.WikiDecisionRow, error)
	// GetRunbook, SetRunbook and RemoveRunbook are what makes a page a runbook, RunbookList lists them and RunbookServices
	// the services of the catalog they can be for
	GetRunbook(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiRunbook, error)
	SetRunbook(ctx context.Context, wikiID string, pageID string, userID string, input thunderdome.WikiRunbookInput) error
	RemoveRunbook(ctx context.Context, wikiID string, pageID string) error
	RunbookList(ctx context.Context, wikiID string, query thunderdome.WikiRunbookQuery) ([]*thunderdome.WikiRunbookRow, error)
	RunbookServices(ctx context.Context, wikiID string) ([]thunderdome.WikiRunbookService, error)
	// GetApproval gets who signs a page off and what they decided, SetApproval chooses them and the rule, RequestApproval
	// asks them and DecideApproval is a reviewer's answer on the version of the page they read
	GetApproval(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiApproval, error)
	SetApproval(ctx context.Context, wikiID string, pageID string, userID string, settings thunderdome.WikiApprovalSettings) error
	RequestApproval(ctx context.Context, wikiID string, pageID string, userID string) error
	DecideApproval(ctx context.Context, wikiID string, pageID string, userID string, input thunderdome.WikiApprovalDecisionInput) error
	SetPageWatch(ctx context.Context, userID string, viewerID string, pageID string, watch thunderdome.WikiPageWatch) error
	// ListQuestions and GetQuestion read the questions asked in a wiki that the person can read, and CreateQuestion,
	// UpdateQuestion, DeleteQuestion and SetQuestionClosed ask and change them. The answers are added, changed and
	// removed, voted for, chosen as the answer, and made a wiki page. SetQuestionWatch is whether a person is told of the
	// answers to a question.
	ListQuestions(ctx context.Context, wikiID string, userID string, params thunderdome.WikiQuestionParams,
	) ([]*thunderdome.WikiQuestionSummary, int, error)
	GetQuestion(ctx context.Context, wikiID string, questionID string, userID string) (*thunderdome.WikiQuestion, error)
	CreateQuestion(ctx context.Context, wikiID string, userID string, input thunderdome.WikiQuestionInput) (string, error)
	UpdateQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool,
		input thunderdome.WikiQuestionInput) error
	DeleteQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool) error
	SetQuestionClosed(ctx context.Context, wikiID string, questionID string, userID string, admin bool, closed bool) error
	AddAnswer(ctx context.Context, wikiID string, questionID string, userID string, html string) (string, error)
	EditAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool, html string) error
	DeleteAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool) error
	VoteAnswer(ctx context.Context, wikiID string, answerID string, userID string, vote bool) error
	AcceptAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string, admin bool) error
	PromoteAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string,
		target thunderdome.WikiPromoteTarget) (string, error)
	SetQuestionWatch(ctx context.Context, userID string, viewerID string, questionID string, watching bool) error
	ListFavoritePages(ctx context.Context, userID string, viewerID string) ([]*thunderdome.WikiPageLink, error)
	SetPageFavorite(ctx context.Context, userID string, viewerID string, pageID string, favorite bool) error
	SearchPages(ctx context.Context, viewerID string, params thunderdome.WikiSearchParams) (
		[]*thunderdome.WikiSearchResult, int, error)
	GetHome(ctx context.Context, wikiID string) (*thunderdome.WikiHome, error)
	// SetHomePage chooses the page a wiki opens on, none when the ID is empty
	SetHomePage(ctx context.Context, wikiID string, pageID string) error
	SetPagePinned(ctx context.Context, wikiID string, pageID string, userID string, pinned bool) error
	// RecordPageView notes that a person opened a page, and ListRecentPages lists those they opened last in a wiki
	RecordPageView(ctx context.Context, wikiID string, pageID string, userID string) error
	ListRecentPages(ctx context.Context, wikiID string, userID string) ([]*thunderdome.WikiRecentPage, error)
	SetPageDisplay(ctx context.Context, wikiID string, pageID string, display thunderdome.WikiPageDisplay) error
	PageLocation(ctx context.Context, pageID string) (*thunderdome.WikiItemPage, error)
	// ResolveLinks tells how links read to the viewer: open with a title, restricted or deleted. LinkTargets finds what
	// a link can be made to, of the kinds. BrokenLinks lists the links of a wiki's pages whose target is gone.
	ResolveLinks(ctx context.Context, refs []thunderdome.WikiLinkRef, viewerID string) ([]*thunderdome.WikiResolvedLink, error)
	LinkTargets(ctx context.Context, viewerID string, kinds []string, search string) ([]*thunderdome.WikiLinkTarget, error)
	BrokenLinks(ctx context.Context, wikiID string, limit int) ([]*thunderdome.WikiBrokenLink, error)
	// ItemPages gets the pages that name a work item, of those the viewer can read
	ItemPages(ctx context.Context, projectID string, itemID string, viewerID string) ([]*thunderdome.WikiItemPage, error)
	// Mentionable gets the people who can be mentioned in the wiki's pages: those who can read it
	Mentionable(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiMentionable, error)
	// RenderPage gets the HTML a page written this way would show, and what of its Markdown rich text couldn't hold
	RenderPage(input thunderdome.WikiPageInput) (string, []string, error)
	// ToMarkdown writes a rich text body as Markdown, and says what of it Markdown couldn't hold
	ToMarkdown(bodyHTML string) (string, []string, error)
	ListPages(ctx context.Context, wikiID string) ([]*thunderdome.WikiPageSummary, error)
	GetPage(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiPage, error)
	CreatePage(ctx context.Context, wikiID string, userID string, parentID *string, input thunderdome.WikiPageInput) (string, error)
	// ImportPages saves pages brought from another tool, each after the one it is under, all of them or none, under a
	// page of the wiki or at its top when under is nil
	ImportPages(ctx context.Context, wikiID string, userID string, under *string, pages []thunderdome.WikiImportPage) error
	UpdatePage(ctx context.Context, wikiID string, pageID string, userID string, version int, input thunderdome.WikiPageInput) error
	MovePage(ctx context.Context, wikiID string, pageID string, userID string, parentID *string, position int) error
	// ListChanges gets the wiki's pages by their last change, newest first, and how many there are with the filter
	ListChanges(ctx context.Context, wikiID string, filter thunderdome.WikiChangeFilter) ([]*thunderdome.WikiChange, int, error)
	ChangeAuthors(ctx context.Context, wikiID string, deleted bool) ([]*thunderdome.WikiChangeAuthor, error)
	// ExportFiles says what the images and files of the wiki with these IDs are, leaving out any that are gone
	ExportFiles(ctx context.Context, wikiID string, ids []string) ([]*thunderdome.WikiExportFile, error)
	// TransferTargets gets the owners above and below the wiki's owner, whose wikis a page can be sent to
	TransferTargets(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiTarget, error)
	// TransferPage copies a page, and those below it when asked, to another wiki, trashing them here with a move
	TransferPage(ctx context.Context, transfer thunderdome.WikiTransfer) (string, error)
	// ClonePage copies a page to just after it, with those below it when asked, and gets the copy's ID
	ClonePage(ctx context.Context, wikiID string, pageID string, userID string, title string, withChildren bool) (string, error)
	SetPageLook(ctx context.Context, wikiID string, pageID string, look thunderdome.WikiPageLook) error
	// GetPageRestriction gets who can read and change a page, which the context's viewer must be able to read
	GetPageRestriction(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiRestriction, error)
	// SetPageRestriction restricts who can read and change a page, for an admin or its owner
	SetPageRestriction(ctx context.Context, wikiID string, pageID string, userID string, admin bool,
		input thunderdome.WikiRestrictionInput) error
	DeletePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error
	ListVersions(ctx context.Context, wikiID string, pageID string, limit int, offset int) ([]*thunderdome.WikiPageVersionSummary, error)
	GetVersion(ctx context.Context, wikiID string, pageID string, version int) (*thunderdome.WikiPageVersion, error)
	ListTrash(ctx context.Context, wikiID string) ([]*thunderdome.WikiTrashedPage, error)
	RestorePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error
	PurgePage(ctx context.Context, wikiID string, pageID string) error
	CreateImage(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string, image thunderdome.ProjectImage, maxTotalBytes int64) (string, error)
	GetImage(ctx context.Context, wikiID string, imageID string) (*thunderdome.ProjectImage, error)
	// CreateAttachment stores a checked file in the owner's wiki, unless the files counting towards the same total
	// would then take up more than maxTotalBytes
	CreateAttachment(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (string, error)
	GetAttachment(ctx context.Context, wikiID string, fileID string) (*thunderdome.WikiAttachment, []byte, error)
}

// SkillDataSvc manages the skill catalogs of organizations
type SkillDataSvc interface {
	OrganizationSkillCatalog(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationSkillCatalog, error)
	OrganizationSkillSettingsSave(ctx context.Context, organizationID string, openCatalog bool) error
	OrganizationSkillCreate(ctx context.Context, organizationID string, userID string, globalAdmin bool, skill *thunderdome.OrganizationSkill) error
	OrganizationSkillUpdate(ctx context.Context, organizationID string, skillID string, name string, category string) error
	OrganizationSkillCategoryRename(ctx context.Context, organizationID string, from string, to string) error
	OrganizationSkillStatusSet(ctx context.Context, organizationID string, skillID string, from string, to string) error
	OrganizationSkillMerge(ctx context.Context, organizationID string, skillID string, intoID string) error
	OrganizationSkillReject(ctx context.Context, organizationID string, actorID string, skillID string) error
	OrganizationSkillStarterAdd(ctx context.Context, organizationID string) error
	OrganizationSkillGet(ctx context.Context, organizationID string, skillID string) (*thunderdome.OrganizationSkill, error)
	OrganizationSkillPeople(ctx context.Context, organizationID string, skillID string, learning bool, limit int, offset int) ([]*thunderdome.SkillPerson, int, error)
	MemberSkillSet(ctx context.Context, organizationID string, userID string, update thunderdome.MemberSkillUpdate) error
	MemberSkillRemove(ctx context.Context, organizationID string, actorID string, userID string, skillID string, globalAdmin bool) error
}

// CredentialDataSvc manages certifications and training records
type CredentialDataSvc interface {
	OrganizationCredentialList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) (*thunderdome.OrganizationCredentialList, error)
	OrganizationCredentialSave(ctx context.Context, organizationID string, credential *thunderdome.OrganizationCredential) error
	OrganizationCredentialDelete(ctx context.Context, organizationID string, credentialID string) error
	MemberCredentialAdd(ctx context.Context, organizationID string, actorID string, userID string, globalAdmin bool, input thunderdome.MemberCredentialInput) (string, error)
	MemberCredentialUpdate(ctx context.Context, organizationID string, userID string, recordID string, input thunderdome.MemberCredentialInput) error
	MemberCredentialDelete(ctx context.Context, organizationID string, actorID string, userID string, recordID string, globalAdmin bool) error
	MemberCredentialVerify(ctx context.Context, organizationID string, actorID string, userID string, recordID string, verified bool) error
	OrganizationCredentialsExpiring(ctx context.Context, organizationID string, status string, limit int, offset int) ([]*thunderdome.ExpiringCredential, int, error)
	OrganizationCredentialExport(ctx context.Context, organizationID string) ([]thunderdome.CredentialExportRow, error)
	OrganizationCredentialImport(ctx context.Context, actorID string, organizationID string, rows []thunderdome.CredentialImportRow, preview bool) (*thunderdome.ProfileImportResult, error)
	OrganizationSkillImport(ctx context.Context, organizationID string, rows []thunderdome.SkillImportRow, preview bool) (*thunderdome.ProfileImportResult, error)
}

// DirectoryDataSvc serves the people directory of teams, departments and organizations
type DirectoryDataSvc interface {
	DirectoryProfileGet(ctx context.Context, userID string) (*thunderdome.DirectoryProfile, error)
	DirectoryProfileSave(ctx context.Context, userID string, profile *thunderdome.DirectoryProfile) error
	DirectoryPage(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.DirectoryFilter) ([]*thunderdome.DirectoryEntry, int, error)
	DirectorySkills(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.DirectorySkillFilter) ([]*thunderdome.DirectorySkill, int, error)
	DirectorySkillMatrix(ctx context.Context, scope thunderdome.DirectoryScope, filter thunderdome.SkillMatrixFilter) (*thunderdome.SkillMatrix, error)
	DirectoryFilterOptions(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool) (*thunderdome.DirectoryFilterOptions, error)
	OrganizationTreeBranch(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, parent string, offset int) (*thunderdome.OrganizationTreeBranch, error)
	OrganizationTreePath(ctx context.Context, scope thunderdome.DirectoryScope, viewerID string, globalAdmin bool, userID string) ([]string, error)
	DirectoryProfileContext(ctx context.Context, userID string) (*thunderdome.DirectoryProfileContext, error)
	OrganizationProfileSettings(ctx context.Context, organizationID string, viewerID string) (*thunderdome.OrganizationProfileSettings, error)
	OrganizationProfileSettingsSave(ctx context.Context, organizationID string, enabled bool, reviewMonths int) error
	OrganizationProfileCompletion(ctx context.Context, organizationID string) (*thunderdome.OrganizationProfileCompletion, error)
	MemberProfileGet(ctx context.Context, organizationID string, userID string, viewerID string, globalAdmin bool) (*thunderdome.MemberProfile, error)
	MemberProfileSave(ctx context.Context, organizationID string, userID string, update thunderdome.MemberProfileUpdate) error
	MemberProfileCopyAccount(ctx context.Context, organizationID string, userID string) error
	MemberProfileStartDateSet(ctx context.Context, organizationID string, userID string, date string) error
	MemberProfileSectionRemove(ctx context.Context, organizationID string, actorID string, userID string, section string) error
}

// DigestDataSvc serves the digests of teams
type DigestDataSvc interface {
	DigestSettingGet(ctx context.Context, teamID string) (*thunderdome.DigestSetting, error)
	DigestSettingSave(ctx context.Context, teamID string, setting *thunderdome.DigestSetting) error
	DigestMemberGet(ctx context.Context, teamID string, userID string) (*thunderdome.DigestMember, error)
	DigestMemberSave(ctx context.Context, teamID string, userID string, frequency string) error
	DigestBuild(
		ctx context.Context, teamID string, userID string, since time.Time, until time.Time, withProjects bool,
	) (*thunderdome.TeamDigest, error)
}

// CatalogDataSvc represents the interface for the service catalogs of teams, departments and organizations
type CatalogDataSvc interface {
	ListServices(ctx context.Context, scope thunderdome.CatalogScope, filter thunderdome.CatalogFilter) ([]*thunderdome.CatalogService, error)
	GetService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, viewer thunderdome.ItemViewer) (*thunderdome.CatalogServiceDetail, error)
	CreateService(ctx context.Context, scope thunderdome.CatalogScope, userID string, input thunderdome.CatalogServiceInput) (*thunderdome.CatalogService, error)
	UpdateService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, input thunderdome.CatalogServiceInput) (*thunderdome.CatalogService, error)
	DeleteService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string) error
	ListCandidates(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, viewer thunderdome.ItemViewer, kind string, text string) ([]thunderdome.CatalogRelated, error)
	AddRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, userID string, viewer thunderdome.ItemViewer, kind string, targetID string) error
	RemoveRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, kind string, targetID string) error
	ListProjectServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) ([]*thunderdome.CatalogService, error)
}

// AgreementDataSvc represents the interface for the working agreements of teams
type AgreementDataSvc interface {
	AgreementGet(ctx context.Context, teamID string) (*thunderdome.TeamAgreement, error)
	AgreementVersions(ctx context.Context, teamID string, limit int, offset int) ([]*thunderdome.AgreementVersion, int, error)
	AgreementSave(ctx context.Context, teamID string, userID string, in thunderdome.AgreementInput) (*thunderdome.TeamAgreement, error)
	AgreementAcknowledge(ctx context.Context, teamID string, userID string, version int) error
	AgreementSetSettings(ctx context.Context, teamID string, settings thunderdome.AgreementSettings) error
	AgreementReview(ctx context.Context, teamID string, userID string) error
}

// AvailabilityDataSvc represents the interface for when people work, their time off and holidays
type AvailabilityDataSvc interface {
	ListTeamAvailability(ctx context.Context, teamID string) ([]*thunderdome.TeamMemberAvailability, error)
	SetTeamMemberAvailability(ctx context.Context, teamID string, userID string, input thunderdome.Availability) error
	ListTeamTimeOff(ctx context.Context, teamID string, from string, to string) ([]*thunderdome.TimeOff, error)
	CreateTeamTimeOff(ctx context.Context, teamID string, userID string, input thunderdome.TimeOffInput) (string, error)
	TeamTimeOffUser(ctx context.Context, teamID string, timeOffID string) (string, error)
	DeleteTeamTimeOff(ctx context.Context, teamID string, timeOffID string) error
	ListHolidays(ctx context.Context, scope availability.Scope) ([]*thunderdome.Holiday, error)
	CreateHoliday(ctx context.Context, scope availability.Scope, input thunderdome.HolidayInput) (*thunderdome.Holiday, error)
	DeleteHoliday(ctx context.Context, scope availability.Scope, holidayID string) error
}

// GrowthDataSvc keeps ratings and growth plans, deciding who sees and changes each
type GrowthDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.GrowthOrganization, error)
	People(ctx context.Context, readerID string, orgID string) ([]*thunderdome.GrowthPerson, error)
	Profile(ctx context.Context, readerID string, orgID string, userID string) (*thunderdome.GrowthProfile, error)
	Rate(ctx context.Context, actorID string, orgID string, userID string, competencyID string, level int) error
	AddAction(ctx context.Context, actorID string, orgID string, userID string,
		input thunderdome.GrowthActionInput) error
	SetActionDone(ctx context.Context, actorID string, orgID string, userID string, actionID string, done bool) error
	DeleteAction(ctx context.Context, actorID string, orgID string, userID string, actionID string) error
}

// CompetencyDataSvc keeps what organizations expect of the people in their roles
type CompetencyDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.CompetencyOrganization, error)
	Library(ctx context.Context, userID string, orgID string) (*thunderdome.CompetencyLibrary, error)
	Save(ctx context.Context, actorID string, orgID string, competencyID string, input thunderdome.CompetencyInput) error
	Delete(ctx context.Context, actorID string, orgID string, competencyID string) error
	SetExpected(ctx context.Context, actorID string, orgID string, departmentID string, roleID string,
		expected []thunderdome.CompetencyExpectation) error
}

// OneOnOneDataSvc keeps the 1:1s between two people, which only those two reach
type OneOnOneDataSvc interface {
	Organizations(ctx context.Context, userID string) ([]*thunderdome.OneOnOneOrganization, error)
	People(ctx context.Context, userID string, orgID string) ([]*thunderdome.OneOnOnePerson, error)
	List(ctx context.Context, userID string) ([]*thunderdome.OneOnOne, error)
	Get(ctx context.Context, userID string, id string) (*thunderdome.OneOnOneDetail, error)
	Create(ctx context.Context, userID string, orgID string, otherID string, frequency string, date string) (string, error)
	Accept(ctx context.Context, userID string, id string) error
	Refuse(ctx context.Context, userID string, id string) error
	SetFrequency(ctx context.Context, userID string, id string, frequency string) error
	AddMeeting(ctx context.Context, userID string, id string, date string) error
	SetMeetingDate(ctx context.Context, userID string, id string, meetingID string, date string) error
	CloseMeeting(ctx context.Context, userID string, id string, meetingID string) error
	AddItem(ctx context.Context, userID string, id string, meetingID string, input thunderdome.OneOnOneItemInput) error
	SetItemDone(ctx context.Context, userID string, id string, meetingID string, itemID string, done bool) error
	DeleteItem(ctx context.Context, userID string, id string, meetingID string, itemID string) error
	SaveNote(ctx context.Context, userID string, id string, meetingID string, content string) error
	TalkingPoints(ctx context.Context, userID string, id string) ([]*thunderdome.OneOnOneTalkingPoint, error)
}

// GoalDataSvc keeps personal goals
type GoalDataSvc interface {
	// Personal goals: each is its owner's to change, and seen by those they report to and whom they share it with
	GoalOrganizations(ctx context.Context, userID string) ([]*thunderdome.GoalOrganization, error)
	Goals(ctx context.Context, readerID string, orgID string, userID string) ([]*thunderdome.Goal, error)
	Goal(ctx context.Context, readerID string, orgID string, goalID string) (*thunderdome.GoalDetail, error)
	CreateGoal(ctx context.Context, userID string, orgID string, input thunderdome.GoalInput, mayLink bool) (string, error)
	UpdateGoal(ctx context.Context, userID string, orgID string, goalID string, input thunderdome.GoalInput, mayLink bool) error
	DeleteGoal(ctx context.Context, userID string, orgID string, goalID string) error
	CheckInGoal(ctx context.Context, userID string, orgID string, goalID string, checkIn thunderdome.ObjectiveCheckIn) error
	SaveGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string,
		input thunderdome.KeyResultInput) error
	DeleteGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string) error
	GoalObjectives(ctx context.Context, userID string, orgID string) ([]*thunderdome.GoalObjective, error)
	ReviewGoals(ctx context.Context, userID string, pairingID string) ([]*thunderdome.Goal, error)
}

// ObjectiveDataSvc represents the interface for the objectives and key results of teams, departments and organizations
type ObjectiveDataSvc interface {
	ListObjectives(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, filter thunderdome.ObjectiveFilter) ([]*thunderdome.Objective, error)
	ListParentOptions(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
	GetObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string) (*thunderdome.ObjectiveDetail, error)
	CreateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	UpdateObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, input thunderdome.ObjectiveInput) (*thunderdome.Objective, error)
	DeleteObjective(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string) error
	CheckIn(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, checkIn thunderdome.ObjectiveCheckIn) (*thunderdome.ObjectiveUpdate, error)
	AddKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	UpdateKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, input thunderdome.KeyResultInput) (*thunderdome.ObjectiveKeyResult, error)
	DeleteKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string) error
	ListCandidates(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, text string) ([]thunderdome.ObjectiveRelated, error)
	AddRelated(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer, objectiveID string, keyResultID string, targetID string) error
	RemoveRelated(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string, keyResultID string, targetID string) error
	ListItemObjectives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Objective, error)
}

// OnboardingDataSvc represents the interface for the onboarding checklists of teams
type OnboardingDataSvc interface {
	OnboardingTemplateList(ctx context.Context, owner thunderdome.OnboardingOwner) ([]*thunderdome.OnboardingTemplate, error)
	OnboardingTemplatesForTeam(ctx context.Context, teamID string) ([]*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateCreate(ctx context.Context, owner thunderdome.OnboardingOwner, input thunderdome.OnboardingTemplateInput) (*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateUpdate(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string, input thunderdome.OnboardingTemplateInput) (*thunderdome.OnboardingTemplate, error)
	OnboardingTemplateDelete(ctx context.Context, owner thunderdome.OnboardingOwner, templateID string) error
	OnboardingList(ctx context.Context, teamID string, userID string, all bool) ([]*thunderdome.Onboarding, error)
	OnboardingListForUser(ctx context.Context, userID string) ([]*thunderdome.Onboarding, error)
	OnboardingGet(ctx context.Context, teamID string, onboardingID string) (*thunderdome.Onboarding, error)
	OnboardingStart(ctx context.Context, teamID string, startedBy string, input thunderdome.OnboardingStartInput) (*thunderdome.Onboarding, error)
	OnboardingSetStep(ctx context.Context, teamID string, onboardingID string, stepID string, done bool, userID string) (*thunderdome.Onboarding, error)
	OnboardingSetStepWorkItem(ctx context.Context, onboardingID string, stepID string, projectID string, itemID string) error
	OnboardingDelete(ctx context.Context, teamID string, onboardingID string) error
}

// FeedbackDataSvc represents the interface for the public feedback portals of projects
type FeedbackDataSvc interface {
	GetFeedbackPortal(ctx context.Context, projectID string) (*thunderdome.FeedbackPortal, error)
	SaveFeedbackPortal(ctx context.Context, projectID string, input thunderdome.FeedbackPortalInput) (*thunderdome.FeedbackPortal, error)
	CreateFeedbackCategory(ctx context.Context, projectID string, input thunderdome.FeedbackCategoryInput) (*thunderdome.FeedbackCategory, error)
	UpdateFeedbackCategory(ctx context.Context, projectID string, categoryID string, input thunderdome.FeedbackCategoryInput) (*thunderdome.FeedbackCategory, error)
	DeleteFeedbackCategory(ctx context.Context, projectID string, categoryID string) error
	ListFeedbackPosts(ctx context.Context, projectID string, filter thunderdome.FeedbackPostFilter) ([]*thunderdome.FeedbackPost, error)
	UpdateFeedbackPost(ctx context.Context, projectID string, postID string, patch thunderdome.FeedbackPostPatch) (*thunderdome.FeedbackPost, error)
	LinkFeedbackPost(ctx context.Context, projectID string, postID string, input thunderdome.FeedbackLinkInput) (*thunderdome.FeedbackPost, error)
	GetFeedbackPost(ctx context.Context, projectID string, postID string) (*thunderdome.FeedbackPost, error)
	SyncFeedbackStatuses(ctx context.Context) error
	MergeFeedbackPost(ctx context.Context, projectID string, postID string, intoID string) (*thunderdome.FeedbackPost, error)
	DeleteFeedbackPost(ctx context.Context, projectID string, postID string) error
	GetItemFeedbackSummary(ctx context.Context, projectID string, itemID string) (*thunderdome.FeedbackItemSummary, error)
	FeedbackPortalProject(ctx context.Context, slug string) (string, error)
	FeedbackPortalRequiresLogin(ctx context.Context, projectID string) (bool, error)
	GetPublicFeedbackPortal(ctx context.Context, projectID string) (*thunderdome.FeedbackPublicPortal, error)
	ListPublicFeedbackPosts(ctx context.Context, projectID string, query thunderdome.FeedbackPublicQuery) (*thunderdome.FeedbackPublicPage, error)
	CreateFeedbackPost(ctx context.Context, projectID string, input thunderdome.FeedbackPostInput, voter thunderdome.FeedbackVoter) (*thunderdome.FeedbackSubmission, error)
	VoteFeedbackPost(ctx context.Context, projectID string, postID string, voter thunderdome.FeedbackVoter) (*thunderdome.FeedbackPublicPost, error)
	RemoveFeedbackVote(ctx context.Context, projectID string, postID string, voterKey string) (*thunderdome.FeedbackPublicPost, error)
	UnsubscribeFeedback(ctx context.Context, token string) error
	RecordFeedbackBlocked(ctx context.Context, projectID string, reason string) error
}

// InitiativeDataSvc represents the interface for the initiatives and planning board of teams, departments and
// organizations
type InitiativeDataSvc interface {
	ListItemInitiatives(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.Initiative, error)
	ListInitiatives(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, filter thunderdome.InitiativeFilter) ([]*thunderdome.Initiative, error)
	GetInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string) (*thunderdome.InitiativeDetail, error)
	CreateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	UpdateInitiative(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, input thunderdome.InitiativeInput) (*thunderdome.Initiative, error)
	DeleteInitiative(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string) error
	ListInitiativeCandidates(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, text string) ([]thunderdome.InitiativeItem, error)
	AddInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	PlaceInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, itemID string, teamID string) error
	RemoveInitiativeItem(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, itemID string) error
	PlaceInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, initiativeID string, teamID string) error
	RemoveInitiativeTeam(ctx context.Context, scope thunderdome.InitiativeScope, initiativeID string, teamID string) error
	GetInitiativePlan(ctx context.Context, scope thunderdome.InitiativeScope, viewer thunderdome.ItemViewer, periodFrom string, periodTo string) (*thunderdome.InitiativePlan, error)
}
