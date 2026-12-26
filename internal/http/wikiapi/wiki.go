package wikiapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type WikiPageCreateRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Title    string  `json:"title" validate:"required"`
	// Format is rich, the default, or markdown
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
} //	@name	http.wikiPageCreateRequestBody

type WikiPreviewRequestBody struct {
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
} //	@name	http.wikiPreviewRequestBody

type WikiPreview struct {
	BodyHTML string `json:"bodyHtml"`
	// Lost is what of the Markdown the rich text editor couldn't hold
	Lost []string `json:"lost"`
} //	@name	http.wikiPreview

type WikiConvertRequestBody struct {
	BodyHTML string `json:"bodyHtml"`
} //	@name	http.wikiConvertRequestBody

type wikiAttachmentSettings struct {
	// CanUpload is false for viewers, and where subscriptions are on and the owner isn't subscribed
	CanUpload    bool  `json:"canUpload"`
	MaxFileBytes int64 `json:"maxFileBytes"`
} //	@name	http.wikiAttachmentSettings

type WikiConversion struct {
	Markdown string `json:"markdown"`
	// Lost is what of the rich text Markdown couldn't hold
	Lost []string `json:"lost"`
} //	@name	http.wikiConversion

type WikiPageUpdateRequestBody struct {
	Title    string `json:"title" validate:"required"`
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
	Version  int    `json:"version" validate:"required,min=1"`
} //	@name	http.wikiPageUpdateRequestBody

type wikiPageMoveRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Position int     `json:"position" validate:"min=0"`
} //	@name	http.wikiPageMoveRequestBody

type wikiPageCloneRequestBody struct {
	// Title is the copy's, "Copy of" and the page's own when empty
	Title string `json:"title"`
	// IncludeChildren copies the pages below it as well
	IncludeChildren bool `json:"includeChildren"`
} //	@name	http.wikiPageCloneRequestBody

// The wiki handlers serve every owner of a wiki: a project, a team, a department or an organization. Each is made
// with the name of the path value holding the owner's ID.

// wikiBodyPath matches the routes that save a page or template, preview or convert a page or upload an image, which take a larger body than other JSON
// requests and apply their own limits after confirming who is asking
var wikiBodyPath = regexp.MustCompile(`^/api/(projects/[^/]+|teams/[^/]+|organizations/[^/]+(?:/departments/[^/]+)?(?:/teams/[^/]+)?)` +
	`/wiki/(pages|pages/[^/]+|templates/[^/]+|preview|convert|files|attachments|import/confluence)$`)

// wikiUpload is what a request to a wiki carries that may be larger than other requests
type wikiUpload int

const (
	wikiUploadNone wikiUpload = iota
	wikiUploadPage
	wikiUploadImage
	wikiUploadFile
	wikiUploadImport
)

// wikiBody says what larger thing the request carries to a wiki, and whether the wiki is a project's
func wikiBody(r *http.Request, prefix string) (upload wikiUpload, project bool) {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix)
	if !ok {
		return wikiUploadNone, false
	}
	found := wikiBodyPath.FindStringSubmatch(rest)
	if found == nil {
		return wikiUploadNone, false
	}
	method, kind := http.MethodPost, wikiUploadPage
	switch found[2] {
	case "files":
		kind = wikiUploadImage
	case "attachments":
		kind = wikiUploadFile
	case "import/confluence":
		kind = wikiUploadImport
	case "pages", "preview", "convert":
	default:
		method = http.MethodPut
	}
	if r.Method != method {
		return wikiUploadNone, false
	}

	return kind, strings.HasPrefix(found[1], "projects/")
}

// IsWikiBody matches the requests to the wikis the instance has that take a larger body. The settings are asked for
// only once a request is one a wiki could take.
func IsWikiBody(r *http.Request, prefix string, settings func() *Config) bool {
	upload, project := wikiBody(r, prefix)
	if upload == wikiUploadNone {
		return false
	}
	config := settings()
	// an import applies its own limit once it has confirmed who is asking
	taken := upload == wikiUploadPage || upload == wikiUploadImport ||
		(upload == wikiUploadImage && config.FeatureProjectImageUploads) ||
		(upload == wikiUploadFile && config.FeatureProjectAttachments)

	return taken && config.FeatureWiki && (!project || config.FeatureProject)
}

