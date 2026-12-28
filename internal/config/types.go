package config

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Config is the main application configuration
type Config struct {
	Http
	Admin
	Otel
	Db
	Smtp
	Config AppConfig
	Feature
	Auth
	Subscription thunderdome.SubscriptionConfig
	// Storage says where the bytes of files such as images are kept
	Storage storage.Config
	// Ws is the websocket bus, which lets several instances share rooms
	Ws Ws
	// Log is what the application writes to its log
	Log Log
}

// Http is the application HTTP server configuration
type Http struct {
	Port                   string
	SecureCookie           bool   `mapstructure:"secure_cookie"`
	BackendCookieName      string `mapstructure:"backend_cookie_name"`
	SessionCookieName      string `mapstructure:"session_cookie_name"`
	FrontendCookieName     string `mapstructure:"frontend_cookie_name"`
	AuthStateCookieName    string `mapstructure:"auth_state_cookie_name"`
	Domain                 string
	PathPrefix             string `mapstructure:"path_prefix"`
	SecureProtocol         bool   `mapstructure:"secure_protocol"`
	WriteTimeout           int    `mapstructure:"write_timeout"`
	ReadTimeout            int    `mapstructure:"read_timeout"`
	IdleTimeout            int    `mapstructure:"idle_timeout"`
	ReadHeaderTimeout      int    `mapstructure:"read_header_timeout"`
	CookieHashkey          string `mapstructure:"cookie_hashkey"`
	WebsocketWriteWaitSec  int    `mapstructure:"websocket_write_wait_sec"`
	WebsocketPingPeriodSec int    `mapstructure:"websocket_ping_period_sec"`
	WebsocketPongWaitSec   int    `mapstructure:"websocket_pong_wait_sec"`
	WebsocketSubdomain     string `mapstructure:"websocket_subdomain"`
	// TrustedProxies are the addresses or CIDR ranges of proxies whose X-Forwarded-For entries name the client
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	// SearchIndexing lets search engines index the public pages, listed by sitemap.xml
	SearchIndexing bool `mapstructure:"search_indexing"`
	// GzipAssets compresses the text files of the UI, for instances without a proxy or CDN that does
	GzipAssets bool `mapstructure:"gzip_assets"`
}

// Admin is the application admin configuration
type Admin struct {
	Email string
}

// Log is the application logging configuration
type Log struct {
	// Level is the least severe level written: debug, info, warn or error
	Level string
}

// Otel is the application OpenTelemetry configuration
type Otel struct {
	Enabled      bool
	ServiceName  string `mapstructure:"service_name"`
	CollectorUrl string `mapstructure:"collector_url"`
	InsecureMode bool   `mapstructure:"insecure_mode"`
}

