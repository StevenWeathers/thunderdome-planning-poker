// Package sketchboardapi holds the REST handlers of the sketchboards of projects, teams, departments and
// organizations.
package sketchboardapi

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SketchboardDataSvc stores sketchboards and their elements
type SketchboardDataSvc interface {
	SketchboardLinkTargets(ctx context.Context, scope thunderdome.SketchboardScope, id string, viewerID string, kind string, search string) ([]*thunderdome.SketchboardLinkTarget, error)
	ListItemSketchboards(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemSketchboard, error)
	AttachSketchboard(ctx context.Context, projectID string, itemID string, id string, userID string) error
	DetachSketchboard(ctx context.Context, projectID string, itemID string, id string) error
	FindSketchboard(ctx context.Context, id string, viewerID string) (*thunderdome.SketchboardLocation, error)
	GetSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string) (*thunderdome.SketchboardShare, error)
	CreateSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int) (string, error)
	DeleteSketchboardShare(ctx context.Context, scope thunderdome.SketchboardScope, id string) error
	GetSharedSketchboard(ctx context.Context, token string) (*thunderdome.SharedSketchboard, error)
	ListSketchboards(ctx context.Context, scope thunderdome.SketchboardScope, userID string, search string) ([]*thunderdome.Sketchboard, error)
	GetSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, limit int) (*thunderdome.Sketchboard, error)
	CreateSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, userID string, input thunderdome.SketchboardInput, content thunderdome.SketchboardContent) (*thunderdome.Sketchboard, error)
	IsSketchboardFavorite(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string) (bool, error)
	SetSketchboardFavorite(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, favorite bool) error
	ListSketchboardLabels(ctx context.Context, scope thunderdome.SketchboardScope) ([]*thunderdome.SketchboardLabel, error)
	CreateSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope, name string, color string) (*thunderdome.SketchboardLabel, error)
	UpdateSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope, labelID string, name string, color string) error
	DeleteSketchboardLabel(ctx context.Context, scope thunderdome.SketchboardScope, labelID string) error
	SetSketchboardLabels(ctx context.Context, scope thunderdome.SketchboardScope, id string, labelIDs []string) error
	ListSketchboardTemplates(ctx context.Context, scope thunderdome.SketchboardScope) ([]*thunderdome.SketchboardTemplate, error)
	GetSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, templateID string) (*thunderdome.SketchboardContent, thunderdome.SketchboardScope, error)
	CreateSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, userID string, name string, boardID string) (*thunderdome.SketchboardTemplate, error)
	RenameSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, templateID string, name string) error
	DeleteSketchboardTemplate(ctx context.Context, scope thunderdome.SketchboardScope, templateID string) error
	SketchboardTargets(ctx context.Context, userID string) ([]*thunderdome.SketchboardTarget, error)
	ListSketchboardHistory(ctx context.Context, scope thunderdome.SketchboardScope, id string) ([]*thunderdome.SketchboardHistoryEntry, error)
	GetSketchboardHistoryEntry(ctx context.Context, scope thunderdome.SketchboardScope, id string, entryID string) (*thunderdome.SketchboardHistoryEntry, error)
	RestoreSketchboardHistory(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, entryID string) (*thunderdome.SketchboardRestored, error)
	PublishSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, note string, revision int) (int, error)
	ListSketchboardVersions(ctx context.Context, scope thunderdome.SketchboardScope, id string) ([]*thunderdome.SketchboardVersion, error)
	GetSketchboardVersion(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int) (*thunderdome.SketchboardVersion, error)
	RestoreSketchboardVersion(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, version int) (*thunderdome.SketchboardRestored, error)
	SketchboardImages(ctx context.Context, id string) ([]string, error)
	ListSketchboardComments(ctx context.Context, scope thunderdome.SketchboardScope, id string) ([]*thunderdome.SketchboardComment, error)
	AddSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, html string, parentID string, targetID string) error
	UpdateSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, commentID string, html string) error
	DeleteSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, commentID string, isAdmin bool) error
	ResolveSketchboardComment(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, commentID string, resolved bool) error
	AddSketchboardCommentReaction(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, commentID string, reaction string) error
	RemoveSketchboardCommentReaction(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, reactionID string) error
	GetSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int) (*thunderdome.SketchboardApproval, error)
	SetSketchboardApprovalRule(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int, min int) error
	RequestSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, version int, approverIDs []string) error
	DecideSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, version int, decision string, note string) error
	RemoveSketchboardApprover(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int, approverID string, isAdmin bool) error
	IsSketchboardWatched(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string) (bool, error)
	SetSketchboardWatch(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, watching bool) error
	MoveSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, target thunderdome.SketchboardScope, userID string, images map[string]string) error
	SetSketchboardBackground(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, background string) (int, error)
	UpdateSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, input thunderdome.SketchboardInput) error
	DeleteSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string) error
	SaveSketchboardElements(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string, change thunderdome.SketchboardChange) (int, error)
}

