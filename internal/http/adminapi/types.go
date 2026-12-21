package adminapi

import (
	"context"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// AdminDataSvc is what these handlers need of it
type AdminDataSvc interface {
	GetAppStats(ctx context.Context) (*thunderdome.ApplicationStats, error)
	ListDailyStats(ctx context.Context, from, to time.Time, metrics []string) ([]*thunderdome.DailyStat, error)
	ListSupportTickets(ctx context.Context, limit, offset int) ([]*thunderdome.SupportTicket, int, error)
	GetSupportTicketByID(ctx context.Context, ticketID string) (*thunderdome.SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, ticket *thunderdome.SupportTicket) (bool, error)
	DeleteSupportTicket(ctx context.Context, ticketID string) error
	ReplyToSupportTicket(ctx context.Context, ticketID string, adminID string, body string) (*thunderdome.AdminSupportTicketMessage, error)
	ListUserMemberships(ctx context.Context, userID string) (*thunderdome.AdminUserMemberships, error)
	ListUserSupportTickets(ctx context.Context, userID string, limit, offset int) ([]*thunderdome.AdminUserSupportTicket, int, error)
	ListAdminUsers(ctx context.Context, limit int, offset int) ([]*thunderdome.User, int, error)
	StorageTotals(ctx context.Context) (*thunderdome.StorageTotals, error)
	StorageOwners(ctx context.Context, ownerType string, sort string, desc bool, limit int, offset int) ([]*thunderdome.StorageOwner, int, error)
	// StorageLimitUse also counts those near a limit, over every page
	StorageLimitUse(ctx context.Context, limits thunderdome.StorageLimits, limit int, offset int) ([]*thunderdome.StorageLimitUse, int, int, error)
	StatsOverview(ctx context.Context) (*thunderdome.AdminStatsOverview, error)
	StatsArea(ctx context.Context, name string) (*thunderdome.AdminStatsArea, error)
}

// DatabaseSvc is how the database is doing
type DatabaseSvc interface {
	Ping(ctx context.Context) error
	MigrateVersion(ctx context.Context) (int64, error)
}

// JobStatusSvc is how the background jobs are doing
type JobStatusSvc interface {
	Status(ctx context.Context) ([]*thunderdome.JobStatus, error)
}

// UserDataSvc is what these handlers need of it
type UserDataSvc interface {
	GetRegisteredUsers(ctx context.Context, filter thunderdome.AdminUserFilter, limit int, offset int) ([]*thunderdome.User, int, error)
	SearchRegisteredUsersByEmail(ctx context.Context, email string, limit int, offset int) ([]*thunderdome.User, int, error)
	CreateUser(ctx context.Context, userName string, email string, userPassword string) (newUser *thunderdome.User, verifyID string, registerErr error)
	PromoteUser(ctx context.Context, userID string) error
	DemoteUser(ctx context.Context, userID string) error
	DisableUser(ctx context.Context, userID string) error
	EnableUser(ctx context.Context, userID string) error
	PreviewCleanGuests(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error)
	CleanGuests(ctx context.Context, daysOld int) (int64, error)
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// EmailSvc is what these handlers need of it
type EmailSvc interface {
	SendTest(userName string, userEmail string) error
	SendWelcome(userName string, userEmail string, verifyID string) error
	SendPasswordUpdate(userName string, userEmail string) error
	SendSupportTicketUpdate(userEmail string, ticketID string, resolved bool) error
	SendPublicLinkLocked(userName string, userEmail string, linkType string, name string, reason string) error
}

// AuthDataSvc is what these handlers need of it
type AuthDataSvc interface {
	HasGoogleAccount(ctx context.Context, email string) (bool, error)
	UserRecoverPassword(ctx context.Context, userID string, password string) (name string, email string, err error)
}

// OrganizationDataSvc is what these handlers need of it
type OrganizationDataSvc interface {
	OrganizationList(ctx context.Context, search string, limit int, offset int) ([]*thunderdome.Organization, int, error)
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
}

// TeamDataSvc is what these handlers need of it
type TeamDataSvc interface {
	TeamList(ctx context.Context, search string, allScopes bool, limit int, offset int) ([]*thunderdome.AdminTeam, int, error)
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}

// ApiKeyDataSvc is what these handlers need of it
type ApiKeyDataSvc interface {
	GetAPIKeys(ctx context.Context, limit int, offset int) []*thunderdome.UserAPIKey
}

// DeliveryDataSvc is what these handlers need of it
type DeliveryDataSvc interface {
	DeliverySummary(ctx context.Context, queues []string) ([]thunderdome.DeliveryQueueSummary, error)
	DeliveryList(ctx context.Context, queue string, limit int, offset int) ([]*thunderdome.DeliveryItem, int, error)
	DeliveryRetry(ctx context.Context, queue string, id string) error
	DeliveryDiscard(ctx context.Context, queue string, id string) error
}

// AlertDataSvc is what these handlers need of it
type AlertDataSvc interface {
	GetActiveAlerts(ctx context.Context) ([]*thunderdome.Alert, error)
	AlertsList(ctx context.Context, limit int, offset int) ([]*thunderdome.Alert, int, error)
	AlertsCreate(ctx context.Context, alert thunderdome.Alert) error
	AlertsUpdate(ctx context.Context, alert thunderdome.Alert) error
	AlertDelete(ctx context.Context, alertID string) error
}

// PokerDataSvc is what these handlers need of it
type PokerDataSvc interface {
	// PurgeOldGames purges Planning Poker games older than a specified number of days
	PurgeOldGames(ctx context.Context, daysOld int) (int64, error)
	PreviewPurgeOldGames(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error)
}

// RetroDataSvc is what these handlers need of it
type RetroDataSvc interface {
	PreviewCleanRetros(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error)
	CleanRetros(ctx context.Context, daysOld int) (int64, error)
}

// StoryboardDataSvc is what these handlers need of it
type StoryboardDataSvc interface {
	PreviewCleanStoryboards(ctx context.Context, daysOld int) (*thunderdome.CleanupPreview, error)
	CleanStoryboards(ctx context.Context, daysOld int) (int64, error)
}

// SubscriptionDataSvc is what these handlers need of it
type SubscriptionDataSvc interface {
	GetSubscriptionByID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error)
	GetActiveSubscriptionsByUserID(ctx context.Context, userID string) ([]thunderdome.Subscription, error)
	CreateSubscription(ctx context.Context, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
	UpdateSubscription(ctx context.Context, subscriptionID string, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
	GetSubscriptions(ctx context.Context, filter thunderdome.SubscriptionFilter, limit int, offset int) ([]thunderdome.Subscription, int, error)
	DeleteSubscription(ctx context.Context, subscriptionID string) error
}

// NotificationDataSvc is what these handlers need of it
type NotificationDataSvc interface {
	NotifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) error
	NotifySupportTicketSubmitter(ctx context.Context, ticketID string, notificationType string, actorID string) (string, error)
	NotifyPublicLinkLocked(ctx context.Context, linkType string, id string, actorID string) (*thunderdome.PublicLinkNotice, error)
}

// PublicLinkDataSvc is what these handlers need of it
type PublicLinkDataSvc interface {
	ListPublicLinks(ctx context.Context, filter thunderdome.PublicLinkFilter, limit int, offset int) ([]*thunderdome.PublicLink, int, error)
	LockPublicLink(ctx context.Context, linkType string, id string, adminID string, reason string) error
	UnlockPublicLink(ctx context.Context, linkType string, id string) error
}
