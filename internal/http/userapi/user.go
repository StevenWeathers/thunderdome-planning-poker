package userapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/registration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/microcosm-cc/bluemonday"

	"go.uber.org/zap"

	"github.com/anthonynsimon/bild/transform"
	"github.com/ipsn/go-adorable"
	"github.com/o1egl/govatar"
)

// handleSessionUserProfile returns the users profile by session user ID
//
//	@Summary		Get Session User Profile
//	@Description	Gets a users profile by session user ID
//	@Tags			auth, user
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		403	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/auth/user [get]
func (s *Service) handleSessionUserProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		user, userErr := s.UserDataSvc.GetUserByID(ctx, sessionUserID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleSessionUserProfile error", zap.Error(userErr),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		web.Success(w, http.StatusOK, user, nil)
	}
}

// handleUserProfile returns the users profile if it matches their session
//
//	@Summary		Get User Profile
//	@Description	Gets a users profile
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId} [get]
func (s *Service) handleUserProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, userErr := s.UserDataSvc.GetUserByID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserProfile error", zap.Error(userErr),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		web.Success(w, http.StatusOK, user, nil)
	}
}

type userprofileUpdateRequestBody struct {
	Name                 string `json:"name" validate:"required,max=64"`
	Avatar               string `json:"avatar" validate:"max=128"`
	NotificationsEnabled bool   `json:"notificationsEnabled"`
	Country              string `json:"country" validate:"omitempty,len=2"`
	Locale               string `json:"locale" validate:"omitempty,len=2"`
	Company              string `json:"company" validate:"max=256"`
	JobTitle             string `json:"jobTitle" validate:"max=128"`
	Email                string `json:"email" validate:"omitempty,email"`
	Theme                string `json:"theme" validate:"max=5"`
	// SingleKeyShortcutsDisabled is left as it is when not given
	SingleKeyShortcutsDisabled *bool `json:"singleKeyShortcutsDisabled"`
} //	@name	http.userprofileUpdateRequestBody

