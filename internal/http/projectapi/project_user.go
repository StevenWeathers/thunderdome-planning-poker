package projectapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectAddUserRequestBody struct {
	UserID string `json:"user_id" validate:"required,uuid"`
	Role   string `json:"role" enums:"MEMBER,ADMIN,VIEWER" validate:"required,oneof=MEMBER ADMIN VIEWER"`
} //	@name	http.projectAddUserRequestBody

type projectUpdateUserRequestBody struct {
	Role string `json:"role" enums:"MEMBER,ADMIN,VIEWER" validate:"required,oneof=MEMBER ADMIN VIEWER"`
} //	@name	http.projectUpdateUserRequestBody

// userInProjectOwner reports whether the user belongs to the organization the project is part of, or for a project
// of a team without one, to that team
func (s *Service) userInProjectOwner(ctx context.Context, scope *thunderdome.ProjectScope, userID string) bool {
	if scope.OrganizationID != "" {
		_, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, scope.OrganizationID)
		return err == nil
	}

	roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, scope.TeamID)

	return err == nil && roles.TeamRole != nil
}

// notifyAddedToProject emails someone who was added without an invite. The user is already added, so a failure is
// only logged.
func (s *Service) notifyAddedToProject(ctx context.Context, projectID string, userID string) {
	if sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string); sessionUserID == userID {
		return
	}

	user, err := s.UserDataSvc.GetUserByID(ctx, userID)
	if err == nil && user.Email == "" {
		return
	}
	var project *thunderdome.Project
	if err == nil {
		project, err = s.ProjectDataSvc.GetProjectByID(ctx, projectID)
	}
	if err == nil && project != nil {
		err = s.Email.SendProjectAdded(project.Name, user.Email, projectID)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("notify added to project error", zap.Error(err),
			zap.String("project_id", projectID), zap.String("entity_user_id", userID))
	}
}

// handleLeaveProject removes a user from a project they were invited to from outside its owner
//
//	@Summary		Leave Project
//	@Description	give up the role on a project, only for users from outside the organization or team that owns it
//	@Tags			project
//	@Produce		json
//	@Param			userId		path		string	true	"the user ID"
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/projects/{projectId} [delete]
func (s *Service) handleLeaveProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId", "projectId")
		if !ok {
			return
		}

		scope, err := s.ProjectDataSvc.GetProjectScope(r.Context(), ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "leave project", err, zap.String("project_id", ids[1]))
			return
		}
		if s.userInProjectOwner(r.Context(), scope, ids[0]) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_LEAVE_NOT_ALLOWED"))
			return
		}

		if err := s.ProjectDataSvc.ProjectRemoveUser(r.Context(), ids[1], ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "leave project", err, zap.String("project_id", ids[1]))
			return
		}
		s.DisconnectFormerTeamMembers(r.Context())

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectUsers gets the direct members of a project
//
//	@Summary		Get Project Users
//	@Description	get the users added to the project, emails are only shown to project admins
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectUser}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/users [get]
func (s *Service) handleGetProjectUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)

		users, count, err := s.ProjectDataSvc.GetProjectUsers(ctx, ids[0], limit, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project users", err, zap.String("project_id", ids[0]))
			return
		}

		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		if role != thunderdome.AdminUserType && userType != thunderdome.AdminUserType {
			for _, user := range users {
				user.Email = ""
			}
		}

		web.Success(w, http.StatusOK, users, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleProjectAddUser adds a user who already belongs to the project's organization or team
//
//	@Summary		Add Project User
//	@Description	add a user of the project's organization, or of its team when it has none
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			user		body		projectAddUserRequestBody	true	"the user to add"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/users [post]
func (s *Service) handleProjectAddUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		scope, projectID, ok := s.projectScope(w, r)
		if !ok {
			return
		}
		var body projectAddUserRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}

		if err := s.ProjectDataSvc.ProjectRefuseDisabled(ctx, projectID, body.UserID, ""); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "add project user", err, zap.String("project_id", projectID))
			return
		}
		if !s.userInProjectOwner(ctx, scope, body.UserID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_BE_INVITED"))
			return
		}

		if err := s.ProjectDataSvc.ProjectAddUser(ctx, projectID, body.UserID, body.Role); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "add project user", err, zap.String("project_id", projectID))
			return
		}
		s.notifyAddedToProject(ctx, projectID, body.UserID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectUpdateUser changes a project member's role
//
//	@Summary		Update Project User
//	@Description	change the role of a user added to the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			userId		path		string							true	"the user ID"
//	@Param			user		body		projectUpdateUserRequestBody	true	"the new role"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/users/{userId} [put]
func (s *Service) handleProjectUpdateUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "userId")
		if !ok {
			return
		}
		var body projectUpdateUserRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}

		if err := s.ProjectDataSvc.ProjectUpdateUser(r.Context(), ids[0], ids[1], body.Role); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "update project user", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectRemoveUser removes a project member