// decodeWikiPage reads and validates a request that saves a page, answering for itself when it can't
func (s *Service) decodeWikiPage(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.WikiPageMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, "REQUEST_TOO_LARGE"))
			return false
		}
	} else {
		err = json.Unmarshal(body, into)
	}
	if err == nil {
		err = validate.Struct(into)
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

func (s *Service) wikiFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrWikiPageNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiPageNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageChanged):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiPageChanged.Error()))
	case errors.Is(err, thunderdome.ErrWikiFull):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageForbidden):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiPageForbidden.Error()))
	case errors.Is(err, thunderdome.ErrPublicLinkLocked):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrPublicLinkLocked.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageRestricted):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiPageRestricted.Error()))
	case errors.Is(err, thunderdome.ErrWikiRestrictionInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiRestrictionInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiTransferInvalid):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiTransferInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiPageInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiPageTooComplex):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiPageTooComplex.Error()))
	case errors.Is(err, thunderdome.ErrWikiLookInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiLookInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiCommentNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiCommentNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiCommentInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiCommentInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiCommentParentInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiCommentParentInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiCommentForbidden):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiCommentForbidden.Error()))
	case errors.Is(err, thunderdome.ErrWikiTemplateNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiTemplateNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiTemplateInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiTemplateInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiTemplateNameTaken):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiTemplateNameTaken.Error()))
	case errors.Is(err, thunderdome.ErrWikiTemplatesFull):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiTemplatesFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiParentInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiParentInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiLabelNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiLabelNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiLabelInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiLabelInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiOwnerInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiOwnerInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiEmbedProject):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiEmbedProject.Error()))
	case errors.Is(err, thunderdome.ErrWikiReviewDateInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiReviewDateInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiVerifyInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiVerifyInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiVerifyNeedsApproval):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiVerifyNeedsApproval.Error()))
	case errors.Is(err, thunderdome.ErrWikiRunbookInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiRunbookInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiRunbookLimitReached):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiRunbookLimitReached.Error()))
	case errors.Is(err, thunderdome.ErrWikiDecisionInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiDecisionInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiDecisionNeedsApproval):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiDecisionNeedsApproval.Error()))
	case errors.Is(err, thunderdome.ErrWikiApprovalInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiApprovalInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiApprovalNotReviewer):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiApprovalNotReviewer.Error()))
	case errors.Is(err, thunderdome.ErrWikiApprovalOwnPage):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiApprovalOwnPage.Error()))
	case errors.Is(err, thunderdome.ErrWikiSharedAdminOnly):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiSharedAdminOnly.Error()))
	case errors.Is(err, thunderdome.ErrWikiApprovalNotRequested):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiApprovalNotRequested.Error()))
	case errors.Is(err, thunderdome.ErrWikiApprovalVersionChanged):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiApprovalVersionChanged.Error()))
	case errors.Is(err, thunderdome.ErrWikiLabelExists):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiLabelExists.Error()))
	case errors.Is(err, thunderdome.ErrWikiDisplayInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiDisplayInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiPinnedFull):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiPinnedFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiLabelsFull):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiLabelsFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiQuestionNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiQuestionNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiAnswerNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiAnswerNotFound.Error()))
	case errors.Is(err, thunderdome.ErrWikiQuestionInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiQuestionInvalid.Error()))
	case errors.Is(err, thunderdome.ErrWikiAnswerOwnVote):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiAnswerOwnVote.Error()))
	case errors.Is(err, thunderdome.ErrWikiQuestionClosed):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiQuestionClosed.Error()))
	case errors.Is(err, thunderdome.ErrWikiQuestionFull):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, thunderdome.ErrWikiQuestionFull.Error()))
	case errors.Is(err, thunderdome.ErrWikiQuestionForbidden):
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiQuestionForbidden.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("path", web.SanitizeForLogs(r.URL.Path)))
		web.Failure(w, http.StatusInternalServerError, err)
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
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return access, false
	}
	ctx := r.Context()
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)

	// the role that decides, admins of what the owner is in are its admins too
	var role string
	switch pathName {
	case "projectId":
		access.scope.ProjectID = ids[0]
		role, _ = ctx.Value(web.ContextKeyUserProjectRole).(string)
	case "teamId":
		access.scope.TeamID = ids[0]
		if roles, found := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo); found && roles != nil {
			role = roles.EffectiveRole()
		}
	case "departmentId":
		access.scope.DepartmentID = ids[0]
		role, _ = ctx.Value(web.ContextKeyDepartmentRole).(string)
		if orgRole, _ := ctx.Value(web.ContextKeyOrgRole).(string); orgRole == thunderdome.AdminUserType {
			role = orgRole
		}
	default:
		access.scope.OrganizationID = ids[0]
		role, _ = ctx.Value(web.ContextKeyOrgRole).(string)
	}
	access.admin = userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
	access.viewer = !access.admin && role == thunderdome.EntityViewerUserType

	// every page the service gives or changes for this request is held to what the person may open and change
	*r = *r.WithContext(thunderdome.WithWikiViewer(ctx, thunderdome.WikiViewer{UserID: web.ViewerID(r), Admin: access.admin}))

	// not every owner's middleware holds viewers to reading
	if access.viewer && !isReadRequest(r) {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
		return access, false
	}

	return access, true
}

// sendWikiPage answers with a page, along with the work items it names that the reader can open
func (s *Service) sendWikiPage(w http.ResponseWriter, r *http.Request, page *thunderdome.WikiPage) {
	if s.Config.FeatureProject {
		items, err := s.WikiDataSvc.LinkedItems(r.Context(), page.ID, web.ViewerID(r))
		if err != nil {
			s.wikiFailure(w, r, "get wiki linked items", err)
			return
		}
		page.Items = items
	}
	links, err := s.WikiDataSvc.ResolveLinks(r.Context(), thunderdome.PageLinkRefs(page.BodyHTML), web.ViewerID(r))
	if err != nil {
		s.wikiFailure(w, r, "resolve wiki links", err)
		return
	}
	page.Links = links
	page.Embeds = s.wikiEmbeds(page.BodyHTML)

	web.Success(w, http.StatusOK, page, nil)
}

