package availabilityapi

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// availabilityFailure writes the response matching an availability data service error, logging unexpected ones
func (s *Service) availabilityFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrAvailabilityInvalid), errors.Is(err, thunderdome.ErrTimeOffInvalid),
		errors.Is(err, thunderdome.ErrHolidayInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrAvailabilityNotTeamMember), errors.Is(err, thunderdome.ErrTimeOffNotFound),
		errors.Is(err, thunderdome.ErrHolidayNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("team_id", r.PathValue("teamId")), zap.String("user_id", r.PathValue("userId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// canChangeAvailability reports whether the requester may change this team member's availability and time off: their
// own, or anyone's as an admin of the team, its department or organization
func canChangeAvailability(r *http.Request, memberID string) bool {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	roles, _ := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)

	if userID == memberID || userType == thunderdome.AdminUserType {
		return true
	}

	return roles != nil && (isAdminRole(roles.TeamRole) || isAdminRole(roles.DepartmentRole) ||
		isAdminRole(roles.OrganizationRole))
}

func isAdminRole(role *string) bool { return web.IsAdminRole(role) }

// forbidAvailability answers a request to change somebody else's availability by someone who isn't a team admin
func (s *Service) forbidAvailability(w http.ResponseWriter, r *http.Request) {
	web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_ADMIN"))
}

// handleGetTeamAvailability gets when the members of a team work
//
//	@Summary		Get Team Availability
//	@Description	get the working days and focus factor of each member of the team, which feed the capacity of sprints
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.TeamMemberAvailability}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/availability [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/availability [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/availability [get]
func (s *Service) handleGetTeamAvailability() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}

		members, err := s.AvailabilityDataSvc.ListTeamAvailability(r.Context(), ids[0])
		if err != nil {
			s.availabilityFailure(w, r, "get team availability", err)
			return
		}

		web.Success(w, http.StatusOK, members, nil)
	}
}

