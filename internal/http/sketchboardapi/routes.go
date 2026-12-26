package sketchboardapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type guard func(http.HandlerFunc) http.HandlerFunc

// exists reports whether the request's sketchboard is one of its owner's
func (s *Service) exists(pathName string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		ownerID, id := r.PathValue(pathName), r.PathValue("sketchboardId")
		owner := ownerScope(pathName, ownerID)
		_, err := s.SketchboardDataSvc.GetSketchboard(r.Context(), owner, id, 1)

		return err == nil
	}
}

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
		router.Handle("PUT "+path+"/{sketchboardId}/background", write(s.handleBackground(pathName)))
		router.Handle("PATCH "+path+"/{sketchboardId}/elements", write(s.handleSaveElements(pathName)))
		router.Handle("GET "+path+"/{sketchboardId}/link-targets", write(s.handleLinkTargets(pathName)))
		s.registerShare(router, path, pathName, write)
		s.registerHistory(router, path, pathName, read, write)
		s.registerDiscussion(router, path, pathName, read, write)
		s.registerApproval(router, path, pathName, read, write)
		s.registerOrganizing(router, strings.TrimSuffix(path, "/sketchboards"), pathName, read, write)
		if s.Images != nil {
			if s.ImageUploads {
				router.Handle("POST "+path+"/{sketchboardId}/images", write(s.handleImageUpload(pathName)))
			}
			router.Handle("GET "+path+"/{sketchboardId}/images/{imageId}",
				web.WithImageNotice(read(s.handleGetImage(pathName))))
		}
		if s.Live != nil {
			// those with a board open see one another, who may is checked as they connect
			router.Handle("GET "+path+"/{sketchboardId}/live", s.Live.ServeWs(sketchboardlive.Access{
				Read: read, Write: write, Exists: s.exists(pathName),
			}))
		}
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
	router.Handle("GET "+prefix+"/api/sketchboards/{sketchboardId}/location", s.Guard.UserOnly(s.handleLocation()))
	s.registerShared(router, prefix, projects)
	if projects {
		register(prefix+"/api/projects/{projectId}/sketchboards", "projectId",
			member(s.Guard.ProjectReaderOnly), member(s.Guard.ProjectUserOnly))
		s.registerItems(router, prefix+"/api/projects/{projectId}",
			member(s.Guard.ProjectReaderOnly), member(s.Guard.ProjectUserOnly))
	}
}
