package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiPageCreateRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Title    string  `json:"title" validate:"required"`
	// Format is rich, the default, or markdown
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
}

type wikiPreviewRequestBody struct {
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
}

type wikiPreview struct {
	BodyHTML string `json:"bodyHtml"`
	// Lost is what of the Markdown the rich text editor couldn't hold
	Lost []string `json:"lost"`
}

type wikiConvertRequestBody struct {
	BodyHTML string `json:"bodyHtml"`
}

type wikiConversion struct {
	Markdown string `json:"markdown"`
	// Lost is what of the rich text Markdown couldn't hold
	Lost []string `json:"lost"`
}

type wikiPageUpdateRequestBody struct {
	Title    string `json:"title" validate:"required"`
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
	Version  int    `json:"version" validate:"required,min=1"`
}

type wikiPageMoveRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Position int     `json:"position" validate:"min=0"`
}

// The wiki handlers serve every owner of a wiki: a project, a team, a department or an organization. Each is made
// with the name of the path value holding the owner's ID.

// wikiBodyPath matches the routes that save, preview or convert a page or upload an image, which take a larger body than other JSON
// requests and apply their own limits after confirming who is asking
var wikiBodyPath = regexp.MustCompile(`^/api/(projects/[^/]+|teams/[^/]+|organizations/[^/]+(?:/departments/[^/]+)?(?:/teams/[^/]+)?)` +
	`/wiki/(pages|pages/[^/]+|preview|convert|files)$`)

// wikiBody says whether the request carries a page or uploads an image, and whether to a wiki
func wikiBody(r *http.Request, prefix string) (page bool, image bool, project bool) {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix)
	if !ok {
		return false, false, false
	}
	found := wikiBodyPath.FindStringSubmatch(rest)
	if found == nil {
		return false, false, false
	}
	project = strings.HasPrefix(found[1], "projects/")
	switch found[2] {
	case "files":
		image = r.Method == http.MethodPost
	case "pages", "preview", "convert":
		page = r.Method == http.MethodPost
	default:
		page = r.Method == http.MethodPut
	}

	return page, image, project
}

// isWikiBody matches the requests to the wikis the instance has that take a larger body
func (s *Service) isWikiBody(r *http.Request, prefix string) bool {
	page, image, project := wikiBody(r, prefix)

	return (page || (image && s.Config.FeatureProjectImageUploads)) &&
		s.Config.FeatureWiki && (!project || s.Config.FeatureProject)
}

// decodeWikiPage reads and validates a request that saves a page, answering for itself when it can't
func (s *Service) decodeWikiPage(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.WikiPageMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			s.Failure(w, r, http.StatusRequestEntityTooLarge, Errorf(EINVALID, "REQUEST_TOO_LARGE"))
			return false
		}
	} else {
		err = json.Unmarshal(body, into)
	}
	if err == nil {
		err = validate.Struct(into)
	}
	if err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return false
	}

	return true
}

func (s *Service) wikiFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrWikiPageNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrWikiPageNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageChanged):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, thunderdome.ErrWikiPageChanged.Error()))
	case errors.Is(err, thunderdome.ErrWikiFull):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, thunderdome.ErrWikiFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageForbidden):
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, thunderdome.ErrWikiPageForbidden.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageInvalid):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrWikiPageInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageTooComplex):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrWikiPageTooComplex.Error()))
	case errors.Is(err, thunderdome.ErrWikiParentInvalid):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrWikiParentInvalid.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("path", sanitizeUserInputForLogs(r.URL.Path)))
		s.Failure(w, r, http.StatusInternalServerError, err)
	}
}

// wikiAccess is whose wiki a request is about, and what whoever is asking may do with it
type wikiAccess struct {
	scope thunderdome.WikiScope
	// viewer may only read
	viewer bool
	// admin may delete and restore pages that others made
	admin bool
}