// wikiPage gets the owner's wiki and the page the path names, answering for itself when it can't
func (s *Service) wikiPage(w http.ResponseWriter, r *http.Request, pathName string) (access wikiAccess, wikiID string,
	pageID string, ok bool,
) {
	access, ok = s.wikiRequest(w, r, pathName)
	if !ok {
		return access, "", "", false
	}
	ids, ok := web.PathIDs(w, r, "pageId")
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

// handleGetWikiMentionable gets the people who can be mentioned in a wiki's pages
//
//	@Summary		Get Wiki Mentionable People
//	@Description	get those who can be mentioned in the pages of a wiki, which are those who can read it, for those who can write it
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiMentionable}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/mentionable [get]
//	@Router			/teams/{teamId}/wiki/mentionable [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/mentionable [get]
//	@Router			/organizations/{orgId}/wiki/mentionable [get]
func (s *Service) handleGetWikiMentionable(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		// only those writing have a use for who there is
		if access.viewer {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return
		}

		people, err := s.WikiDataSvc.Mentionable(r.Context(), access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki mentionable", err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}

// handleGetItemWikiPages gets the wiki pages that name a work item
//
//	@Summary		Get Work Item Wiki Pages
//	@Description	gets the wiki pages that name the work item by its key, of those the user can read
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.WikiItemPage}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/wiki-pages [get]
func (s *Service) handleGetItemWikiPages() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		pages, err := s.WikiDataSvc.ItemPages(r.Context(), ids[0], ids[1], web.ViewerID(r))
		if err != nil {
			s.wikiFailure(w, r, "get item wiki pages", err)
			return
		}

		web.Success(w, http.StatusOK, pages, nil)
	}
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
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiPageSummary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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

		web.Success(w, http.StatusOK, pages, nil)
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
//	@Param			recent			query		bool	false	"true to add the page to the recently viewed pages of the person asking"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		// only for the app opening a page, so that what reads pages for someone doesn't fill their recent ones
		if userID, _ := r.Context().Value(web.ContextKeyUserID).(string); userID != "" && r.URL.Query().Get("recent") == "true" {
			if err := s.WikiDataSvc.RecordPageView(r.Context(), wikiID, pageID, userID); err != nil {
				s.Logger.Ctx(r.Context()).Warn("record wiki page view error", zap.Error(err))
			}
		}

		s.sendWikiPage(w, r, page)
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
//	@Param			page		body		WikiPageCreateRequestBody	true	"the page"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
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
		var body WikiPageCreateRequestBody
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
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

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

		s.sendWikiPage(w, r, page)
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
//	@Param			page		body		WikiPageUpdateRequestBody	true	"the page"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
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
		var body WikiPageUpdateRequestBody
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
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		if err := s.WikiDataSvc.UpdatePage(ctx, wikiID, pageID, userID, body.Version, input); err != nil {
			s.wikiFailure(w, r, "update wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.GetPage(ctx, wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}

		s.sendWikiPage(w, r, page)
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
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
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
		if !web.DecodeValid(w, r, &body) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WikiDataSvc.MovePage(r.Context(), wikiID, pageID, userID, body.ParentID, body.Position); err != nil {
			s.wikiFailure(w, r, "move wiki page", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleWikiPageClone copies a page within its wiki
//
//	@Summary		Clone Wiki Page
//	@Description	copies a page to just after it, under the same parent, with its body, format, icon and cover, and
//	@Description	those of the pages below it when asked. The copy starts its own history, and has none of the original's
//	@Description	comments, favorites or public link. Without a title it is named "Copy of" and the page's own. Viewers
//	@Description	and archived projects are read only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			pageId		path		string						true	"the page ID"
//	@Param			clone		body		wikiPageCloneRequestBody	true	"the copy"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/clone [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/clone [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/clone [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/clone [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/clone [post]
func (s *Service) handleWikiPageClone(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var body wikiPageCloneRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		cloneID, err := s.WikiDataSvc.ClonePage(ctx, wikiID, pageID, userID, body.Title, body.IncludeChildren)
		if err != nil {
			s.wikiFailure(w, r, "clone wiki page", err)
			return
		}
		page, err := s.WikiDataSvc.GetPage(ctx, wikiID, cloneID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page", err)
			return
		}

		s.sendWikiPage(w, r, page)
	}
}

// handleWikiPageLook gives a page of a wiki its icon and cover
//
//	@Summary		Set Wiki Page Icon and Cover
//	@Description	gives a page an emoji icon and a cover, which is color:blue, green, purple, amber, red or gray, or
//	@Description	the path of an image uploaded to a wiki. An empty one takes it away. The page's version stays.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			pageId		path		string						true	"the page ID"
//	@Param			look		body		thunderdome.WikiPageLook	true	"the icon and cover"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/appearance [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/appearance [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/appearance [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/appearance [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/appearance [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/appearance [put]
func (s *Service) handleWikiPageLook(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var look thunderdome.WikiPageLook
		if !web.DecodeValid(w, r, &look) {
			return
		}
		if err := look.Normalize(); err != nil {
			s.wikiFailure(w, r, "set wiki page look", err)
			return
		}

		if err := s.WikiDataSvc.SetPageLook(r.Context(), wikiID, pageID, look); err != nil {
			s.wikiFailure(w, r, "set wiki page look", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		if err := s.WikiDataSvc.DeletePage(ctx, wikiID, pageID, userID, access.admin); err != nil {
			s.wikiFailure(w, r, "delete wiki page", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiPageVersionSummary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		limit, offset := web.LimitOffset(r)

		versions, err := s.WikiDataSvc.ListVersions(r.Context(), wikiID, pageID, min(limit, wikiVersionsLimitMax), offset)
		if err != nil {
			s.wikiFailure(w, r, "list wiki page versions", err)
			return
		}

		web.Success(w, http.StatusOK, versions, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiPageVersion}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_VERSION"))
			return
		}

		version, err := s.WikiDataSvc.GetVersion(r.Context(), wikiID, pageID, int(number))
		if err != nil {
			s.wikiFailure(w, r, "get wiki page version", err)
			return
		}

		web.Success(w, http.StatusOK, version, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiTrashedPage}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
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

		web.Success(w, http.StatusOK, pages, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)

		if err := s.WikiDataSvc.RestorePage(ctx, wikiID, pageID, userID, access.admin); err != nil {
			s.wikiFailure(w, r, "restore wiki page", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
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
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// wikiIsPaid says whether the wiki's owner has a subscription, or the instance doesn't require one
func (s *Service) wikiIsPaid(r *http.Request, scope thunderdome.WikiScope) (bool, error) {
	return s.OwnerPaid(r.Context(), scope, r.PathValue("orgId"))
}

// OwnerPaid is wikiIsPaid for a wiki that isn't the one in the request's path, whose organization is orgID where it has
// one
func (s *Service) OwnerPaid(ctx context.Context, scope thunderdome.WikiScope, orgID string) (bool, error) {
	switch {
	case scope.ProjectID != "":
		return s.Guard.ProjectIsPaid(ctx, scope.ProjectID)
	case !s.Config.SubscriptionsEnabled:
		return true, nil
	case scope.TeamID != "":
		return s.TeamDataSvc.TeamIsSubscribed(ctx, scope.TeamID)
	default:
		// a department is covered by its organization's subscription
		return s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, orgID)
	}
}

// hasPaidWikiFeatures reports whether the wiki may take new files and templates, which need a subscription when
// subscriptions are on. Global admins always may, as with work item attachments.
func (s *Service) hasPaidWikiFeatures(r *http.Request, scope thunderdome.WikiScope) (bool, error) {
	if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true, nil
	}

	return s.wikiIsPaid(r, scope)
}

// handleGetWikiAttachments says whether files can be added to a wiki
//
//	@Summary		Get Wiki File Settings
//	@Description	whether files can be added to the wiki, which needs a subscription where the instance requires one,
//	@Description	and the largest one may be
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiAttachmentSettings}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/attachments [get]
//	@Router			/teams/{teamId}/wiki/attachments [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/attachments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/attachments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/attachments [get]
//	@Router			/organizations/{orgId}/wiki/attachments [get]
func (s *Service) handleGetWikiAttachments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		canUpload, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki file settings", err)
			return
		}

		web.Success(w, http.StatusOK, wikiAttachmentSettings{
			CanUpload: canUpload && !access.viewer, MaxFileBytes: s.Config.AttachmentMaxBytes,
		}, nil)
	}
}

// handleWikiAttachmentUpload stores a file for the pages of a wiki to link to
//
//	@Summary		Upload Wiki File
//	@Description	stores the file sent as the request body, with its name in the name query parameter, for pages to link
//	@Description	to. The types and sizes allowed are those of work item attachments, and a project's wiki shares its
//	@Description	attachment total. The body is sent as application/octet-stream. Files are not scanned for viruses, and
//	@Description	those no page links to are removed. Only when files are kept in a directory or a bucket, and when
//	@Description	subscriptions are on, only for subscribed owners.
//	@Tags			wiki
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			name			query		string	true	"the file name"
//	@Param			file			body		string	true	"the file"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiAttachment}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/attachments [post]
//	@Router			/teams/{teamId}/wiki/attachments [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/attachments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/attachments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/attachments [post]
//	@Router			/organizations/{orgId}/wiki/attachments [post]
func (s *Service) handleWikiAttachmentUpload(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		// before reading the body, which can be large
		canUpload, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "upload wiki file", err)
			return
		}
		if !canUpload {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}
		file, err := web.ReadAttachmentUpload(w, r, s.Config.AttachmentMaxBytes)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload wiki file", err)
			return
		}

		ctx := r.Context()
		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		id, err := s.WikiDataSvc.CreateAttachment(ctx, access.scope, wikiID, userID, file,
			s.Config.ProjectAttachmentsMaxBytes)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload wiki file", err)
			return
		}

		web.Success(w, http.StatusOK, thunderdome.WikiAttachment{
			ID: id, Name: file.Name, ContentType: file.ContentType, Size: int64(len(file.Data)),
		}, nil)
	}
}

