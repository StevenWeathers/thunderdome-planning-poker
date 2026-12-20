package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetProjectSprintCapacity gets what a sprint's members can give it
//
//	@Summary		Get Project Sprint Capacity
//	@Description	get what each member of the project can give a sprint after time off and allocation, their total, the
//	@Description	points planned in the sprint and the average velocity of the latest completed sprints
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SprintCapacity}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/capacity [get]
func (s *Service) handleGetProjectSprintCapacity() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		capacity, err := s.WorkItemDataSvc.GetSprintCapacity(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get sprint capacity", err)
			return
		}

		web.Success(w, http.StatusOK, capacity, nil)
	}
}

// handleProjectSprintCapacitySet sets what a member can give a sprint
//
//	@Summary		Set Project Sprint Capacity
//	@Description	set what a member of the project can give a sprint that isn't completed. Members set their own, project admins anyone's.
//	@Tags			sprint
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			sprintId	path		string							true	"the sprint ID"
//	@Param			userId		path		string							true	"the member's user ID"
//	@Param			capacity	body		thunderdome.SprintCapacityInput	true	"the capacity"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/capacity/{userId} [put]
func (s *Service) handleProjectSprintCapacitySet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId", "userId")
		if !ok {
			return
		}
		if !canSetSprintCapacity(r, ids[2]) {
			s.forbidSprintCapacity(w, r)
			return
		}
		var input thunderdome.SprintCapacityInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate sprint capacity", err)
			return
		}

		if err := s.WorkItemDataSvc.SetSprintCapacity(r.Context(), ids[0], ids[1], ids[2], input); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set sprint capacity", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectSprintCapacityClear removes what a member was set to give a sprint
//
//	@Summary		Clear Project Sprint Capacity
//	@Description	remove what a member of the project was set to give a sprint that isn't completed. Members set their own, project admins anyone's.
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Param			userId		path		string	true	"the member's user ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/capacity/{userId} [delete]
func (s *Service) handleProjectSprintCapacityClear() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId", "userId")
		if !ok {
			return
		}
		if !canSetSprintCapacity(r, ids[2]) {
			s.forbidSprintCapacity(w, r)
			return
		}

		if err := s.WorkItemDataSvc.ClearSprintCapacity(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "clear sprint capacity", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// canSetSprintCapacity reports whether the requester may change this member's capacity: their own, or anyone's as an
// admin of the project
func canSetSprintCapacity(r *http.Request, memberID string) bool {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)

	return userID == memberID || userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
}

// forbidSprintCapacity answers a request to change somebody else's capacity by someone who isn't an admin
func (s *Service) forbidSprintCapacity(w http.ResponseWriter, r *http.Request) {
	web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_ADMIN_REQUIRED"))
}
