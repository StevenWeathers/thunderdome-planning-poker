// Package adminapi holds the REST handlers of app administration: admins, alerts, maintenance, queued deliveries,
// subscriptions and the system status.
package adminapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	MagicLinkRequired         bool
	OrganizationsEnabled      bool
	CleanupBattlesDaysOld     int
	CleanupRetrosDaysOld      int
	CleanupStoryboardsDaysOld int
	CleanupGuestsDaysOld      int
	SubscriptionsEnabled      bool
	// ProjectAttachmentsMaxBytes is the most a project's attachments may take up together
	ProjectAttachmentsMaxBytes int64
	SMTPEnabled                bool
	// FeedbackRequireLogin makes every feedback portal need an account to post and vote
	FeedbackRequireLogin bool
	// ItemEmailNotifications and FeatureProjectFeedbackPortal turn on the queues of their email
	ItemEmailNotifications       bool
	FeatureProjectFeedbackPortal bool
	// FeatureProjectWebhooks turns on the queue of webhook deliveries, FeaturePoker that of integration jobs, which
	// are all about Planning Poker stories
	FeatureProjectWebhooks bool
	FeaturePoker           bool
	// FeatureRetro and FeatureStoryboard, with FeaturePoker, say which cleanups there are
	FeatureRetro      bool
	FeatureStoryboard bool
	// Version, WebsocketBus and StorageBackend are told on the System page
	Version        string
	WebsocketBus   string
	StorageBackend string
	// Settings are what the System page shows of the configuration
	Settings []*thunderdome.ConfigSection
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	AdminDataSvc        AdminDataSvc
	UserDataSvc         UserDataSvc
	Email               EmailSvc
	AuthDataSvc         AuthDataSvc
	OrganizationDataSvc OrganizationDataSvc
	TeamDataSvc         TeamDataSvc
	ApiKeyDataSvc       ApiKeyDataSvc
	AlertDataSvc        AlertDataSvc
	PokerDataSvc        PokerDataSvc
	RetroDataSvc        RetroDataSvc
	StoryboardDataSvc   StoryboardDataSvc
	SubscriptionDataSvc SubscriptionDataSvc
	NotificationDataSvc NotificationDataSvc
	PublicLinkDataSvc   PublicLinkDataSvc
	DeliveryDataSvc     DeliveryDataSvc
	Database            DatabaseSvc
	Jobs                JobStatusSvc

	// DisconnectUser ends a user's live connections
	DisconnectUser func(userID string)
}