// handleGetWikiAttachment sends one of a wiki's files as a download
//
//	@Summary		Download Wiki File
//	@Description	downloads a file added to the wiki, for everyone who can see its owner. It is always sent as a
//	@Description	download, never to be shown in a page.
//	@Tags			wiki
//	@Produce		octet-stream
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			fileId			path		string	true	"the file ID"
//	@Success		200				{file}		file
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/attachments/{fileId} [get]
//	@Router			/teams/{teamId}/wiki/attachments/{fileId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/attachments/{fileId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/attachments/{fileId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/attachments/{fileId} [get]
//	@Router			/organizations/{orgId}/wiki/attachments/{fileId} [get]
func (s *Service) handleGetWikiAttachment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "fileId")
		if !ok {
			return
		}

		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID == "" {
			err = thunderdome.ErrAttachmentNotFound
		}
		var file *thunderdome.WikiAttachment
		var data []byte
		if err == nil {
			file, data, err = s.WikiDataSvc.GetAttachment(r.Context(), wikiID, ids[0])
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "download wiki file", err)
			return
		}

		web.ServeDownload(w, file.Name, file.ContentType, data)
	}
}

// wikiImagesLimit is the most the images counting towards the same total as the wiki's may take up
func (s *Service) wikiImagesLimit(r *http.Request, scope thunderdome.WikiScope) (int64, error) {
	return s.WikiImagesLimit(r.Context(), scope, r.PathValue("orgId"))
}

