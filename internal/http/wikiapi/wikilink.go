package wikiapi

import (
	"net/http"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// wikiBrokenLinksMax is the most broken links the report lists
const wikiBrokenLinksMax = 500

// linkKinds are the kinds of target the picker can be asked for, in the order they are looked for
var linkKinds = []string{
	thunderdome.WikiLinkItem, thunderdome.WikiLinkRetro, thunderdome.WikiLinkStoryboard, thunderdome.WikiLinkGame,
}

// enabledLinkKinds are the kinds the settings leave on, which a link can't be to when the feature is off
func (s *Service) enabledLinkKinds() []string {
	kinds := make([]string, 0, len(linkKinds))
	for _, kind := range linkKinds {
		if (kind == thunderdome.WikiLinkItem && s.Config.FeatureProject) ||
			(kind == thunderdome.WikiLinkRetro && s.Config.FeatureRetro) ||
			(kind == thunderdome.WikiLinkStoryboard && s.Config.FeatureStoryboard) ||
			(kind == thunderdome.WikiLinkGame && s.Config.FeaturePoker) {
			kinds = append(kinds, kind)
		}
	}

	return kinds
}

// handleGetLinkTargets gets what a link can be made to
//
//	@Summary		Search Link Targets
//	@Description	finds the work items, retrospectives, storyboards and Planning Poker games the user can open that have the words searched
//	@Description	for in their title, or in a work item's key, for the picker that links to them from rich text
//	@Tags			wiki
//	@Produce		json
//	@Param			q		query		string	true	"the words to search for"
//	@Param			kind	query		string	false	"only this kind: item, retro, storyboard or game"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.WikiLinkTarget}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/link-targets [get]
func (s *Service) handleGetLinkTargets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		search := strings.TrimSpace(query.Get("q"))
		kinds := s.enabledLinkKinds()
		if kind := query.Get("kind"); kind != "" {
			if !slices.Contains(linkKinds, kind) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_LINK_KIND"))
				return
			}
			kinds = slices.DeleteFunc(kinds, func(other string) bool { return other != kind })
		}
		if len(search) > 100 {
			search = search[:100]
		}

		targets, err := s.WikiDataSvc.LinkTargets(r.Context(), web.ViewerID(r), kinds, search)
		if err != nil {
			s.wikiFailure(w, r, "get link targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleGetWikiBrokenLinks gets the broken links report of a wiki
//
//	@Summary		Get Wiki Broken Links Report
//	@Description	lists the links in the wiki's pages whose page, work item, retro, storyboard or Planning Poker game has been
//	@Description	deleted, with what each page calls the link. Only the pages the reader can see are listed, and a link to
//	@Description	something that is there but that the reader can't open is not reported.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiBrokenLink}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/links/broken [get]
//	@Router			/teams/{teamId}/wiki/links/broken [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/links/broken [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/links/broken [get]
//	@Router			/organizations/{orgId}/wiki/links/broken [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/links/broken [get]
func (s *Service) handleGetWikiBrokenLinks(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		links := make([]*thunderdome.WikiBrokenLink, 0)
		if wikiID != "" {
			var err error
			if links, err = s.WikiDataSvc.BrokenLinks(r.Context(), wikiID, wikiBrokenLinksMax); err != nil {
				s.wikiFailure(w, r, "get wiki broken links", err)
				return
			}
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}
