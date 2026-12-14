package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type sprintRequestBody struct {
	Name string `json:"name" validate:"required"`
	Goal string `json:"goal"`
	// TeamID is a team of the project the sprint belongs to, empty for none
	TeamID string `json:"teamId" validate:"omitempty,uuid"`
	// StartDate and EndDate are YYYY-MM-DD
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type sprintStartRequestBody struct {
	// StartDate and EndDate are YYYY-MM-DD, both are needed to start
	StartDate string `json:"startDate" validate:"required"`
	EndDate   string `json:"endDate" validate:"required"`
}

type sprintCompleteRequestBody struct {
	// Unfinished is where the items that aren't done go
	Unfinished string `json:"unfinished" validate:"required,oneof=move backlog drop"`
	// TargetSprintID is the planned sprint unfinished items move to
	TargetSprintID string `json:"targetSprintId" validate:"required_if=Unfinished move,omitempty,uuid"`
	// StatusID is the status dropped items are given
	StatusID string `json:"statusId" validate:"required_if=Unfinished drop,omitempty,uuid"`
}

type sprintDropResponse struct {
	// NotDropped are the items whose workflow didn't allow the status
	NotDropped []*thunderdome.SprintDropItem `json:"notDropped"`
}

type itemSprintRequestBody struct {
	ItemIDs []string `json:"itemIds" validate:"required,min=1,max=1000,dive,uuid"`
	// SprintID is the sprint to put the items in, empty to send them to the backlog
	SprintID string `json:"sprintId" validate:"omitempty,uuid"`
	// IncludeChildren moves the items under each too, other than any in a sprint of their own
	IncludeChildren bool `json:"includeChildren"`
	// AfterID and BeforeID rank a single item at the same time
	AfterID  string `json:"afterId" validate:"omitempty,uuid"`
	BeforeID string `json:"beforeId" validate:"omitempty,uuid"`
}

// sprintInput reads and validates the sprint in the request body
func (s *Service) sprintInput(w http.ResponseWriter, r *http.Request) (thunderdome.SprintInput, bool) {
	var input thunderdome.SprintInput
	var body sprintRequestBody
	if !s.decodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.SprintInput{
		Name: body.Name, Goal: body.Goal, TeamID: body.TeamID, StartDate: body.StartDate, EndDate: body.EndDate,
	}
	if err := input.Normalize(); err != nil {
		s.workItemFailure(w, r, "validate sprint", err)
		return input, false
	}

	return input, true
}

// handleGetProjectSprints gets a project's sprints
//
//	@Summary		Get Project Sprints
//	@Description	get a project's sprints with their progress: the active one, those planned, then those completed
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		query		string	false	"only the sprints of this team, or none for those without one"
//	@Failure		400			{object}	standardJsonResponse{}
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.Sprint}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints [get]
func (s *Service) handleGetProjectSprints() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teamID, ok := s.teamFilter(w, r)
		if !ok {
			return
		}

		sprints, err := s.WorkItemDataSvc.ListSprints(r.Context(), ids[0], teamID)
		if err != nil {
			s.workItemFailure(w, r, "list sprints", err)
			return
		}

		s.Success(w, r, http.StatusOK, sprints, nil)
	}
}

// handleGetProjectSprint gets one of a project's sprints
//
//	@Summary		Get Project Sprint
//	@Description	get a sprint with its progress
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [get]
func (s *Service) handleGetProjectSprint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		sprint, err := s.WorkItemDataSvc.GetSprint(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "get sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, sprint, nil)
	}
}

// handleGetProjectSprintReport gets what was recorded of a completed sprint
//
//	@Summary		Get Project Sprint Report
//	@Description	get which work items were in a completed sprint when it started and when it was completed, with the
//	@Description	points counted then
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.SprintReportItem}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/report [get]
func (s *Service) handleGetProjectSprintReport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		items, err := s.WorkItemDataSvc.ListSprintReport(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "get sprint report", err)
			return
		}

		s.Success(w, r, http.StatusOK, items, nil)
	}
}

// handleProjectSprintCreate creates a sprint
//
//	@Summary		Create Project Sprint
//	@Description	creates a planned sprint
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			sprint		body		sprintRequestBody	true	"the sprint"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints [post]
func (s *Service) handleProjectSprintCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.sprintInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		sprint, err := s.WorkItemDataSvc.CreateSprint(r.Context(), ids[0], userID, input)
		if err != nil {
			s.workItemFailure(w, r, "create sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, sprint, nil)
	}
}

// handleProjectSprintUpdate updates a sprint
//
//	@Summary		Update Project Sprint
//	@Description	replaces the name, goal and dates of a sprint that isn't completed
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			sprintId	path		string				true	"the sprint ID"
//	@Param			sprint		body		sprintRequestBody	true	"the sprint"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [put]
func (s *Service) handleProjectSprintUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		input, ok := s.sprintInput(w, r)
		if !ok {
			return
		}

		sprint, err := s.WorkItemDataSvc.UpdateSprint(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.workItemFailure(w, r, "update sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, sprint, nil)
	}
}

