package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiWatchRequestBody struct {
	// IncludeChildren is whether the pages under the page are watched too
	IncludeChildren bool `json:"includeChildren"`
} //	@name	http.wikiWatchRequestBody

// handleGetUserWikiWatches gets the wiki pages a user watches
//
//	@Summary		Get User Wiki Watches
//	@Description	get the pages a user watches, of every wiki, those they can still read
//	@Tags			wiki
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.WikiPageWatchEntry}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-watches [get]
func (s *Service) handleGetUserWikiWatches() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}

		pages, err := s.WikiDataSvc.ListWatchedPages(r.Context(), ids[0], s.favoriteViewer(r, ids[0]))
		if err != nil {
			s.wikiFailure(w, r, "list watched wiki pages", err)
			return
		}

		web.Success(w, http.StatusOK, pages, nil)
	}
}

// handleUserWikiWatch starts or stops a user watching a wiki page
//
//	@Summary		Watch Wiki Page
//	@Description	starts the user watching a page, to be notified when it is saved, commented on, moved or deleted, and
//	@Description	with includeChildren the pages under it too. DELETE stops watching. Viewers can.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			userId	path		string					true	"the user ID"
//	@Param			pageId	path		string					true	"the page ID"
//	@Param			watch	body		wikiWatchRequestBody	false	"whether to watch the pages under it too"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-watches/{pageId} [put]
//	@Router			/users/{userId}/wiki-watches/{pageId} [delete]
func (s *Service) handleUserWikiWatch(watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId", "pageId")
		if !ok {
			return
		}
		var body wikiWatchRequestBody
		if watching && r.ContentLength != 0 && !s.wikiBody(w, r, &body) {
			return
		}

		err := s.WikiDataSvc.SetPageWatch(r.Context(), ids[0], s.favoriteViewer(r, ids[0]), ids[1],
			thunderdome.WikiPageWatch{Watching: watching, IncludeChildren: body.IncludeChildren})
		if err != nil {
			s.wikiFailure(w, r, "set wiki page watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
