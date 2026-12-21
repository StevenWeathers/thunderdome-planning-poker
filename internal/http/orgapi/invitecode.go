package orgapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// inviteKinds maps the invite type in a path to its kind
var inviteKinds = map[string]string{
	"team":         thunderdome.InviteKindTeam,
	"organization": thunderdome.InviteKindOrganization,
	"department":   thunderdome.InviteKindDepartment,
	"project":      thunderdome.InviteKindProject,
}

// InviteByCode lets the invite in the path be named by the code emailed to its recipient, which opens it only for a
// day, as well as by its ID, which anyone who can see the invite knows. The kind is that of the invite, or taken
// from the inviteType path value when empty. Where strict, only a code will do.
// A code is swapped for the invite's ID before the handler runs, and the handler can tell with openedByInviteCode.
func (s *Service) InviteByCode(kind string, strict bool, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		inviteKind := kind
		if inviteKind == "" {
			inviteKind = inviteKinds[r.PathValue("inviteType")]
		}
		if inviteKind == "" {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
			return
		}

		param := r.PathValue("inviteId")
		if validate.Var(param, "required,uuid") == nil {
			if strict {
				web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
				return
			}
			h(w, r)
			return
		}
		if len(param) != thunderdome.InviteCodeLength || validate.Var(param, "hexadecimal") != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		inviteID, err := s.InviteCodeDataSvc.InviteCodeResolve(ctx, inviteKind, param)
		if errors.Is(err, thunderdome.ErrInviteNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("InviteByCode error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		r.SetPathValue("inviteId", inviteID)
		h(w, r.WithContext(context.WithValue(ctx, web.ContextKeyInviteByCode, true)))
	}
}

// openedByInviteCode reports whether the request named its invite by the code emailed to the invited
func openedByInviteCode(ctx context.Context) bool {
	byCode, _ := ctx.Value(web.ContextKeyInviteByCode).(bool)

	return byCode
}

// VerifyInvitedUser marks the email of the user accepting an invite verified when they opened it by the code emailed
// to that address, which proves they own it. The invite is accepted either way, so a failure is only logged.
func (s *Service) VerifyInvitedUser(ctx context.Context, user *thunderdome.User) {
	if !openedByInviteCode(ctx) || user.Verified {
		return
	}

	if err := s.InviteCodeDataSvc.InviteCodeVerifyEmail(ctx, user.ID, user.Email); err != nil {
		s.Logger.Ctx(ctx).Error("VerifyInvitedUser error", zap.Error(err), zap.String("entity_user_id", user.ID))
	}
}

// SendInviteEmail issues a new code for the invite, replacing the last, and emails it. An email that fails to send is
// queued to be tried again, which queued reports, and one that sends takes the invite off the queue. There is only an
// error when the invite was neither emailed nor queued.
func (s *Service) SendInviteEmail(
	ctx context.Context, kind string, inviteID string, send func(code string) error,
) (queued bool, err error) {
	code, err := s.InviteCodeDataSvc.InviteCodeIssue(ctx, kind, inviteID)
	if err == nil {
		err = send(code)
	}

	// the queue is kept in step even when whoever asked has stopped waiting on a slow mail server
	queueCtx := context.WithoutCancel(ctx)
	fields := []zap.Field{zap.String("kind", kind), zap.String("invite_id", inviteID)}
	if err == nil {
		// with email off nothing went out, so what is queued waits until it is on
		if !s.Config.SMTPEnabled {
			return false, nil
		}
		// the email is out, so a failure here is not the request's
		if goneErr := s.InviteCodeDataSvc.InviteSendGone(queueCtx, kind, inviteID); goneErr != nil {
			s.Logger.Ctx(ctx).Error("SendInviteEmail dequeue error", append(fields, zap.Error(goneErr))...)
		}

		return false, nil
	}

	if queueErr := s.InviteCodeDataSvc.InviteSendQueue(queueCtx, kind, inviteID, err.Error()); queueErr != nil {
		return false, errors.Join(err, queueErr)
	}
	s.Logger.Ctx(ctx).Error("SendInviteEmail error, queued to be tried again", append(fields, zap.Error(err))...)

	return true, nil
}

// inviteNotFound writes the failure for an invite that doesn't exist, or isn't the path's
func (s *Service) inviteNotFound(w http.ResponseWriter, r *http.Request) {
	web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrInviteNotFound.Error()))
}

