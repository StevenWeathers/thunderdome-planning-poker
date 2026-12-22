package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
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
} //	@name	http.sprintRequestBody

type sprintStartRequestBody struct {
	// StartDate and EndDate are YYYY-MM-DD, both are needed to start
	StartDate string `json:"startDate" validate:"required"`
	EndDate   string `json:"endDate" validate:"required"`
} //	@name	http.sprintStartRequestBody

type sprintCompleteRequestBody struct {
	// Unfinished is where the items that aren't done go
	Unfinished string `json:"unfinished" validate:"required,oneof=move backlog drop"`
	// TargetSprintID is the planned sprint unfinished items move to
	TargetSprintID string `json:"targetSprintId" validate:"required_if=Unfinished move,omitempty,uuid"`
	// StatusID is the status dropped items are given
	StatusID string `json:"statusId" validate:"required_if=Unfinished drop,omitempty,uuid"`
	// Extend carries unfinished bets on into planned sprints, the others are dropped
	Extend []thunderdome.SprintExtension `json:"extend" validate:"omitempty,max=200,dive"`
} //	@name	http.sprintCompleteRequestBody

type sprintDropResponse struct {
	// NotDropped are the items whose workflow didn't allow the status
	NotDropped []*thunderdome.SprintDropItem `json:"notDropped"`
} //	@name	http.sprintDropResponse

type itemSprintRequestBody struct {
	ItemIDs []string `json:"itemIds" validate:"required,min=1,max=1000,dive,uuid"`
	// SprintID is the sprint to put the items in, empty to send them to the backlog
	SprintID string `json:"sprintId" validate:"omitempty,uuid"`
	// CooldownSprintID puts the items in the cooldown after that sprint instead, taking them out of any sprint
	CooldownSprintID string `json:"cooldownSprintId" validate:"omitempty,uuid,excluded_with=SprintID"`
	// IncludeChildren moves the items under each too, other than any in a sprint of their own
	IncludeChildren bool `json:"includeChildren"`
	// AfterID and BeforeID rank a single item at the same time
	AfterID  string `json:"afterId" validate:"omitempty,uuid"`
	BeforeID string `json:"beforeId" validate:"omitempty,uuid"`
} //	@name	http.itemSprintRequestBody