// Live tells those with a sketchboard open what happens to it, and knows what they are in the middle of changing
type Live interface {
	Held(sketchboardID string, userID string, ids []string) []string
	Changed(sketchboardID string, revision int, change thunderdome.SketchboardChange)
	Recolored(sketchboardID string, revision int, background string, clientID string)
	Commented(sketchboardID string)
	Deleted(sketchboardID string)
	ServeWs(access sketchboardlive.Access) http.HandlerFunc
}

var validate = validator.New()

// MaxElementsRequestBytes is the largest body a save of elements may have, more than other requests since a stroke
// holds many points
const MaxElementsRequestBytes = int64(1024 * 1024)

// IsElementsSave reports whether the request saves a sketchboard's elements
func IsElementsSave(r *http.Request, prefix string) bool {
	path := strings.TrimPrefix(r.URL.Path, prefix+"/api/")

	return r.Method == http.MethodPatch && strings.Contains(path, "/sketchboards/") &&
		strings.HasSuffix(path, "/elements")
}

// Images keeps the pictures of an owner's boards, with the rest of its images and within the same allowance
type Images interface {
	// Add stores a picture, orgID being that of the request's path where it has one
	Add(ctx context.Context, scope thunderdome.SketchboardScope, orgID string, userID string,
		image thunderdome.ProjectImage) (string, error)
	Get(ctx context.Context, scope thunderdome.SketchboardScope, imageID string) (*thunderdome.ProjectImage, error)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request, needed to register routes
	Guard              *access.Guard
	Logger             *otelzap.Logger
	SketchboardDataSvc SketchboardDataSvc
	// Live is left out where boards are not worked on together, as in tests
	Live Live
	// Images is left out where boards hold no pictures, as in tests
	Images Images
	// Owners is left out where boards aren't cloned or moved, as in tests
	Owners Owners
	// ImageUploads is off where the instance takes no pictures, those already there still being shown
	ImageUploads bool
	// WithoutDiagrams is where the instance has none, so there are none to link to
	WithoutDiagrams bool
	// PublicLinks is whether boards can be given view only links that are read without signing in
	PublicLinks bool
	// TrustedProxies are those whose word is taken for who is reading a public link
	TrustedProxies []netip.Prefix
}

type sketchboardRequestBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// TemplateID is the saved template a new board starts from
	TemplateID string `json:"templateId,omitempty"`
} //	@name	http.sketchboardRequestBody

type sketchboardSaveResponse struct {
	Revision int `json:"revision"`
	// Refused are the elements left as they were, someone else being in the middle of changing them
	Refused []string `json:"refused,omitempty"`
} //	@name	http.sketchboardSaveResponse

