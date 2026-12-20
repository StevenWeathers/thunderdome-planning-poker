package userapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RegisterRoutes adds the routes of a user's profile, avatar, email, invites and notifications
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	ownInvites := s.OwnInvites
	router.Handle("GET "+prefix+"/api/auth/user", s.Guard.UserOnly(s.handleSessionUserProfile()))
	router.Handle("GET "+prefix+"/api/users/{userId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserProfile())))
	router.Handle("PUT "+prefix+"/api/users/{userId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserProfileUpdate())))
	router.Handle("DELETE "+prefix+"/api/users/{userId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserDelete())))
	router.Handle("GET "+prefix+"/api/users/{userId}/avatar", s.Guard.UserOnly(s.handleGetUserAvatarImage()))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/avatar", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserAvatarDelete())))
	router.Handle("GET "+prefix+"/api/users/{userId}/credential", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserCredential())))
	router.Handle("POST "+prefix+"/api/users/{userId}/request-verify", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleVerifyRequest())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleChangeEmailRequest())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change/{changeId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleChangeEmailAction())))
	router.Handle("POST "+prefix+"/api/users/{userId}/email-change/{token}/confirm", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleChangeEmailConfirm())))
	router.Handle("POST "+prefix+"/api/users/{userId}/support-ticket", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleCreateSupportTicket())))
	router.Handle("GET "+prefix+"/api/users/{userId}/support-tickets", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserSupportTickets())))
	router.Handle("GET "+prefix+"/api/users/{userId}/support-tickets/{ticketId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserSupportTicket())))
	router.Handle("POST "+prefix+"/api/users/{userId}/support-tickets/{ticketId}/replies", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserSupportTicketReply())))
	router.Handle("GET "+prefix+"/api/users/{userId}/invites", s.Guard.UserOnly(s.Guard.RegisteredUserOnly(ownInvites(s.handleGetPendingUserInvites()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/team/{inviteId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.InviteByCode(thunderdome.InviteKindTeam, false, s.handleUserTeamInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/team/{inviteId}", s.Guard.UserOnly(s.Guard.RegisteredUserOnly(ownInvites(s.InviteByCode(thunderdome.InviteKindTeam, false, s.handleRejectUserTeamInvite())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/organization/{inviteId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.InviteByCode(thunderdome.InviteKindOrganization, false, s.handleUserOrganizationInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/organization/{inviteId}", s.Guard.UserOnly(s.Guard.RegisteredUserOnly(ownInvites(s.InviteByCode(thunderdome.InviteKindOrganization, false, s.handleRejectUserOrganizationInvite())))))
	router.Handle("POST "+prefix+"/api/users/{userId}/invite/department/{inviteId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.InviteByCode(thunderdome.InviteKindDepartment, false, s.handleUserDepartmentInvite())))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/department/{inviteId}", s.Guard.UserOnly(s.Guard.RegisteredUserOnly(ownInvites(s.InviteByCode(thunderdome.InviteKindDepartment, false, s.handleRejectUserDepartmentInvite())))))
	router.Handle("GET "+prefix+"/api/users/{userId}/invite/{inviteType}/{inviteId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.InviteByCode("", false, s.handleGetUserInvite())))))
	router.Handle("GET "+prefix+"/api/users/{userId}/notifications", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserNotifications()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/read", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleMarkUserNotificationsRead()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/unread", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleMarkUserNotificationsUnread()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/dismiss", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleDismissUserNotifications()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/notifications/email-preferences", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetItemEmailPreferences()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/email-preferences", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleSetItemEmailPreferences()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/notifications/checkin-reminders", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetCheckinReminderPreference()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/notifications/checkin-reminders", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleSetCheckinReminderPreference()))))
}

// RegisterAvatarUploadRoute adds the route of uploading one's own picture
func (s *Service) RegisterAvatarUploadRoute(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/users/{userId}/avatar", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleUserAvatarUpload())))))
}

// RegisterAvatarImageRoutes adds the routes of the generated avatars
func (s *Service) RegisterAvatarImageRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/avatar/{width}/{id}/{avatar}", s.handleUserAvatar())
	router.Handle("GET "+prefix+"/avatar/{width}/{id}", s.handleUserAvatar())
}

// RegisterAPIKeyRoutes adds the routes of a user's API keys
func (s *Service) RegisterAPIKeyRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/users/{userId}/apikeys", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserAPIKeys())))
	router.Handle("POST "+prefix+"/api/users/{userId}/apikeys", s.Guard.UserOnly(s.Guard.VerifiedUserOnly(s.handleAPIKeyGenerate())))
	router.Handle("PUT "+prefix+"/api/users/{userId}/apikeys/{keyID}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserAPIKeyUpdate())))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/apikeys/{keyID}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleUserAPIKeyDelete())))
}

// RegisterActiveCountryRoutes adds the route of the countries people use the app from
func (s *Service) RegisterActiveCountryRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/active-countries", s.handleGetActiveCountries())
}

// RegisterDigestRoutes adds the routes of the digest of the team at teamPath
func (s *Service) RegisterDigestRoutes(router *http.ServeMux, prefix string, teamPath string) {
	router.Handle("GET "+prefix+teamPath+"/digest", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleDigestGet())))
	router.Handle("GET "+prefix+teamPath+"/digest/settings", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleDigestSettingGet())))
	router.Handle("PUT "+prefix+teamPath+"/digest/settings", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleDigestSettingSave()))))
	router.Handle("GET "+prefix+teamPath+"/digest/me", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleDigestMemberGet())))
	router.Handle("PUT "+prefix+teamPath+"/digest/me", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleDigestMemberSave())))
}