// sprintInput reads and validates the sprint in the request body
func (s *Service) sprintInput(w http.ResponseWriter, r *http.Request) (thunderdome.SprintInput, bool) {
	var input thunderdome.SprintInput
	var body sprintRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.SprintInput{
		Name: body.Name, Goal: body.Goal, TeamID: body.TeamID, StartDate: body.StartDate, EndDate: body.EndDate,
	}
	if err := input.Normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate sprint", err)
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
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Sprint}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints [get]
func (s *Service) handleGetProjectSprints() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teamID, ok := web.TeamFilter(w, r)
		if !ok {
			return
		}

		sprints, err := s.WorkItemDataSvc.ListSprints(r.Context(), ids[0], teamID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list sprints", err)
			return
		}

		web.Success(w, http.StatusOK, sprints, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [get]
func (s *Service) handleGetProjectSprint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		sprint, err := s.WorkItemDataSvc.GetSprint(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get sprint", err)
			return
		}

		web.Success(w, http.StatusOK, sprint, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.SprintReportItem}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/report [get]
func (s *Service) handleGetProjectSprintReport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		items, err := s.WorkItemDataSvc.ListSprintReport(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get sprint report", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints [post]
func (s *Service) handleProjectSprintCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.sprintInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		sprint, err := s.WorkItemDataSvc.CreateSprint(r.Context(), ids[0], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create sprint", err)
			return
		}

		web.Success(w, http.StatusOK, sprint, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Sprint}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [put]
func (s *Service) handleProjectSprintUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		input, ok := s.sprintInput(w, r)
		if !ok {
			return
		}

		sprint, err := s.WorkItemDataSvc.UpdateSprint(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update sprint", err)
			return
		}

		web.Success(w, http.StatusOK, sprint, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId} [delete]
func (s *Service) handleProjectSprintDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.DeleteSprint(r.Context(), ids[0], ids[1], userID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete sprint", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/start [post]
func (s *Service) handleProjectSprintStart() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		var body sprintStartRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.WorkItemDataSvc.StartSprint(r.Context(), ids[0], ids[1], body.StartDate, body.EndDate); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "start sprint", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectSprintComplete completes the active sprint
//
//	@Summary		Complete Project Sprint
//	@Description	completes the active sprint, moving its unfinished work items to a planned sprint or the backlog, or
//	@Description	dropping them. Dropping gives them, and the unfinished items under them, the status given by statusId,
//	@Description	a Done status that isn't delivered. Those whose workflow doesn't allow it are returned in notDropped,
//	@Description	and those of the sprint go to the backlog.
//	@Description	With pitches on, a pitch in the sprint that isn't done is an unfinished bet. Unless extend names a
//	@Description	planned sprint of the same team for it, it returns to shaping and leaves the sprint, and the unfinished
//	@Description	work under it is closed as not delivered. So is the unfinished work under a finished pitch. What
//	@Description	couldn't be closed is returned in notDropped.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string												true	"the project ID"
//	@Param			sprintId	path		string												true	"the sprint ID"
//	@Param			completion	body		sprintCompleteRequestBody							true	"where unfinished items go"
//	@Success		200			{object}	http.standardJsonResponse{data=sprintDropResponse}	"data is only given when something was to be dropped"
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/complete [post]
func (s *Service) handleProjectSprintComplete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		var body sprintCompleteRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if body.Unfinished == thunderdome.SprintUnfinishedDrop {
			kept, err := s.WorkItemDataSvc.DropSprint(r.Context(), ids[0], ids[1], userID, body.StatusID, body.Extend...)
			if err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "complete sprint", err)
				return
			}

			web.Success(w, http.StatusOK, sprintDropResponse{NotDropped: kept}, nil)
			return
		}

		kept, err := s.WorkItemDataSvc.CompleteSprint(r.Context(), ids[0], ids[1], userID, body.Unfinished,
			body.TargetSprintID, body.Extend...)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "complete sprint", err)
			return
		}
		if len(kept) > 0 {
			web.Success(w, http.StatusOK, sprintDropResponse{NotDropped: kept}, nil)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectSprintDropPreview tells what dropping the unfinished work of a sprint would reach beyond it
//
//	@Summary		Preview Dropping Sprint Work
//	@Description	get how many unfinished sub-items outside the active sprint would be dropped along with its
//	@Description	unfinished work items, and the unfinished bets of the sprint
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SprintDropPreview}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/drop-preview [get]
func (s *Service) handleGetProjectSprintDropPreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		preview, err := s.WorkItemDataSvc.GetSprintDropPreview(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "preview sprint drop", err)
			return
		}

		web.Success(w, http.StatusOK, preview, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/reopen [post]
func (s *Service) handleProjectSprintReopen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.ReopenSprint(r.Context(), ids[0], ids[1], userID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "reopen sprint", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemSprint puts work items into a sprint or the backlog
//
//	@Summary		Set Project Item Sprint
//	@Description	puts work items into a sprint that isn't completed, or sends them to the backlog, optionally ranking one. In a project with pitches on
//	@Description	this is how a pitch is bet on and withdrawn: its unfinished scopes and tasks go into the sprint, or out of it.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			items		body		itemSprintRequestBody	true	"the items and the sprint"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-sprint [put]
func (s *Service) handleProjectItemSprint() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body itemSprintRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		set, target := s.WorkItemDataSvc.SetItemsSprint, body.SprintID
		if body.CooldownSprintID != "" {
			set, target = s.WorkItemDataSvc.SetItemsCooldown, body.CooldownSprintID
		}
		err := set(r.Context(), ids[0], userID, body.ItemIDs, target, body.IncludeChildren, body.AfterID, body.BeforeID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set item sprint", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