// wikiRequest reads the owner of the wiki from the route, and what the user's role there lets them do, answering for
// itself when it can't or they may not. The routes are behind the owner's own check that they may be there.
func (s *Service) wikiRequest(w http.ResponseWriter, r *http.Request, pathName string) (wikiAccess, bool) {
	var access wikiAccess
	ids, ok := s.pathIDs(w, r, pathName)
	if !ok {
		return access, false
	}
	ctx := r.Context()
	userType, _ := ctx.Value(contextKeyUserType).(string)

	// the role that decides, admins of what the owner is in are its admins too
	var role string
	switch pathName {
	case "projectId":
		access.scope.ProjectID = ids[0]
		role, _ = ctx.Value(contextKeyUserProjectRole).(string)
	case "teamId":
		access.scope.TeamID = ids[0]
		if roles, found := ctx.Value(contextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo); found && roles != nil {
			role = roles.EffectiveRole()
		}
	case "departmentId":
		access.scope.DepartmentID = ids[0]
		role, _ = ctx.Value(contextKeyDepartmentRole).(string)
		if orgRole, _ := ctx.Value(contextKeyOrgRole).(string); orgRole == thunderdome.AdminUserType {
			role = orgRole
		}
	default:
		access.scope.OrganizationID = ids[0]
		role, _ = ctx.Value(contextKeyOrgRole).(string)
	}
	access.admin = userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
	access.viewer = !access.admin && role == thunderdome.EntityViewerUserType

	// not every owner's middleware holds viewers to reading
	if access.viewer && !isReadRequest(r) {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
		return access, false
	}

	return access, true
}

// wikiPage gets the owner's wiki and the page the path names, answering for itself when it can't
func (s *Service) wikiPage(w http.ResponseWriter, r *http.Request, pathName string) (access wikiAccess, wikiID string,
	pageID string, ok bool,
) {
	access, ok = s.wikiRequest(w, r, pathName)
	if !ok {
		return access, "", "", false
	}
	ids, ok := s.pathIDs(w, r, "pageId")
	if !ok {
		return access, "", "", false
	}
	wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
	if err == nil && wikiID == "" {
		err = thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		s.wikiFailure(w, r, "get wiki", err)
		return access, "", "", false
	}

	return access, wikiID, ids[0], true
}

// handleGetWikiPages gets the pages of a wiki
//
//	@Summary		Get Wiki Pages
//	@Description	get where each page of a wiki is in its tree, for everyone who can see its owner
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.WikiPageSummary}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages [get]
//	@Router			/teams/{teamId}/wiki/pages [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages [get]
//	@Router			/organizations/{orgId}/wiki/pages [get]
func (s *Service) handleGetWikiPages(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}

		pages := make([]*thunderdome.WikiPageSummary, 0)
		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID != "" {
			pages, err = s.WikiDataSvc.ListPages(r.Context(), wikiID)
		}
		if err != nil {
			s.wikiFailure(w, r, "list wiki pages", err)
			return
		}

		s.Success(w, r, http.StatusOK, pages, nil)
	}
}

// handleGetWikiPage gets a page of a wiki
//
//	@Summary		Get Wiki Page
//	@Description	get a page of a wiki, for everyone who can see its owner
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId} [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId} [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId} [get]
func (s *Service) handleGetWikiPage(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}

		page, err := s.WikiDataSvc.GetPage(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, page, nil)
	}
}

// handleWikiPageCreate adds a page to a wiki
//
//	@Summary		Create Wiki Page
//	@Description	adds a page to a wiki, after those under the parent. The body is HTML, which is sanitized,
//	@Description	and the request at most 1 MB. Viewers and archived projects are read only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			page		body		wikiPageCreateRequestBody	true	"the page"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		413			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages [post]
//	@Router			/teams/{teamId}/wiki/pages [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages [post]
//	@Router			/organizations/{orgId}/wiki/pages [post]
func (s *Service) handleWikiPageCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		var body wikiPageCreateRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}
		input := thunderdome.WikiPageInput{
			Title: body.Title, Format: body.Format, BodyHTML: body.BodyHTML, Markdown: body.Markdown,
		}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki page", err)
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		pageID, err := s.WikiDataSvc.CreatePage(ctx, wikiID, userID, body.ParentID, input)
		if err != nil {
			s.wikiFailure(w, r, "create wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.GetPage(ctx, wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, page, nil)
	}
}

