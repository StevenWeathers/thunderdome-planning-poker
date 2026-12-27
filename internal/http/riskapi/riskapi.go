// Package riskapi holds the REST handlers of the risk registers of projects, teams, departments and organizations.
package riskapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// RiskDataSvc keeps the risk registers
type RiskDataSvc interface {
	ListRisks(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, filter thunderdome.RiskFilter) (*thunderdome.RiskList, error)
	GetRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) (*thunderdome.Risk, error)
	CreateRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, input thunderdome.RiskInput) (*thunderdome.Risk, error)
	UpdateRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, input thunderdome.RiskInput) (*thunderdome.Risk, error)
	SetRiskClosed(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, closed bool) (*thunderdome.Risk, error)
	DeleteRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) error
	MoveRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, target thunderdome.RiskScope) error
	ListRiskMoveTargets(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, projects bool) ([]*thunderdome.RiskSource, error)
	ListRiskItems(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) (*thunderdome.RiskItems, error)
	ListRiskItemCandidates(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, search string) ([]*thunderdome.RiskItem, error)
	LinkRiskItem(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, itemID string) error
	UnlinkRiskItem(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, itemID string) error
	ListItemRisks(ctx context.Context, projectID string, itemID string, actor thunderdome.RiskActor) ([]*thunderdome.Risk, error)
	ListRiskComments(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) (*thunderdome.RiskComments, error)
	AddRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, html string, parentID string) error
	UpdateRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, commentID string, html string) error
	DeleteRiskComment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, commentID string) error
	AddRiskCommentReaction(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, commentID string, reaction string) error
	RemoveRiskCommentReaction(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, reactionID string) error
	ListRiskOwners(ctx context.Context, scope thunderdome.RiskScope) ([]*thunderdome.RiskOwner, error)
	SetRiskWatch(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string, watching bool) error
	GetRiskOrigin(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) (*thunderdome.RiskOrigin, error)
	ListRiskRegisters(ctx context.Context, userID string, projects bool) ([]*thunderdome.RiskSource, error)
	ListRiskLabels(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor) (*thunderdome.RiskLabelList, error)
	CreateRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, input thunderdome.RiskLabelInput) (*thunderdome.RiskLabel, error)
	UpdateRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, labelID string, input thunderdome.RiskLabelInput) (*thunderdome.RiskLabel, error)
	DeleteRiskLabel(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, labelID string) error
	ListRiskInitiatives(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
		riskID string) (*thunderdome.RiskInitiatives, error)
	ListRiskInitiativeCandidates(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
		riskID string, search string) ([]*thunderdome.RiskInitiative, error)
	LinkRiskInitiative(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
		initiativeID string) error
	UnlinkRiskInitiative(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
		initiativeID string) error
	ListRiskAttachments(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
		riskID string) (*thunderdome.ItemAttachmentList, error)
	CreateRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
		file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
		attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteRiskAttachment(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
		attachmentID string) error
	ListRiskRatings(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string) ([]*thunderdome.RiskRating, error)
	ImportRisks(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, rows []thunderdome.RiskImportRow) (*thunderdome.RiskImportResult, error)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request, needed to register routes
	Guard       *access.Guard
	Logger      *otelzap.Logger
	RiskDataSvc RiskDataSvc
	// AttachmentsEnabled is whether files can be attached to risks
	AttachmentsEnabled bool
	// AttachmentMaxBytes is the largest one file may be, ProjectAttachmentsMaxBytes the most an owner's may be together
	AttachmentMaxBytes         int64
	ProjectAttachmentsMaxBytes int64
	// projects is whether the instance has Projects, set as routes are registered
	projects bool
}

func (s *Service) failure(w http.ResponseWriter, r *http.Request, action string, err error) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{thunderdome.ErrRiskNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrRiskInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskOwnerInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrRiskMoveInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskItemInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskLinkInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrAttachmentNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrAttachmentInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrAttachmentTooLarge, http.StatusRequestEntityTooLarge, web.EINVALID},
		{thunderdome.ErrAttachmentQuotaReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrAttachmentForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrAttachmentsUnavailable, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrRiskLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrRiskOriginInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskLabelNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrRiskLabelInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskLabelExists, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrRiskLabelLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrRiskImportInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrRiskImportTooMany, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentEmpty, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReplyInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReactionInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrCommentNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrCommentReactionNotFound, http.StatusNotFound, web.ENOTFOUND},
	} {
		if errors.Is(err, known.err) {
			web.Failure(w, known.status, web.Errorf(known.code, known.err.Error()))
			return
		}
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("risk_id", r.PathValue("riskId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

// scope reads what registers the risks from the route, pathName being the path value holding its ID
func scope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.RiskScope, bool) {
	var scope thunderdome.RiskScope
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}
	switch pathName {
	case "projectId":
		scope.ProjectID = ids[0]
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// actor is the person asking, with what the guard of the route found them to be in the scope
func actor(r *http.Request, pathName string) thunderdome.RiskActor {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	a := thunderdome.RiskActor{UserID: userID}
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		a.Admin, a.Writer, a.Global = true, true, true

		return a
	}

	var role string
	orgRole, _ := ctx.Value(web.ContextKeyOrgRole).(string)
	switch pathName {
	case "projectId":
		role, _ = ctx.Value(web.ContextKeyUserProjectRole).(string)
	case "teamId":
		if roles, ok := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo); ok {
			role = roles.EffectiveRole()
		}
	case "departmentId":
		role, _ = ctx.Value(web.ContextKeyDepartmentRole).(string)
		if orgRole == thunderdome.AdminUserType {
			role = orgRole
		}
	default:
		role = orgRole
	}
	a.Admin = role == thunderdome.AdminUserType
	a.Writer = role != "" && role != thunderdome.EntityViewerUserType

	return a
}
