package diagramapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramDetailsRequestBody struct {
	Description string   `json:"description"`
	LabelIDs    []string `json:"labelIds"`
} //	@name	http.diagramDetailsRequestBody

type diagramLabelRequestBody struct {
	Name string `json:"name"`
	// Color is one of those project labels have, gray when left out
	Color string `json:"color"`
} //	@name	http.diagramLabelRequestBody

// diagramVersionPath reads the version number of the path, writing the failure when it isn't one
func (s *Service) diagramVersionPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	number, err := strconv.ParseInt(r.PathValue("version"), 10, 32)
	if err != nil || number < 1 {
		s.diagramFailure(w, r, "validate diagram version", thunderdome.ErrDiagramInvalid)
		return 0, false
	}

	return int(number), true
}

// diagramLabelInput reads and validates the label in the request body
func (s *Service) diagramLabelInput(w http.ResponseWriter, r *http.Request) (diagramLabelRequestBody, bool) {
	var body diagramLabelRequestBody
	if !web.DecodeBody(w, r, &body) {
		return body, false
	}
	name, color, err := thunderdome.NormalizeDiagramLabel(body.Name, body.Color)
	if err != nil {
		s.diagramFailure(w, r, "validate diagram label", err)
		return body, false
	}

	return diagramLabelRequestBody{Name: name, Color: color}, true
}

