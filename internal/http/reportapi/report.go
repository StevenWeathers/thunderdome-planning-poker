package reportapi

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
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
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid "+name))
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SprintBurndown}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/burndown [get]
func (s *Service) handleGetProjectSprintBurndown() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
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
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get sprint burndown", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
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
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.SprintVelocity}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/velocity [get]
func (s *Service) handleGetProjectVelocity() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		teamID, ok := web.TeamFilter(w, r)
		if !ok {
			return
		}

		sprints, err := s.WorkItemDataSvc.ListVelocity(r.Context(), ids[0], teamID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get velocity", err)
			return
		}

		web.Success(w, http.StatusOK, sprints, nil)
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
//	@Param			label		query		string	false	"only items with this label, ignoring case"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.CycleTimeItem}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cycle-time [get]
func (s *Service) handleGetProjectCycleTime() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter, ok := s.reportFilter(w, r)
		if !ok {
			return
		}

		items, err := s.WorkItemDataSvc.ListCycleTimes(r.Context(), ids[0], filter)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get cycle time", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CardAges}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/card-ages [get]
func (s *Service) handleGetProjectCardAges() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		ages, err := s.WorkItemDataSvc.GetCardAges(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get card ages", err)
			return
		}

		web.Success(w, http.StatusOK, ages, nil)
	}
}

// handleGetProjectTimesheet gets the work logged in a project over a period
//
//	@Summary		Get Project Timesheet
//	@Description	get the time logged in a period of up to 366 days, by member, work item or time category and day, with
//	@Description	everyone who logged any. Time counts on the day it started. The rows can be limited to one member.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			from		query		string	true	"the first day, YYYY-MM-DD"
//	@Param			to			query		string	true	"the last day, YYYY-MM-DD"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Param			userId		query		string	false	"only the work of this member"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Timesheet}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/timesheet [get]
func (s *Service) handleGetProjectTimesheet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		query := r.URL.Query()
		from, to, err := thunderdome.NewTimesheetRange(query.Get("from"), query.Get("to"))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get timesheet", err)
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
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		timesheet, err := s.WorkItemDataSvc.ListTimesheet(r.Context(), ids[0], from, to, offset, userID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get timesheet", err)
			return
		}

		web.Success(w, http.StatusOK, timesheet, nil)
	}
}

// reportFilter reads the days to look back over, and the type and label to limit to, for the reports on the work
func (s *Service) reportFilter(w http.ResponseWriter, r *http.Request) (thunderdome.ReportFilter, bool) {
	days, ok := s.queryNumber(w, r, "days", 90, func(value int) bool {
		return slices.Contains(thunderdome.CycleTimePeriods, value)
	})
	if !ok {
		return thunderdome.ReportFilter{}, false
	}
	filter := thunderdome.ReportFilter{
		Days: days, TypeID: r.URL.Query().Get("typeId"), Label: strings.TrimSpace(r.URL.Query().Get("label")),
	}
	if err := errors.Join(
		validate.Var(filter.TypeID, "omitempty,uuid"), validate.Var(filter.Label, "max=255"),
	); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return thunderdome.ReportFilter{}, false
	}

	return filter, true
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
//	@Param			label		query		string	false	"only items with this label, ignoring case"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CumulativeFlow}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/cumulative-flow [get]
func (s *Service) handleGetProjectCumulativeFlow() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter, ok := s.reportFilter(w, r)
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		flow, err := s.WorkItemDataSvc.GetCumulativeFlow(r.Context(), ids[0], filter, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get cumulative flow", err)
			return
		}

		web.Success(w, http.StatusOK, flow, nil)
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
//	@Param			label		query		string	false	"only items with this label, ignoring case"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CreatedResolved}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/created-resolved [get]
func (s *Service) handleGetProjectCreatedResolved() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter, ok := s.reportFilter(w, r)
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetCreatedResolved(r.Context(), ids[0], filter, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get created resolved", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReleaseBurnup}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/burnup [get]
func (s *Service) handleGetProjectReleaseBurnup() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetReleaseBurnup(r.Context(), ids[0], ids[1], offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get release burnup", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
	}
}

// handleGetProjectForecast says how likely work is to be finished
//
//	@Summary		Get Project Forecast
//	@Description	get how many work items are likely to be finished by a date, or when a number of items are, at 50, 70,
//	@Description	85 and 95% confidence. 10,000 futures are played out by drawing days at random from the last 30, 90 or
//	@Description	180, each with the items that were delivered on it, starting tomorrow. Without a date or items it is
//	@Description	for the open items. There are no levels when fewer than 5 items were delivered.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			days		query		int		false	"how far back to look, 30, 90 (default) or 180"
//	@Param			typeId		query		string	false	"only items of this type"
//	@Param			label		query		string	false	"only items with this label, ignoring case"
//	@Param			date		query		string	false	"how many are finished by this day, YYYY-MM-DD, after today and up to 730 days ahead"
//	@Param			items		query		int		false	"when this many are finished, 1 to 10000"
//	@Param			releaseId	query		string	false	"when the open items of this release are finished"
//	@Param			offset		query		int		false	"minutes the viewer's days are ahead of UTC"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Forecast}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/forecast [get]
func (s *Service) handleGetProjectForecast() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		filter, ok := s.reportFilter(w, r)
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}
		items, ok := s.queryNumber(w, r, "items", 0, func(value int) bool {
			return value >= 1 && value <= thunderdome.ForecastMaxItems
		})
		if !ok {
			return
		}
		input := thunderdome.ForecastInput{
			ReportFilter: filter, Items: items, OffsetMinutes: offset,
			Date: r.URL.Query().Get("date"), ReleaseID: r.URL.Query().Get("releaseId"),
		}
		if err := validate.Var(input.ReleaseID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if _, err := time.Parse(time.DateOnly, input.Date); input.Date != "" && err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid date"))
			return
		}

		forecast, err := s.WorkItemDataSvc.GetForecast(r.Context(), ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get forecast", err)
			return
		}

		web.Success(w, http.StatusOK, forecast, nil)
	}
}

// handleGetProjectTechDebt shows how much of a project's work is tech debt
//
//	@Summary		Get Project Tech Debt Report
//	@Description	get how much of the delivered work and of the open backlog is flagged as tech debt, for each of the
//	@Description	last 3, 6 or 12 months and for each of the latest completed sprints, with the age of the open debt and
//	@Description	the oldest open items. Which work is debt is as it is flagged now, except that the open debt of a past
//	@Description	month only counts from when it was flagged.
//	@Tags			report
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			months		query		int		false	"how far back to look, 3, 6 (default) or 12"
//	@Param			offset		query		int		false	"minutes the viewer's months are ahead of UTC"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TechDebtReport}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/tech-debt [get]
func (s *Service) handleGetProjectTechDebt() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		months, ok := s.queryNumber(w, r, "months", 6, func(value int) bool {
			return slices.Contains(thunderdome.TechDebtPeriods, value)
		})
		if !ok {
			return
		}
		offset, ok := s.queryOffset(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetTechDebtReport(r.Context(), ids[0],
			thunderdome.TechDebtReportFilter{Months: months, OffsetMinutes: offset})
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get tech debt report", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
	}
}
