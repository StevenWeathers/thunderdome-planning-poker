package http

import (
	"net/http"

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
//	@Success		200				object	standardJsonResponse{data=[]thunderdome.Container}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/projects [get]
func (s *Service) handleGetConnectionProjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		query := r.URL.Query().Get("query")
		if len(query) > 100 {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		allowSlowCall(w)

		projects, err := s.IntegrationSvc.Projects(r.Context(), integrationActor(r.Context()),
			r.PathValue("connectionId"), query)
		if err != nil {
			s.connectionFailure(w, r, "handleGetConnectionProjects", err)
			return
		}

		s.Success(w, r, http.StatusOK, projects, nil)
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
//	@Success		200				object	standardJsonResponse{data=[]thunderdome.IssueType}
//	@Failure		400				object	standardJsonResponse{}
//	@Failure		404				object	standardJsonResponse{}
//	@Router			/users/{userId}/connections/{connectionId}/projects/{projectKey}/issue-types [get]
func (s *Service) handleGetConnectionProjectIssueTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "userId", "connectionId") {
			return
		}
		allowSlowCall(w)

		types, err := s.IntegrationSvc.ProjectIssueTypes(r.Context(), integrationActor(r.Context()),
			r.PathValue("connectionId"), r.PathValue("projectKey"))
		if err != nil {
			s.connectionFailure(w, r, "handleGetConnectionProjectIssueTypes", err)
			return
		}

		s.Success(w, r, http.StatusOK, types, nil)
	}
}