//
//	@Summary		Remove Project User
//	@Description	remove a user added to the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			userId		path		string	true	"the user ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/users/{userId} [delete]
func (s *Service) handleProjectRemoveUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "userId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.ProjectRemoveUser(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "remove project user", err, zap.String("project_id", ids[0]))
			return
		}
		s.DisconnectFormerTeamMembers(r.Context())

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectUserInvites gets a project's pending invites
//
//	@Summary		Get Project Invites
//	@Description	get the project's pending invites and those that expired in the last 30 days
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectUserInvite}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/invites [get]
func (s *Service) handleGetProjectUserInvites() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		invites, err := s.ProjectDataSvc.ProjectGetUserInvites(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project invites", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, invites, nil)
	}
}

// handleProjectInviteUser invites someone to a project by email
//
//	@Summary		Invite Project User
//	@Description	add a user by email. People of the project's organization, or its team when it has none, are added
//	@Description	right away and anyone else is sent an invite, which needs the project to be subscribed where the
//	@Description	instance requires subscriptions.
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			user		body		orgapi.TeamInviteUserRequestBody	true	"the user to invite"
//	@Success		200			{object}	http.standardJsonResponse{meta=orgapi.UserAddMeta}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/invites [post]
func (s *Service) handleProjectInviteUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		scope, projectID, ok := s.projectScope(w, r)
		if !ok {
			return
		}
		var body orgapi.TeamInviteUserRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		fail := func(err error) {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "invite project user", err, zap.String("project_id", projectID))
		}

		email, err := s.OrgAPI().InviteEmail(ctx, body.Email)
		if err != nil {
			fail(err)
			return
		}

		// only people outside the project's organization, or its team when it has none, need an invite
		user, userErr := s.UserDataSvc.GetUserByEmail(ctx, email)
		if userErr != nil && !errors.Is(userErr, sql.ErrNoRows) {
			fail(userErr)
			return
		}
		if err := s.ProjectDataSvc.ProjectRefuseDisabled(ctx, projectID, "", email); err != nil {
			fail(err)
			return
		}
		if userErr == nil && s.userInProjectOwner(ctx, scope, user.ID) {
			if err := s.ProjectDataSvc.ProjectAddUser(ctx, projectID, user.ID, body.Role); err != nil {
				fail(err)
				return
			}
			s.notifyAddedToProject(ctx, projectID, user.ID)
			web.Success(w, http.StatusOK, nil, orgapi.UserAddMeta{Invited: false, Added: true})
			return
		}

		if !s.confirmOutsideInvite(w, r, projectID) {
			return
		}

		project, err := s.ProjectDataSvc.GetProjectByID(ctx, projectID)
		if err == nil && project == nil {
			err = thunderdome.ErrProjectNotFound
		}
		if err != nil {
			fail(err)
			return
		}
		inviteID, err := s.ProjectDataSvc.ProjectInviteUser(ctx, projectID, email, body.Role)
		if err != nil {
			fail(err)
			return
		}
		queued, err := s.OrgAPI().SendInviteEmail(ctx, thunderdome.InviteKindProject, inviteID, func(code string) error {
			return s.Email.SendProjectInvite(project.Name, email, code)
		})
		if err != nil {
			fail(err)
			return
		}

		web.Success(w, http.StatusOK, nil, orgapi.UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}