// handleDiagramVersionRestore restore project diagram version
//
//	@Summary		Restore Diagram Version
//	@Description	draw a diagram as a published version has it, as a new change
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			version			path		int		true	"the version number"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/restore [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/restore [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/restore [post]
func (s *Service) handleDiagramVersionRestore(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		number, ok := s.diagramVersionPath(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RestoreDiagramVersion(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, number); err != nil {
			s.diagramFailure(w, r, "restore diagram version", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetViewableDiagramVersion get diagram version
//
//	@Summary		Get Diagram Version
//	@Description	get a published version by the diagram ID alone, whichever project it is in, when the user can open that project
//	@Tags			diagram
//	@Produce		json
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			version		path		int		true	"the version number"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DiagramVersion}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/diagrams/{diagramId}/versions/{version} [get]
func (s *Service) handleGetViewableDiagramVersion() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "diagramId")
		if !ok {
			return
		}
		number, ok := s.diagramVersionPath(w, r)
		if !ok {
			return
		}
		version, err := s.DiagramDataSvc.GetViewableDiagramVersion(r.Context(), web.ViewerID(r), ids[0], number)
		if err != nil {
			s.diagramFailure(w, r, "get diagram version", err)
			return
		}

		web.Success(w, http.StatusOK, version, nil)
	}
}

// handleDiagramDetails set project diagram details
//
//	@Summary		Set Diagram Details
//	@Description	set the description and labels of a diagram, which are not part of its drawing or versions
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			details			body		diagramDetailsRequestBody	true	"the description and label IDs"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/details [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/details [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/details [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/details [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/details [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/details [put]
func (s *Service) handleDiagramDetails(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		var body diagramDetailsRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		description := strings.TrimSpace(body.Description)
		labelIDs := slices.Compact(slices.Sorted(slices.Values(body.LabelIDs)))
		if utf8.RuneCountInString(description) > thunderdome.DiagramDescriptionMaxLength ||
			len(labelIDs) > thunderdome.DiagramLabelsPerDiagram ||
			slices.ContainsFunc(labelIDs, func(id string) bool { return validate.Var(id, "uuid") != nil }) {
			s.diagramFailure(w, r, "validate diagram details", thunderdome.ErrDiagramInvalid)
			return
		}
		if labelIDs == nil {
			labelIDs = []string{}
		}
		if err := s.DiagramDataSvc.SetDiagramDetails(r.Context(), ownerScope(pathName, ids[0]), ids[1], description, labelIDs); err != nil {
			s.diagramFailure(w, r, "set diagram details", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetDiagramHistory get project diagram history
//
//	@Summary		Get Diagram History
//	@Description	get who changed a diagram and when, newest first
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.DiagramHistoryEntry}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/history [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/history [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/history [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/history [get]
func (s *Service) handleGetDiagramHistory(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		entries, err := s.DiagramDataSvc.ListDiagramHistory(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram history", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleGetDiagramHistoryEntry get project diagram history entry
//
//	@Summary		Get Diagram History Entry
//	@Description	get a history entry with the diagram as it left it
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			entryId			path		string	true	"the history entry ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.DiagramHistoryEntry}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history/{entryId} [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/history/{entryId} [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/history/{entryId} [get]
func (s *Service) handleGetDiagramHistoryEntry(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "entryId")
		if !ok {
			return
		}
		entry, err := s.DiagramDataSvc.GetDiagramHistoryEntry(r.Context(), ownerScope(pathName, ids[0]), ids[1], ids[2])
		if err != nil {
			s.diagramFailure(w, r, "get diagram history", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleDiagramHistoryRestore restore project diagram history entry
//
//	@Summary		Restore Diagram History Entry
//	@Description	draw a diagram as a history entry left it, as a new change
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			entryId			path		string	true	"the history entry ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history/{entryId}/restore [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/history/{entryId}/restore [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/history/{entryId}/restore [post]
func (s *Service) handleDiagramHistoryRestore(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "entryId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RestoreDiagramHistory(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, ids[2]); err != nil {
			s.diagramFailure(w, r, "restore diagram history", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetDiagramLabels get project diagram labels
//
//	@Summary		Get Diagram Labels
//	@Description	get the labels of the diagrams of a project
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.DiagramLabel}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels [get]
//	@Router			/teams/{teamId}/diagram-labels [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-labels [get]
//	@Router			/organizations/{orgId}/diagram-labels [get]
func (s *Service) handleGetDiagramLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		labels, err := s.DiagramDataSvc.ListDiagramLabels(r.Context(), ownerScope(pathName, ids[0]))
		if err != nil {
			s.diagramFailure(w, r, "list diagram labels", err)
			return
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleDiagramLabelCreate create project diagram label
//
//	@Summary		Create Diagram Label
//	@Description	add a label for the diagrams of a project
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			label			body		diagramLabelRequestBody	true	"the label"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.DiagramLabel}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels [post]
//	@Router			/teams/{teamId}/diagram-labels [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-labels [post]
//	@Router			/organizations/{orgId}/diagram-labels [post]
func (s *Service) handleDiagramLabelCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		body, ok := s.diagramLabelInput(w, r)
		if !ok {
			return
		}
		label, err := s.DiagramDataSvc.CreateDiagramLabel(r.Context(), ownerScope(pathName, ids[0]), body.Name, body.Color)
		if err != nil {
			s.diagramFailure(w, r, "create diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleDiagramLabelUpdate update project diagram label
//
//	@Summary		Update Diagram Label
//	@Description	rename or recolor a diagram label, project admins only
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string					false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string					false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's diagrams"
//	@Param			labelId			path		string					true	"the label ID"
//	@Param			label			body		diagramLabelRequestBody	true	"the label"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels/{labelId} [put]
//	@Router			/teams/{teamId}/diagram-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-labels/{labelId} [put]
//	@Router			/organizations/{orgId}/diagram-labels/{labelId} [put]
func (s *Service) handleDiagramLabelUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "labelId")
		if !ok {
			return
		}
		body, ok := s.diagramLabelInput(w, r)
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.UpdateDiagramLabel(r.Context(), ownerScope(pathName, ids[0]), ids[1], body.Name, body.Color); err != nil {
			s.diagramFailure(w, r, "update diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramLabelDelete delete project diagram label
//
//	@Summary		Delete Diagram Label
//	@Description	delete a diagram label, taking it off its diagrams, project admins only
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			labelId			path		string	true	"the label ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels/{labelId} [delete]
//	@Router			/teams/{teamId}/diagram-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/diagram-labels/{labelId} [delete]
func (s *Service) handleDiagramLabelDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "labelId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DeleteDiagramLabel(r.Context(), ownerScope(pathName, ids[0]), ids[1]); err != nil {
			s.diagramFailure(w, r, "delete diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
