package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectImportRequest struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	// ContainerKey is the key of the project in the other tool
	ContainerKey string `json:"containerKey" validate:"required,max=100"`
}

// handleProjectImportStart starts reading the issues of a project of another tool
//
//	@Summary		Start Project Import
//	@Description	starts importing the issues of a project of another tool, such as Jira, into a project, with the
//	@Description	person's own connection. The issues are read first, so that they can be looked at before anything is
//	@Description	written. A project has one import at a time. Needs the project's owner to be subscribed. API keys
//	@Description	can't be used.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string					true	"the project ID"
//	@Param			import		body	projectImportRequest	true	"the connection and the project to read"
//	@Success		201			object	standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		409			object	standardJsonResponse{}
//	@Router			/projects/{projectId}/imports [post]
func (s *Service) handleProjectImportStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "projectId") {
			return
		}
		var body projectImportRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		body.ContainerKey = strings.TrimSpace(body.ContainerKey)
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if !s.confirmProjectSubscribed(w, r, r.PathValue("projectId")) {
			return
		}

		started, err := s.IntegrationSvc.StartImport(r.Context(), integrationActor(r.Context()),
			r.PathValue("projectId"), body.ConnectionID, body.ContainerKey)
		if err != nil {
			s.connectionFailure(w, r, "handleProjectImportStart", err)
			return
		}

		s.Success(w, r, http.StatusCreated, started, nil)
	}
}

// handleProjectImportGet returns an import and what it has found so far
//
//	@Summary		Get Project Import
//	@Description	where an import of another tool's issues has got to, and once its issues are read, what they hold
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			importId	path	string	true	"the import ID"
//	@Success		200			object	standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId} [get]
func (s *Service) handleProjectImportGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "projectId", "importId") {
			return
		}

		found, err := s.IntegrationSvc.GetImport(r.Context(), r.PathValue("projectId"), r.PathValue("importId"))
		if err != nil {
			s.connectionFailure(w, r, "handleProjectImportGet", err)
			return
		}

		s.Success(w, r, http.StatusOK, found, nil)
	}
}

// handleProjectImportCancel ends an import that hasn't finished
//
//	@Summary		Cancel Project Import
//	@Description	ends an import that hasn't finished and drops the issues read for it, which frees the project for
//	@Description	another. Work items already made stay.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			importId	path	string	true	"the import ID"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		409			object	standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId} [delete]
func (s *Service) handleProjectImportCancel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.validIDs(w, r, "projectId", "importId") {
			return
		}

		if err := s.IntegrationSvc.CancelImport(r.Context(), r.PathValue("projectId"), r.PathValue("importId")); err != nil {
			s.connectionFailure(w, r, "handleProjectImportCancel", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
