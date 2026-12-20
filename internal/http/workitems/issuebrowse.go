package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetConnectionProjects lists the projects whose issues can be picked from
//
//	@Summary		Get Connection Projects
//	@Description	the projects of another tool the person can see, matching a query, with their own connection. API
//	@Description	keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			query			query	string	false	"part of a key or name"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.Container}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/projects [get]
func (s *Service) handleGetConnectionProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		connection.AllowSlowCall(w)

		projects, err := s.IntegrationSvc.Projects(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), query)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionProjects", err)
			return
		}

		web.Success(w, http.StatusOK, projects, nil)
	}
}

// handleGetConnectionProjectIssueTypes lists the kinds of issue a project has
//
//	@Summary		Get Connection Project Issue Types
//	@Description	every kind of issue a project has, with the user's own connection. API keys can't be used.
//	@Tags			integration
//	@Produce		json
//	@Param			userId			path	string	true	"the user ID"
//	@Param			connectionId	path	string	true	"the connection ID"
//	@Param			projectKey		path	string	true	"the project key"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.IssueType}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/projects/{projectKey}/issue-types [get]
func (s *Service) handleGetConnectionProjectIssueTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		connection.AllowSlowCall(w)

		types, err := s.IntegrationSvc.ProjectIssueTypes(r.Context(), connection.Actor(r.Context()),
			r.PathValue("connectionId"), r.PathValue("projectKey"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleGetConnectionProjectIssueTypes", err)
			return
		}

		web.Success(w, http.StatusOK, types, nil)
	}
}
