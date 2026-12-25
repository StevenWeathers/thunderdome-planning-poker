package projectapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DiagramReloader tells those with a diagram open that it was changed
type DiagramReloader interface {
	Reload(diagramID string)
	// Commented tells them that its comments changed
	Commented(diagramID string)
	// Close ends the connections of those with the diagram open
	Close(diagramID string)
}

func (s *Service) reloadDiagram(diagramID string) {
	if s.DiagramLive != nil {
		s.DiagramLive.Reload(diagramID)
	}
}

type diagramRequestBody struct {
	Name string                  `json:"name"`
	Data thunderdome.DiagramData `json:"data"`
	// Revision is the one the change started from, not used when creating
	Revision int `json:"revision"`
} //	@name	http.diagramRequestBody

type diagramPublishRequestBody struct {
	Note string `json:"note"`
	// Revision is that of the saved diagram to publish
	Revision int `json:"revision" validate:"required,min=1"`
} //	@name	http.diagramPublishRequestBody

func (s *Service) diagramFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{thunderdome.ErrDiagramNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramVersionNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrDiagramChanged, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramVersionsReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramHistoryNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramLabelNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramLabelExists, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramLabelLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramApprovalInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrDiagramApproverNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramApprovalForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrDiagramTargetInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrDiagramTemplateNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrDiagramTemplateExists, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramTemplateLimitReached, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrDiagramUnpublished, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrPublicLinkLocked, http.StatusForbidden, web.EUNAUTHORIZED},
		{thunderdome.ErrCommentNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrCommentReactionNotFound, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrCommentEmpty, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReplyInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentReactionInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrCommentForbidden, http.StatusForbidden, web.EUNAUTHORIZED},
	} {
		if errors.Is(err, known.err) {
			web.Failure(w, known.status, web.Errorf(known.code, known.err.Error()))
			return
		}
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("project_id", r.PathValue("projectId")), zap.String("diagram_id", r.PathValue("diagramId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

// diagramInput reads and validates the diagram in the request body
func (s *Service) diagramInput(w http.ResponseWriter, r *http.Request) (diagramRequestBody, bool) {
	var body diagramRequestBody
	if !web.DecodeBody(w, r, &body) {
		return body, false
	}
	name, err := thunderdome.NormalizeDiagramName(body.Name)
	if err == nil {
		err = body.Data.Validate()
	}
	if err != nil {
		s.diagramFailure(w, r, "validate diagram", err)
		return body, false
	}
	body.Name = name

	return body, true
}

// handleGetProjectDiagrams gets a project's diagrams
//
//	@Summary		Get Project Diagrams
//	@Description	get a project's diagrams, the session user's favorites first and then the last changed first
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Diagram}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams [get]
func (s *Service) handleGetProjectDiagrams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		diagrams, err := s.DiagramDataSvc.ListDiagrams(r.Context(), ids[0], sessionUserID(r))
		if err != nil {
			s.diagramFailure(w, r, "list diagrams", err)
			return
		}

		web.Success(w, http.StatusOK, diagrams, nil)
	}
}

// handleGetProjectDiagram gets one of a project's diagrams
//
//	@Summary		Get Project Diagram
//	@Description	get a diagram as it is being worked on
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId} [get]
func (s *Service) handleGetProjectDiagram() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		diagram, err := s.DiagramDataSvc.GetDiagram(r.Context(), ids[0], ids[1])
		if err != nil {
			s.diagramFailure(w, r, "get diagram", err)
			return
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}

// handleProjectDiagramCreate creates a diagram
//
//	@Summary		Create Project Diagram
//	@Description	creates a diagram in the project
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			diagram		body		diagramRequestBody	true	"the diagram"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams [post]
func (s *Service) handleProjectDiagramCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		body, ok := s.diagramInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		diagram, err := s.DiagramDataSvc.CreateDiagram(r.Context(), ids[0], userID, body.Name, body.Data)
		if err != nil {
			s.diagramFailure(w, r, "create diagram", err)
			return
		}

		web.Success(w, http.StatusOK, diagram, nil)
	}
}