func (s *Service) failure(w http.ResponseWriter, r *http.Request, action string, err error) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{thunderdome.ErrSketchboardUnpublished, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrPublicLinkLocked, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrSketchboardLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardFull, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardDeleteForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrSketchboardLabelNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardLabelExists, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardLabelLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardTemplateNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardTemplateExists, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardTemplateLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardTargetInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrSketchboardHistoryNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardVersionNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardVersionsReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardChanged, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSketchboardApprovalInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrSketchboardApproverNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSketchboardApprovalForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrCommentNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrCommentReactionNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrCommentEmpty, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReplyInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReactionInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
	} {
		if errors.Is(err, known.err) {
			web.Failure(w, known.status, web.Errorf(known.code, known.err.Error()))
			return
		}
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("sketchboard_id", r.PathValue("sketchboardId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

// scope reads the owner of the sketchboards from the route, pathName being the path value holding its ID
func scope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.SketchboardScope, bool) {
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return thunderdome.SketchboardScope{}, false
	}

	return ownerScope(pathName, ids[0]), true
}

// ownerScope is the owner a route's path value names
func ownerScope(pathName string, id string) thunderdome.SketchboardScope {
	switch pathName {
	case "projectId":
		return thunderdome.SketchboardScope{ProjectID: id}
	case "teamId":
		return thunderdome.SketchboardScope{TeamID: id}
	case "departmentId":
		return thunderdome.SketchboardScope{DepartmentID: id}
	default:
		return thunderdome.SketchboardScope{OrganizationID: id}
	}
}

// scopeAndID reads the owner and the sketchboard's ID
func scopeAndID(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.SketchboardScope, string, bool) {
	owner, ok := scope(w, r, pathName)
	if !ok {
		return owner, "", false
	}
	ids, ok := web.PathIDs(w, r, "sketchboardId")
	if !ok {
		return owner, "", false
	}

	return owner, ids[0], true
}

// ownerAdmin reports whether the request is by an admin of what owns the sketchboard, or of something above it, as the
// route's checks found
func ownerAdmin(r *http.Request, pathName string) bool {
	if access.IsGlobalAdmin(r) {
		return true
	}
	isAdmin := func(key any) bool {
		role, _ := r.Context().Value(key).(string)

		return role == thunderdome.AdminUserType
	}

	switch pathName {
	case "projectId":
		return access.IsProjectAdmin(r)
	case "teamId":
		roles, ok := r.Context().Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
		if !ok {
			return false
		}
		for _, role := range []*string{roles.TeamRole, roles.DepartmentRole, roles.OrganizationRole} {
			if role != nil && *role == thunderdome.AdminUserType {
				return true
			}
		}

		return false
	case "departmentId":
		return isAdmin(web.ContextKeyDepartmentRole) || isAdmin(web.ContextKeyOrgRole)
	default:
		return isAdmin(web.ContextKeyOrgRole)
	}
}

func userID(r *http.Request) string {
	id, _ := r.Context().Value(web.ContextKeyUserID).(string)

	return id
}

func markDeletable(r *http.Request, pathName string, boards ...*thunderdome.Sketchboard) {
	admin := ownerAdmin(r, pathName)
	for _, board := range boards {
		board.CanDelete = admin || board.CreatedBy == userID(r)
	}
}

func (s *Service) input(w http.ResponseWriter, r *http.Request) (thunderdome.SketchboardInput, string, bool) {
	var body sketchboardRequestBody
	if !web.DecodeBody(w, r, &body) {
		return thunderdome.SketchboardInput{}, "", false
	}
	input := thunderdome.SketchboardInput{Name: body.Name, Description: body.Description}
	if err := input.Normalize(); err != nil {
		s.failure(w, r, "validate sketchboard", err)
		return input, "", false
	}

	return input, body.TemplateID, true
}

// handleList gets an owner's sketchboards
//
//	@Summary		Get Sketchboards
//	@Description	get the sketchboards of a project, team, department or organization, the last changed first, without their elements
//	@Tags			sketchboard
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's sketchboards"
//	@Param			teamId			path		string	false	"the team ID, for a team's sketchboards"
//	@Param			departmentId	path		string	false	"the department ID, for a department's sketchboards"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's sketchboards"
//	@Param			search			query		string	false	"only those whose name, description or writing hold this"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Sketchboard}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards [get]
//	@Router			/teams/{teamId}/sketchboards [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards [get]
//	@Router			/organizations/{orgId}/sketchboards [get]
func (s *Service) handleList(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}

		search := strings.TrimSpace(strings.ToValidUTF8(r.URL.Query().Get("search"), ""))
		if utf8.RuneCountInString(search) > thunderdome.SketchboardNameMaxLength {
			s.failure(w, r, "search sketchboards", thunderdome.ErrSketchboardInvalid)
			return
		}
		boards, err := s.SketchboardDataSvc.ListSketchboards(r.Context(), owner, userID(r), search)
		if err != nil {
			s.failure(w, r, "list sketchboards", err)
			return
		}
		markDeletable(r, pathName, boards...)

		web.Success(w, http.StatusOK, boards, nil)
	}
}

