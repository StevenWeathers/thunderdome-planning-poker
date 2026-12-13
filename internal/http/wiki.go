package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiPageCreateRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Title    string  `json:"title" validate:"required"`
	BodyHTML string  `json:"bodyHtml"`
}

type wikiPageUpdateRequestBody struct {
	Title    string `json:"title" validate:"required"`
	BodyHTML string `json:"bodyHtml"`
	Version  int    `json:"version" validate:"required,min=1"`
}

type wikiPageMoveRequestBody struct {
	ParentID *string `json:"parentId" validate:"omitempty,uuid"`
	Position int     `json:"position" validate:"min=0"`
}

// isWikiPageWrite matches the routes that save a page, which take a larger body than other JSON requests and apply
// their own limit after confirming who is asking
func isWikiPageWrite(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || (r.Method != http.MethodPost && r.Method != http.MethodPut) {
		return false
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 3 || parts[0] == "" || parts[1] != "wiki" || parts[2] != "pages" {
		return false
	}

	return (r.Method == http.MethodPost && len(parts) == 3) || (r.Method == http.MethodPut && len(parts) == 4)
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
	case errors.Is(err, thunderdome.ErrWikiParentInvalid):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrWikiParentInvalid.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("project_id", r.PathValue("projectId")), zap.String("page_id", r.PathValue("pageId")))
		s.Failure(w, r, http.StatusInternalServerError, err)
	}
}

// projectWikiPage gets the project's wiki and the page the path names, answering for itself when it can't
func (s *Service) projectWikiPage(w http.ResponseWriter, r *http.Request) (wikiID string, pageID string, ok bool) {
	ids, ok := s.pathIDs(w, r, "projectId", "pageId")
	if !ok {
		return "", "", false
	}
	wikiID, err := s.WikiDataSvc.ProjectWikiID(r.Context(), ids[0])
	if err == nil && wikiID == "" {
		err = thunderdome.ErrWikiPageNotFound
	}
	if err != nil {
		s.wikiFailure(w, r, "get project wiki", err)
		return "", "", false
	}

	return wikiID, ids[1], true
}

// handleGetWikiPages gets the pages of a project's wiki
//
//	@Summary		Get Wiki Pages
//	@Description	get where each page of a project's wiki is in its tree, for everyone who can open the project
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.WikiPageSummary}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages [get]
func (s *Service) handleGetWikiPages() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		pages := make([]*thunderdome.WikiPageSummary, 0)
		wikiID, err := s.WikiDataSvc.ProjectWikiID(r.Context(), ids[0])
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

// handleGetWikiPage gets a page of a project's wiki
//
//	@Summary		Get Wiki Page
//	@Description	get a page of a project's wiki, for everyone who can open the project
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			pageId		path		string	true	"the page ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.WikiPage}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId} [get]
func (s *Service) handleGetWikiPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, pageID, ok := s.projectWikiPage(w, r)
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

// handleWikiPageCreate adds a page to a project's wiki
//
//	@Summary		Create Wiki Page
//	@Description	adds a page to a project's wiki, after those under the parent. The body is HTML, which is sanitized,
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
func (s *Service) handleWikiPageCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body wikiPageCreateRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}
		input := thunderdome.WikiPageInput{Title: body.Title, BodyHTML: body.BodyHTML}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki page", err)
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		wikiID, err := s.WikiDataSvc.EnsureProjectWiki(ctx, ids[0])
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

// handleWikiPageUpdate saves a page of a project's wiki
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
func (s *Service) handleWikiPageUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, pageID, ok := s.projectWikiPage(w, r)
		if !ok {
			return
		}
		var body wikiPageUpdateRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}
		input := thunderdome.WikiPageInput{Title: body.Title, BodyHTML: body.BodyHTML}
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

// handleWikiPageMove moves a page within a project's wiki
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
func (s *Service) handleWikiPageMove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, pageID, ok := s.projectWikiPage(w, r)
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

// handleWikiPageDelete moves a page of a project's wiki to the trash
//
//	@Summary		Delete Wiki Page
//	@Description	moves a page and those below it to the trash. Project admins may delete any page, others only when
//	@Description	they made every page that would go.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			pageId		path		string	true	"the page ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId} [delete]
func (s *Service) handleWikiPageDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, pageID, ok := s.projectWikiPage(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)
		role, _ := ctx.Value(contextKeyUserProjectRole).(string)
		userType, _ := ctx.Value(contextKeyUserType).(string)
		admin := role == thunderdome.AdminUserType || userType == thunderdome.AdminUserType

		if err := s.WikiDataSvc.DeletePage(ctx, wikiID, pageID, userID, admin); err != nil {
			s.wikiFailure(w, r, "delete wiki page", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