// handleResendProjectUserInvite renews a project invite and emails it again
//
//	@Summary		Resend Project Invite
//	@Description	give an invite, expired or not, another 30 days and email it again with a new link. Someone who has since joined the
//	@Description	project's organization or team is added right away instead.
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			inviteId	path		string	true	"the invite ID"
//	@Success		200			{object}	http.standardJsonResponse{meta=orgapi.UserAddMeta}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendProjectUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "projectId", "inviteId")
		if !ok {
			return
		}
		scope, projectID, ok := s.projectScope(w, r)
		if !ok {
			return
		}
		fail := func(err error) {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "resend project invite", err, zap.String("project_id", projectID),
				zap.String("invite_id", ids[1]))
		}

		// before renewing, so that a refused invite isn't left open
		invites, err := s.ProjectDataSvc.ProjectGetUserInvites(ctx, projectID)
		if err != nil {
			fail(err)
			return
		}
		for _, pending := range invites {
			if pending.InviteID != ids[1] {
				continue
			}
			if err := s.ProjectDataSvc.ProjectRefuseDisabled(ctx, projectID, "", pending.Email); err != nil {
				fail(err)
				return
			}
			user, userErr := s.UserDataSvc.GetUserByEmail(ctx, pending.Email)
			if userErr != nil && !errors.Is(userErr, sql.ErrNoRows) {
				fail(userErr)
				return
			}
			outsider := userErr != nil || !s.userInProjectOwner(ctx, scope, user.ID)
			if outsider && !s.confirmOutsideInvite(w, r, projectID) {
				return
			}
		}

		invite, err := s.ProjectDataSvc.ProjectRenewUserInvite(ctx, projectID, ids[1])
		if err != nil {
			fail(err)
			return
		}

		user, userErr := s.UserDataSvc.GetUserByEmail(ctx, invite.Email)
		if userErr != nil && !errors.Is(userErr, sql.ErrNoRows) {
			fail(userErr)
			return
		}
		if userErr == nil && s.userInProjectOwner(ctx, scope, user.ID) {
			err := s.ProjectDataSvc.ProjectAddUser(ctx, projectID, user.ID, invite.Role)
			if err == nil {
				err = s.ProjectDataSvc.ProjectDeleteUserInvite(ctx, projectID, invite.InviteID)
			}
			if err != nil {
				fail(err)
				return
			}
			s.notifyAddedToProject(ctx, projectID, user.ID)
			web.Success(w, http.StatusOK, nil, orgapi.UserAddMeta{Invited: false, Added: true})
			return
		}

		queued, err := s.OrgAPI().SendInviteEmail(ctx, thunderdome.InviteKindProject, invite.InviteID, func(code string) error {
			return s.Email.SendProjectInvite(invite.ProjectName, invite.Email, code)
		})
		if err != nil {
			fail(err)
			return
		}

		web.Success(w, http.StatusOK, nil, orgapi.UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}

// handleDeleteProjectUserInvite deletes a project's pending invite
//
//	@Summary		Delete Project Invite
//	@Description	delete a pending invite to the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			inviteId	path		string	true	"the invite ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/invites/{inviteId} [delete]
func (s *Service) handleDeleteProjectUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "inviteId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.ProjectDeleteUserInvite(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "delete project invite", err, zap.String("project_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectInviteByID gets a project invite's details
//
//	@Summary		Get Project Invite
//	@Description	Get a project user invite details
//	@Tags			auth
//	@Produce		json
//	@Param			inviteId	path		string	true	"the code emailed to the invited"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectUserInvite}
//	@Router			/auth/invite/project/{inviteId} [get]
func (s *Service) handleGetProjectInviteByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "inviteId")
		if !ok {
			return
		}

		invite, err := s.ProjectDataSvc.ProjectUserGetInviteByID(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project invite", err, zap.String("invite_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, invite, nil)
	}
}

