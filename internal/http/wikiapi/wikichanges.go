package wikiapi

import (
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// optionalTime reads an RFC 3339 query parameter, nil when it isn't given
func optionalTime(r *http.Request, name string) (*time.Time, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// handleGetWikiChanges gets what changed lately in a wiki
//
//	@Summary		Get Wiki Recent Changes
//	@Description	get each page of a wiki by its last change, newest first: created, edited, moved, restored or deleted.
//	@Description	Deleted pages are left out for viewers, who can't see the trash, and those deleted along with a page
//	@Description	above them are left to it.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			userId			query		string	false	"only changes made by this user"
//	@Param			from			query		string	false	"only changes made at or after this RFC 3339 time"
//	@Param			to				query		string	false	"only changes made before this RFC 3339 time"
//	@Param			limit			query		int		false	"Max number of results to return, at most 100"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiChange}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/changes [get]
//	@Router			/teams/{teamId}/wiki/changes [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/changes [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/changes [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/changes [get]
//	@Router			/organizations/{orgId}/wiki/changes [get]
func (s *Service) handleGetWikiChanges(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}

		limit, offset := web.LimitOffset(r)
		filter := thunderdome.WikiChangeFilter{
			UserID:  r.URL.Query().Get("userId"),
			Deleted: !access.viewer,
			Limit:   min(limit, thunderdome.WikiChangesMax),
			Offset:  offset,
		}
		if err := validate.Var(filter.UserID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_USER_ID"))
			return
		}
		var err error
		if filter.From, err = optionalTime(r, "from"); err == nil {
			filter.To, err = optionalTime(r, "to")
		}
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DATE"))
			return
		}

		changes, count := make([]*thunderdome.WikiChange, 0), 0
		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID != "" {
			changes, count, err = s.WikiDataSvc.ListChanges(r.Context(), wikiID, filter)
		}
		if err != nil {
			s.wikiFailure(w, r, "list wiki changes", err)
			return
		}

		web.Success(w, http.StatusOK, changes, &web.Pagination{Count: count, Offset: filter.Offset, Limit: filter.Limit})
	}
}

// handleGetWikiChangeAuthors gets who a wiki's recent changes can be narrowed to
//
//	@Summary		Get Wiki Recent Change Authors
//	@Description	get those who made the last change of any page of a wiki, to filter its recent changes by
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiChangeAuthor}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/changes/authors [get]
//	@Router			/teams/{teamId}/wiki/changes/authors [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/changes/authors [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/changes/authors [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/changes/authors [get]
//	@Router			/organizations/{orgId}/wiki/changes/authors [get]
func (s *Service) handleGetWikiChangeAuthors(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}

		authors := make([]*thunderdome.WikiChangeAuthor, 0)
		wikiID, err := s.WikiDataSvc.WikiID(r.Context(), access.scope)
		if err == nil && wikiID != "" {
			authors, err = s.WikiDataSvc.ChangeAuthors(r.Context(), wikiID, !access.viewer)
		}
		if err != nil {
			s.wikiFailure(w, r, "list wiki change authors", err)
			return
		}

		web.Success(w, http.StatusOK, authors, nil)
	}
}