// handleUserProfileUpdate attempts to update users profile
//
//	@Summary		Update User Profile
//	@Description	Update a users profile
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string							true	"the user ID"
//	@Param			user	body	userprofileUpdateRequestBody	true	"the user profile object to update"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId} [put]
func (s *Service) handleUserProfileUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		sessionUserType := ctx.Value(web.ContextKeyUserType).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var profile = userprofileUpdateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &profile)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(profile)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		invalidUsername := web.ContainsLink(profile.Name)
		if invalidUsername {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_USERNAME"))
			return
		}

		if sessionUserType == thunderdome.AdminUserType {
			_, _, vErr := registration.ValidateAccount(profile.Name, profile.Email)
			if vErr != nil {
				web.Failure(w, http.StatusBadRequest, vErr)
				return
			}
			updateErr := s.UserDataSvc.UpdateUserAccount(ctx, userID, profile.Name, profile.Email, profile.Avatar, profile.NotificationsEnabled, profile.Country, profile.Locale, profile.Company, profile.JobTitle, profile.Theme)
			if updateErr != nil {
				s.Logger.Ctx(ctx).Error("handleUserProfileUpdate error", zap.Error(updateErr),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
				web.Failure(w, http.StatusInternalServerError, updateErr)
				return
			}
		} else {
			var updateErr error
			if !s.Config.LdapEnabled {
				if profile.Name == "" {
					web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_USERNAME"))
					return
				}
				updateErr = s.UserDataSvc.UpdateUserProfile(ctx, userID, profile.Name, profile.Avatar, profile.NotificationsEnabled, profile.Country, profile.Locale, profile.Company, profile.JobTitle, profile.Theme)
			} else {
				updateErr = s.UserDataSvc.UpdateUserProfileLdap(ctx, userID, profile.Avatar, profile.NotificationsEnabled, profile.Country, profile.Locale, profile.Company, profile.JobTitle, profile.Theme)
			}
			if updateErr != nil {
				s.Logger.Ctx(ctx).Error("handleUserProfileUpdate error", zap.Error(updateErr),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
				web.Failure(w, http.StatusInternalServerError, updateErr)
				return
			}
		}

		if profile.SingleKeyShortcutsDisabled != nil {
			updateErr := s.UserDataSvc.SetSingleKeyShortcutsDisabled(ctx, userID, *profile.SingleKeyShortcutsDisabled)
			if updateErr != nil {
				s.Logger.Ctx(ctx).Error("handleUserProfileUpdate error", zap.Error(updateErr),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
				web.Failure(w, http.StatusInternalServerError, updateErr)
				return
			}
		}

		user, userErr := s.UserDataSvc.GetUserByID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserProfileUpdate error", zap.Error(userErr),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		web.Success(w, http.StatusOK, user, nil)
	}
}

// handleUserDelete attempts to delete a users account
//
//	@Summary		Delete User
//	@Description	Deletes a user
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId} [delete]
func (s *Service) handleUserDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		user, userErr := s.UserDataSvc.GetUserByID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDelete error", zap.Error(userErr),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		updateErr := s.UserDataSvc.DeleteUser(ctx, userID)
		if updateErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDelete error", zap.Error(updateErr),
				zap.String("user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, updateErr)
			return
		}

		// don't attempt to send email to guest users
		if user.Email != "" {
			emailErr := s.Email.SendDeleteConfirmation(user.Name, user.Email)
			if emailErr != nil {
				s.Logger.Ctx(ctx).Error("handleUserDelete error sending delete confirmation email", zap.Error(emailErr),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			}
		}

		// don't clear admins user cookies when deleting other users
		if userID == sessionUserID {
			s.Cookie.ClearUserCookies(w)
		}

		s.DisconnectUser(userID)
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleVerifyRequest sends verification Email
//
//	@Summary		Request Verification Email
//	@Description	Sends verification Email
//	@Tags			user
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Success		400		object	http.standardJsonResponse{}
//	@Success		500		object	http.standardJsonResponse{}
//	@Router			/users/{userId}/request-verify [post]
func (s *Service) handleVerifyRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, verifyID, err := s.AuthDataSvc.UserVerifyRequest(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleVerifyRequest error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		emailErr := s.Email.SendEmailVerification(user.Name, user.Email, verifyID)
		if emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleVerifyRequest error sending email verification", zap.Error(emailErr),
				zap.String("entity_user_id", userID), zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, emailErr)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetActiveCountries gets a list of registered users countries
//
//	@Summary		Get Active Countries
//	@Description	Gets a list of users countries
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{[]string}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Router			/active-countries [get]
func (s *Service) handleGetActiveCountries() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		countries, err := s.UserDataSvc.GetActiveCountries(ctx)

		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetActiveCountries error", zap.Error(err),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		w.Header().Set("Cache-Control", "max-age=3600") // cache for 1 hour just to decrease load
		web.Success(w, http.StatusOK, countries, nil)
	}
}

