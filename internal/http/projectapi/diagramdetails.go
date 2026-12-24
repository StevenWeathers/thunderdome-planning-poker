package projectapi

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

// handleProjectDiagramVersionRestore restore project diagram version
//
//	@Summary		Restore Project Diagram Version
//	@Description	draw a diagram as a published version has it, as a new change
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			version		path		int		true	"the version number"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/restore [post]
func (s *Service) handleProjectDiagramVersionRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		number, ok := s.diagramVersionPath(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RestoreDiagramVersion(r.Context(), ids[0], ids[1], userID, number); err != nil {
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

// handleProjectDiagramDetails set project diagram details
//
//	@Summary		Set Project Diagram Details
//	@Description	set the description and labels of a diagram, which are not part of its drawing or versions
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			details		body		diagramDetailsRequestBody	true	"the description and label IDs"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/details [put]
func (s *Service) handleProjectDiagramDetails() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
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
		if err := s.DiagramDataSvc.SetDiagramDetails(r.Context(), ids[0], ids[1], description, labelIDs); err != nil {
			s.diagramFailure(w, r, "set diagram details", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectDiagramHistory get project diagram history
//
//	@Summary		Get Project Diagram History
//	@Description	get who changed a diagram and when, newest first
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DiagramHistoryEntry}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history [get]
func (s *Service) handleGetProjectDiagramHistory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		entries, err := s.DiagramDataSvc.ListDiagramHistory(r.Context(), ids[0], ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram history", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleGetProjectDiagramHistoryEntry get project diagram history entry
//
//	@Summary		Get Project Diagram History Entry
//	@Description	get a history entry with the diagram as it left it
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			entryId		path		string	true	"the history entry ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DiagramHistoryEntry}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history/{entryId} [get]
func (s *Service) handleGetProjectDiagramHistoryEntry() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "entryId")
		if !ok {
			return
		}
		entry, err := s.DiagramDataSvc.GetDiagramHistoryEntry(r.Context(), ids[0], ids[1], ids[2])
		if err != nil {
			s.diagramFailure(w, r, "get diagram history", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleProjectDiagramHistoryRestore restore project diagram history entry
//
//	@Summary		Restore Project Diagram History Entry
//	@Description	draw a diagram as a history entry left it, as a new change
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			entryId		path		string	true	"the history entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/history/{entryId}/restore [post]
func (s *Service) handleProjectDiagramHistoryRestore() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "entryId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RestoreDiagramHistory(r.Context(), ids[0], ids[1], userID, ids[2]); err != nil {
			s.diagramFailure(w, r, "restore diagram history", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectDiagramLabels get project diagram labels
//
//	@Summary		Get Project Diagram Labels
//	@Description	get the labels of the diagrams of a project
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DiagramLabel}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels [get]
func (s *Service) handleGetProjectDiagramLabels() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		labels, err := s.DiagramDataSvc.ListDiagramLabels(r.Context(), ids[0])
		if err != nil {
			s.diagramFailure(w, r, "list diagram labels", err)
			return
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleProjectDiagramLabelCreate create project diagram label
//
//	@Summary		Create Project Diagram Label
//	@Description	add a label for the diagrams of a project
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			label		body		diagramLabelRequestBody	true	"the label"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DiagramLabel}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels [post]
func (s *Service) handleProjectDiagramLabelCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		body, ok := s.diagramLabelInput(w, r)
		if !ok {
			return
		}
		label, err := s.DiagramDataSvc.CreateDiagramLabel(r.Context(), ids[0], body.Name, body.Color)
		if err != nil {
			s.diagramFailure(w, r, "create diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleProjectDiagramLabelUpdate update project diagram label
//
//	@Summary		Update Project Diagram Label
//	@Description	rename or recolor a diagram label, project admins only
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			labelId		path		string					true	"the label ID"
//	@Param			label		body		diagramLabelRequestBody	true	"the label"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels/{labelId} [put]
func (s *Service) handleProjectDiagramLabelUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "labelId")
		if !ok {
			return
		}
		body, ok := s.diagramLabelInput(w, r)
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.UpdateDiagramLabel(r.Context(), ids[0], ids[1], body.Name, body.Color); err != nil {
			s.diagramFailure(w, r, "update diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectDiagramLabelDelete delete project diagram label
//
//	@Summary		Delete Project Diagram Label
//	@Description	delete a diagram label, taking it off its diagrams, project admins only
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			labelId		path		string	true	"the label ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-labels/{labelId} [delete]
func (s *Service) handleProjectDiagramLabelDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "labelId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DeleteDiagramLabel(r.Context(), ids[0], ids[1]); err != nil {
			s.diagramFailure(w, r, "delete diagram label", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
