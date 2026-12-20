package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetWikiHome gets where a wiki opens
//
//	@Summary		Get Wiki Home
//	@Description	gets the page the wiki opens on when none is named, empty for none, and the pages pinned to the top of
//	@Description	it, in the order they were pinned. Pages in the trash are left out.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiHome}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/home [get]
//	@Router			/teams/{teamId}/wiki/home [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/home [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/home [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/home [get]
//	@Router			/organizations/{orgId}/wiki/home [get]
func (s *Service) handleGetWikiHome(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		home := &thunderdome.WikiHome{PinnedIDs: make([]string, 0)}
		if wikiID != "" {
			var err error
			if home, err = s.WikiDataSvc.GetHome(r.Context(), wikiID); err != nil {
				s.wikiFailure(w, r, "get wiki home", err)
				return
			}
		}

		web.Success(w, http.StatusOK, home, nil)
	}
}

// handleWikiHomeSet chooses the page a wiki opens on
//
//	@Summary		Set Wiki Home Page
//	@Description	chooses the page the wiki opens on when none is named, or takes the choice away when the page ID is
//	@Description	empty. Admins of the owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			home			body		thunderdome.WikiHomeInput	true	"the page"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/home [put]
//	@Router			/teams/{teamId}/wiki/home [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/home [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/home [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/home [put]
//	@Router			/organizations/{orgId}/wiki/home [put]
func (s *Service) handleWikiHomeSet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, true)
		if !ok {
			return
		}
		var body thunderdome.WikiHomeInput
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "set wiki home", s.WikiDataSvc.SetHomePage(r.Context(), wikiID, body.PageID))
	}
}

// handleWikiPagePin pins a page to the top of its wiki, or takes it off
//
//	@Summary		Pin Wiki Page
//	@Description	pins a page to the top of the wiki's page list for everyone who reads it, or takes it off. A wiki
//	@Description	keeps up to 20 pinned. Admins of the owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			pin				body		thunderdome.WikiPinInput	true	"whether it is pinned"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/pin [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/pin [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/pin [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/pin [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/pin [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/pin [put]
func (s *Service) handleWikiPagePin(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body thunderdome.WikiPinInput
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "pin wiki page",
			s.WikiDataSvc.SetPagePinned(r.Context(), target.wikiID, target.id, target.userID, body.Pinned))
	}
}

// handleGetWikiRecent gets the pages the person opened last in a wiki
//
//	@Summary		Get Recently Viewed Wiki Pages
//	@Description	gets the pages the person asking opened last in the wiki, newest first, up to 10. Opening a page with
//	@Description	recent=true on its request adds it. Pages in the trash are left out.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiRecentPage}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/recent [get]
//	@Router			/teams/{teamId}/wiki/recent [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/recent [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/recent [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/recent [get]
//	@Router			/organizations/{orgId}/wiki/recent [get]
func (s *Service) handleGetWikiRecent(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		pages := make([]*thunderdome.WikiRecentPage, 0)
		if wikiID != "" && userID != "" {
			var err error
			if pages, err = s.WikiDataSvc.ListRecentPages(r.Context(), wikiID, userID); err != nil {
				s.wikiFailure(w, r, "list recent wiki pages", err)
				return
			}
		}

		web.Success(w, http.StatusOK, pages, nil)
	}
}

// handleWikiPageDisplay says how a page shows the pages under it
//
//	@Summary		Set Wiki Page Display
//	@Description	sets how the pages under a page are ordered, by hand, by title or by when they were last saved, and
//	@Description	whether they are listed below the page. It isn't a save of the page, so its version stays.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			display			body		thunderdome.WikiPageDisplay	true	"how the subpages show"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/display [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/display [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/display [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/display [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/display [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/display [put]
func (s *Service) handleWikiPageDisplay(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var display thunderdome.WikiPageDisplay
		if !s.wikiBody(w, r, &display) {
			return
		}
		if err := display.Normalize(); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		s.wikiCommentDone(w, r, "set wiki page display", s.WikiDataSvc.SetPageDisplay(r.Context(), wikiID, pageID, display))
	}
}
