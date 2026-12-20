package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// favoriteViewer is the session user as the one reading their favorites, empty for a global admin
func (s *Service) favoriteViewer(r *http.Request, userID string) string {
	viewer := access.UserViewer(r, userID)
	if viewer.IsAdmin {
		return ""
	}

	return viewer.UserID
}

// handleGetUserWikiFavorites gets the wiki pages a user marked as favorites
//
//	@Summary		Get User Wiki Favorites
//	@Description	get the pages a user marked as favorites, of every wiki, those they can still read
//	@Tags			wiki
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.WikiPageLink}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-favorites [get]
func (s *Service) handleGetUserWikiFavorites() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}

		pages, err := s.WikiDataSvc.ListFavoritePages(r.Context(), ids[0], s.favoriteViewer(r, ids[0]))
		if err != nil {
			s.wikiFailure(w, r, "list wiki favorites", err)
			return
		}

		web.Success(w, http.StatusOK, pages, nil)
	}
}

// handleUserWikiFavorite marks a wiki page as a favorite of a user, or takes the mark back
//
//	@Summary		Favorite Wiki Page
//	@Description	marks a page as a favorite of the user, which only they see. DELETE takes it back. Viewers can.
//	@Tags			wiki
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Param			pageId	path		string	true	"the page ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/wiki-favorites/{pageId} [put]
//	@Router			/users/{userId}/wiki-favorites/{pageId} [delete]
func (s *Service) handleUserWikiFavorite(favorite bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId", "pageId")
		if !ok {
			return
		}

		err := s.WikiDataSvc.SetPageFavorite(r.Context(), ids[0], s.favoriteViewer(r, ids[0]), ids[1], favorite)
		if err != nil {
			s.wikiFailure(w, r, "set wiki favorite", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
