package availabilityapi

import (
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// serveWorkload responds with the work planned across the projects of the owner in the path. Like the project lists
// it reads, it is limited to what the session user can open, which is everything for a global admin.
func (s *Service) serveWorkload(w http.ResponseWriter, r *http.Request, pathName string,
	owner func(id string) thunderdome.ProjectOwnerFilter,
) {
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return
	}

	query := r.URL.Query()
	period, err := thunderdome.NewWorkloadRange(query.Get("from"), query.Get("to"), query.Get("unit"),
		query.Get("granularity"), time.Now().UTC())
	if err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get workload", err)
		return
	}

	viewerID, _ := r.Context().Value(web.ContextKeyUserID).(string)
	if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		viewerID = ""
	}

	workload, err := s.WorkItemDataSvc.GetWorkload(r.Context(), owner(ids[0]), viewerID, period)
	if err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get workload", err)
		return
	}

	web.Success(w, http.StatusOK, workload, nil)
}

// handleGetOrganizationWorkload gets the work planned across an organization's projects
//
//	@Summary		Get Organization Workload
//	@Description	get the open work of the organization's projects spread over the periods of a date range, a row for each
//	@Description	project and a total, with the capacity of their sprints to set it against. Archived projects, and done and
//	@Description	archived items, are left out. Items without dates are unscheduled. A premium feature for organization
//	@Description	admins.
//	@Tags			project
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			from		query		string	false	"first day, YYYY-MM-DD, the start of this week by default"
//	@Param			to			query		string	false	"last day, YYYY-MM-DD, four weeks after the first by default"
//	@Param			unit		query		string	false	"hours (default), points or count"
//	@Param			granularity	query		string	false	"day, week (default) or month"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Workload}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/workload [get]
func (s *Service) handleGetOrganizationWorkload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.serveWorkload(w, r, "orgId", organizationOwner) }
}

// handleGetDepartmentWorkload gets the work planned across a department's projects
//
//	@Summary		Get Department Workload
//	@Description	get the open work of the department's projects, see Get Organization Workload
//	@Tags			project
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			from			query		string	false	"first day, YYYY-MM-DD, the start of this week by default"
//	@Param			to				query		string	false	"last day, YYYY-MM-DD, four weeks after the first by default"
//	@Param			unit			query		string	false	"hours (default), points or count"
//	@Param			granularity		query		string	false	"day, week (default) or month"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Workload}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/workload [get]
func (s *Service) handleGetDepartmentWorkload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.serveWorkload(w, r, "departmentId", departmentOwner) }
}

// handleGetTeamWorkload gets the work planned across the projects a team owns or takes part in
//
//	@Summary		Get Team Workload
//	@Description	get the open work of the team's projects, see Get Organization Workload
//	@Tags			project
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			from		query		string	false	"first day, YYYY-MM-DD, the start of this week by default"
//	@Param			to			query		string	false	"last day, YYYY-MM-DD, four weeks after the first by default"
//	@Param			unit		query		string	false	"hours (default), points or count"
//	@Param			granularity	query		string	false	"day, week (default) or month"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Workload}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/workload [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/workload [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/workload [get]
func (s *Service) handleGetTeamWorkload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.serveWorkload(w, r, "teamId", teamOwner) }
}
