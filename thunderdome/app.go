package thunderdome

type SubscriptionPlanConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	MonthPrice        string `mapstructure:"month_price"`
	YearPrice         string `mapstructure:"year_price"`
	MonthCheckoutLink string `mapstructure:"month_checkout_link"`
	YearCheckoutLink  string `mapstructure:"year_checkout_link"`
}

type SubscriptionConfig struct {
	ManageLink    string                 `mapstructure:"manage_link"`
	AccountSecret string                 `mapstructure:"account_secret" json:"-"`
	WebhookSecret string                 `mapstructure:"webhook_secret" json:"-"`
	Individual    SubscriptionPlanConfig `mapstructure:"individual"`
	Team          SubscriptionPlanConfig `mapstructure:"team"`
	Organization  SubscriptionPlanConfig `mapstructure:"organization"`
}

type AppConfig struct {
	AllowedPointValues        []string
	DefaultPointValues        []string
	ShowWarriorRank           bool
	AvatarService             string
	ToastTimeout              int
	AllowGuests               bool
	AllowRegistration         bool
	AllowJiraImport           bool
	AllowCsvImport            bool
	DefaultLocale             string
	OrganizationsEnabled      bool
	AppVersion                string
	CookieName                string
	PathPrefix                string
	ExternalAPIEnabled        bool
	UserAPIKeyLimit           int
	CleanupGuestsDaysOld      int
	CleanupBattlesDaysOld     int
	CleanupRetrosDaysOld      int
	CleanupStoryboardsDaysOld int
	ShowActiveCountries       bool
	LdapEnabled               bool
	HeaderAuthEnabled         bool
	MagicLinkEnabled          bool
	MagicLinkRequired         bool
	PasskeyEnabled            bool
	RequireVerifiedEmail      bool
	// OrgSSOEnabled is whether organizations may sign their members in through their own identity provider
	OrgSSOEnabled                 bool
	GoogleAuthEnabled             bool
	OIDCAuthEnabled               bool
	OIDCProviderName              string
	FeaturePoker                  bool
	FeatureRetro                  bool
	FeatureSprintReview           bool
	FeatureStoryboard             bool
	FeatureProject                bool
	FeatureHealthCheck            bool
	FeatureMCP                    bool
	FeatureMCPOAuth               bool
	FeatureProjectImageUploads    bool
	FeatureUserAvatarUploads      bool
	FeatureLogoUploads            bool
	FeatureStoryImageImport       bool
	FeatureProjectAttachments     bool
	FeatureStoryboardAttachments  bool
	FeatureRiskAttachments        bool
	FeatureProjectWebhooks        bool
	FeatureWiki                   bool
	FeatureDiagram                bool
	FeatureSketchboard            bool
	FeatureSketchboardPublicLinks bool
	FeatureRisks                  bool
	FeatureStoryboardPublicLinks  bool
	FeatureWikiPublicLinks        bool
	FeatureDiagramPublicLinks     bool
	// FeatureWikiEmbeds is whether pages may embed content of other services, WikiEmbedServices the ones allowed
	FeatureWikiEmbeds           bool
	WikiEmbedServices           []WikiEmbedService
	FeatureFeedbackPortal       bool
	AttachmentMaxBytes          int64
	RequireTeams                bool
	RepoURL                     string
	SubscriptionsEnabled        bool
	Subscription                SubscriptionConfig
	RetroDefaultTemplateID      string
	WebsocketSubdomain          string
	DefaultPointAverageRounding string
	// ItemEmailNotifications is whether work item notifications are emailed to those who want them
	ItemEmailNotifications bool
	// TeamDigests is whether teams can email digests of what happened in them, which needs email
	TeamDigests bool
}

type UIConfig struct {
	AppConfig    AppConfig
	ActiveAlerts []*Alert
}
