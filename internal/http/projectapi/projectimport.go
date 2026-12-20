package projectapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectImportRequest struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	// ContainerKey is the key of the project in the other tool
	ContainerKey string `json:"containerKey" validate:"required,max=201"`
} //	@name	http.projectImportRequest

// handleProjectImportStart starts reading the issues of a project of another tool
//
//	@Summary		Start Project Import
//	@Description	starts importing the issues of a project of another tool, such as Jira, a GitHub repository, a GitLab project, a Forgejo repository, a Linear team, a Trello board, an Asana project or an Azure DevOps project, into a project, with the
//	@Description	person's own connection. The issues are read first, so that they can be looked at before anything is
//	@Description	written. A project has one import at a time. Needs the project's owner to be subscribed. API keys
//	@Description	can't be used.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string					true	"the project ID"
//	@Param			import		body	projectImportRequest	true	"the connection and the project to read"
//	@Success		201			object	http.standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports [post]
func (s *Service) handleProjectImportStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId"); !ok {
			return
		}
		var body projectImportRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrIssueInvalid.Error()))
			return
		}
		body.ContainerKey = strings.TrimSpace(body.ContainerKey)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, r.PathValue("projectId")) {
			return
		}

		started, err := s.IntegrationSvc.StartImport(r.Context(), connection.Actor(r.Context()),
			r.PathValue("projectId"), body.ConnectionID, body.ContainerKey)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportStart", err)
			return
		}

		web.Success(w, http.StatusCreated, started, nil)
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
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId} [get]
func (s *Service) handleProjectImportGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId", "importId"); !ok {
			return
		}

		found, err := s.IntegrationSvc.GetImport(r.Context(), r.PathValue("projectId"), r.PathValue("importId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportGet", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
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
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId} [delete]
func (s *Service) handleProjectImportCancel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId", "importId"); !ok {
			return
		}

		if err := s.IntegrationSvc.CancelImport(r.Context(), r.PathValue("projectId"), r.PathValue("importId")); err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportCancel", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectImportMappingGet returns what an import's mapping can be chosen from
//
//	@Summary		Get Project Import Mapping
//	@Description	for an import whose issues are read: the project's types, statuses, priorities and people to match
//	@Description	the other tool's names to, a suggested match for each, and the match chosen before. Never has
//	@Description	anyone's email.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			importId	path	string	true	"the import ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.ImportMappingOptions}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId}/mapping [get]
func (s *Service) handleProjectImportMappingGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId", "importId"); !ok {
			return
		}

		canCreate, err := s.canCreateImportLookups(r.Context(), r.PathValue("projectId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportMappingGet", err)
			return
		}

		options, err := s.IntegrationSvc.ImportMappingOptions(r.Context(), r.PathValue("projectId"), r.PathValue("importId"), canCreate)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportMappingGet", err)
			return
		}

		web.Success(w, http.StatusOK, options, nil)
	}
}

// handleProjectImportMappingSave keeps the mapping chosen for an import
//
//	@Summary		Save Project Import Mapping
//	@Description	keeps which of the project's types, statuses, priorities and people each of the other tool's names
//	@Description	becomes, for an import whose issues are read. Every type and status the issues use needs one. It
//	@Description	answers with what importing would do.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string						true	"the project ID"
//	@Param			importId	path	string						true	"the import ID"
//	@Param			mapping		body	thunderdome.ImportMapping	true	"the mapping"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.ImportPreview}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId}/mapping [put]
func (s *Service) handleProjectImportMappingSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId", "importId"); !ok {
			return
		}
		var mapping thunderdome.ImportMapping
		if err := json.NewDecoder(r.Body).Decode(&mapping); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImportMappingInvalid.Error()))
			return
		}

		canCreate, err := s.canCreateImportLookups(r.Context(), r.PathValue("projectId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportMappingSave", err)
			return
		}

		preview, err := s.IntegrationSvc.SaveImportMapping(r.Context(), r.PathValue("projectId"), r.PathValue("importId"), canCreate, mapping)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportMappingSave", err)
			return
		}

		web.Success(w, http.StatusOK, preview, nil)
	}
}

