package workitems

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type timeCategoryRequestBody struct {
	// Name is what the category is called, unique in the project ignoring case
	Name string `json:"name"`
	// Color is one of the label colors, gray when left out
	Color string `json:"color"`
	// SortOrder places the category in the list, last when left out
	SortOrder int `json:"sortOrder"`
	// Archived categories keep their time but take no more
	Archived bool `json:"archived"`
} //	@name	http.timeCategoryRequestBody

type timeEntryRequestBody struct {
	// CategoryID is what the time was spent on
	CategoryID string `json:"categoryId"`
	// SprintID is the sprint the time belongs to, left out when it has none
	SprintID string `json:"sprintId"`
	// Minutes is the time spent, from 1 minute to a day
	Minutes int `json:"minutes"`
	// StartedAt is when the time began, RFC 3339, now when left out
	StartedAt string `json:"startedAt"`
	// Description says what it was, plain text
	Description string `json:"description"`
} //	@name	http.timeEntryRequestBody

// timeCategoryBody reads and checks the body of a request to make or change a time category
func (s *Service) timeCategoryBody(w http.ResponseWriter, r *http.Request) (thunderdome.TimeCategoryInput, bool) {
	var body timeCategoryRequestBody
	if !web.DecodeBody(w, r, &body) {
		return thunderdome.TimeCategoryInput{}, false
	}
	input, err := thunderdome.NewTimeCategoryInput(body.Name, body.Color, body.SortOrder, body.Archived)
	if err != nil {
		s.failures().WorkItem(w, r, "read time category", err)
		return input, false
	}

	return input, true
}

// timeEntryBody reads and checks the body of a request to log time
func (s *Service) timeEntryBody(w http.ResponseWriter, r *http.Request) (thunderdome.TimeEntryInput, bool) {
	var body timeEntryRequestBody
	if !web.DecodeBody(w, r, &body) {
		return thunderdome.TimeEntryInput{}, false
	}
	categoryID, sprintID := strings.TrimSpace(body.CategoryID), strings.TrimSpace(body.SprintID)
	if validate.Var(categoryID, "required,uuid") != nil || validate.Var(sprintID, "omitempty,uuid") != nil {
		s.failures().WorkItem(w, r, "read time entry", thunderdome.ErrTimeEntryInvalid)
		return thunderdome.TimeEntryInput{}, false
	}
	input, err := thunderdome.NewTimeEntryInput(categoryID, sprintID, body.Minutes,
		strings.TrimSpace(body.StartedAt), body.Description, time.Now().UTC())
	if err != nil {
		s.failures().WorkItem(w, r, "read time entry", err)
		return input, false
	}

	return input, true
}

// handleGetTimeCategories gets what a project's time is logged against
//
//	@Summary		Get Project Time Categories
//	@Description	get the categories time that isn't on a work item is logged against, in order
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			archived	query		bool	false	"include the archived categories"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TimeCategory}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-categories [get]
func (s *Service) handleGetTimeCategories() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		categories, err := s.WorkItemDataSvc.ListTimeCategories(r.Context(), ids[0], r.URL.Query().Get("archived") == "true")
		if err != nil {
			s.failures().WorkItem(w, r, "list time categories", err)
			return
		}

		web.Success(w, http.StatusOK, categories, nil)
	}
}

// handleTimeCategoryCreate adds a time category
//
//	@Summary		Create Project Time Category
//	@Description	adds a category to log time that isn't on a work item against. A project has at most 50.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			category	body		timeCategoryRequestBody	true	"the category"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TimeCategory}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-categories [post]
func (s *Service) handleTimeCategoryCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.timeCategoryBody(w, r)
		if !ok {
			return
		}

		category, err := s.WorkItemDataSvc.CreateTimeCategory(r.Context(), ids[0], input)
		if err != nil {
			s.failures().WorkItem(w, r, "create time category", err)
			return
		}

		web.Success(w, http.StatusOK, category, nil)
	}
}

