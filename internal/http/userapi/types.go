package userapi

import (
	"context"
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// UserDataSvc is what user accounts need of it
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
	UpdateUserAccount(ctx context.Context, userID string, userName string, email string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	UpdateUserProfile(ctx context.Context, userID string, userName string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	UpdateUserProfileLdap(ctx context.Context, userID string, userAvatar string, notificationsEnabled bool, country string, locale string, company string, jobTitle string, theme string) error
	SetUserAvatar(ctx context.Context, userID string, avatar thunderdome.UserAvatar) (string, error)
	SetSingleKeyShortcutsDisabled(ctx context.Context, userID string, disabled bool) error
	GetUserAvatar(ctx context.Context, userID string) (*thunderdome.UserAvatar, error)
	DeleteUserAvatar(ctx context.Context, userID string) error
	DeleteUser(ctx context.Context, userID string) error
	GetActiveCountries(ctx context.Context) ([]string, error)
	GetUserCredentialByUserID(ctx context.Context, userID string) (*thunderdome.Credential, error)
	RequestEmailChange(ctx context.Context, userId string) (string, error)
	StartNewEmailVerification(ctx context.Context, userID string, changeID string, newEmail string) (string, error)
	ConfirmEmailChange(ctx context.Context, userID string, token string) (string, error)
	CreateSupportTicket(ctx context.Context, userId, fullName, email, inquiry string) (thunderdome.SupportTicket, error)
	ListUserSupportTickets(ctx context.Context, userID string, limit, offset int) ([]*thunderdome.UserSupportTicket, int, error)
	GetUserSupportTicket(ctx context.Context, userID string, ticketID string) (*thunderdome.UserSupportTicket, error)
	ReplyToUserSupportTicket(ctx context.Context, userID string, ticketID string, body string) (*thunderdome.SupportTicketMessage, error)
}

// OrganizationDataSvc is what user accounts need of it
type OrganizationDataSvc interface {
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	OrganizationAddUser(ctx context.Context, orgID string, userID string, Role string) (string, error)
	OrganizationUpsertUser(ctx context.Context, orgID string, userID string, Role string) (string, error)
	OrganizationUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationDeleteUserInvite(ctx context.Context, orgID string, inviteID string) error
	OrganizationGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.OrganizationUserInvite, error)
	DepartmentGetByID(ctx context.Context, departmentID string) (*thunderdome.Department, error)
	DepartmentAddUser(ctx context.Context, departmentID string, userID string, Role string) (string, error)
	DepartmentUpsertUser(ctx context.Context, departmentID string, userID string, Role string) (string, error)
	DepartmentUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error)
	DepartmentDeleteUserInvite(ctx context.Context, departmentID string, inviteID string) error
	DepartmentGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.DepartmentUserInvite, error)
}

// NotificationDataSvc is what user accounts need of it
type NotificationDataSvc interface {
	GetUserNotifications(ctx context.Context, userID string, includeInvites bool, includeProjects bool) ([]*thunderdome.Notification, error)
	MarkNotificationsRead(ctx context.Context, userID string, notificationIDs []string) error
	MarkNotificationsUnread(ctx context.Context, userID string, notificationIDs []string) error
	DismissNotifications(ctx context.Context, userID string, notificationIDs []string) error
	NotifyNewSupportTicket(ctx context.Context, ticketID string) error
	NotifySupportTicketReply(ctx context.Context, ticketID string) ([]*thunderdome.User, error)
	GetItemEmailPreferences(ctx context.Context, userID string) (thunderdome.ItemEmailPreferences, error)
	SetItemEmailPreferences(ctx context.Context, userID string, prefs thunderdome.ItemEmailPreferences) error
}

// CheckinReminderDataSvc is what user accounts need of it
type CheckinReminderDataSvc interface {
	CheckinReminderPreferenceGet(ctx context.Context, userID string) (thunderdome.CheckinReminderPreference, error)
	CheckinReminderPreferenceSave(ctx context.Context, userID string, preference thunderdome.CheckinReminderPreference) error
}

// TeamDataSvc is what user accounts need of it
type TeamDataSvc interface {
	TeamAddUser(ctx context.Context, teamID string, userID string, role string) (string, error)
	TeamUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.TeamUserInvite, error)
	TeamDeleteUserInvite(ctx context.Context, teamID string, inviteID string) error
	TeamGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.TeamUserInvite, error)
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
}

// DigestDataSvc is what user accounts need of it
type DigestDataSvc interface {
	DigestSettingGet(ctx context.Context, teamID string) (*thunderdome.DigestSetting, error)
	DigestSettingSave(ctx context.Context, teamID string, setting *thunderdome.DigestSetting) error
	DigestMemberGet(ctx context.Context, teamID string, userID string) (*thunderdome.DigestMember, error)
	DigestMemberSave(ctx context.Context, teamID string, userID string, frequency string) error
	DigestBuild(
		ctx context.Context, teamID string, userID string, since time.Time, until time.Time, withProjects bool,
	) (*thunderdome.TeamDigest, error)
}

// APIKeyDataSvc is what user accounts need of it
type APIKeyDataSvc interface {
	GenerateAPIKey(ctx context.Context, userID string, keyName string, ssoOrgID string) (*thunderdome.APIKey, error)
	GetUserAPIKeys(ctx context.Context, userID string) ([]*thunderdome.APIKey, error)
	UpdateUserAPIKey(ctx context.Context, userID string, keyID string, active bool) ([]*thunderdome.APIKey, error)
	DeleteUserAPIKey(ctx context.Context, userID string, keyID string) ([]*thunderdome.APIKey, error)
}

// ProjectDataSvc is what user accounts need of it
type ProjectDataSvc interface {
	ProjectGetUserPendingInvites(ctx context.Context, email string) ([]thunderdome.ProjectUserInvite, error)
	ProjectUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.ProjectUserInvite, error)
}

// AdminDataSvc is what user accounts need of it
type AdminDataSvc interface {
	ListAdminUsers(ctx context.Context, limit int, offset int) ([]*thunderdome.User, int, error)
}

// AuthDataSvc is what user accounts need of it
type AuthDataSvc interface {
	UserVerifyRequest(ctx context.Context, userId string) (*thunderdome.User, string, error)
}

// EmailService is what user accounts need of it
type EmailService interface {
	SendDeleteConfirmation(userName string, userEmail string) error
	SendEmailChangeRequest(userName string, userEmail string, changeId string) error
	SendEmailChangeConfirmation(userName string, userEmail string, newEmail string) error
	SendNewEmailVerification(userName string, newEmail string, token string) error
	SendNewTicketToAdmins(adminUser thunderdome.User, ticketID string) error
	SendSupportTicketReplyToAdmins(adminUser thunderdome.User, ticketID string) error
	SendEmailVerification(userName string, userEmail string, verifyID string) error
}

// CookieManager is what user accounts need of it
type CookieManager interface {
	ClearUserCookies(w http.ResponseWriter)
}