// handleProjectImportRun has an import write its work items
//
//	@Summary		Run Project Import
//	@Description	makes work items of the issues an import has read, matched as its mapping says. Numbers the issues
//	@Description	had are kept where the project hadn't issued them, issues imported before are left alone, and
//	@Description	nobody is notified. It runs in the background: read the import for how far it has got. Needs the
//	@Description	project's owner to be subscribed.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			importId	path	string	true	"the import ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/{importId}/run [post]
func (s *Service) handleProjectImportRun() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId", "importId"); !ok {
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, r.PathValue("projectId")) {
			return
		}

		canCreate, err := s.canCreateImportLookups(r.Context(), r.PathValue("projectId"))
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportRun", err)
			return
		}

		if err := s.IntegrationSvc.StartImportRun(r.Context(), r.PathValue("projectId"), r.PathValue("importId"), canCreate); err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportRun", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectImportCurrent returns the import a project is busy with, or the latest that ended
//
//	@Summary		Get Current Project Import
//	@Description	the import the project is busy with, otherwise the latest that ended, so that someone who left can
//	@Description	come back to it. The data is empty for a project that has had none.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/current [get]
func (s *Service) handleProjectImportCurrent() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId"); !ok {
			return
		}

		current, err := s.IntegrationSvc.CurrentImport(r.Context(), r.PathValue("projectId"))
		if errors.Is(err, thunderdome.ErrImportNotFound) {
			web.Success(w, http.StatusOK, nil, nil)
			return
		} else if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportCurrent", err)
			return
		}

		web.Success(w, http.StatusOK, current, nil)
	}
}

// canCreateImportLookups says whether the person may have an import make the types, statuses and priorities that are
// missing: global admins, and those who administer the project's owner when it is subscribed, as for those in its
// settings
func (s *Service) canCreateImportLookups(ctx context.Context, projectID string) (bool, error) {
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true, nil
	}
	paid, err := s.Guard.ProjectIsPaid(ctx, projectID)
	if err != nil || !paid {
		return false, err
	}
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	details, err := s.ProjectDataSvc.GetProjectContext(ctx, projectID, userID)
	if err != nil {
		return false, err
	}

	return details.CanManage, nil
}

// IsProjectImportFileUpload matches the API route that takes an uploaded file of issues as its body, which applies its
// own limit once it has confirmed who is asking
func IsProjectImportFileUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 3 && parts[0] != "" && parts[1] == "imports" && parts[2] == "file"
}

// handleProjectImportFileStart starts an import of the issues in an uploaded file
//
//	@Summary		Start Project Import From File
//	@Description	starts importing the issues of a CSV file, of a Jira XML export or of a Trello board's JSON export. The file is
//	@Description	the request body, up to 10 MB, and the issues are staged to be looked at before anything is written.
//	@Description	A project has one import at a time. Needs the project's owner to be subscribed. API keys can't be
//	@Description	used.
//	@Tags			project
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId	path	string	true	"the project ID"
//	@Param			format		query	string	true	"the kind of file"	Enums(csv, jira_xml, trello_json)
//	@Success		201			object	http.standardJsonResponse{data=thunderdome.ProjectImport}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		413			object	http.standardJsonResponse{}
//	@Router			/projects/{projectId}/imports/file [post]
func (s *Service) handleProjectImportFileStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "projectId"); !ok {
			return
		}

		var parse func([]byte) ([]thunderdome.ImportItem, error)
		var source thunderdome.ProjectImport
		switch r.URL.Query().Get("format") {
		case "csv":
			source.Provider, parse = thunderdome.ImportProviderCSV, importfile.ParseCSV
			if !s.Config.AllowCsvImport {
				connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", thunderdome.ErrImportFileDisabled)
				return
			}
		case "jira_xml":
			source.Provider, parse = thunderdome.ImportProviderJiraXML, importfile.ParseJiraXML
			if !s.Config.AllowJiraImport {
				connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", thunderdome.ErrImportFileDisabled)
				return
			}
		case "trello_json":
			source.Provider, source.BaseURL = thunderdome.ImportProviderTrello, thunderdome.ImportTrelloBaseURL
			parse = func(data []byte) ([]thunderdome.ImportItem, error) {
				board, items, err := importfile.ParseTrelloJSON(data)
				source.ContainerKey = board
				return items, err
			}
		default:
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrImportFileInvalid.Error()))
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, r.PathValue("projectId")) {
			return
		}

		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, thunderdome.ImportFileMaxBytes))
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", thunderdome.ErrImportFileTooLarge)
			return
		} else if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", thunderdome.ErrImportFileInvalid)
			return
		}

		items, err := parse(data)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", err)
			return
		}

		started, err := s.IntegrationSvc.StartFileImport(r.Context(), connection.Actor(r.Context()),
			r.PathValue("projectId"), source, items)
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleProjectImportFileStart", err)
			return
		}

		web.Success(w, http.StatusCreated, started, nil)
	}
}