// WikiImagesLimit is wikiImagesLimit for a wiki that isn't the one in the request's path
func (s *Service) WikiImagesLimit(ctx context.Context, scope thunderdome.WikiScope, orgID string) (int64, error) {
	if scope.ProjectID != "" {
		return s.ProjectImagesLimit(ctx, scope.ProjectID)
	}

	paid, err := s.OwnerPaid(ctx, scope, orgID)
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
//	@Success		200				{object}	http.standardJsonResponse{data=web.ProjectImageResponse}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		image, err := web.ReadImageUpload(w, r)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload wiki image", err)
			return
		}

		ctx := r.Context()
		maxTotal, err := s.wikiImagesLimit(r, access.scope)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload wiki image", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "create wiki", err)
			return
		}
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		id, err := s.WikiDataSvc.CreateImage(ctx, access.scope, wikiID, userID, image, maxTotal)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "upload wiki image", err)
			return
		}

		web.Success(w, http.StatusOK, web.ProjectImageResponse{ID: id}, nil)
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
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		ids, ok := web.PathIDs(w, r, "imageId")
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
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get wiki image", err)
			return
		}

		web.ServeImage(w, image)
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
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		// a frame isn't read in a file, so the link stands in its place
		source = embed.LinksInMarkdown(source)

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
//	@Param			page			body		WikiPreviewRequestBody	true	"the page as written"
//	@Success		200				{object}	http.standardJsonResponse{data=WikiPreview}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		var body WikiPreviewRequestBody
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

		web.Success(w, http.StatusOK, WikiPreview{BodyHTML: rendered, Lost: lost}, nil)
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
//	@Param			page			body		WikiConvertRequestBody	true	"the rich text"
//	@Success		200				{object}	http.standardJsonResponse{data=WikiConversion}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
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
		var body WikiConvertRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}

		converted, lost, err := s.WikiDataSvc.ToMarkdown(body.BodyHTML)
		if err != nil {
			s.wikiFailure(w, r, "convert wiki page", err)
			return
		}

		web.Success(w, http.StatusOK, WikiConversion{Markdown: converted, Lost: lost}, nil)
	}
}