// userAndProjectInvite gets the path user and the path invite, writing the failure response when it can't
func (s *Service) userAndProjectInvite(w http.ResponseWriter, r *http.Request) (*thunderdome.User, thunderdome.ProjectUserInvite, bool) {
	var invite thunderdome.ProjectUserInvite
	ids, ok := web.PathIDs(w, r, "userId", "inviteId")
	if !ok {
		return nil, invite, false
	}

	user, err := s.UserDataSvc.GetUserByID(r.Context(), ids[0])
	if err == nil {
		invite, err = s.ProjectDataSvc.ProjectUserGetInviteByID(r.Context(), ids[1])
	}
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "get user project invite", err, zap.String("invite_id", ids[1]))
		return nil, invite, false
	}

	return user, invite, true
}

// handleUserProjectInvite accepts a project invite for the user
//
//	@Summary		User Project Invite
//	@Description	Accepts a project invite, adding the user to the project only
//	@Tags			user
//	@Param			userId		path		string	true	"the user ID"
//	@Param			inviteId	path		string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.UserProject}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/invite/project/{inviteId} [post]
func (s *Service) handleUserProjectInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user, invite, ok := s.userAndProjectInvite(w, r)
		if !ok {
			return
		}
		if user.Email != invite.Email {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVITE_EMAIL_MISMATCH"))
			return
		}
		s.OrgAPI().VerifyInvitedUser(ctx, user)

		project, err := s.ProjectDataSvc.GetProjectByID(ctx, invite.ProjectID)
		if err == nil && project == nil {
			err = thunderdome.ErrProjectNotFound
		}
		if err == nil {
			err = s.ProjectDataSvc.ProjectAddUser(ctx, invite.ProjectID, user.ID, invite.Role)
		}
		if err == nil {
			err = s.ProjectDataSvc.ProjectDeleteUserInvite(ctx, invite.ProjectID, invite.InviteID)
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "accept project invite", err, zap.String("invite_id", invite.InviteID))
			return
		}

		web.Success(w, http.StatusOK, thunderdome.UserProject{Project: *project, Role: invite.Role}, nil)
	}
}

// handleRejectUserProjectInvite deletes a project invite sent to the user
//
//	@Summary		Reject User Project Invite
//	@Description	Rejects a project invite for the user
//	@Tags			user
//	@Param			userId		path		string	true	"the user ID"
//	@Param			inviteId	path		string	true	"the invite ID, or the code emailed to the invited"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/invite/project/{inviteId} [delete]
func (s *Service) handleRejectUserProjectInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, invite, ok := s.userAndProjectInvite(w, r)
		if !ok {
			return
		}
		if !strings.EqualFold(user.Email, invite.Email) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		if err := s.ProjectDataSvc.ProjectDeleteUserInvite(r.Context(), invite.ProjectID, invite.InviteID); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "reject project invite", err, zap.String("invite_id", invite.InviteID))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetUserProjects gets every project the user can open
//
//	@Summary		Get User Projects
//	@Description	get every project the user can open
//	@Tags			project
//	@Produce		json
//	@Param			userId		path		string	true	"the user ID"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			archived	query		bool	false	"include the archived projects, which are left out by default"
//	@Param			favorites	query		bool	false	"list only the user's favorites, which come first when not"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.UserProject}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/projects [get]
func (s *Service) handleGetUserProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)

		projects, count, err := s.ProjectDataSvc.GetUserProjects(r.Context(), ids[0], limit, offset, projectListOptions(r, ids[0]))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get user projects", err, zap.String("entity_user_id", ids[0]))
			return
		}

		web.Success(w, http.StatusOK, projects, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// confirmOutsideInvite rejects inviting someone from outside a project's owner unless the project is subscribed, with
// bypass for global admins. It writes the failure response.
func (s *Service) confirmOutsideInvite(w http.ResponseWriter, r *http.Request, projectID string) bool {
	return s.Guard.ConfirmProjectSubscribed(w, r, projectID)
}
