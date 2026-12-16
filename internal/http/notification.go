package http

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type notificationIDsRequestBody struct {
	IDs []string `json:"ids" validate:"required,min=1,max=100,dive,uuid"`
}

// handleGetUserNotifications gets the user's notifications
//
//	@Summary		Get User Notifications
//	@Description	Gets the user's newest notifications, such as pending invites
//	@Tags			user
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	standardJsonResponse{data=[]thunderdome.Notification}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications [get]
func (s *Service) handleGetUserNotifications() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId")
		if !ok {
			return
		}
		userID := ids[0]

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		var notifications []*thunderdome.Notification
		if err == nil {
			// the same rule as listing invites, so unverified users can't learn what an address was invited to
			notifications, err = s.NotificationDataSvc.GetUserNotifications(
				ctx, userID, user.Verified || s.trustedEmailAuth(), s.Config.FeatureProject)
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserNotifications error", zap.Error(err),
				zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, notifications, nil)
	}
}

// updateUserNotifications applies a change to the user's notifications listed in the request body
func (s *Service) updateUserNotifications(
	name string, update func(ctx context.Context, userID string, notificationIDs []string) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId")
		if !ok {
			return
		}
		userID := ids[0]

		var body notificationIDsRequestBody
		data, err := io.ReadAll(r.Body)
		if err == nil {
			err = json.Unmarshal(data, &body)
		}
		if err == nil {
			err = validate.Struct(body)
		}
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := update(ctx, userID, body.IDs); err != nil {
			s.Logger.Ctx(ctx).Error(name+" error", zap.Error(err), zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleMarkUserNotificationsRead marks the user's notifications as read
//
//	@Summary		Mark User Notifications Read
//	@Description	Marks the listed notifications as read
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId			path		string						true	"the user ID"
//	@Param			notifications	body		notificationIDsRequestBody	true	"the notification IDs"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/read [put]
func (s *Service) handleMarkUserNotificationsRead() http.HandlerFunc {
	return s.updateUserNotifications("handleMarkUserNotificationsRead", func(ctx context.Context, userID string, ids []string) error {
		return s.NotificationDataSvc.MarkNotificationsRead(ctx, userID, ids)
	})
}

// handleMarkUserNotificationsUnread marks the user's notifications as unread
//
//	@Summary		Mark User Notifications Unread
//	@Description	Marks the listed notifications as unread
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId			path		string						true	"the user ID"
//	@Param			notifications	body		notificationIDsRequestBody	true	"the notification IDs"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/unread [put]
func (s *Service) handleMarkUserNotificationsUnread() http.HandlerFunc {
	return s.updateUserNotifications("handleMarkUserNotificationsUnread", func(ctx context.Context, userID string, ids []string) error {
		return s.NotificationDataSvc.MarkNotificationsUnread(ctx, userID, ids)
	})
}

// handleDismissUserNotifications stops listing the user's notifications
//
//	@Summary		Dismiss User Notifications
//	@Description	Stops listing the notifications. What they're about, such as a pending invite, is left as it is.
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId			path		string						true	"the user ID"
//	@Param			notifications	body		notificationIDsRequestBody	true	"the notification IDs"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/dismiss [put]
func (s *Service) handleDismissUserNotifications() http.HandlerFunc {
	return s.updateUserNotifications("handleDismissUserNotifications", func(ctx context.Context, userID string, ids []string) error {
		return s.NotificationDataSvc.DismissNotifications(ctx, userID, ids)
	})
}

// getUserInvite gets a pending invite of the given type along with the email it was sent to
func (s *Service) getUserInvite(
	ctx context.Context, inviteType string, inviteID string,
) (thunderdome.UserInvite, string, error) {
	result := thunderdome.UserInvite{InviteID: inviteID, InviteType: inviteType}
	var email string
	var err error

	switch inviteType {
	case "organization":
		var invite thunderdome.OrganizationUserInvite
		if invite, err = s.OrganizationDataSvc.OrganizationUserGetInviteByID(ctx, inviteID); err == nil {
			email, result.Role, result.ExpireDate = invite.Email, invite.Role, invite.ExpireDate
			var org *thunderdome.Organization
			if org, err = s.OrganizationDataSvc.OrganizationGetByID(ctx, invite.OrganizationID); err == nil {
				result.Name = org.Name
			}
		}
	case "department":
		var invite thunderdome.DepartmentUserInvite
		if invite, err = s.OrganizationDataSvc.DepartmentUserGetInviteByID(ctx, inviteID); err == nil {
			email, result.Role, result.ExpireDate = invite.Email, invite.Role, invite.ExpireDate
			var dept *thunderdome.Department
			if dept, err = s.OrganizationDataSvc.DepartmentGetByID(ctx, invite.DepartmentID); err == nil {
				result.Name = dept.Name
			}
		}
	case "team":
		var invite thunderdome.TeamUserInvite
		if invite, err = s.TeamDataSvc.TeamUserGetInviteByID(ctx, inviteID); err == nil {
			email, result.Role, result.ExpireDate = invite.Email, invite.Role, invite.ExpireDate
			var team *thunderdome.Team
			if team, err = s.TeamDataSvc.TeamGetByID(ctx, invite.TeamID); err == nil {
				result.Name = team.Name
			}
		}
	case "project":
		if !s.Config.FeatureProject {
			return result, "", thunderdome.ErrInviteNotFound
		}
		var invite thunderdome.ProjectUserInvite
		if invite, err = s.ProjectDataSvc.ProjectUserGetInviteByID(ctx, inviteID); err == nil {
			email, result.Role, result.ExpireDate = invite.Email, invite.Role, invite.ExpireDate
			result.Name = invite.ProjectName
		}
	default:
		return result, "", thunderdome.ErrInviteNotFound
	}

	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, thunderdome.ErrProjectInviteNotFound) {
		err = thunderdome.ErrInviteNotFound
	}

	return result, email, err
}

// handleGetUserInvite gets the details of an invite sent to the user, so they can decide whether to accept it
//
//	@Summary		Get User Invite
//	@Description	Gets the details of a pending invite sent to the user
//	@Tags			user
//	@Produce		json
//	@Param			userId		path		string	true	"the user ID"
//	@Param			inviteType	path		string	true	"the invite type"	Enums(organization, department, team, project)
//	@Param			inviteId	path		string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.UserInvite}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/invite/{inviteType}/{inviteId} [get]
func (s *Service) handleGetUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId", "inviteId")
		if !ok {
			return
		}
		userID, inviteID := ids[0], ids[1]

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		var invite thunderdome.UserInvite
		var email string
		if err == nil {
			invite, email, err = s.getUserInvite(ctx, r.PathValue("inviteType"), inviteID)
		}
		if errors.Is(err, thunderdome.ErrInviteNotFound) {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetUserInvite error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("invite_id", inviteID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}
		if !strings.EqualFold(user.Email, email) {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVITE_EMAIL_MISMATCH"))
			return
		}

		s.Success(w, r, http.StatusOK, invite, nil)
	}
}

// notifyAddedToTeam tells a user that someone else added them to a team.
// A failure is only logged, as they have been added either way.
func (s *Service) notifyAddedToTeam(ctx context.Context, teamID string, userID string) {
	if sessionUserID, _ := ctx.Value(contextKeyUserID).(string); sessionUserID == userID {
		return
	}

	if err := s.NotificationDataSvc.NotifyAddedToTeam(ctx, teamID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifyAddedToTeam error", zap.Error(err),
			zap.String("team_id", teamID), zap.String("entity_user_id", userID))
	}
}