// handleUserAvatar creates an avatar for the given user by ID
func (s *Service) handleUserAvatar() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		width, _ := strconv.Atoi(r.PathValue("width"))
		userID := r.PathValue("id")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		avatarGender := govatar.MALE
		userGender := r.PathValue("avatar")
		if userGender == "female" {
			avatarGender = govatar.FEMALE
		}

		var avatar image.Image
		if s.Config.AvatarService == "govatar" {
			avatar, _ = govatar.GenerateForUsername(avatarGender, userID)
		} else { // must be goadorable
			var err error
			avatar, _, err = image.Decode(bytes.NewReader(adorable.PseudoRandom([]byte(userID))))
			if err != nil {
				s.Logger.Ctx(ctx).Error(err.Error())
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}

		img := transform.Resize(avatar, width, width, transform.Linear)
		buffer := new(bytes.Buffer)

		if err := png.Encode(buffer, img); err != nil {
			s.Logger.Ctx(ctx).Error("handleUserAvatar error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.Stringp("session_user_id", sessionUserID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", strconv.Itoa(len(buffer.Bytes())))

		if _, err := w.Write(buffer.Bytes()); err != nil {
			s.Logger.Ctx(ctx).Error("handleUserAvatar error", zap.Error(err), zap.String("entity_user_id", userID),
				zap.Stringp("session_user_id", sessionUserID))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
}

// handleUserOrganizationInvite processes an organization invite for the user
//
//	@Summary		User Organization Invite
//	@Description	Processes an organization invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/organization/{inviteId} [post]
func (s *Service) handleUserOrganizationInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		orgInvite, err := s.OrganizationDataSvc.OrganizationUserGetInviteByID(ctx, inviteID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if user.Email != orgInvite.Email {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVITE_EMAIL_MISMATCH"))
			return
		}
		s.VerifyInvitedUser(ctx, user)

		orgID, inviteErr := s.OrganizationDataSvc.OrganizationAddUser(ctx, orgInvite.OrganizationID, userID, orgInvite.Role)
		if inviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserOrganizationInvite error adding invited user to organization",
				zap.Error(inviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", orgInvite.InviteID))
			failure.Reporter{Logger: s.Logger}.Member(w, r, inviteErr)
			return
		}

		delInviteErr := s.OrganizationDataSvc.OrganizationDeleteUserInvite(ctx, orgInvite.OrganizationID, orgInvite.InviteID)
		if delInviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserOrganizationInvite error deleting user invite to organization",
				zap.Error(delInviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", orgInvite.InviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		organization, orgErr := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		if orgErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserOrganizationInvite error getting organization",
				zap.Error(delInviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", orgInvite.InviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		result := thunderdome.UserOrganization{
			Organization: *organization,
			Role:         orgInvite.Role,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleRejectUserOrganizationInvite deletes an organization invite for the user
//
//	@Summary		Reject User Organization Invite
//	@Description	Rejects an organization invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/organization/{inviteId} [delete]
func (s *Service) handleRejectUserOrganizationInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserOrganizationInvite get user error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		invite, err := s.OrganizationDataSvc.OrganizationUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserOrganizationInvite get invite error", zap.Error(err),
				zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if !strings.EqualFold(user.Email, invite.Email) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		err = s.OrganizationDataSvc.OrganizationDeleteUserInvite(ctx, invite.OrganizationID, invite.InviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserOrganizationInvite delete invite error", zap.Error(err),
				zap.String("invite_id", invite.InviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type pendingUserInvitesResponse struct {
	OrganizationInvites []thunderdome.OrganizationUserInvite `json:"organizationInvites"`
	DepartmentInvites   []thunderdome.DepartmentUserInvite   `json:"departmentInvites"`
	TeamInvites         []thunderdome.TeamUserInvite         `json:"teamInvites"`
	ProjectInvites      []thunderdome.ProjectUserInvite      `json:"projectInvites"`
} //	@name	http.pendingUserInvitesResponse

// handleGetPendingUserInvites gets pending invites for a verified user
//
//	@Summary		Get Pending User Invites
//	@Description	Get all pending organization, department, and team invites for the current verified user
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=pendingUserInvitesResponse}
//	@Success		400		object	http.standardJsonResponse{}
//	@Success		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/invites [get]
func (s *Service) handleGetPendingUserInvites() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPendingUserInvites error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		userEmail := strings.ToLower(user.Email)

		organizationInvites, err := s.OrganizationDataSvc.OrganizationGetUserPendingInvites(ctx, userEmail)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPendingUserInvites organization invites error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		departmentInvites, err := s.OrganizationDataSvc.DepartmentGetUserPendingInvites(ctx, userEmail)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPendingUserInvites department invites error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		teamInvites, err := s.TeamDataSvc.TeamGetUserPendingInvites(ctx, userEmail)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetPendingUserInvites team invites error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		projectInvites := make([]thunderdome.ProjectUserInvite, 0)
		if s.Config.FeatureProject {
			projectInvites, err = s.ProjectDataSvc.ProjectGetUserPendingInvites(ctx, userEmail)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleGetPendingUserInvites project invites error", zap.Error(err),
					zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
		}

		result := pendingUserInvitesResponse{
			OrganizationInvites: organizationInvites,
			DepartmentInvites:   departmentInvites,
			TeamInvites:         teamInvites,
			ProjectInvites:      projectInvites,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleUserDepartmentInvite processes an department invite for the user
//
//	@Summary		User Department Invite
//	@Description	Processes an department invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/department/{inviteId} [post]
func (s *Service) handleUserDepartmentInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		deptInvite, err := s.OrganizationDataSvc.DepartmentUserGetInviteByID(ctx, inviteID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if user.Email != deptInvite.Email {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVITE_EMAIL_MISMATCH"))
			return
		}
		s.VerifyInvitedUser(ctx, user)

		dept, deptErr := s.OrganizationDataSvc.DepartmentGetByID(ctx, deptInvite.DepartmentID)
		if deptErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDepartmentInvite get department error", zap.Error(deptErr),
				zap.String("department_id", dept.ID),
				zap.String("session_user_id", *sessionUserID))
			web.Failure(w, http.StatusInternalServerError, deptErr)
			return
		}

		org, orgErr := s.OrganizationDataSvc.OrganizationGetByID(ctx, dept.OrganizationID)
		if orgErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDepartmentInvite get organization error", zap.Error(orgErr),
				zap.String("organization_id", org.ID),
				zap.String("department_id", dept.ID),
				zap.String("session_user_id", *sessionUserID))
			web.Failure(w, http.StatusInternalServerError, orgErr)
			return
		}

		parentRole := invitedParentRole(deptInvite.Role)
		_, orgAddErr := s.OrganizationDataSvc.OrganizationUpsertUser(ctx, org.ID, userID, parentRole)
		if orgAddErr != nil {
			s.Logger.Ctx(ctx).Error(
				"handleUserDepartmentInvite upsert organization user error", zap.Error(orgAddErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("organization_id", org.ID),
				zap.String("department_id", dept.ID),
				zap.String("user_id", userID), zap.String("user_role", parentRole))
			web.Failure(w, http.StatusInternalServerError, orgAddErr)
			return
		}

		_, inviteErr := s.OrganizationDataSvc.DepartmentAddUser(ctx, deptInvite.DepartmentID, userID, deptInvite.Role)
		if inviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDepartmentInvite error adding invited user to organization",
				zap.Error(inviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", deptInvite.InviteID))
			failure.Reporter{Logger: s.Logger}.Member(w, r, inviteErr)
			return
		}

		delInviteErr := s.OrganizationDataSvc.DepartmentDeleteUserInvite(ctx, deptInvite.DepartmentID, deptInvite.InviteID)
		if delInviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserDepartmentInvite error deleting user invite to organization",
				zap.Error(delInviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", deptInvite.InviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		result := thunderdome.UserDepartment{
			Department: *dept,
			Role:       deptInvite.Role,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleRejectUserDepartmentInvite deletes a department invite for the user
//
//	@Summary		Reject User Department Invite
//	@Description	Rejects a department invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/department/{inviteId} [delete]
func (s *Service) handleRejectUserDepartmentInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserDepartmentInvite get user error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		invite, err := s.OrganizationDataSvc.DepartmentUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserDepartmentInvite get invite error", zap.Error(err),
				zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if !strings.EqualFold(user.Email, invite.Email) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		err = s.OrganizationDataSvc.DepartmentDeleteUserInvite(ctx, invite.DepartmentID, invite.InviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserDepartmentInvite delete invite error", zap.Error(err),
				zap.String("invite_id", invite.InviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleUserTeamInvite processes a team invite for the user
//
//	@Summary		User Team Invite
//	@Description	Processes a team invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/team/{inviteId} [post]
func (s *Service) handleUserTeamInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		teamInvite, err := s.TeamDataSvc.TeamUserGetInviteByID(ctx, inviteID)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if user.Email != teamInvite.Email {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVITE_EMAIL_MISMATCH"))
			return
		}
		s.VerifyInvitedUser(ctx, user)

		team, teamErr := s.TeamDataSvc.TeamGetByID(ctx, teamInvite.TeamID)
		if teamErr != nil {
			s.Logger.Ctx(ctx).Error("handleTeamInviteUser error", zap.Error(teamErr),
				zap.String("team_id", teamInvite.TeamID), zap.String("session_user_id", *sessionUserID))
			web.Failure(w, http.StatusInternalServerError, teamErr)
			return
		}

		parentRole := invitedParentRole(teamInvite.Role)

		if team.OrganizationID != "" {
			_, orgAddErr := s.OrganizationDataSvc.OrganizationUpsertUser(ctx, team.OrganizationID, userID, parentRole)
			if orgAddErr != nil {
				s.Logger.Ctx(ctx).Error(
					"handleTeamInviteUser upsert organization user error", zap.Error(orgAddErr),
					zap.String("session_user_id", *sessionUserID),
					zap.String("organization_id", team.OrganizationID),
					zap.String("user_id", userID), zap.String("user_role", parentRole))
				web.Failure(w, http.StatusInternalServerError, orgAddErr)
				return
			}
		}

		if team.DepartmentID != "" {
			dept, deptErr := s.OrganizationDataSvc.DepartmentGetByID(ctx, team.DepartmentID)
			if deptErr != nil {
				s.Logger.Ctx(ctx).Error("handleTeamInviteUser get department error", zap.Error(deptErr),
					zap.String("department_id", dept.ID),
					zap.String("session_user_id", *sessionUserID))
				web.Failure(w, http.StatusInternalServerError, deptErr)
				return
			}

			org, orgErr := s.OrganizationDataSvc.OrganizationGetByID(ctx, dept.OrganizationID)
			if orgErr != nil {
				s.Logger.Ctx(ctx).Error("handleTeamInviteUser get organization error", zap.Error(orgErr),
					zap.String("organization_id", org.ID),
					zap.String("department_id", dept.ID),
					zap.String("session_user_id", *sessionUserID))
				web.Failure(w, http.StatusInternalServerError, orgErr)
				return
			}

			team.OrganizationID = org.ID

			_, orgAddErr := s.OrganizationDataSvc.OrganizationUpsertUser(ctx, org.ID, userID, parentRole)
			if orgAddErr != nil {
				s.Logger.Ctx(ctx).Error(
					"handleTeamInviteUser upsert organization user error", zap.Error(orgAddErr),
					zap.String("session_user_id", *sessionUserID),
					zap.String("organization_id", org.ID),
					zap.String("department_id", dept.ID),
					zap.String("user_id", userID), zap.String("user_role", parentRole))
				web.Failure(w, http.StatusInternalServerError, orgAddErr)
				return
			}

			_, deptAddErr := s.OrganizationDataSvc.DepartmentUpsertUser(ctx, team.DepartmentID, userID, parentRole)
			if deptAddErr != nil {
				s.Logger.Ctx(ctx).Error(
					"handleTeamInviteUser upsert department user error", zap.Error(deptAddErr),
					zap.String("session_user_id", *sessionUserID),
					zap.String("department_id", team.DepartmentID),
					zap.String("user_id", userID), zap.String("user_role", parentRole))
				web.Failure(w, http.StatusInternalServerError, deptAddErr)
				return
			}
		}

		_, inviteErr := s.TeamDataSvc.TeamAddUser(ctx, teamInvite.TeamID, userID, teamInvite.Role)
		if inviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error adding invited user to team", zap.Error(inviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", teamInvite.InviteID))
			failure.Reporter{Logger: s.Logger}.Member(w, r, inviteErr)
			return
		}

		delInviteErr := s.TeamDataSvc.TeamDeleteUserInvite(ctx, teamInvite.TeamID, teamInvite.InviteID)
		if delInviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserRegistration error deleting user invite to team", zap.Error(delInviteErr),
				zap.String("session_user_id", *sessionUserID),
				zap.String("invite_id", teamInvite.InviteID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		result := thunderdome.UserTeam{
			Team: *team,
			Role: teamInvite.Role,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleRejectUserTeamInvite deletes a team invite for the user
//
//	@Summary		Reject User Team Invite
//	@Description	Rejects a team invite for the user
//	@Tags			user
//	@Param			userId		path	string	true	"the user ID"
//	@Param			inviteId	path	string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Router			/users/{userId}/invite/team/{inviteId} [delete]
func (s *Service) handleRejectUserTeamInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		inviteID := r.PathValue("inviteId")
		idErr = validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		user, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserTeamInvite get user error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		invite, err := s.TeamDataSvc.TeamUserGetInviteByID(ctx, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserTeamInvite get invite error", zap.Error(err),
				zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		if !strings.EqualFold(user.Email, invite.Email) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		err = s.TeamDataSvc.TeamDeleteUserInvite(ctx, invite.TeamID, invite.InviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRejectUserTeamInvite delete invite error", zap.Error(err),
				zap.String("invite_id", invite.InviteID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleUserCredential returns the users credential if they have one
//
//	@Summary		Get User Credential
//	@Description	Gets a users credential
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.Credential}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/credential [get]
func (s *Service) handleUserCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		credential, userErr := s.UserDataSvc.GetUserCredentialByUserID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleUserCredential error", zap.Error(userErr),
				zap.String("entity_user_id", userID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		web.Success(w, http.StatusOK, credential, nil)
	}
}

// handleChangeEmailRequest attempts to send a change email Email
//
//	@Summary		Change Email Request
//	@Description	Sends a change email request Email to user
//	@Tags			auth
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/user/{userId}/email-change [post]
func (s *Service) handleChangeEmailRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ssoEnabled() {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "SSO_ENABLED"))
			return
		}

		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		u, userErr := s.UserDataSvc.GetUserByID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailRequest error", zap.Error(userErr),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		changeId, changeErr := s.UserDataSvc.RequestEmailChange(ctx, userID)
		if changeErr == nil {
			emailErr := s.Email.SendEmailChangeRequest(u.Name, u.Email, changeId)

			if emailErr != nil {
				s.Logger.Ctx(ctx).Error("handleChangeEmailRequest error", zap.Error(emailErr),
					zap.String("session_user_id", sessionUserID),
					zap.String("user_id", userID))
				web.Failure(w, http.StatusInternalServerError, emailErr)
				return
			}
		} else {
			s.Logger.Ctx(ctx).Error("handleChangeEmailRequest error", zap.Error(changeErr),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type changeEmailRequestBody struct {
	Email string `json:"email" validate:"required,email"`
} //	@name	http.changeEmailRequestBody

// handleChangeEmailAction emails a confirmation link to the user's requested new email
//
//	@Summary		Change Email Action
//	@Description	Sends a confirmation link to the new email, the email is unchanged until it is confirmed
//	@Description	Requires a valid change ID, sent to the current email
//	@Tags			auth
//	@Produce		json
//	@Param			userId		path	string					true	"the user ID"
//	@Param			changeId	path	string					true	"the change ID"
//	@Param			user		body	changeEmailRequestBody	true	"the new email"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/user/{userId}/email-change/{changeId} [post]
func (s *Service) handleChangeEmailAction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ssoEnabled() {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "SSO_ENABLED"))
			return
		}

		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		changeId := r.PathValue("changeId")
		idErr = validate.Var(changeId, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		u, userErr := s.UserDataSvc.GetUserByID(ctx, userID)
		if userErr != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailAction error", zap.Error(userErr),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, userErr)
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var cr = changeEmailRequestBody{}
		jsonErr := json.Unmarshal(body, &cr)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(cr)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		newEmail := thunderdome.SanitizeEmail(cr.Email)

		token, changeErr := s.UserDataSvc.StartNewEmailVerification(ctx, userID, changeId, newEmail)
		if changeErr != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailAction error", zap.Error(changeErr),
				zap.String("session_user_id", sessionUserID), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, changeErr)
			return
		}

		if emailErr := s.Email.SendNewEmailVerification(u.Name, newEmail, token); emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailAction error", zap.Error(emailErr),
				zap.String("session_user_id", sessionUserID), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, emailErr)
			return
		}

		web.Success(w, http.StatusOK, u, changeEmailMeta{NewEmail: newEmail})
	}
}

type changeEmailMeta struct {
	// NewEmail is the address the confirmation link was sent to
	NewEmail string `json:"newEmail"`
}

// handleChangeEmailConfirm changes the user's email with the token sent to the new address. It requires the
// user's session too, so that only someone with both the account and the new mailbox can complete it.
//
//	@Summary		Change Email Confirm
//	@Description	Changes the users email with the token sent to the new email
//	@Tags			auth
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Param			token	path	string	true	"the token sent to the new email"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/email-change/{token}/confirm [post]
func (s *Service) handleChangeEmailConfirm() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ssoEnabled() {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "SSO_ENABLED"))
			return
		}

		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		token := r.PathValue("token")
		for _, id := range []string{userID, token} {
			if idErr := validate.Var(id, "required,uuid"); idErr != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
				return
			}
		}

		u, err := s.UserDataSvc.GetUserByID(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailConfirm error", zap.Error(err),
				zap.String("session_user_id", sessionUserID), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		oldEmail := u.Email

		newEmail, err := s.UserDataSvc.ConfirmEmailChange(ctx, userID, token)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailConfirm error", zap.Error(err),
				zap.String("session_user_id", sessionUserID), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		// only log, the change is already made
		if emailErr := s.Email.SendEmailChangeConfirmation(u.Name, oldEmail, newEmail); emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleChangeEmailConfirm error", zap.Error(emailErr),
				zap.String("session_user_id", sessionUserID), zap.String("user_id", userID))
		}

		u.Email, u.Verified = newEmail, true
		web.Success(w, http.StatusOK, u, nil)
	}
}