// handleWikiPageUpdate saves a page of a wiki
//
//	@Summary		Update Wiki Page
//	@Description	saves a page's title and body, saying the version the changes were made to. When the page has been
//	@Description	saved since, nothing is changed and WIKI_PAGE_CHANGED is returned. Every save is kept as a version.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			pageId		path		string						true	"the page ID"
//	@Param			page		body		wikiPageUpdateRequestBody	true	"the page"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		413			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId} [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId} [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId} [put]
func (s *Service) handleWikiPageUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var body wikiPageUpdateRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}
		input := thunderdome.WikiPageInput{
			Title: body.Title, Format: body.Format, BodyHTML: body.BodyHTML, Markdown: body.Markdown,
		}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki page", err)
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		if err := s.WikiDataSvc.UpdatePage(ctx, wikiID, pageID, userID, body.Version, input); err != nil {
			s.wikiFailure(w, r, "update wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.GetPage(ctx, wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, page, nil)
	}
}

// handleWikiPageMove moves a page within a wiki
//
//	@Summary		Move Wiki Page
//	@Description	puts a page under another, or at the top without a parent, as that one of its siblings counting from 0
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			pageId		path		string					true	"the page ID"
//	@Param			place		body		wikiPageMoveRequestBody	true	"where to put it"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/position [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/position [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/position [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/position [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/position [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/position [put]
func (s *Service) handleWikiPageMove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var body wikiPageMoveRequestBody
		if !s.decodeValid(w, r, &body) {
			return
		}

		if err := s.WikiDataSvc.MovePage(r.Context(), wikiID, pageID, body.ParentID, body.Position); err != nil {
			s.wikiFailure(w, r, "move wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleWikiPageDelete moves a page of a wiki to the trash
//
//	@Summary		Delete Wiki Page
//	@Description	moves a page and those below it to the trash. Admins of the owner may delete any page, others only when
//	@Description	they made every page that would go.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId} [delete]
//	@Router			/teams/{teamId}/wiki/pages/{pageId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId} [delete]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId} [delete]
func (s *Service) handleWikiPageDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		if err := s.WikiDataSvc.DeletePage(ctx, wikiID, pageID, userID, access.admin); err != nil {
			s.wikiFailure(w, r, "delete wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

const wikiVersionsLimitMax = 100

// handleGetWikiPageVersions gets the history of a page of a wiki
//
//	@Summary		Get Wiki Page Versions
//	@Description	get who saved a page and when, newest first, for everyone who can see its owner
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Param			limit			query		int		false	"Max number of results to return, at most 100"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.WikiPageVersionSummary}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/versions [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/versions [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/versions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/versions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/versions [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/versions [get]
func (s *Service) handleGetWikiPageVersions(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		limit, offset := getLimitOffsetFromRequest(r)

		versions, err := s.WikiDataSvc.ListVersions(r.Context(), wikiID, pageID, min(limit, wikiVersionsLimitMax), offset)
		if err != nil {
			s.wikiFailure(w, r, "list wiki page versions", err)
			return
		}

		s.Success(w, r, http.StatusOK, versions, nil)
	}
}

// handleGetWikiPageVersion gets a page of a wiki as it was saved
//
//	@Summary		Get Wiki Page Version
//	@Description	get a page as it was saved. To restore it, save its title and body over the page.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Param			version			path		int		true	"the version"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.WikiPageVersion}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/versions/{version} [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/versions/{version} [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/versions/{version} [get]
func (s *Service) handleGetWikiPageVersion(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		number, err := strconv.ParseInt(r.PathValue("version"), 10, 32)
		if err != nil || number < 1 {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_VERSION"))
			return
		}

		version, err := s.WikiDataSvc.GetVersion(r.Context(), wikiID, pageID, int(number))
		if err != nil {
			s.wikiFailure(w, r, "get wiki page version", err)
			return
		}

		s.Success(w, r, http.StatusOK, version, nil)
	}
}

// handleGetWikiTrash gets the deleted pages of a wiki
//
//	@Summary		Get Wiki Trash
//	@Description	get the deleted pages, the last deleted first. Pages deleted along with one above them are counted
//	@Description	with it. Viewers can't see the trash.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	standardJsonResponse{data=[]thunderdome.WikiTrashedPage}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/trash [get]
//	@Router			/teams/{teamId}/wiki/trash [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/trash [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/trash [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/trash [get]
//	@Router			/organizations/{orgId}/wiki/trash [get]
func (s *Service) handleGetWikiTrash(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		// viewers may make any request that reads, and the trash is for those who can use it
		if access.viewer {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return
		}

		pages := make([]*thunderdome.WikiTrashedPage, 0)
		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID != "" {
			pages, err = s.WikiDataSvc.ListTrash(r.Context(), wikiID)
		}
		if err != nil {
			s.wikiFailure(w, r, "list wiki trash", err)
			return
		}

		s.Success(w, r, http.StatusOK, pages, nil)
	}
}

// handleWikiPageRestore takes a page of a wiki out of the trash
//
//	@Summary		Restore Wiki Page
//	@Description	takes a page and those deleted with it out of the trash. It goes back where it was, or to the top when
//	@Description	the page above is still deleted. Admins of the owner may restore any page, others only when they made
//	@Description	every page that would come back.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/trash/{pageId}/restore [post]
//	@Router			/teams/{teamId}/wiki/trash/{pageId}/restore [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/trash/{pageId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/trash/{pageId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/trash/{pageId}/restore [post]
//	@Router			/organizations/{orgId}/wiki/trash/{pageId}/restore [post]
func (s *Service) handleWikiPageRestore(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		if err := s.WikiDataSvc.RestorePage(ctx, wikiID, pageID, userID, access.admin); err != nil {
			s.wikiFailure(w, r, "restore wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleWikiPagePurge removes a page of a wiki from the trash for good
//
//	@Summary		Delete Wiki Page Forever
//	@Description	removes a page in the trash, its history and the pages deleted with it. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/trash/{pageId} [delete]
//	@Router			/teams/{teamId}/wiki/trash/{pageId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/trash/{pageId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/trash/{pageId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/trash/{pageId} [delete]
//	@Router			/organizations/{orgId}/wiki/trash/{pageId} [delete]
func (s *Service) handleWikiPagePurge(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}

		if err := s.WikiDataSvc.PurgePage(r.Context(), wikiID, pageID); err != nil {
			s.wikiFailure(w, r, "purge wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// wikiImagesLimit is the most the images counting towards the same total as the wiki's may take up
func (s *Service) wikiImagesLimit(r *http.Request, scope thunderdome.WikiScope) (int64, error) {
	ctx := r.Context()
	if scope.ProjectID != "" {
		return s.projectImagesLimit(ctx, scope.ProjectID)
	}

	paid := !s.Config.SubscriptionsEnabled
	var err error
	if !paid {
		if scope.TeamID != "" {
			paid, err = s.TeamDataSvc.TeamIsSubscribed(ctx, scope.TeamID)
		} else {
			// a department is covered by its organization's subscription
			paid, err = s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, r.PathValue("orgId"))
		}
	}
	if err != nil || !paid {
		return thunderdome.ProjectImagesMaxFreeBytes, err
	}

	return thunderdome.ProjectImagesMaxTotalBytes, nil
}

// handleWikiImageUpload stores an image for use in the pages of a wiki
//
//	@Summary		Upload Wiki Image
//	@Description	stores a PNG, JPEG, GIF or WebP image sent as the request body, as for work item descriptions. The
//	@Description	images of a wiki count towards the same total as those of its work items.
//	@Tags			wiki
//	@Accept			png,jpeg,gif
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			image			body		string	true	"the image file"
//	@Success		200				{object}	standardJsonResponse{data=projectImageResponse}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		413				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/files [post]
//	@Router			/teams/{teamId}/wiki/files [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/files [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/files [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/files [post]
//	@Router			/organizations/{orgId}/wiki/files [post]
func (s *Service) handleWikiImageUpload(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		image, err := readImageUpload(w, r)
		if err != nil {
			s.workItemFailure(w, r, "upload wiki image", err)
			return
		}

		ctx := r.Context()
		maxTotal, err := s.wikiImagesLimit(r, access.scope)
		if err != nil {
			s.workItemFailure(w, r, "upload wiki image", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		userID, _ := ctx.Value(contextKeyUserID).(string)
		id, err := s.WikiDataSvc.CreateImage(ctx, access.scope, wikiID, userID, image, maxTotal)
		if err != nil {
			s.workItemFailure(w, r, "upload wiki image", err)
			return
		}

		s.Success(w, r, http.StatusOK, projectImageResponse{ID: id}, nil)
	}
}

// handleGetWikiImage serves an image of a wiki
//
//	@Summary		Get Wiki Image
//	@Description	get an image uploaded to the wiki, for everyone who can see its owner
//	@Tags			wiki
//	@Produce		png,jpeg,gif
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			imageId			path		string	true	"the image ID"
//	@Success		200				{file}		file
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/files/{imageId} [get]
//	@Router			/teams/{teamId}/wiki/files/{imageId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/files/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/files/{imageId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/files/{imageId} [get]
//	@Router			/organizations/{orgId}/wiki/files/{imageId} [get]
func (s *Service) handleGetWikiImage(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := s.pathIDs(w, r, "imageId")
		if !ok {
			return
		}

		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID == "" {
			err = thunderdome.ErrImageNotFound
		}
		var image *thunderdome.ProjectImage
		if err == nil {
			image, err = s.WikiDataSvc.GetImage(r.Context(), wikiID, ids[0])
		}
		if err != nil {
			s.workItemFailure(w, r, "get wiki image", err)
			return
		}

		serveImage(w, image)
	}
}

var unsafeFileName = regexp.MustCompile(`[\x00-\x1f\x7f/\\:*?"<>|]+`)

// handleGetWikiPageMarkdown downloads a page as a Markdown file
//
//	@Summary		Download Wiki Page as Markdown
//	@Description	download a page as a Markdown file named after it
//	@Tags			wiki
//	@Produce		text/markdown
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{string}	string
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/markdown [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/markdown [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/markdown [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/markdown [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/markdown [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/markdown [get]
func (s *Service) handleGetWikiPageMarkdown(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}

		page, err := s.WikiDataSvc.GetPage(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}
		source := page.Markdown
		if page.Format != thunderdome.WikiFormatMarkdown {
			if source, _, err = s.WikiDataSvc.ToMarkdown(page.BodyHTML); err != nil {
				s.wikiFailure(w, r, "convert wiki page", err)
				return
			}
		}

		// named after the page, without what a file name can't hold
		name := strings.TrimSpace(unsafeFileName.ReplaceAllString(page.Title, "-"))
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
			"filename": name + ".md",
		}))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := io.WriteString(w, source); err != nil {
			s.Logger.Ctx(r.Context()).Warn("write wiki page markdown error", zap.Error(err))
		}
	}
}

// handleWikiPreview gets what a page would show once saved
//
//	@Summary		Preview Wiki Page
//	@Description	get the HTML a page written as rich text or Markdown would show once saved
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's wiki"
//	@Param			page			body		wikiPreviewRequestBody	true	"the page as written"
//	@Success		200				{object}	standardJsonResponse{data=wikiPreview}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/preview [post]
//	@Router			/teams/{teamId}/wiki/preview [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/preview [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/preview [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/preview [post]
//	@Router			/organizations/{orgId}/wiki/preview [post]
func (s *Service) handleWikiPreview(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.wikiRequest(w, r, pathName); !ok {
			return
		}
		var body wikiPreviewRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}

		rendered, lost, err := s.WikiDataSvc.RenderPage(thunderdome.WikiPageInput{
			Format: body.Format, BodyHTML: body.BodyHTML, Markdown: body.Markdown,
		})
		if err != nil {
			s.wikiFailure(w, r, "preview wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, wikiPreview{BodyHTML: rendered, Lost: lost}, nil)
	}
}

// handleWikiConvert writes a rich text body as Markdown
//
//	@Summary		Convert Wiki Page to Markdown
//	@Description	write a rich text body as Markdown
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's wiki"
//	@Param			page			body		wikiConvertRequestBody	true	"the rich text"
//	@Success		200				{object}	standardJsonResponse{data=wikiConversion}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/convert [post]
//	@Router			/teams/{teamId}/wiki/convert [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/convert [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/convert [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/convert [post]
//	@Router			/organizations/{orgId}/wiki/convert [post]
func (s *Service) handleWikiConvert(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.wikiRequest(w, r, pathName); !ok {
			return
		}
		var body wikiConvertRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}

		converted, lost, err := s.WikiDataSvc.ToMarkdown(body.BodyHTML)
		if err != nil {
			s.wikiFailure(w, r, "convert wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, wikiConversion{Markdown: converted, Lost: lost}, nil)
	}
}

// wikiRoutes registers a wiki under its owner's path. member lets in those who may see the owner, admin only its admins.
func (s *Service) wikiRoutes(router *http.ServeMux, path string, pathName string,
	member func(http.HandlerFunc) http.HandlerFunc, admin func(http.HandlerFunc) http.HandlerFunc,
) {
	pages, trash, files := path+"/pages", path+"/trash", path+"/files"
	router.Handle("GET "+pages, member(s.handleGetWikiPages(pathName)))
	router.Handle("POST "+pages, member(s.handleWikiPageCreate(pathName)))
	router.Handle("GET "+pages+"/{pageId}", member(s.handleGetWikiPage(pathName)))
	router.Handle("PUT "+pages+"/{pageId}", member(s.handleWikiPageUpdate(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/position", member(s.handleWikiPageMove(pathName)))
	router.Handle("DELETE "+pages+"/{pageId}", member(s.handleWikiPageDelete(pathName)))
	router.Handle("GET "+pages+"/{pageId}/markdown", member(s.handleGetWikiPageMarkdown(pathName)))
	router.Handle("POST "+path+"/preview", member(s.handleWikiPreview(pathName)))
	router.Handle("POST "+path+"/convert", member(s.handleWikiConvert(pathName)))
	router.Handle("GET "+pages+"/{pageId}/versions", member(s.handleGetWikiPageVersions(pathName)))
	router.Handle("GET "+pages+"/{pageId}/versions/{version}", member(s.handleGetWikiPageVersion(pathName)))
	router.Handle("GET "+trash, member(s.handleGetWikiTrash(pathName)))
	router.Handle("POST "+trash+"/{pageId}/restore", member(s.handleWikiPageRestore(pathName)))
	router.Handle("DELETE "+trash+"/{pageId}", admin(s.handleWikiPagePurge(pathName)))
	// images already uploaded stay readable when uploads are turned off
	router.Handle("GET "+files+"/{imageId}", member(s.handleGetWikiImage(pathName)))
	if s.Config.FeatureProjectImageUploads {
		router.Handle("POST "+files, member(s.handleWikiImageUpload(pathName)))
	}
}
