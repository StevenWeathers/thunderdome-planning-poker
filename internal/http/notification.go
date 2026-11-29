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

type notificationsReadRequestBody struct {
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

// handleMarkUserNotificationsRead marks the user's notifications as read
//
//	@Summary		Mark User Notifications Read
//	@Description	Marks the listed notifications as read
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId			path		string							true	"the user ID"
//	@Param			notifications	body		notificationsReadRequestBody	true	"the notification IDs"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/read [put]
func (s *Service) handleMarkUserNotificationsRead() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId")
		if !ok {
			return
		}
		userID := ids[0]

		var body notificationsReadRequestBody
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

		if err := s.NotificationDataSvc.MarkNotificationsRead(ctx, userID, body.IDs); err != nil {
			s.Logger.Ctx(ctx).Error("handleMarkUserNotificationsRead error", zap.Error(err),
				zap.String("entity_user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleDismissUserNotification stops listing one of the user's notifications
//
//	@Summary		Dismiss User Notification
//	@Description	Stops listing the notification. What it's about, such as a pending invite, is left as it is.
//	@Tags			user
//	@Produce		json
//	@Param			userId			path		string	true	"the user ID"
//	@Param			notificationId	path		string	true	"the notification ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/{notificationId} [delete]
func (s *Service) handleDismissUserNotification() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := s.pathIDs(w, r, "userId", "notificationId")
		if !ok {
			return
		}
		userID, notificationID := ids[0], ids[1]

		if err := s.NotificationDataSvc.DismissNotification(ctx, userID, notificationID); err != nil {
			s.Logger.Ctx(ctx).Error("handleDismissUserNotification error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("notification_id", notificationID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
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
//	@Param			inviteId	path		string	true	"the invite ID"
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