type supportTicketRequestBody struct {
	FullName string `json:"fullName" validate:"required" maxLength:"255" minLength:"2"`
	Email    string `json:"email" validate:"required,email"`
	Inquiry  string `json:"inquiry" validate:"required" maxLength:"2500" minLength:"10"`
} //	@name	http.supportTicketRequestBody

// handleCreateSupportTicket creates a support ticket for the session user
//
//	@Summary		Create Support Ticket
//	@Description	Creates a support ticket for the session user
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.SupportTicket}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/support-ticket [post]
func (s *Service) handleCreateSupportTicket() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var cr = supportTicketRequestBody{}
		jsonErr := json.Unmarshal(body, &cr)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(cr)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		p := bluemonday.StrictPolicy()
		cr.FullName = p.Sanitize(strings.TrimSpace(cr.FullName))
		cr.Email = p.Sanitize(strings.TrimSpace(cr.Email))
		cr.Inquiry = p.Sanitize(strings.TrimSpace(cr.Inquiry))

		ticket, ticketErr := s.UserDataSvc.CreateSupportTicket(ctx, userID, cr.FullName, cr.Email, cr.Inquiry)
		if errors.Is(ticketErr, thunderdome.ErrSupportTicketLimit) {
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, ticketErr.Error()))
			return
		}
		if ticketErr != nil {
			s.Logger.Ctx(ctx).Error("handleCreateSupportTicket error", zap.Error(ticketErr),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, ticketErr)
			return
		}

		s.notifyNewSupportTicket(ctx, ticket.ID)

		// send email to admins in background
		go func(ctx context.Context) {
			adminUsers, _, adminErr := s.AdminDataSvc.ListAdminUsers(ctx, 10, 0)
			if adminErr != nil {
				s.Logger.Ctx(ctx).Error("handleCreateSupportTicket error", zap.Error(adminErr),
					zap.String("session_user_id", sessionUserID),
					zap.String("user_id", userID))
				return
			}

			for _, adminUser := range adminUsers {
				if adminUser.Disabled {
					continue
				}
				emailErr := s.Email.SendNewTicketToAdmins(*adminUser, ticket.ID)
				if emailErr != nil {
					s.Logger.Ctx(ctx).Error("handleCreateSupportTicket error", zap.Error(emailErr),
						zap.String("session_user_id", sessionUserID),
						zap.String("user_id", userID))
				}
			}
		}(context.WithoutCancel(ctx))

		web.Success(w, http.StatusOK, ticket, nil)
	}
}
