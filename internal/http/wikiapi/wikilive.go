package wikiapi

import (
	"net/http"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// LiveSvc relays what people writing a wiki page together type
type LiveSvc interface {
	Join(w http.ResponseWriter, r *http.Request, pageID string, userID string, version int, epoch string)
}

// handleWikiLive connects a writer to a page others may be writing too
//
//	@Summary		Join Wiki Page Editing
//	@Description	a websocket over which those writing a rich text page at once share their changes, for those who can
//	@Description	write the wiki. Nothing is saved to the page over it.
//	@Tags			wiki
//	@Param			projectId		path	string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path	string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path	string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path	string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			path	string	true	"the page ID"
//	@Param			version			query	int		false	"the version of the page held"
//	@Param			epoch			query	string	false	"the shared document held, when connecting again"
//	@Success		101
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/live [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/live [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/live [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/live [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/live [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/live [get]
func (s *Service) handleWikiLive(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		// viewers read the page, which is what was last saved
		if access.viewer {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrViewerReadOnly.Error()))
			return
		}
		page, err := s.WikiDataSvc.GetPage(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "join wiki page", err)
			return
		}
		// a page that is restricted to those who can change it is read as it was last saved by the rest
		if page.ReadOnly {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiPageForbidden.Error()))
			return
		}
		if page.Format == thunderdome.WikiFormatMarkdown {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiPageInvalid.Error()))
			return
		}
		// connecting again, the version held may be behind, so that saving over a newer one is stopped
		version := page.Version
		if held, err := strconv.Atoi(r.URL.Query().Get("version")); err == nil && held > 0 && held < version {
			version = held
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		s.Live.Join(w, r, pageID, userID, version, r.URL.Query().Get("epoch"))
	}
}