// resendFailure writes the failure for an invite that couldn't be sent again
func (s *Service) resendFailure(w http.ResponseWriter, r *http.Request, name string, err error, fields ...zap.Field) {
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, thunderdome.ErrInviteNotFound) {
		s.inviteNotFound(w, r)
		return
	}

	s.Logger.Ctx(r.Context()).Error(name+" error", append(fields, zap.Error(err))...)
	failure.Reporter{Logger: s.Logger}.Member(w, r, err)
}

// handleResendTeamUserInvite renews a team invite and emails it again
//
//	@Summary		Resend Team Invite
//	@Description	give an invite to the team, expired or not, another 30 days and email it again, with a new link that
//	@Description	replaces the last one
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			team
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			inviteId	path		string	true	"the invite ID"
//	@Success		200			{object}	http.standardJsonResponse{meta=UserAddMeta}
//	@Failure		404			object		http.standardJsonResponse{}
//	@Failure		500			object		http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendTeamUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("team_id", teamID), zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(teamID, "required,uuid") != nil || validate.Var(inviteID, "required,uuid") != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		var queued bool
		invite, err := s.TeamDataSvc.TeamRenewUserInvite(ctx, teamID, inviteID)
		if err == nil {
			queued, err = s.SendInviteEmail(ctx, thunderdome.InviteKindTeam, inviteID, func(code string) error {
				return s.Email.SendTeamInvite(invite.TeamName, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendTeamUserInvite", err, fields...)
			return
		}

		web.Success(w, http.StatusOK, nil, UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}

// handleResendOrganizationUserInvite renews an organization invite and emails it again
//
//	@Summary		Resend Organization Invite
//	@Description	give an invite to the organization, expired or not, another 30 days and email it again, with a new
//	@Description	link that replaces the last one
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			inviteId	path		string	true	"the invite ID"
//	@Success		200			{object}	http.standardJsonResponse{meta=UserAddMeta}
//	@Failure		404			object		http.standardJsonResponse{}
//	@Failure		500			object		http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendOrganizationUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("organization_id", orgID), zap.String("invite_id", inviteID),
			zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(orgID, "required,uuid") != nil || validate.Var(inviteID, "required,uuid") != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		var queued bool
		invite, err := s.OrganizationDataSvc.OrganizationRenewUserInvite(ctx, orgID, inviteID)
		if err == nil {
			queued, err = s.SendInviteEmail(ctx, thunderdome.InviteKindOrganization, inviteID, func(code string) error {
				return s.Email.SendOrganizationInvite(invite.OrganizationName, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendOrganizationUserInvite", err, fields...)
			return
		}

		web.Success(w, http.StatusOK, nil, UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}

// handleResendDepartmentUserInvite renews a department invite and emails it again
//
//	@Summary		Resend Department Invite
//	@Description	give an invite to the department, expired or not, another 30 days and email it again, with a new
//	@Description	link that replaces the last one
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			inviteId		path		string	true	"the invite ID"
//	@Success		200				{object}	http.standardJsonResponse{meta=UserAddMeta}
//	@Failure		404				object		http.standardJsonResponse{}
//	@Failure		500				object		http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/invites/{inviteId}/resend [post]
func (s *Service) handleResendDepartmentUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		departmentID := r.PathValue("departmentId")
		inviteID := r.PathValue("inviteId")
		fields := []zap.Field{
			zap.String("organization_id", orgID), zap.String("department_id", departmentID),
			zap.String("invite_id", inviteID), zap.String("session_user_id", sessionUserID),
		}
		if validate.Var(orgID, "required,uuid") != nil || validate.Var(departmentID, "required,uuid") != nil ||
			validate.Var(inviteID, "required,uuid") != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_INVITE"))
			return
		}

		org, err := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		var invite thunderdome.DepartmentUserInvite
		var queued bool
		if err == nil {
			invite, err = s.OrganizationDataSvc.DepartmentRenewUserInvite(ctx, departmentID, inviteID)
		}
		if err == nil {
			queued, err = s.SendInviteEmail(ctx, thunderdome.InviteKindDepartment, inviteID, func(code string) error {
				return s.Email.SendDepartmentInvite(org.Name, invite.DepartmentName, invite.Email, code)
			})
		}
		if err != nil {
			s.resendFailure(w, r, "handleResendDepartmentUserInvite", err, fields...)
			return
		}

		web.Success(w, http.StatusOK, nil, UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}