// handleGet gets one sketchboard with its elements
//
//	@Summary		Get Sketchboard
//	@Description	get a sketchboard with its elements, back to front
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			preview			query		bool	false	"only as many elements as a thumbnail needs"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Sketchboard}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId} [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId} [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId} [get]
func (s *Service) handleGet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		limit := 0
		if r.URL.Query().Get("preview") == "true" {
			limit = thunderdome.SketchboardPreviewElements
		}

		board, err := s.SketchboardDataSvc.GetSketchboard(r.Context(), owner, id, limit)
		if err != nil {
			s.failure(w, r, "get sketchboard", err)
			return
		}
		markDeletable(r, pathName, board)

		web.Success(w, http.StatusOK, board, nil)
	}
}

// handleCreate creates a sketchboard
//
//	@Summary		Create Sketchboard
//	@Description	creates an empty sketchboard for a project, team, department or organization, for anyone who works in it
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboard	body		sketchboardRequestBody	true	"the sketchboard"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Sketchboard}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards [post]
//	@Router			/teams/{teamId}/sketchboards [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards [post]
//	@Router			/organizations/{orgId}/sketchboards [post]
func (s *Service) handleCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		input, templateID, ok := s.input(w, r)
		if !ok {
			return
		}
		var content thunderdome.SketchboardContent
		if templateID != "" {
			if validate.Var(templateID, "uuid") != nil {
				s.failure(w, r, "create sketchboard", thunderdome.ErrSketchboardTemplateNotFound)
				return
			}
			found, from, err := s.SketchboardDataSvc.GetSketchboardTemplate(r.Context(), owner, templateID)
			if err != nil {
				s.failure(w, r, "get sketchboard template", err)
				return
			}
			copies, err := s.copyImages(r.Context(), from, owner, r.PathValue("orgId"), userID(r), found.Elements)
			if err != nil {
				s.imageFailure(w, r, "copy template pictures", err)
				return
			}
			content = copied(*found, copies)
		}

		board, err := s.SketchboardDataSvc.CreateSketchboard(r.Context(), owner, userID(r), input, content)
		if err != nil {
			s.failure(w, r, "create sketchboard", err)
			return
		}
		markDeletable(r, pathName, board)

		web.Success(w, http.StatusOK, board, nil)
	}
}