// notifyNewSupportTicket tells the admins that a support ticket was submitted.
// A failure is only logged, as the ticket has been created either way.
func (s *Service) notifyNewSupportTicket(ctx context.Context, ticketID string) {
	if err := s.NotificationDataSvc.NotifyNewSupportTicket(ctx, ticketID); err != nil {
		s.Logger.Ctx(ctx).Error("notifyNewSupportTicket error", zap.Error(err), zap.String("ticket_id", ticketID))
	}
}

// notifySupportTicketAssigned tells an admin that someone else assigned them a support ticket.
// A failure is only logged, as it has been assigned either way.
func (s *Service) notifySupportTicketAssigned(ctx context.Context, ticketID string, userID string) {
	if sessionUserID, _ := ctx.Value(contextKeyUserID).(string); strings.EqualFold(sessionUserID, userID) {
		return
	}

	if err := s.NotificationDataSvc.NotifySupportTicketAssigned(ctx, ticketID, userID); err != nil {
		s.Logger.Ctx(ctx).Error("notifySupportTicketAssigned error", zap.Error(err),
			zap.String("ticket_id", ticketID), zap.String("entity_user_id", userID))
	}
}

// handleGetItemEmailPreferences gets what the user wants emailed about work items
//
//	@Summary		Get Work Item Email Preferences
//	@Description	Gets which work item notifications the user wants emailed
//	@Tags			user
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ItemEmailPreferences}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/email-preferences [get]
func (s *Service) handleGetItemEmailPreferences() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId")
		if !ok {
			return
		}
		userID := ids[0]

		prefs, err := s.NotificationDataSvc.GetItemEmailPreferences(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetItemEmailPreferences error", zap.Error(err),
				zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, prefs, nil)
	}
}

// handleSetItemEmailPreferences saves what the user wants emailed about work items
//
//	@Summary		Update Work Item Email Preferences
//	@Description	Saves which work item notifications the user wants emailed
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId		path		string								true	"the user ID"
//	@Param			preferences	body		thunderdome.ItemEmailPreferences	true	"the preferences"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemEmailPreferences}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/email-preferences [put]
func (s *Service) handleSetItemEmailPreferences() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId")
		if !ok {
			return
		}
		userID := ids[0]

		// a client from before roadmaps, wiki pages, retros or digests were emailed does not send those choices, which stay on
		prefs := thunderdome.ItemEmailPreferences{Roadmaps: true, Wiki: true, WikiAutoWatch: true, Retros: true, Digests: true}
		data, err := io.ReadAll(r.Body)
		if err == nil {
			err = json.Unmarshal(data, &prefs)
		}
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := s.NotificationDataSvc.SetItemEmailPreferences(ctx, userID, prefs); err != nil {
			s.Logger.Ctx(ctx).Error("handleSetItemEmailPreferences error", zap.Error(err),
				zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, prefs, nil)
	}
}