// Db is the application database configuration
type Db struct {
	Host            string
	Port            int
	User            string
	Pass            string
	Name            string
	Sslmode         string
	MaxOpenConns    int `mapstructure:"max_open_conns"`
	MaxIdleConns    int `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int `mapstructure:"conn_max_lifetime"`
}

// Smtp is the application SMTP configuration
type Smtp struct {
	Enabled       bool
	Host          string
	Port          int
	Secure        bool
	Sender        string
	User          string
	Pass          string
	SkipTLSVerify bool `mapstructure:"skip_tls_verify"`
	Auth          string
}

// AppConfig is the application configuration
type AppConfig struct {
	AesHashkey                  string   `mapstructure:"aes_hashkey"`
	AllowedPointValues          []string `mapstructure:"allowedPointValues"`
	DefaultPointValues          []string `mapstructure:"defaultPointValues"`
	ShowWarriorRank             bool     `mapstructure:"show_warrior_rank"`
	AvatarService               string   `mapstructure:"avatar_service"`
	ToastTimeout                int      `mapstructure:"toast_timeout"`
	AllowGuests                 bool     `mapstructure:"allow_guests"`
	AllowRegistration           bool     `mapstructure:"allow_registration"`
	AllowJiraImport             bool     `mapstructure:"allow_jira_import"`
	AllowCsvImport              bool     `mapstructure:"allow_csv_import"`
	DefaultLocale               string   `mapstructure:"default_locale"`
	AllowExternalApi            bool     `mapstructure:"allow_external_api"`
	ExternalApiVerifyRequired   bool     `mapstructure:"external_api_verify_required"`
	UserApikeyLimit             int      `mapstructure:"user_apikey_limit"`
	ShowActiveCountries         bool     `mapstructure:"show_active_countries"`
	CleanupBattlesDaysOld       int      `mapstructure:"cleanup_battles_days_old"`
	CleanupGuestsDaysOld        int      `mapstructure:"cleanup_guests_days_old"`
	CleanupRetrosDaysOld        int      `mapstructure:"cleanup_retros_days_old"`
	CleanupStoryboardsDaysOld   int      `mapstructure:"cleanup_storyboards_days_old"`
	StoryboardHistoryDays       int      `mapstructure:"storyboard_history_days"`
	OrganizationsEnabled        bool     `mapstructure:"organizations_enabled"`
	RequireTeams                bool     `mapstructure:"require_teams"`
	SubscriptionsEnabled        bool     `mapstructure:"subscriptions_enabled"`
	RetroDefaultTemplateID      string   `mapstructure:"retro_default_template_id"`
	DefaultPointAverageRounding string   `mapstructure:"default_point_average_rounding"`

	// Refuse connecting to other tools on private, loopback and link local addresses
	IntegrationsBlockPrivateAddresses bool `mapstructure:"integrations_block_private_addresses"`

	// AttachmentMaxMB is the largest file that can be attached to a work item, ProjectAttachmentsMaxMB the most a
	// project's attachments take up together. Files can only be attached where files are kept outside the database.
	AttachmentMaxMB         int `mapstructure:"attachment_max_mb"`
	ProjectAttachmentsMaxMB int `mapstructure:"project_attachments_max_mb"`

	// InviteResendMaxAttempts is how many times emailing a queued invite is tried, InviteResendRetryMinutes how long a
	// failed try waits per try made before the next, and InviteResendBatchSize how many of them are emailed a minute.
	// Invites are queued when their email fails to send, and by the upgrade that moved invite links to codes.
	InviteResendMaxAttempts  int `mapstructure:"invite_resend_max_attempts"`
	InviteResendRetryMinutes int `mapstructure:"invite_resend_retry_minutes"`
	InviteResendBatchSize    int `mapstructure:"invite_resend_batch_size"`

	// ItemEmailNotifications turns on emailing work item notifications to the people who haven't turned them off.
	// It needs SMTP.
	ItemEmailNotifications bool `mapstructure:"item_email_notifications"`

	// FeedbackPostLimit is how many posts one client address may send to the public feedback portals in an hour,
	// FeedbackVoteLimit how many votes in a minute
	FeedbackPostLimit int `mapstructure:"feedback_post_limit"`
	FeedbackVoteLimit int `mapstructure:"feedback_vote_limit"`

	// How the public feedback portals turn bots away. The honeypot field and the signed form token can't cost a
	// person anything and are on, the rest is off until set. See docs/CONFIGURATION.md.
	FeedbackHoneypot               bool     `mapstructure:"feedback_honeypot"`
	FeedbackFormToken              bool     `mapstructure:"feedback_form_token"`
	FeedbackMinSeconds             int      `mapstructure:"feedback_min_seconds"`
	FeedbackTokenMaxHours          int      `mapstructure:"feedback_token_max_hours"`
	FeedbackMaxLinks               int      `mapstructure:"feedback_max_links"`
	FeedbackBlockedTerms           []string `mapstructure:"feedback_blocked_terms"`
	FeedbackContentAction          string   `mapstructure:"feedback_content_action"`
	FeedbackDuplicateWindowMinutes int      `mapstructure:"feedback_duplicate_window_minutes"`
	// FeedbackRequireLogin makes every public feedback portal need an account to post and vote
	FeedbackRequireLogin bool `mapstructure:"feedback_require_login"`
}

// Feature is the application feature enablement configuration
type Feature struct {
	Poker        bool
	Retro        bool
	SprintReview bool `mapstructure:"sprint_review"`
	Storyboard   bool
	Project      bool
	HealthCheck  bool `mapstructure:"health_check"`
	// MCP serves the Model Context Protocol endpoint, for AI agents to work with what the other features have on, using
	// an API key. It needs the external API.
	MCP bool `mapstructure:"mcp"`
	// MCPOAuth lets apps sign in to the MCP endpoint with OAuth, which opens public endpoints. It needs MCP.
	MCPOAuth bool `mapstructure:"mcp_oauth"`
	// ProjectImageUploads allows images to be uploaded into work item descriptions
	ProjectImageUploads bool `mapstructure:"project_image_uploads"`
	// UserAvatarUploads allows people to upload a picture to be their avatar
	UserAvatarUploads bool `mapstructure:"user_avatar_uploads"`
	// LogoUploads allows projects, teams, organizations and departments to upload a logo
	LogoUploads bool `mapstructure:"logo_uploads"`
	// ProjectAttachments allows files to be attached to work items, which also needs files kept outside the database
	ProjectAttachments bool `mapstructure:"project_attachments"`
	// StoryboardAttachments allows files to be attached to storyboard stories, which also needs files kept outside the
	// database. Where subscriptions are on it needs a subscribed user, owner or team.
	StoryboardAttachments bool `mapstructure:"storyboard_attachments"`
	// RiskAttachments allows files to be attached to risks, which also needs files kept outside the database. Where
	// subscriptions are on it needs a subscribed owner.
	RiskAttachments bool `mapstructure:"risk_attachments"`
	// ProjectOutboundWebhooks allows projects to tell addresses of what happens in them
	ProjectOutboundWebhooks bool `mapstructure:"project_outbound_webhooks"`
	// Wiki gives projects a wiki
	Wiki bool `mapstructure:"wiki"`
	// StoryboardPublicLinks lets facilitators give storyboards view only links that anyone reads without signing in
	StoryboardPublicLinks bool `mapstructure:"storyboard_public_links"`
	// Sketchboard gives projects, teams, departments and organizations freeform boards to draw on
	Sketchboard bool `mapstructure:"sketchboard"`
	// Risks gives projects, teams, departments and organizations risk registers
	Risks bool `mapstructure:"risks"`
	// Diagram gives projects, teams, departments and organizations diagrams
	Diagram bool `mapstructure:"diagram"`
	// DiagramPublicLinks lets admins give diagrams view only links that anyone reads without signing in
	DiagramPublicLinks bool `mapstructure:"diagram_public_links"`
	// SketchboardPublicLinks lets admins give sketchboards view only links that anyone reads without signing in
	SketchboardPublicLinks bool `mapstructure:"sketchboard_public_links"`
	// WikiPublicLinks lets admins give wiki pages links that anyone reads without signing in
	WikiPublicLinks bool `mapstructure:"wiki_public_links"`
	// WikiEmbeds lets wiki pages embed videos, designs and boards of the services WikiEmbedServices allows
	WikiEmbeds bool `mapstructure:"wiki_embeds"`
	// WikiEmbedServices are the services pages may embed, every one the app knows when none are named
	WikiEmbedServices []string `mapstructure:"wiki_embed_services"`
	// ProjectFeedbackPortal lets project admins open a public feedback portal, which anyone with its address uses
	ProjectFeedbackPortal bool `mapstructure:"project_feedback_portal"`
	// StoryImageImport allows the images of Jira descriptions to be copied into Planning Poker stories
	StoryImageImport bool `mapstructure:"story_image_import"`
}

// Google is the application Google OAuth2 configuration
type Google struct {
	Enabled      bool   `mapstructure:"enabled"`
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
}

// OIDC is the application OpenID Connect OAuth2 configuration
type OIDC struct {
	ProviderName           string   `mapstructure:"provider_name"`
	ProviderURL            string   `mapstructure:"provider_url"`
	ClientID               string   `mapstructure:"client_id"`
	ClientSecret           string   `mapstructure:"client_secret"`
	RequestedScopes        []string `mapstructure:"requested_scopes"`
	RequestedIDTokenClaims []string `mapstructure:"requested_id_token_claims"`
	RequireVerifiedEmail   bool     `mapstructure:"require_verified_email"`
}

// Auth is the application authentication configuration
type Auth struct {
	Method string
	Ldap   AuthLdap
	Header AuthHeader
	Google
	OIDC
	MagicLink         AuthMagicLink         `mapstructure:"magic_link"`
	Passkey           AuthPasskey           `mapstructure:"passkey"`
	EmailVerification AuthEmailVerification `mapstructure:"email_verification"`
	OrgSSO            AuthOrgSSO            `mapstructure:"org_sso"`
}

// AuthOrgSSO is the configuration of organizations signing their members in through their own identity provider,
// only used with normal authentication
type AuthOrgSSO struct {
	Enabled bool
	// AllowedPrivateNetworks are private address ranges identity providers may be reached at, for self hosted ones.
	// Link local addresses, where cloud metadata services are, can't be allowed.
	AllowedPrivateNetworks []string `mapstructure:"allowed_private_networks"`
}

// AuthEmailVerification is the email verification configuration, only used with normal authentication
type AuthEmailVerification struct {
	// Required stops password users who registered after it was turned on from signing in until they verify their
	// email address. Users who already had an account keep signing in.
	Required bool
}

// AuthPasskey is the passkey (WebAuthn) login configuration, only used with normal authentication
type AuthPasskey struct {
	Enabled bool
	// RPID is the domain passkeys are bound to, defaulting to http.domain. Changing it orphans registered passkeys.
	RPID string `mapstructure:"rp_id"`
	// RPName is the name the authenticator shows when registering a passkey
	RPName string `mapstructure:"rp_name"`
	// Origins are the addresses the app is served from, defaulting to http.domain over http.secure_protocol
	Origins []string
}

// AuthMagicLink is the email magic link login configuration, only used with normal authentication
type AuthMagicLink struct {
	Enabled bool
	// Required replaces password login with magic links
	Required bool
}

// AuthHeader is the application authentication header configuration
type AuthHeader struct {
	UsernameHeader string `mapstructure:"usernameHeader"`
	EmailHeader    string `mapstructure:"emailHeader"`
}

// AuthLdap is the application LDAP authentication configuration
type AuthLdap struct {
	Url      string
	UseTls   bool `mapstructure:"use_tls"`
	Bindname string
	Bindpass string
	Basedn   string
	Filter   string
	MailAttr string `mapstructure:"mail_attr"`
	CnAttr   string `mapstructure:"cn_attr"`
}

// Ws is the websocket settings beyond those of the HTTP server
type Ws struct {
	Bus WsBus
}

// WsBus is how instances share websocket rooms. The default, memory, keeps them in the process, so there can be only one.
type WsBus struct {
	// Driver is memory, postgres, nats or redis
	Driver   string
	Postgres WsBusPostgres
	Nats     WsBusNats
	Redis    WsBusRedis
}

// WsBusPostgres is the postgres driver, which needs the database only
type WsBusPostgres struct {
	// Dsn is how the listening connection reaches the database when it can't be as the app does, which is through
	// PgBouncer in transaction pooling mode
	Dsn string
}

// WsBusNats is the nats driver
type WsBusNats struct {
	// Urls are the servers, separated by commas
	Urls         string
	Prefix       string
	Name         string
	Token        string
	User         string
	Password     string
	CredsFile    string `mapstructure:"creds_file"`
	NkeySeedFile string `mapstructure:"nkey_seed_file"`
	Tls          bool
	CaFile       string `mapstructure:"ca_file"`
	CertFile     string `mapstructure:"cert_file"`
	KeyFile      string `mapstructure:"key_file"`
}

// WsBusRedis is the redis driver, for Redis and Valkey
type WsBusRedis struct {
	// Url is a single server, redis:// or rediss://. Use it, or Sentinel, or ClusterAddrs.
	Url                string
	SentinelMasterName string   `mapstructure:"sentinel_master_name"`
	SentinelAddrs      []string `mapstructure:"sentinel_addrs"`
	SentinelPassword   string   `mapstructure:"sentinel_password"`
	ClusterAddrs       []string `mapstructure:"cluster_addrs"`
	Prefix             string
	Username           string
	Password           string
	Db                 int
	Tls                bool
	CaFile             string `mapstructure:"ca_file"`
	CertFile           string `mapstructure:"cert_file"`
	KeyFile            string `mapstructure:"key_file"`
}
