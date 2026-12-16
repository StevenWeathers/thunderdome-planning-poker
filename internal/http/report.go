package http

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// queryNumber reads a whole number from the query, which must be one of those allowed
func (s *Service) queryNumber(w http.ResponseWriter, r *http.Request, name string, missing int,
	allowed func(int) bool,
) (int, bool) {
	value := missing
	if raw := r.URL.Query().Get(name); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || !allowed(parsed) {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "invalid "+name))
			return 0, false
		}
		value = parsed
	}

	return value, true
}

// handleGetProjectSprintBurndown follows the work left in a sprint
//
//	@Summary		Get Sprint Burndown
//	@Description	get the work left in a sprint that has started, day by day, with an ideal line skipping weekends
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.SprintBurndown}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/burndown [get]
func (s *Service) handleGetProjectSprintBurndown() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}
		offset, ok := s.queryNumber(w, r, "offset", 0, func(value int) bool {
			return value >= -thunderdome.ReportMaxOffsetMinutes && value <= thunderdome.ReportMaxOffsetMinutes
		})
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetSprintBurndown(r.Context(), ids[0], ids[1], offset)
		if err != nil {
			s.workItemFailure(w, r, "get sprint burndown", err)
			return
		}

		s.Success(w, r, http.StatusOK, report, nil)
	}
}

// handleGetProjectVelocity gets a project's velocity
//
//	@Summary		Get Project Velocity
//	@Description	get what the last 10 completed sprints committed to and finished, oldest first
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		query		string	false	"only the sprints of this team, or none for those without one"
//	@Failure		400			{object}	standardJsonResponse{}
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.SprintVelocity}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/velocity [get]
func (s *Service) handleGetProjectVelocity() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teamID, ok := s.teamFilter(w, r)
		if !ok {
			return
		}

		sprints, err := s.WorkItemDataSvc.ListVelocity(r.Context(), ids[0], teamID)
		if err != nil {
			s.workItemFailure(w, r, "get velocity", err)
			return
		}

		s.Success(w, r, http.StatusOK, sprints, nil)
	}
}

// handleGetProjectCycleTime gets how long a project's finished items took
//
//	@Summary		Get Project Cycle Time
//	@Description	get the cycle and lead time, and the story points, of the work items delivered in the last 30, 90 or
//	@Description	180 days. An item's points are 0 when work under it has its own.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			days		query		int		false	"how far back to look, 30, 90 (default) or 180"
//	@Param			typeId		query		string	false	"only items of this type"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.CycleTimeItem}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cycle-time [get]
func (s *Service) handleGetProjectCycleTime() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		days, ok := s.queryNumber(w, r, "days", 90, func(value int) bool {
			return slices.Contains(thunderdome.CycleTimePeriods, value)
		})
		if !ok {
			return
		}
		typeID := r.URL.Query().Get("typeId")
		if err := validate.Var(typeID, "omitempty,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		items, err := s.WorkItemDataSvc.ListCycleTimes(r.Context(), ids[0], days, typeID)
		if err != nil {
			s.workItemFailure(w, r, "get cycle time", err)
			return
		}

		s.Success(w, r, http.StatusOK, items, nil)
	}
}

// handleGetProjectCardAges gets how long a project's work in progress has been going
//
//	@Summary		Get Project Card Ages
//	@Description	get the days since each work item in progress first started, and the age past which one is slow: the
//	@Description	cycle time 85% of the items delivered in the last 90 days didn't exceed, null until 10 have one
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.CardAges}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/card-ages [get]
func (s *Service) handleGetProjectCardAges() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		ages, err := s.WorkItemDataSvc.GetCardAges(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "get card ages", err)
			return
		}

		s.Success(w, r, http.StatusOK, ages, nil)
	}
}