// handleProjectDiagramUpdate saves a diagram
//
//	@Summary		Update Project Diagram
//	@Description	saves a diagram, refused when it was saved since the revision given
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			diagramId	path		string				true	"the diagram ID"
//	@Param			diagram		body		diagramRequestBody	true	"the diagram"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Diagram}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId} [put]
func (s *Service) handleProjectDiagramUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		body, ok := s.diagramInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		diagram, err := s.DiagramDataSvc.UpdateDiagram(
			r.Context(), ids[0], ids[1], userID, body.Name, body.Data, body.Revision)
		if err != nil {
			s.diagramFailure(w, r, "update diagram", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, diagram, nil)
	}
}

// handleProjectDiagramDelete deletes a diagram
//
//	@Summary		Delete Project Diagram
//	@Description	deletes a diagram and its versions, for project admins
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId} [delete]
func (s *Service) handleProjectDiagramDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DeleteDiagram(r.Context(), ids[0], ids[1]); err != nil {
			s.diagramFailure(w, r, "delete diagram", err)
			return
		}
		s.reloadDiagram(ids[1])

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectDiagramPublish publishes a version of a diagram
//
//	@Summary		Publish Project Diagram Version
//	@Description	keeps the saved diagram as a version that never changes
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			version		body		diagramPublishRequestBody	true	"what to publish"
//	@Success		200			{object}	http.standardJsonResponse{data=int}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions [post]
func (s *Service) handleProjectDiagramPublish() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		var body diagramPublishRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		note := strings.TrimSpace(body.Note)
		if utf8.RuneCountInString(note) > thunderdome.DiagramNoteMaxLength {
			s.diagramFailure(w, r, "validate diagram version", thunderdome.ErrDiagramInvalid)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		version, err := s.DiagramDataSvc.PublishDiagram(r.Context(), ids[0], ids[1], userID, note, body.Revision)
		if err != nil {
			s.diagramFailure(w, r, "publish diagram", err)
			return
		}

		web.Success(w, http.StatusOK, version, nil)
	}
}

// handleGetProjectDiagramVersions gets a diagram's published versions
//
//	@Summary		Get Project Diagram Versions
//	@Description	get a diagram's published versions, newest first, without what they draw
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DiagramVersion}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions [get]
func (s *Service) handleGetProjectDiagramVersions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		versions, err := s.DiagramDataSvc.ListDiagramVersions(r.Context(), ids[0], ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram versions", err)
			return
		}

		web.Success(w, http.StatusOK, versions, nil)
	}
}

// handleGetProjectDiagramVersion gets a published version of a diagram
//
//	@Summary		Get Project Diagram Version
//	@Description	get a published version with what it draws
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			version		path		int		true	"the version"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DiagramVersion}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version} [get]
func (s *Service) handleGetProjectDiagramVersion() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		number, err := strconv.ParseInt(r.PathValue("version"), 10, 32)
		if err != nil || number < 1 {
			s.diagramFailure(w, r, "validate diagram version", thunderdome.ErrDiagramInvalid)
			return
		}
		version, err := s.DiagramDataSvc.GetDiagramVersion(r.Context(), ids[0], ids[1], int(number))
		if err != nil {
			s.diagramFailure(w, r, "get diagram version", err)
			return
		}

		web.Success(w, http.StatusOK, version, nil)
	}
}

// handleGetItemDiagrams gets the diagrams of a work item
//
//	@Summary		Get Work Item Diagrams
//	@Description	get the diagrams attached to a work item, or with a shape linked to it
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemDiagram}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/diagrams [get]
func (s *Service) handleGetItemDiagrams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		diagrams, err := s.DiagramDataSvc.ListItemDiagrams(r.Context(), ids[0], ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list item diagrams", err)
			return
		}

		web.Success(w, http.StatusOK, diagrams, nil)
	}
}

// handleItemDiagramAttach attaches a diagram to a work item
//
//	@Summary		Attach Work Item Diagram
//	@Description	attach a diagram of the project to a work item
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/diagrams/{diagramId} [put]
func (s *Service) handleItemDiagramAttach() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "diagramId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.AttachDiagram(r.Context(), ids[0], ids[1], ids[2], userID); err != nil {
			s.diagramFailure(w, r, "attach diagram", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemDiagramDetach takes a diagram off a work item
//
//	@Summary		Detach Work Item Diagram
//	@Description	take an attached diagram off a work item, shapes linked to the item are left
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/diagrams/{diagramId} [delete]
func (s *Service) handleItemDiagramDetach() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "diagramId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DetachDiagram(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			s.diagramFailure(w, r, "detach diagram", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
