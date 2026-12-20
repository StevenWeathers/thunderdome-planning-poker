package workitems

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetUserWorkItems gets the work items that are a user's work
//
//	@Summary		Get User Work Items
//	@Description	get the active work items assigned to, reported by or watched by a user, across the projects they can
//	@Description	open. Deprecated: My work reads the same lists with GET /users/{userId}/item-query, where assigned, reported
//	@Description	and watching are built-in views.
//	@Deprecated
//	@Tags		workItem
//	@Produce	json
//	@Param		userId	path		string	true	"the user ID"
//	@Param		view	query		string	false	"assigned (default), reported or watching"
//	@Param		done	query		bool	false	"include done items"
//	@Param		limit	query		int		false	"Max number of results to return, at most 100"
//	@Param		offset	query		int		false	"Starting point to return rows from"
//	@Success	200		{object}	http.standardJsonResponse{data=[]thunderdome.FoundItem}
//	@Failure	400		{object}	http.standardJsonResponse{}
//	@Failure	500		{object}	http.standardJsonResponse{}
//	@Security	ApiKeyAuth
//	@Router		/users/{userId}/work-items [get]
func (s *Service) handleGetUserWorkItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		view := r.URL.Query().Get("view")
		if view == "" {
			view = thunderdome.WorkViewAssigned
		}
		if err := validate.Var(view, "oneof=assigned reported watching"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, thunderdome.ItemListMaxLimit)

		items, count, err := s.WorkItemDataSvc.ListWork(r.Context(), access.UserViewer(r, ids[0]), view,
			r.URL.Query().Get("done") == "true", limit, offset)
		if err != nil {
			s.failures().WorkItem(w, r, "list work", err)
			return
		}

		web.Success(w, http.StatusOK, items, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleSearchUserWorkItems searches the work items a user can see
//
//	@Summary		Search User Work Items
//	@Description	search the key, title, external reference, description and comments of the work items in every project the user can open,
//	@Description	for items holding all the words, best matches first
//	@Tags			workItem
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Param			q		query		string	true	"the words to search for"
//	@Param			limit	query		int		false	"Max number of results to return, at most 100"
//	@Param			offset	query		int		false	"Starting point to return rows from"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ItemSearchResult}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-search [get]
func (s *Service) handleSearchUserWorkItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		search := strings.TrimSpace(r.URL.Query().Get("q"))
		if search == "" || utf8.RuneCountInString(search) > thunderdome.ItemSearchMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid q"))
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, thunderdome.ItemListMaxLimit)

		results, count, err := s.WorkItemDataSvc.SearchItems(r.Context(), access.UserViewer(r, ids[0]), search, limit, offset)
		if err != nil {
			s.failures().WorkItem(w, r, "search items", err)
			return
		}

		web.Success(w, http.StatusOK, results, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}