// handleTimeCategoryUpdate changes a time category
//
//	@Summary		Update Project Time Category
//	@Description	renames, recolors, reorders, archives or restores a time category
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			categoryId	path		string					true	"the category ID"
//	@Param			category	body		timeCategoryRequestBody	true	"the category"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TimeCategory}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-categories/{categoryId} [put]
func (s *Service) handleTimeCategoryUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "categoryId")
		if !ok {
			return
		}
		input, ok := s.timeCategoryBody(w, r)
		if !ok {
			return
		}

		category, err := s.WorkItemDataSvc.UpdateTimeCategory(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failures().WorkItem(w, r, "update time category", err)
			return
		}

		web.Success(w, http.StatusOK, category, nil)
	}
}

// handleTimeCategoryDelete removes a time category
//
//	@Summary		Delete Project Time Category
//	@Description	removes a time category nothing was logged against, the others are archived instead
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			categoryId	path		string	true	"the category ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-categories/{categoryId} [delete]
func (s *Service) handleTimeCategoryDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "categoryId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteTimeCategory(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete time category", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// timeEntryFilter reads who, what and which days to list time entries of
func (s *Service) timeEntryFilter(w http.ResponseWriter, r *http.Request) (thunderdome.TimeEntryFilter, bool) {
	query := r.URL.Query()
	filter := thunderdome.TimeEntryFilter{UserID: query.Get("userId"), CategoryID: query.Get("categoryId")}
	if validate.Var(filter.UserID, "omitempty,uuid") != nil || validate.Var(filter.CategoryID, "omitempty,uuid") != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid filter"))
		return filter, false
	}

	if raw := query.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < -thunderdome.ReportMaxOffsetMinutes || offset > thunderdome.ReportMaxOffsetMinutes {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid offset"))
			return filter, false
		}
		filter.OffsetMinutes = offset
	}

	if query.Get("from") != "" || query.Get("to") != "" {
		from, to, err := thunderdome.NewTimesheetRange(query.Get("from"), query.Get("to"))
		if err != nil {
			s.failures().WorkItem(w, r, "read time entry days", err)
			return filter, false
		}
		filter.From, filter.To = from, to
	}

	return filter, true
}

// handleGetTimeEntries gets the time logged on a project that isn't on a work item
//
//	@Summary		Get Project Time Entries
//	@Description	get the time logged on a project that isn't on a work item, the latest first and at most 500. Days
//	@Description	are in the viewer's time zone and count when the time began.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			from		query		string	false	"the first day, YYYY-MM-DD, with to"
//	@Param			to			query		string	false	"the last day, YYYY-MM-DD, up to 366 days after from"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Param			userId		query		string	false	"only the time of this member"
//	@Param			categoryId	query		string	false	"only the time of this category"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TimeEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-entries [get]
func (s *Service) handleGetTimeEntries() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter, ok := s.timeEntryFilter(w, r)
		if !ok {
			return
		}

		entries, err := s.WorkItemDataSvc.ListTimeEntries(r.Context(), ids[0], filter)
		if err != nil {
			s.failures().WorkItem(w, r, "list time entries", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleTimeEntryCreate logs time on a project
//
//	@Summary		Create Project Time Entry
//	@Description	logs time spent on a project that isn't on a work item, such as a standup, against a category
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			entry		body		timeEntryRequestBody	true	"the time"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TimeEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-entries [post]
func (s *Service) handleTimeEntryCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.timeEntryBody(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.CreateTimeEntry(r.Context(), ids[0], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "create time entry", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleTimeEntryUpdate changes logged time
//
//	@Summary		Update Project Time Entry
//	@Description	changes logged time, only its author may
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			entryId		path		string					true	"the time entry ID"
//	@Param			entry		body		timeEntryRequestBody	true	"the time"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TimeEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-entries/{entryId} [put]
func (s *Service) handleTimeEntryUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "entryId")
		if !ok {
			return
		}
		input, ok := s.timeEntryBody(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.UpdateTimeEntry(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "update time entry", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handleTimeEntryDelete removes logged time
//
//	@Summary		Delete Project Time Entry
//	@Description	removes logged time, only for its author and project admins
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			entryId		path		string	true	"the time entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-entries/{entryId} [delete]
func (s *Service) handleTimeEntryDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "entryId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType

		if err := s.WorkItemDataSvc.DeleteTimeEntry(ctx, ids[0], ids[1], userID, isAdmin); err != nil {
			s.failures().WorkItem(w, r, "delete time entry", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
