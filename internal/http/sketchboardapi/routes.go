package sketchboardapi

import "net/http"

type guard func(http.HandlerFunc) http.HandlerFunc

// RegisterRoutes adds the sketchboards of organizations, departments and teams (on each of their paths), and of
// projects when the instance has them. Everyone who works in the owner reads and draws on them, a project's viewers only
// read.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, projects bool) {
	register := func(path string, pathName string, read guard, write guard) {
		router.Handle("GET "+path, read(s.handleList(pathName)))
		router.Handle("POST "+path, write(s.handleCreate(pathName)))
		router.Handle("GET "+path+"/{sketchboardId}", read(s.handleGet(pathName)))
		router.Handle("PUT "+path+"/{sketchboardId}", write(s.handleUpdate(pathName)))
		router.Handle("DELETE "+path+"/{sketchboardId}", write(s.handleDelete(pathName)))
		router.Handle("PATCH "+path+"/{sketchboardId}/elements", write(s.handleSaveElements(pathName)))
	}

	member := func(check guard) guard {
		return func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(check(h)) }
	}
	organization := member(s.Guard.OrgUserOnly)
	register(prefix+"/api/organizations/{orgId}/sketchboards", "orgId", organization, organization)
	department := member(s.Guard.DepartmentUserOnly)
	register(prefix+"/api/organizations/{orgId}/departments/{departmentId}/sketchboards", "departmentId",
		department, department)
	team := member(s.Guard.TeamUserOnly)
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		register(prefix+teamPath+"/sketchboards", "teamId", team, team)
	}
	if projects {
		register(prefix+"/api/projects/{projectId}/sketchboards", "projectId",
			member(s.Guard.ProjectReaderOnly), member(s.Guard.ProjectUserOnly))
	}
}
