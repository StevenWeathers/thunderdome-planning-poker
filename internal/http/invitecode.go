package http

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// inviteKinds maps the invite type in a path to its kind
var inviteKinds = map[string]string{
	"team":         thunderdome.InviteKindTeam,
	"organization": thunderdome.InviteKindOrganization,
	"department":   thunderdome.InviteKindDepartment,
	"project":      thunderdome.InviteKindProject,
}

// inviteByCode lets the invite in the path be named by the code emailed to its recipient, which opens it only for a
// day, as well as by its ID, which anyone who can see the invite knows. The kind is that of the invite, or taken
// from the inviteType path value when empty. Where strict, only a code will do.
// A code is swapped for the invite's ID before the handler runs, and the handler can tell with openedByInviteCode.
func (s *Service) inviteByCode(kind string, strict bool, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		inviteKind := kind
		if inviteKind == "" {
			inviteKind = inviteKinds[r.PathValue("inviteType")]
		}
		if inviteKind == "" {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
			return
		}

		param := r.PathValue("inviteId")
		if validate.Var(param, "required,uuid") == nil {
			if strict {
				s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
				return
			}
			h(w, r)
			return
		}
		if len(param) != thunderdome.InviteCodeLength || validate.Var(param, "hexadecimal") != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_INVITE"))
			return
		}

		inviteID, err := s.InviteCodeDataSvc.InviteCodeResolve(ctx, inviteKind, param)
		if errors.Is(err, thunderdome.ErrInviteNotFound) {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("inviteByCode error", zap.Error(err))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		r.SetPathValue("inviteId", inviteID)
		h(w, r.WithContext(context.WithValue(ctx, contextKeyInviteByCode, true)))
	}
}

// openedByInviteCode reports whether the request named its invite by the code emailed to the invited
func openedByInviteCode(ctx context.Context) bool {
	byCode, _ := ctx.Value(contextKeyInviteByCode).(bool)

	return byCode
}

// verifyInvitedUser marks the email of the user accepting an invite verified when they opened it by the code emailed
// to that address, which proves they own it. The invite is accepted either way, so a failure is only logged.
func (s *Service) verifyInvitedUser(ctx context.Context, user *thunderdome.User) {
	if !openedByInviteCode(ctx) || user.Verified {
		return
	}

	if err := s.InviteCodeDataSvc.InviteCodeVerifyEmail(ctx, user.ID, user.Email); err != nil {
		s.Logger.Ctx(ctx).Error("verifyInvitedUser error", zap.Error(err), zap.String("entity_user_id", user.ID))
	}
}

// sendInviteEmail issues a new code for the invite, replacing the last, and emails it
func (s *Service) sendInviteEmail(
	ctx context.Context, kind string, inviteID string, send func(code string) error,
) error {
	code, err := s.InviteCodeDataSvc.InviteCodeIssue(ctx, kind, inviteID)
	if err != nil {
		return err
	}

	return send(code)
}

// inviteNotFound writes the failure for an invite that doesn't exist, or isn't the path's
func (s *Service) inviteNotFound(w http.ResponseWriter, r *http.Request) {
	s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
}

// resendFailure writes the failure for an invite that couldn't be sent again
func (s *Service) resendFailure(w http.ResponseWriter, r *http.Request, name string, err error, fields ...zap.Field) {
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, thunderdome.ErrInviteNotFound) {
		s.inviteNotFound(w, r)
		return
	}

	s.Logger.Ctx(r.Context()).Error(name+" error", append(fields, zap.Error(err))...)
	s.Failure(w, r, http.StatusInternalServerError, err)
}

// handleResendTeamUserInvite emails a team invite again
//
//	@Summary		Resend Team Invite
//	@Description	email a pending invite to the team again, with a new link that replaces the last one
//	@Tags			team
//	@Produce		json
//	@Param			teamId		path	string	true	"the team ID"
//	@Param			inviteId	path	string	true	"the invite ID"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendTeamUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("team_id", teamID), zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(teamID, "required,uuid") != nil || validate.Var(inviteID, "required,uuid") != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_INVITE"))
			return
		}

		invite, err := s.TeamDataSvc.TeamUserGetInviteByID(ctx, inviteID)
		if err == nil && invite.TeamID != teamID {
			err = thunderdome.ErrInviteNotFound
		}
		var team *thunderdome.Team
		if err == nil {
			team, err = s.TeamDataSvc.TeamGetByID(ctx, teamID)
		}
		if err == nil {
			err = s.sendInviteEmail(ctx, thunderdome.InviteKindTeam, inviteID, func(code string) error {
				return s.Email.SendTeamInvite(team.Name, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendTeamUserInvite", err, fields...)
			return
		}

		s.Success(w, r, http.StatusOK, nil, userAddMeta{Invited: true, Added: false})
	}
}

// handleResendOrganizationUserInvite emails an organization invite again
//
//	@Summary		Resend Organization Invite
//	@Description	email a pending invite to the organization again, with a new link that replaces the last one
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			inviteId	path	string	true	"the invite ID"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendOrganizationUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("organization_id", orgID), zap.String("invite_id", inviteID),
			zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(orgID, "required,uuid") != nil || validate.Var(inviteID, "required,uuid") != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_INVITE"))
			return
		}

		invite, err := s.OrganizationDataSvc.OrganizationUserGetInviteByID(ctx, inviteID)
		if err == nil && invite.OrganizationID != orgID {
			err = thunderdome.ErrInviteNotFound
		}
		var org *thunderdome.Organization
		if err == nil {
			org, err = s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		}
		if err == nil {
			err = s.sendInviteEmail(ctx, thunderdome.InviteKindOrganization, inviteID, func(code string) error {
				return s.Email.SendOrganizationInvite(org.Name, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendOrganizationUserInvite", err, fields...)
			return
		}

		s.Success(w, r, http.StatusOK, nil, userAddMeta{Invited: true, Added: false})
	}
}

// handleResendDepartmentUserInvite emails a department invite again
//
//	@Summary		Resend Department Invite
//	@Description	email a pending invite to the department again, with a new link that replaces the last one
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Param			inviteId		path	string	true	"the invite ID"
//	@Success		200				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Failure		500				object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendDepartmentUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		departmentID := r.PathValue("departmentId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("organization_id", orgID), zap.String("department_id", departmentID),
			zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(orgID, "required,uuid") != nil || validate.Var(departmentID, "required,uuid") != nil ||
			validate.Var(inviteID, "required,uuid") != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_INVITE"))
			return
		}

		invite, err := s.OrganizationDataSvc.DepartmentUserGetInviteByID(ctx, inviteID)
		if err == nil && invite.DepartmentID != departmentID {
			err = thunderdome.ErrInviteNotFound
		}
		var org *thunderdome.Organization
		if err == nil {
			org, err = s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		}
		var dept *thunderdome.Department
		if err == nil {
			dept, err = s.OrganizationDataSvc.DepartmentGetByID(ctx, departmentID)
		}
		if err == nil {
			err = s.sendInviteEmail(ctx, thunderdome.InviteKindDepartment, inviteID, func(code string) error {
				return s.Email.SendDepartmentInvite(org.Name, dept.Name, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendDepartmentUserInvite", err, fields...)
			return
		}

		s.Success(w, r, http.StatusOK, nil, userAddMeta{Invited: true, Added: false})
	}
}