// handleGetProjectTimesheet gets the work logged in a project over a period
//
//	@Summary		Get Project Timesheet
//	@Description	get the time logged on work items in a period of up to 366 days, by member, work item and day, with
//	@Description	everyone who logged any. Work counts on the day it started. The rows can be limited to one member.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			from		query		string	true	"the first day, YYYY-MM-DD"
//	@Param			to			query		string	true	"the last day, YYYY-MM-DD"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Param			userId		query		string	false	"only the work of this member"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.Timesheet}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/timesheet [get]
func (s *Service) handleGetProjectTimesheet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		query := r.URL.Query()
		from, to, err := thunderdome.NewTimesheetRange(query.Get("from"), query.Get("to"))
		if err != nil {
			s.workItemFailure(w, r, "get timesheet", err)
			return
		}
		offset, ok := s.queryNumber(w, r, "offset", 0, func(value int) bool {
			return value >= -thunderdome.ReportMaxOffsetMinutes && value <= thunderdome.ReportMaxOffsetMinutes
		})
		if !ok {
			return
		}
		userID := query.Get("userId")
		if err := validate.Var(userID, "omitempty,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		timesheet, err := s.WorkItemDataSvc.ListTimesheet(r.Context(), ids[0], from, to, offset, userID)
		if err != nil {
			s.workItemFailure(w, r, "get timesheet", err)
			return
		}

		s.Success(w, r, http.StatusOK, timesheet, nil)
	}
}

// reportPeriodAndType reads the days to look back over and the type to limit to, for the reports that follow the work
func (s *Service) reportPeriodAndType(w http.ResponseWriter, r *http.Request) (days int, typeID string, ok bool) {
	days, ok = s.queryNumber(w, r, "days", 90, func(value int) bool {
		return slices.Contains(thunderdome.CycleTimePeriods, value)
	})
	if !ok {
		return 0, "", false
	}
	typeID = r.URL.Query().Get("typeId")
	if err := validate.Var(typeID, "omitempty,uuid"); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return 0, "", false
	}

	return days, typeID, true
}

// queryOffset reads the minutes the viewer's days are ahead of UTC
func (s *Service) queryOffset(w http.ResponseWriter, r *http.Request) (int, bool) {
	return s.queryNumber(w, r, "offset", 0, func(value int) bool {
		return value >= -thunderdome.ReportMaxOffsetMinutes && value <= thunderdome.ReportMaxOffsetMinutes
	})
}

// handleGetProjectCumulativeFlow follows how a project's work was spread over its statuses
//
//	@Summary		Get Project Cumulative Flow
//	@Description	get how many work items were to do, in progress and done at the end of each of the last 30, 90 or 180
//	@Description	days. Archived work and work closed without being delivered is not counted.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			days		query		int		false	"how far back to look, 30, 90 (default) or 180"
//	@Param			typeId		query		string	false	"only items of this type"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.CumulativeFlow}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cumulative-flow [get]
func (s *Service) handleGetProjectCumulativeFlow() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		days, typeID, ok := s.reportPeriodAndType(w, r)
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		flow, err := s.WorkItemDataSvc.GetCumulativeFlow(r.Context(), ids[0], days, typeID, offset)
		if err != nil {
			s.workItemFailure(w, r, "get cumulative flow", err)
			return
		}

		s.Success(w, r, http.StatusOK, flow, nil)
	}
}

// handleGetProjectCreatedResolved compares the work created to the work resolved
//
//	@Summary		Get Project Created vs Resolved
//	@Description	get how many work items were created, and how many were moved into a done status that delivers the
//	@Description	work, on each of the last 30, 90 or 180 days
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			days		query		int		false	"how far back to look, 30, 90 (default) or 180"
//	@Param			typeId		query		string	false	"only items of this type"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.CreatedResolved}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/created-resolved [get]
func (s *Service) handleGetProjectCreatedResolved() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		days, typeID, ok := s.reportPeriodAndType(w, r)
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetCreatedResolved(r.Context(), ids[0], days, typeID, offset)
		if err != nil {
			s.workItemFailure(w, r, "get created resolved", err)
			return
		}

		s.Success(w, r, http.StatusOK, report, nil)
	}
}

// handleGetProjectReleaseBurnup follows the work of a release being finished
//
//	@Summary		Get Release Burnup
//	@Description	get the work in a release, and how much of it is finished, at the end of each day from when the release
//	@Description	started until it was released or is due
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ReleaseBurnup}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/burnup [get]
func (s *Service) handleGetProjectReleaseBurnup() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetReleaseBurnup(r.Context(), ids[0], ids[1], offset)
		if err != nil {
			s.workItemFailure(w, r, "get release burnup", err)
			return
		}

		s.Success(w, r, http.StatusOK, report, nil)
	}
}