// handleUpdate renames a sketchboard
//
//	@Summary		Update Sketchboard
//	@Description	replaces a sketchboard's name and description
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string					true	"the sketchboard ID"
//	@Param			sketchboard		body		sketchboardRequestBody	true	"the sketchboard"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId} [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId} [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId} [put]
func (s *Service) handleUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		input, _, ok := s.input(w, r)
		if !ok {
			return
		}

		if err := s.SketchboardDataSvc.UpdateSketchboard(r.Context(), owner, id, userID(r), input); err != nil {
			s.failure(w, r, "update sketchboard", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDelete deletes a sketchboard
//
//	@Summary		Delete Sketchboard
//	@Description	deletes a sketchboard, for whoever made it and the admins of its owner
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId} [delete]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId} [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId} [delete]
func (s *Service) handleDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		board, err := s.SketchboardDataSvc.GetSketchboard(r.Context(), owner, id, 1)
		if err != nil {
			s.failure(w, r, "get sketchboard", err)
			return
		}
		markDeletable(r, pathName, board)
		if !board.CanDelete {
			s.failure(w, r, "delete sketchboard", thunderdome.ErrSketchboardDeleteForbidden)
			return
		}

		if err := s.SketchboardDataSvc.DeleteSketchboard(r.Context(), owner, id); err != nil {
			s.failure(w, r, "delete sketchboard", err)
			return
		}
		if s.Live != nil {
			s.Live.Deleted(id)
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// withoutHeld takes out of a change the elements someone else is in the middle of changing, and returns their IDs
func (s *Service) withoutHeld(id string, userID string, change *thunderdome.SketchboardChange) []string {
	if s.Live == nil {
		return nil
	}
	ids := slices.Clone(change.Remove)
	for _, element := range change.Upsert {
		ids = append(ids, element.ID)
	}
	held := s.Live.Held(id, userID, ids)
	if len(held) == 0 {
		return nil
	}
	isHeld := make(map[string]bool, len(held))
	for _, h := range held {
		isHeld[h] = true
	}
	change.Upsert = slices.DeleteFunc(change.Upsert, func(e *thunderdome.SketchElement) bool { return isHeld[e.ID] })
	change.Remove = slices.DeleteFunc(change.Remove, func(e string) bool { return isHeld[e] })

	return held
}

// handleSaveElements changes what is on a sketchboard
//
//	@Summary		Save Sketchboard Elements
//	@Description	adds, changes and removes elements of a sketchboard, and tells those with it open. Where two people change one element the later save stays, except for elements someone is in the middle of changing, which are refused. The body may be at most 1 MB.
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			change			body		thunderdome.SketchboardChange	true	"the change"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardSaveResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/elements [patch]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/elements [patch]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/elements [patch]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/elements [patch]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/elements [patch]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/elements [patch]
func (s *Service) handleSaveElements(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var change thunderdome.SketchboardChange
		if !web.DecodeBody(w, r, &change) {
			return
		}
		if err := change.Validate(); err != nil {
			s.failure(w, r, "validate sketchboard elements", err)
			return
		}

		refused := s.withoutHeld(id, userID(r), &change)
		if len(change.Upsert)+len(change.Remove) == 0 {
			board, err := s.SketchboardDataSvc.GetSketchboard(r.Context(), owner, id, 1)
			if err != nil {
				s.failure(w, r, "get sketchboard", err)
				return
			}
			web.Success(w, http.StatusOK, sketchboardSaveResponse{Revision: board.Revision, Refused: refused}, nil)
			return
		}

		revision, err := s.SketchboardDataSvc.SaveSketchboardElements(r.Context(), owner, id, userID(r), change)
		if err != nil {
			s.failure(w, r, "save sketchboard elements", err)
			return
		}
		if s.Live != nil {
			s.Live.Changed(id, revision, change)
		}

		web.Success(w, http.StatusOK, sketchboardSaveResponse{Revision: revision, Refused: refused}, nil)
	}
}

type sketchboardBackgroundRequest struct {
	Background string `json:"background" enums:",gray,blue,yellow,pink"`
	// ClientID names the tab that asked, so it can tell its own change when it is passed on
	ClientID string `json:"clientId" validate:"max=32"`
}

// handleBackground colors the canvas of a sketchboard
//
//	@Summary		Set Sketchboard Background
//	@Description	sets the color of a sketchboard's canvas, empty for the usual one
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			background		body		sketchboardBackgroundRequest	true	"the color"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardSaveResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/background [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/background [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/background [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/background [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/background [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/background [put]
func (s *Service) handleBackground(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var input sketchboardBackgroundRequest
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if !slices.Contains(thunderdome.SketchboardBackgrounds, input.Background) || len(input.ClientID) > 32 {
			s.failure(w, r, "validate sketchboard background", thunderdome.ErrSketchboardInvalid)
			return
		}

		revision, err := s.SketchboardDataSvc.SetSketchboardBackground(r.Context(), owner, id, userID(r), input.Background)
		if err != nil {
			s.failure(w, r, "set sketchboard background", err)
			return
		}
		if s.Live != nil {
			s.Live.Recolored(id, revision, input.Background, input.ClientID)
		}

		web.Success(w, http.StatusOK, sketchboardSaveResponse{Revision: revision}, nil)
	}
}
