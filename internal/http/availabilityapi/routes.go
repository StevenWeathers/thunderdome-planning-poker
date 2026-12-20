package availabilityapi

import "net/http"

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {

}

// RegisterOrganizationRoutes adds the routes of an organization's workload and holidays
func (s *Service) RegisterOrganizationRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/workload", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleGetOrganizationWorkload()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/holidays", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationHolidays())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/holidays", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationHolidayCreate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/holidays/{holidayId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationHolidayDelete())))
}

// RegisterDepartmentRoutes adds the routes of a department's workload and holidays
func (s *Service) RegisterDepartmentRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/workload", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleGetDepartmentWorkload()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentHolidays())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentHolidayCreate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/holidays/{holidayId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentHolidayDelete())))
}

// RegisterTeamRoutes adds the routes of a team's workload, availability, time off and holidays
func (s *Service) RegisterTeamRoutes(router *http.ServeMux, prefix string, teamPath string) {
	router.Handle("GET "+prefix+teamPath+"/workload", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleGetTeamWorkload())))))
	// Availability and time off feed the capacity of sprints. Reading stays open to the team so that what a
	// subscription made is still seen after it ends, changing is premium.
	router.Handle("GET "+prefix+teamPath+"/availability", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamAvailability())))
	router.Handle("PUT "+prefix+teamPath+"/users/{userId}/availability", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamAvailabilitySet()))))
	router.Handle("GET "+prefix+teamPath+"/time-off", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamTimeOff())))
	router.Handle("POST "+prefix+teamPath+"/users/{userId}/time-off", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamTimeOffCreate()))))
	router.Handle("DELETE "+prefix+teamPath+"/time-off/{timeOffId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamTimeOffDelete())))
	router.Handle("GET "+prefix+teamPath+"/holidays", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamHolidays())))
	router.Handle("POST "+prefix+teamPath+"/holidays", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHolidayCreate())))))
	router.Handle("DELETE "+prefix+teamPath+"/holidays/{holidayId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHolidayDelete()))))
}
