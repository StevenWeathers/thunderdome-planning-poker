package workitems

import (
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemWorklogRequestBody struct {
	// TimeSpentMinutes is the time worked, from 1 minute
	TimeSpentMinutes int `json:"timeSpentMinutes"`
	// RemainingMinutes is what is left on the item after the work, left out when not estimated
	RemainingMinutes *int `json:"remainingMinutes"`
	// StartedAt is when the work began, RFC 3339, now when left out
	StartedAt string `json:"startedAt"`
	// Description says what was done, HTML that is sanitized
	Description string `json:"description"`
} //	@name	http.itemWorklogRequestBody

// itemWorklogBody reads and checks the body of a request to log work
func (s *Service) itemWorklogBody(w http.ResponseWriter, r *http.Request) (thunderdome.ItemWorklogInput, bool) {
	var body itemWorklogRequestBody
	if !web.DecodeBody(w, r, &body) {
		return thunderdome.ItemWorklogInput{}, false
	}
	input, err := thunderdome.NewItemWorklogInput(body.TimeSpentMinutes, body.RemainingMinutes,
		strings.TrimSpace(body.StartedAt), strings.TrimSpace(body.Description),
		time.Now().UTC())
	if err != nil {
		s.failures().WorkItem(w, r, "read item worklog", err)
		return input, false
	}

	return input, true
}

// handleGetItemWorklog gets the work logged on a work item
//
//	@Summary		Get Item Worklog
//	@Description	get the work logged on a work item, the latest work first, with the time it adds up to and the latest
//	@Description	estimate of the time remaining
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemWorklog}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/worklog [get]
func (s *Service) handleGetItemWorklog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		worklog, err := s.WorkItemDataSvc.ListItemWorklog(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item worklog", err)
			return
		}

		web.Success(w, http.StatusOK, worklog, nil)
	}
}

// handleItemWorklogCreate logs work on a work item
//
//	@Summary		Create Item Worklog Entry
//	@Description	logs time spent working on a work item, with when the work began, a description of
//	@Description	the work, and optionally what is left on the item afterwards. An item has at most 1000 entries.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			worklog		body		itemWorklogRequestBody	true	"the work"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemWorklogEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/worklog [post]
func (s *Service) handleItemWorklogCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		input, ok := s.itemWorklogBody(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.CreateItemWorklog(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "create item worklog", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleItemWorklogUpdate changes logged work
//
//	@Summary		Update Item Worklog Entry
//	@Description	changes logged work, only its author may
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			worklogId	path		string					true	"the worklog entry ID"
//	@Param			worklog		body		itemWorklogRequestBody	true	"the work"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemWorklogEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/worklog/{worklogId} [put]
func (s *Service) handleItemWorklogUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "worklogId")
		if !ok {
			return
		}
		input, ok := s.itemWorklogBody(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.UpdateItemWorklog(r.Context(), ids[0], ids[1], ids[2], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "update item worklog", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleItemWorklogDelete removes logged work
//
//	@Summary		Delete Item Worklog Entry
//	@Description	removes logged work, only for its author and project admins
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			worklogId	path		string	true	"the worklog entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/worklog/{worklogId} [delete]
func (s *Service) handleItemWorklogDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "worklogId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType

		if err := s.WorkItemDataSvc.DeleteItemWorklog(ctx, ids[0], ids[1], ids[2], userID, isAdmin); err != nil {
			s.failures().WorkItem(w, r, "delete item worklog", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