// RegisterWikiRoutes registers a wiki under its owner's path. member lets in those who may see the owner, admin only its admins.
func (s *Service) RegisterWikiRoutes(router *http.ServeMux, path string, pathName string,
	member func(http.HandlerFunc) http.HandlerFunc, admin func(http.HandlerFunc) http.HandlerFunc,
) {
	pages, trash, files := path+"/pages", path+"/trash", path+"/files"
	router.Handle("GET "+pages, member(s.handleGetWikiPages(pathName)))
	router.Handle("GET "+path+"/mentionable", member(s.handleGetWikiMentionable(pathName)))
	router.Handle("POST "+pages, member(s.handleWikiPageCreate(pathName)))
	router.Handle("GET "+path+"/changes", member(s.handleGetWikiChanges(pathName)))
	router.Handle("GET "+path+"/changes/authors", member(s.handleGetWikiChangeAuthors(pathName)))
	router.Handle("GET "+pages+"/{pageId}", member(s.handleGetWikiPage(pathName)))
	router.Handle("PUT "+pages+"/{pageId}", member(s.handleWikiPageUpdate(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/position", member(s.handleWikiPageMove(pathName)))
	router.Handle("POST "+pages+"/{pageId}/clone", member(s.handleWikiPageClone(pathName)))
	router.Handle("POST "+pages+"/{pageId}/transfer", member(s.handleWikiPageTransfer(pathName)))
	router.Handle("GET "+path+"/transfer-targets", member(s.handleGetWikiTransferTargets(pathName)))
	router.Handle("GET "+path+"/export", member(s.handleWikiExport(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/appearance", member(s.handleWikiPageLook(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/display", member(s.handleWikiPageDisplay(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/pin", admin(s.handleWikiPagePin(pathName)))
	router.Handle("GET "+path+"/home", member(s.handleGetWikiHome(pathName)))
	router.Handle("PUT "+path+"/home", admin(s.handleWikiHomeSet(pathName)))
	router.Handle("GET "+path+"/recent", member(s.handleGetWikiRecent(pathName)))
	router.Handle("GET "+path+"/items", member(s.handleGetWikiItems(pathName)))
	router.Handle("GET "+path+"/items/options", member(s.handleGetWikiItemOptions(pathName)))
	router.Handle("GET "+path+"/diagrams", member(s.handleGetWikiDiagrams(pathName)))
	router.Handle("GET "+path+"/sketchboards", member(s.handleGetWikiSketchboards(pathName)))
	router.Handle("GET "+path+"/report", member(s.handleGetWikiReport(pathName)))
	router.Handle("GET "+path+"/search", member(s.handleSearchWikiPages(pathName)))
	router.Handle("DELETE "+pages+"/{pageId}", member(s.handleWikiPageDelete(pathName)))
	router.Handle("GET "+pages+"/{pageId}/markdown", member(s.handleGetWikiPageMarkdown(pathName)))
	router.Handle("POST "+path+"/preview", member(s.handleWikiPreview(pathName)))
	if s.Live != nil {
		router.Handle("GET "+pages+"/{pageId}/live", member(s.handleWikiLive(pathName)))
	}
	router.Handle("POST "+path+"/convert", member(s.handleWikiConvert(pathName)))
	// for those who can change the wiki. Reading Notion is for subscribers, over a connection, which holds the person's
	// token, so API keys can't reach it
	router.Handle("POST "+path+"/import/notion", member(s.handleWikiNotionImport(pathName)))
	router.Handle("POST "+path+"/import/notion/pages",
		member(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleWikiNotionPages(pathName)))))
	router.Handle("POST "+path+"/import/notion/api",
		member(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleWikiNotionAPIImport(pathName)))))
	router.Handle("POST "+path+"/import/confluence", admin(s.handleWikiConfluenceImport(pathName)))
	// connections hold the person's tokens, so API keys can't reach them
	router.Handle("POST "+path+"/import/connection",
		admin(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.handleWikiConnectionImport(pathName)))))
	router.Handle("GET "+pages+"/{pageId}/versions", member(s.handleGetWikiPageVersions(pathName)))
	router.Handle("GET "+pages+"/{pageId}/versions/{version}", member(s.handleGetWikiPageVersion(pathName)))
	comments := path + "/comments/{commentId}"
	router.Handle("GET "+pages+"/{pageId}/comments", member(s.handleGetWikiComments(pathName)))
	router.Handle("POST "+pages+"/{pageId}/comments", member(s.handleWikiCommentCreate(pathName)))
	router.Handle("PUT "+comments, member(s.handleWikiCommentUpdate(pathName)))
	router.Handle("DELETE "+comments, member(s.handleWikiCommentDelete(pathName)))
	router.Handle("PUT "+comments+"/resolved", member(s.handleWikiCommentResolve(pathName)))
	questions := path + "/questions"
	router.Handle("GET "+questions, member(s.handleGetWikiQuestions(pathName)))
	router.Handle("POST "+questions, member(s.handleWikiQuestionCreate(pathName)))
	router.Handle("GET "+questions+"/{questionId}", member(s.handleGetWikiQuestion(pathName)))
	router.Handle("PUT "+questions+"/{questionId}", member(s.handleWikiQuestionUpdate(pathName)))
	router.Handle("DELETE "+questions+"/{questionId}", member(s.handleWikiQuestionDelete(pathName)))
	router.Handle("PUT "+questions+"/{questionId}/closed", member(s.handleWikiQuestionClosed(pathName)))
	router.Handle("PUT "+questions+"/{questionId}/accepted", member(s.handleWikiQuestionAccept(pathName)))
	answers := questions + "/{questionId}/answers"
	router.Handle("POST "+answers, member(s.handleWikiAnswerCreate(pathName)))
	router.Handle("PUT "+answers+"/{answerId}", member(s.handleWikiAnswerUpdate(pathName)))
	router.Handle("DELETE "+answers+"/{answerId}", member(s.handleWikiAnswerDelete(pathName)))
	router.Handle("PUT "+answers+"/{answerId}/vote", member(s.handleWikiAnswerVote(pathName)))
	router.Handle("POST "+answers+"/{answerId}/promote", member(s.handleWikiAnswerPromote(pathName)))
	labels := path + "/labels"
	router.Handle("GET "+labels, member(s.handleGetWikiLabels(pathName)))
	router.Handle("POST "+labels, member(s.handleWikiLabelCreate(pathName)))
	router.Handle("PUT "+labels+"/{labelId}", admin(s.handleWikiLabelUpdate(pathName)))
	router.Handle("DELETE "+labels+"/{labelId}", admin(s.handleWikiLabelDelete(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/labels", member(s.handleWikiPageLabels(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/owner", member(s.handleWikiPageOwner(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/review", member(s.handleWikiPageReview(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/verification", member(s.handleWikiPageVerify(pathName)))
	router.Handle("DELETE "+pages+"/{pageId}/verification", member(s.handleWikiPageUnverify(pathName)))
	verification := path + "/verification"
	router.Handle("GET "+verification+"/settings", member(s.handleGetWikiVerifySettings(pathName)))
	router.Handle("PUT "+verification+"/settings", admin(s.handleWikiVerifySettingsUpdate(pathName)))
	router.Handle("GET "+verification+"/report", member(s.handleGetWikiVerifyReport(pathName)))
	router.Handle("GET "+path+"/links/broken", member(s.handleGetWikiBrokenLinks(pathName)))
	runbooks := path + "/runbooks"
	router.Handle("GET "+runbooks, member(s.handleGetWikiRunbooks(pathName)))
	router.Handle("GET "+runbooks+"/services", member(s.handleGetWikiRunbookServices(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/runbook", member(s.handleWikiRunbookSet(pathName)))
	router.Handle("DELETE "+pages+"/{pageId}/runbook", member(s.handleWikiRunbookRemove(pathName)))
	decisions := path + "/decisions"
	router.Handle("GET "+decisions, member(s.handleGetWikiDecisions(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/decision", member(s.handleWikiDecisionSet(pathName)))
	router.Handle("DELETE "+pages+"/{pageId}/decision", member(s.handleWikiDecisionRemove(pathName)))
	approval := pages + "/{pageId}/approval"
	router.Handle("GET "+approval, member(s.handleGetWikiApproval(pathName)))
	router.Handle("PUT "+approval, member(s.handleWikiApprovalSet(pathName)))
	router.Handle("POST "+approval+"/request", member(s.handleWikiApprovalRequest(pathName)))
	router.Handle("POST "+approval+"/decision", member(s.handleWikiApprovalDecide(pathName)))
	router.Handle("GET "+pages+"/{pageId}/restriction", member(s.handleGetWikiRestriction(pathName)))
	router.Handle("PUT "+pages+"/{pageId}/restriction", member(s.handleWikiRestrictionSet(pathName)))
	router.Handle("POST "+comments+"/reactions", member(s.handleWikiCommentReactionAdd(pathName)))
	router.Handle("DELETE "+comments+"/reactions/{reactionId}", member(s.handleWikiCommentReactionDelete(pathName)))
	if s.Config.FeatureWikiPublicLinks {
		share := pages + "/{pageId}/share"
		router.Handle("GET "+share, admin(s.handleGetWikiShare(pathName)))
		router.Handle("POST "+share, admin(s.handleWikiShareCreate(pathName)))
		router.Handle("DELETE "+share, admin(s.handleWikiShareDelete(pathName)))
		router.Handle("GET "+path+"/share/settings", member(s.handleGetWikiShareSettings(pathName)))
		router.Handle("PUT "+path+"/share/settings", admin(s.handleWikiShareSettingsUpdate(pathName)))
	}
	templates := path + "/templates"
	router.Handle("GET "+templates, member(s.handleGetWikiTemplates(pathName)))
	router.Handle("POST "+templates, admin(s.handleWikiTemplateCreate(pathName)))
	router.Handle("GET "+templates+"/{templateId}", member(s.handleGetWikiTemplate(pathName)))
	router.Handle("PUT "+templates+"/{templateId}", admin(s.handleWikiTemplateUpdate(pathName)))
	router.Handle("DELETE "+templates+"/{templateId}", admin(s.handleWikiTemplateDelete(pathName)))
	router.Handle("GET "+trash, member(s.handleGetWikiTrash(pathName)))
	router.Handle("POST "+trash+"/{pageId}/restore", member(s.handleWikiPageRestore(pathName)))
	router.Handle("DELETE "+trash+"/{pageId}", admin(s.handleWikiPagePurge(pathName)))
	// images already uploaded stay readable when uploads are turned off
	router.Handle("GET "+files+"/{imageId}", member(s.handleGetWikiImage(pathName)))
	if s.Config.FeatureProjectImageUploads {
		router.Handle("POST "+files, member(s.handleWikiImageUpload(pathName)))
	}
	// as with images, files already added stay readable when adding them is turned off
	attachments := path + "/attachments"
	router.Handle("GET "+attachments+"/{fileId}", member(s.handleGetWikiAttachment(pathName)))
	if s.Config.FeatureProjectAttachments {
		router.Handle("GET "+attachments, member(s.handleGetWikiAttachments(pathName)))
		router.Handle("POST "+attachments, member(s.handleWikiAttachmentUpload(pathName)))
	}
}

// wikiSearchParams reads what a search of wiki pages asks for, answering for itself when it is wrong. The words may
// be left out when the search is narrowed by who owns the pages or when they were saved.
func (s *Service) wikiSearchParams(w http.ResponseWriter, r *http.Request) (thunderdome.WikiSearchParams, bool) {
	query := r.URL.Query()
	params := thunderdome.WikiSearchParams{
		Search:         strings.TrimSpace(query.Get("q")),
		OwnerID:        query.Get("ownerId"),
		ApprovalStatus: query.Get("approval"),
	}
	if utf8.RuneCountInString(params.Search) > thunderdome.ItemSearchMaxLength {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid q"))
		return params, false
	}
	if params.OwnerID != "" {
		if err := validate.Var(params.OwnerID, "uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid ownerId"))
			return params, false
		}
	}
	if params.ApprovalStatus != "" && !slices.Contains(thunderdome.WikiApprovalStatuses, params.ApprovalStatus) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid approval"))
		return params, false
	}
	var err error
	if params.ChangedFrom, err = thunderdome.ParseWikiSearchDate(query.Get("changedFrom")); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid changedFrom"))
		return params, false
	}
	if params.ChangedTo, err = thunderdome.ParseWikiSearchDate(query.Get("changedTo")); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid changedTo"))
		return params, false
	}
	if params.Search == "" && params.OwnerID == "" && params.ApprovalStatus == "" && params.ChangedFrom == "" && params.ChangedTo == "" {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid q"))
		return params, false
	}
	params.Limit, params.Offset = web.LimitOffset(r)
	params.Limit = min(params.Limit, thunderdome.ItemListMaxLimit)

	return params, true
}

// handleSearchUserWikiPages searches the wiki pages a user can read
//
//	@Summary		Search User Wiki Pages
//	@Description	search the titles and text of the pages of every wiki the user can read, for pages holding all the words,
//	@Description	each as written, by its stem or by its start. Those with them in the title come first, then the best match.
//	@Description	A word that starts with # is a label. Each result has a snippet around the words found, which are between
//	@Description	U+E000 and U+E001. Only the first 100,000 characters of a page are searched.
//	@Tags			wiki
//	@Produce		json
//	@Param			userId		path		string	true	"the user ID"
//	@Param			q			query		string	false	"the words to search for, which may be left out when ownerId or a date is given"
//	@Param			ownerId		query		string	false	"only the pages this user owns"
//	@Param			changedFrom	query		string	false	"only the pages saved on or after this day, as 2026-12-31"
//	@Param			changedTo	query		string	false	"only the pages saved on or before this day, as 2026-12-31"
//	@Param			approval	query		string	false	"only the pages in this state of sign off: draft, in_review, approved or changes_requested"
//	@Param			limit		query		int		false	"Max number of results to return, at most 100"
//	@Param			offset		query		int		false	"Starting point to return rows from"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.WikiSearchResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-search [get]
func (s *Service) handleSearchUserWikiPages() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		params, ok := s.wikiSearchParams(w, r)
		if !ok {
			return
		}

		viewer := access.UserViewer(r, ids[0])
		viewerID := viewer.UserID
		if viewer.IsAdmin {
			viewerID = ""
		}

		results, count, err := s.WikiDataSvc.SearchPages(r.Context(), viewerID, params)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleSearchUserWikiPages error", zap.Error(err),
				zap.String("user_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, results, &web.Pagination{Count: count, Offset: params.Offset, Limit: params.Limit})
	}
}

// handleSearchWikiPages searches the pages of one wiki
//
//	@Summary		Search Wiki Pages
//	@Description	search the titles and text of the pages of a wiki, as the search of every wiki a user can read does
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			q				query		string	false	"the words to search for, which may be left out when ownerId or a date is given"
//	@Param			ownerId			query		string	false	"only the pages this user owns"
//	@Param			changedFrom		query		string	false	"only the pages saved on or after this day, as 2026-12-31"
//	@Param			changedTo		query		string	false	"only the pages saved on or before this day, as 2026-12-31"
//	@Param			approval		query		string	false	"only the pages in this state of sign off: draft, in_review, approved or changes_requested"
//	@Param			limit			query		int		false	"Max number of results to return, at most 100"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiSearchResult}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/search [get]
//	@Router			/teams/{teamId}/wiki/search [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/search [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/search [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/search [get]
//	@Router			/organizations/{orgId}/wiki/search [get]
func (s *Service) handleSearchWikiPages(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		params, ok := s.wikiSearchParams(w, r)
		if !ok {
			return
		}

		results := make([]*thunderdome.WikiSearchResult, 0)
		count := 0
		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID != "" {
			params.WikiID = wikiID
			results, count, err = s.WikiDataSvc.SearchPages(r.Context(), web.ViewerID(r), params)
		}
		if err != nil {
			s.wikiFailure(w, r, "search wiki pages", err)
			return
		}

		web.Success(w, http.StatusOK, results, &web.Pagination{Count: count, Offset: params.Offset, Limit: params.Limit})
	}
}