// handleProjectSprintDelete deletes a sprint
//
//	@Summary		Delete Project Sprint
//	@Description	deletes a sprint and what was recorded of it, its work items go to the backlog. For project admins.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [delete]
func (s *Service) handleProjectSprintDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		if err := s.WorkItemDataSvc.DeleteSprint(r.Context(), ids[0], ids[1], userID); err != nil {
			s.workItemFailure(w, r, "delete sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleProjectSprintStart starts a planned sprint
//
//	@Summary		Start Project Sprint
//	@Description	starts a planned sprint, a project runs one at a time
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			sprintId	path		string					true	"the sprint ID"
//	@Param			dates		body		sprintStartRequestBody	true	"when it runs"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/start [post]
func (s *Service) handleProjectSprintStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		var body sprintStartRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		if err := s.WorkItemDataSvc.StartSprint(r.Context(), ids[0], ids[1], body.StartDate, body.EndDate); err != nil {
			s.workItemFailure(w, r, "start sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleProjectSprintComplete completes the active sprint
//
//	@Summary		Complete Project Sprint
//	@Description	completes the active sprint, moving its unfinished work items to a planned sprint or the backlog, or
//	@Description	dropping them. Dropping gives them, and the unfinished items under them, the status given by statusId,
//	@Description	a Done status that isn't delivered. Those whose workflow doesn't allow it are returned in notDropped,
//	@Description	and those of the sprint go to the backlog.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string											true	"the project ID"
//	@Param			sprintId	path		string											true	"the sprint ID"
//	@Param			completion	body		sprintCompleteRequestBody						true	"where unfinished items go"
//	@Success		200			{object}	standardJsonResponse{data=sprintDropResponse}	"data is only given when dropping"
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/complete [post]
func (s *Service) handleProjectSprintComplete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		var body sprintCompleteRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		if body.Unfinished == thunderdome.SprintUnfinishedDrop {
			kept, err := s.WorkItemDataSvc.DropSprint(r.Context(), ids[0], ids[1], userID, body.StatusID)
			if err != nil {
				s.workItemFailure(w, r, "complete sprint", err)
				return
			}

			s.Success(w, r, http.StatusOK, sprintDropResponse{NotDropped: kept}, nil)
			return
		}

		err := s.WorkItemDataSvc.CompleteSprint(r.Context(), ids[0], ids[1], userID, body.Unfinished,
			body.TargetSprintID)
		if err != nil {
			s.workItemFailure(w, r, "complete sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleGetProjectSprintDropPreview tells what dropping the unfinished work of a sprint would reach beyond it
//
//	@Summary		Preview Dropping Sprint Work
//	@Description	get how many unfinished sub-items outside the active sprint would be dropped along with its
//	@Description	unfinished work items
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.SprintDropPreview}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/drop-preview [get]
func (s *Service) handleGetProjectSprintDropPreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		preview, err := s.WorkItemDataSvc.GetSprintDropPreview(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "preview sprint drop", err)
			return
		}

		s.Success(w, r, http.StatusOK, preview, nil)
	}
}

// handleProjectSprintReopen makes a completed sprint active again
//
//	@Summary		Reopen Project Sprint
//	@Description	makes a completed sprint the active one again when no other is running. Unfinished items that moved
//	@Description	when it was completed come back, unless moved since or the sprint they went to has started. Dropped
//	@Description	items get their status back, unless it or their sprint has changed since.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/reopen [post]
func (s *Service) handleProjectSprintReopen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		if err := s.WorkItemDataSvc.ReopenSprint(r.Context(), ids[0], ids[1], userID); err != nil {
			s.workItemFailure(w, r, "reopen sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleProjectItemSprint puts work items into a sprint or the backlog
//
//	@Summary		Set Project Item Sprint
//	@Description	puts work items into a sprint that isn't completed, or sends them to the backlog, optionally ranking one
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			items		body		itemSprintRequestBody	true	"the items and the sprint"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-sprint [put]
func (s *Service) handleProjectItemSprint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body itemSprintRequestBody
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)

		err := s.WorkItemDataSvc.SetItemsSprint(r.Context(), ids[0], userID, body.ItemIDs, body.SprintID,
			body.IncludeChildren, body.AfterID, body.BeforeID)
		if err != nil {
			s.workItemFailure(w, r, "set item sprint", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// teamFilter reads the optional teamId query: a team's ID, or none for the sprints without a team
func (s *Service) teamFilter(w http.ResponseWriter, r *http.Request) (string, bool) {
	teamID := r.URL.Query().Get("teamId")
	if teamID != "" && teamID != thunderdome.SprintFilterNoTeam {
		if err := validate.Var(teamID, "uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "invalid teamId"))
			return "", false
		}
	}

	return teamID, true
}