// handleTeamAvailabilitySet sets when a member of a team works
//
//	@Summary		Set Team Member Availability
//	@Description	set the working days and focus factor of a member of the team. Members set their own, team admins anyone's.
//	@Description	A premium feature.
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string						true	"the team ID"
//	@Param			userId			path		string						true	"the member's user ID"
//	@Param			availability	body		thunderdome.Availability	true	"working days, 0 for Sunday to 6, and focus percent"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/users/{userId}/availability [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/users/{userId}/availability [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/availability [put]
func (s *Service) handleTeamAvailabilitySet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "userId")
		if !ok {
			return
		}
		if !canChangeAvailability(r, ids[1]) {
			s.forbidAvailability(w, r)
			return
		}
		var input thunderdome.Availability
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			s.availabilityFailure(w, r, "validate availability", err)
			return
		}

		if err := s.AvailabilityDataSvc.SetTeamMemberAvailability(r.Context(), ids[0], ids[1], input); err != nil {
			s.availabilityFailure(w, r, "set availability", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetTeamTimeOff gets the time off of a team's members
//
//	@Summary		Get Team Time Off
//	@Description	get the dates the members of the team are away, soonest first. Only dates are kept, not reasons.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Param			from	query		string	false	"leave out time off that ends before this date, YYYY-MM-DD"
//	@Param			to		query		string	false	"leave out time off that starts after this date, YYYY-MM-DD"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.TimeOff}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/time-off [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/time-off [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/time-off [get]
func (s *Service) handleGetTeamTimeOff() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		query := r.URL.Query()
		for _, date := range []string{query.Get("from"), query.Get("to")} {
			if date != "" && validate.Var(date, "datetime=2006-01-02") != nil {
				s.availabilityFailure(w, r, "get team time off", thunderdome.ErrTimeOffInvalid)
				return
			}
		}

		list, err := s.AvailabilityDataSvc.ListTeamTimeOff(r.Context(), ids[0], query.Get("from"), query.Get("to"))
		if err != nil {
			s.availabilityFailure(w, r, "get team time off", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleTeamTimeOffCreate records time off for a member of a team
//
//	@Summary		Create Team Member Time Off
//	@Description	record the dates a member of the team is away. Members record their own, team admins anyone's.
//	@Description	A premium feature.
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string						true	"the team ID"
//	@Param			userId	path		string						true	"the member's user ID"
//	@Param			timeOff	body		thunderdome.TimeOffInput	true	"first and last day away, YYYY-MM-DD"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/users/{userId}/time-off [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/users/{userId}/time-off [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/time-off [post]
func (s *Service) handleTeamTimeOffCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "userId")
		if !ok {
			return
		}
		if !canChangeAvailability(r, ids[1]) {
			s.forbidAvailability(w, r)
			return
		}
		var input thunderdome.TimeOffInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			s.availabilityFailure(w, r, "validate time off", err)
			return
		}

		id, err := s.AvailabilityDataSvc.CreateTeamTimeOff(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.availabilityFailure(w, r, "create time off", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleTeamTimeOffDelete removes time off of a member of a team
//
//	@Summary		Delete Team Member Time Off
//	@Description	remove time off of a member of the team. Members remove their own, team admins anyone's.
//	@Tags			team
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			timeOffId	path		string	true	"the time off ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/time-off/{timeOffId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/time-off/{timeOffId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/time-off/{timeOffId} [delete]
func (s *Service) handleTeamTimeOffDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "timeOffId")
		if !ok {
			return
		}

		owner, err := s.AvailabilityDataSvc.TeamTimeOffUser(r.Context(), ids[0], ids[1])
		if err != nil {
			s.availabilityFailure(w, r, "get time off", err)
			return
		}
		if !canChangeAvailability(r, owner) {
			s.forbidAvailability(w, r)
			return
		}
		if err := s.AvailabilityDataSvc.DeleteTeamTimeOff(r.Context(), ids[0], ids[1]); err != nil {
			s.availabilityFailure(w, r, "delete time off", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// holidayScope gives where the holidays of a request are set, from the IDs in its path
func holidayScope(r *http.Request, level string) availability.Scope {
	switch level {
	case "team":
		return availability.Scope{TeamID: r.PathValue("teamId")}
	case "department":
		return availability.Scope{DepartmentID: r.PathValue("departmentId")}
	}

	return availability.Scope{OrganizationID: r.PathValue("orgId")}
}

// holidayIDName is the path value that holds the ID of what a level of holidays belongs to
func holidayIDName(level string) string {
	switch level {
	case "team":
		return "teamId"
	case "department":
		return "departmentId"
	}

	return "orgId"
}

// serveHolidays gets the holidays that apply to a team, department or organization
func (s *Service) serveHolidays(level string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, holidayIDName(level)); !ok {
			return
		}

		list, err := s.AvailabilityDataSvc.ListHolidays(r.Context(), holidayScope(r, level))
		if err != nil {
			s.availabilityFailure(w, r, "get holidays", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// serveHolidayCreate adds a holiday to a team, department or organization
func (s *Service) serveHolidayCreate(level string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, holidayIDName(level)); !ok {
			return
		}
		var input thunderdome.HolidayInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			s.availabilityFailure(w, r, "validate holiday", err)
			return
		}

		holiday, err := s.AvailabilityDataSvc.CreateHoliday(r.Context(), holidayScope(r, level), input)
		if err != nil {
			s.availabilityFailure(w, r, "create holiday", err)
			return
		}

		web.Success(w, http.StatusOK, holiday, nil)
	}
}

// serveHolidayDelete removes a holiday from a team, department or organization
func (s *Service) serveHolidayDelete(level string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, holidayIDName(level), "holidayId")
		if !ok {
			return
		}

		if err := s.AvailabilityDataSvc.DeleteHoliday(r.Context(), holidayScope(r, level), ids[1]); err != nil {
			s.availabilityFailure(w, r, "delete holiday", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetTeamHolidays gets the holidays of a team
//
//	@Summary		Get Team Holidays
//	@Description	get the days off that apply to the team, those set for it and for its department and organization.
//	@Description	They reduce the capacity of sprints they fall in. Soonest first.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.Holiday}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/holidays [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/holidays [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/holidays [get]
func (s *Service) handleGetTeamHolidays() http.HandlerFunc { return s.serveHolidays("team") }

// handleTeamHolidayCreate adds a holiday to a team
//
//	@Summary		Create Team Holiday
//	@Description	add a day off for everyone in the team. A premium feature for team admins.
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string						true	"the team ID"
//	@Param			holiday	body		thunderdome.HolidayInput	true	"the holiday's name and date, YYYY-MM-DD"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Holiday}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/holidays [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/holidays [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/holidays [post]
func (s *Service) handleTeamHolidayCreate() http.HandlerFunc { return s.serveHolidayCreate("team") }

// handleTeamHolidayDelete removes a holiday from a team
//
//	@Summary		Delete Team Holiday
//	@Description	remove a day off set for the team. Those it inherits are removed where they were set.
//	@Tags			team
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			holidayId	path		string	true	"the holiday ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/holidays/{holidayId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/holidays/{holidayId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/holidays/{holidayId} [delete]
func (s *Service) handleTeamHolidayDelete() http.HandlerFunc { return s.serveHolidayDelete("team") }

// handleGetDepartmentHolidays gets the holidays of a department
//
//	@Summary		Get Department Holidays
//	@Description	get the days off that apply to the department, those set for it and for its organization
//	@Tags			department
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Holiday}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/holidays [get]
func (s *Service) handleGetDepartmentHolidays() http.HandlerFunc {
	return s.serveHolidays("department")
}

// handleDepartmentHolidayCreate adds a holiday to a department
//
//	@Summary		Create Department Holiday
//	@Description	add a day off for every team in the department. A premium feature for department admins.
//	@Tags			department
//	@Accept			json
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			holiday			body		thunderdome.HolidayInput	true	"the holiday's name and date, YYYY-MM-DD"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.Holiday}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/holidays [post]
func (s *Service) handleDepartmentHolidayCreate() http.HandlerFunc {
	return s.serveHolidayCreate("department")
}

// handleDepartmentHolidayDelete removes a holiday from a department
//
//	@Summary		Delete Department Holiday
//	@Description	remove a day off set for the department
//	@Tags			department
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			holidayId		path		string	true	"the holiday ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/holidays/{holidayId} [delete]
func (s *Service) handleDepartmentHolidayDelete() http.HandlerFunc {
	return s.serveHolidayDelete("department")
}

// handleGetOrganizationHolidays gets the holidays of an organization
//
//	@Summary		Get Organization Holidays
//	@Description	get the days off set for the organization, which apply to all of its departments and teams
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.Holiday}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/holidays [get]
func (s *Service) handleGetOrganizationHolidays() http.HandlerFunc {
	return s.serveHolidays("organization")
}

// handleOrganizationHolidayCreate adds a holiday to an organization
//
//	@Summary		Create Organization Holiday
//	@Description	add a day off for every team in the organization. A premium feature for organization admins.
//	@Tags			organization
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string						true	"the organization ID"
//	@Param			holiday	body		thunderdome.HolidayInput	true	"the holiday's name and date, YYYY-MM-DD"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Holiday}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/holidays [post]
func (s *Service) handleOrganizationHolidayCreate() http.HandlerFunc {
	return s.serveHolidayCreate("organization")
}

// handleOrganizationHolidayDelete removes a holiday from an organization
//
//	@Summary		Delete Organization Holiday
//	@Description	remove a day off set for the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			holidayId	path		string	true	"the holiday ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/holidays/{holidayId} [delete]
func (s *Service) handleOrganizationHolidayDelete() http.HandlerFunc {
	return s.serveHolidayDelete("organization")
}
