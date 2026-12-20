package workitems

import (
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemquery"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleQueryUserItems gets the work items across projects that meet a query
//
//	@Summary		Query User Work Items
//	@Description	get the work items that meet a query, in every project the user can open, which are a table of items with their
//	@Description	project. Types, statuses and priorities match by name or key, as projects name them their own way, and a name
//	@Description	no project has gives no items. Fields: project (a key or name), type, status, statusCategory, priority, assignee,
//	@Description	reporter, watcher, parent, label, release, sprint, key, title, text, created, updated, startDate, endDate, points,
//	@Description	estimate, score, flagged, techDebt and archived. Custom fields are read in one project at a time. Archived projects
//	@Description	are left out unless asked for.
//	@Tags			workItem
//	@Produce		json
//	@Param			userId				path		string	true	"the user ID"
//	@Param			query				query		string	false	"the query, as for a project's items, at most 1000 characters"
//	@Param			groupBy				query		string	false	"project, type, status, priority, assignee, sprint or release, listed first"
//	@Param			archivedProjects	query		bool	false	"also look in archived projects"
//	@Param			tz					query		string	false	"the IANA time zone the query's days are in, UTC when not given"
//	@Param			limit				query		int		false	"Max number of results to return, at most 100"
//	@Param			offset				query		int		false	"Starting point to return rows from"
//	@Success		200					{object}	http.standardJsonResponse{data=[]thunderdome.CrossItem}
//	@Failure		400					{object}	http.standardJsonResponse{}
//	@Failure		500					{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-query [get]
func (s *Service) handleQueryUserItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		query := r.URL.Query()
		input := thunderdome.CrossItemQuery{
			Query: strings.TrimSpace(query.Get("query")), GroupBy: query.Get("groupBy"),
			IncludeArchivedProjects: query.Get("archivedProjects") == "true", TimeZone: query.Get("tz"),
		}
		if input.GroupBy != "" && !slices.Contains(thunderdome.QueryViewGroups, input.GroupBy) ||
			utf8.RuneCountInString(input.Query) > itemquery.MaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid query or groupBy"))
			return
		}
		if _, err := time.LoadLocation(input.TimeZone); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid tz"))
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, thunderdome.ItemListMaxLimit)

		items, count, err := s.WorkItemDataSvc.QueryItems(r.Context(), access.UserViewer(r, ids[0]), input, limit, offset)
		if err != nil {
			s.failures().WorkItem(w, r, "query items", err)
			return
		}

		web.Success(w, http.StatusOK, items, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// queryViewInput reads a view's body and checks it, its query being read so that it can be run
func (s *Service) queryViewInput(w http.ResponseWriter, r *http.Request, action string) (thunderdome.QueryViewInput, bool) {
	var input thunderdome.QueryViewInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	if err := input.Normalize(); err != nil {
		s.failures().WorkItem(w, r, action, err)
		return input, false
	}
	// a view of nothing is every item, and a query that can't be read is no view
	if input.Query == "" {
		s.failures().WorkItem(w, r, action, thunderdome.ErrQueryViewInvalid)
		return input, false
	}
	if _, err := itemquery.Parse(input.Query); err != nil {
		s.failures().WorkItem(w, r, action, err)
		return input, false
	}

	return input, true
}

// handleGetQueryViews gets the views across projects a user has
//
//	@Summary		Get Query Views
//	@Description	get the views across projects the user has: the ones everyone has (assigned, reported and watching, which
//	@Description	are My work), their own, and those shared with a team, department or organization they are in
//	@Tags			workItem
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.QueryView}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-query-views [get]
func (s *Service) handleGetQueryViews() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}

		views, err := s.WorkItemDataSvc.ListQueryViews(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list query views", err)
			return
		}

		web.Success(w, http.StatusOK, views, nil)
	}
}

// handleQueryViewCreate saves a view across projects
//
//	@Summary		Create Query View
//	@Description	saves a query over the work items of every project the user can open, under a name of at most 60
//	@Description	characters. It is the user's own, or with scope team, department or organization and its scopeId shared with
//	@Description	its members, which only an admin of it does, up to 50 views each. A person has up to 50 of their own.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			userId	path		string						true	"the user ID"
//	@Param			view	body		thunderdome.QueryViewInput	true	"the name, query and scope"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.QueryView}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-query-views [post]
func (s *Service) handleQueryViewCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		input, ok := s.queryViewInput(w, r, "create query view")
		if !ok {
			return
		}

		view, err := s.WorkItemDataSvc.CreateQueryView(r.Context(), ids[0], input)
		if err != nil {
			s.failures().WorkItem(w, r, "create query view", err)
			return
		}

		web.Success(w, http.StatusOK, view, nil)
	}
}

// isSystemQueryView says whether the path names one of the views everyone has, which can't be changed
func isSystemQueryView(r *http.Request) bool {
	return slices.Contains([]string{thunderdome.WorkViewAssigned, thunderdome.WorkViewReported, thunderdome.WorkViewWatching},
		r.PathValue("viewId"))
}

// handleQueryViewUpdate replaces a view across projects
//
//	@Summary		Update Query View
//	@Description	replaces the name, query, grouping and archived projects of a view the user saved, or of one shared with a
//	@Description	team, department or organization they are an admin of. Who it is shared with stays.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			userId	path		string						true	"the user ID"
//	@Param			viewId	path		string						true	"the view ID"
//	@Param			view	body		thunderdome.QueryViewInput	true	"the name and query"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.QueryView}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-query-views/{viewId} [put]
func (s *Service) handleQueryViewUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if isSystemQueryView(r) {
			s.failures().WorkItem(w, r, "update query view", thunderdome.ErrQueryViewForbidden)
			return
		}
		ids, ok := web.PathIDs(w, r, "userId", "viewId")
		if !ok {
			return
		}
		input, ok := s.queryViewInput(w, r, "update query view")
		if !ok {
			return
		}

		view, err := s.WorkItemDataSvc.UpdateQueryView(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failures().WorkItem(w, r, "update query view", err)
			return
		}

		web.Success(w, http.StatusOK, view, nil)
	}
}

// handleQueryViewDelete deletes a view across projects
//
//	@Summary		Delete Query View
//	@Description	deletes a view the user saved, or one shared with a team, department or organization they are an admin of.
//	@Description	The views everyone has can't be deleted.
//	@Tags			workItem
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Param			viewId	path		string	true	"the view ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/item-query-views/{viewId} [delete]
func (s *Service) handleQueryViewDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if isSystemQueryView(r) {
			s.failures().WorkItem(w, r, "delete query view", thunderdome.ErrQueryViewForbidden)
			return
		}
		ids, ok := web.PathIDs(w, r, "userId", "viewId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteQueryView(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete query view", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
