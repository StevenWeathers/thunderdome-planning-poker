package reportapi

import "net/http"

// RegisterRoutes adds the routes of a project's reports, wrapped as the other project routes are
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string,
	projectUser func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/burndown", projectUser(s.handleGetProjectSprintBurndown()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/velocity", projectUser(s.handleGetProjectVelocity()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/cycle-time", projectUser(s.handleGetProjectCycleTime()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/card-ages", projectUser(s.handleGetProjectCardAges()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/cumulative-flow", projectUser(s.handleGetProjectCumulativeFlow()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/created-resolved", projectUser(s.handleGetProjectCreatedResolved()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/tech-debt", projectUser(s.handleGetProjectTechDebt()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/forecast", projectUser(s.handleGetProjectForecast()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/burnup", projectUser(s.handleGetProjectReleaseBurnup()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/timesheet", projectUser(s.handleGetProjectTimesheet()))
}
