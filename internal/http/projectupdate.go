package http

import (
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectUpdateRequestBody struct {
	Health string `json:"health" validate:"required"`
	Body   string `json:"body"`
}

type projectWatchResponse struct {
	Watching bool `json:"watching"`
}

// handleGetProjectUpdates gets the latest status updates of a project
//
//	@Summary		Get Project Updates
//	@Description	get the latest 50 status updates of a project, newest first. The first is how the project is going.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.ProjectUpdate}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/updates [get]
func (s *Service) handleGetProjectUpdates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		updates, err := s.ProjectDataSvc.ListProjectUpdates(r.Context(), ids[0])
		if err != nil {
			s.projectFailure(w, r, "list project updates", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, updates, nil)
	}
}

// handleProjectUpdatePost posts a status update on a project
//
//	@Summary		Post Project Update
//	@Description	posts how a project is going: on_track, at_risk, off_track, completed, on_hold or cancelled, with a note.
//	@Description	Those who follow the project are told, and its admins when the health changed. For project admins and the
//	@Description	admins of its owner. An archived project is read only.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			update		body		projectUpdateRequestBody	true	"the status update"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ProjectUpdate}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/updates [post]
func (s *Service) handleProjectUpdatePost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body projectUpdateRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		input := thunderdome.ProjectUpdateInput{Health: strings.TrimSpace(body.Health), Body: body.Body}
		if err := input.Normalize(); err != nil {
			s.projectFailure(w, r, "validate project update", err)
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)

		// the health before, to tell the admins only when it changes
		before := ""
		if updates, err := s.ProjectDataSvc.ListProjectUpdates(ctx, ids[0]); err == nil && len(updates) > 0 {
			before = updates[0].Health
		}

		update, err := s.ProjectDataSvc.CreateProjectUpdate(ctx, ids[0], userID, input)
		if err != nil {
			s.projectFailure(w, r, "post project update", err, zap.String("project_id", ids[0]))
			return
		}

		// those who follow the project are told of every update, the admins when the health changed. A first update
		// saying all is well is no news to them.
		changed := input.Health != before && (before != "" || input.Health != thunderdome.RoadmapHealthOnTrack)
		s.notifyProjectUpdate(r, ids[0], userID, input.Health, changed)
		s.Success(w, r, http.StatusOK, update, nil)
	}
}

// notifyProjectUpdate tells those who follow a project, and with admins those who administer it, that a status update
// was posted. A failure is only logged, as the update has been posted either way.
func (s *Service) notifyProjectUpdate(r *http.Request, projectID string, actorID string, health string, admins bool) {
	ctx := r.Context()
	audience, err := s.ProjectDataSvc.ProjectUpdateAudience(ctx, projectID, admins)
	if err == nil {
		err = s.NotificationDataSvc.NotifyProjectUpdate(ctx, projectID, actorID, health, audience)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("notifyProjectUpdate error", zap.Error(err), zap.String("project_id", projectID))
	}
}

// handleProjectUpdateDelete removes a status update of a project
//
//	@Summary		Delete Project Update
//	@Description	removes a status update of a project, which leaves the one before it as how the project is going. For
//	@Description	project admins and the admins of its owner.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			updateId	path		string	true	"the status update ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/updates/{updateId} [delete]
func (s *Service) handleProjectUpdateDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "updateId")
		if !ok {
			return
		}

		if err := s.ProjectDataSvc.DeleteProjectUpdate(r.Context(), ids[0], ids[1]); err != nil {
			s.projectFailure(w, r, "delete project update", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleGetProjectWatch gets whether the session user follows the status updates of a project
//
//	@Summary		Get Project Watch
//	@Description	gets whether the session user follows the status updates of a project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=projectWatchResponse}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/watch [get]
func (s *Service) handleGetProjectWatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		watching, err := s.ProjectDataSvc.IsProjectWatched(r.Context(), ids[0], userID)
		if err != nil {
			s.projectFailure(w, r, "get project watch", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, projectWatchResponse{Watching: watching}, nil)
	}
}

// handleProjectWatch starts or stops the session user following the status updates of a project
//
//	@Summary		Watch Project
//	@Description	starts the session user following the status updates of a project, to be notified of each one. DELETE stops.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/watch [put]
//	@Router			/projects/{projectId}/watch [delete]
func (s *Service) handleProjectWatch(watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		if err := s.ProjectDataSvc.SetProjectWatch(r.Context(), ids[0], userID, watching); err != nil {
			s.projectFailure(w, r, "set project watch", err, zap.String("project_id", ids[0]))
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
