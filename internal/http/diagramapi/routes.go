package diagramapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/diagramlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type guard = func(http.HandlerFunc) http.HandlerFunc

// ProjectGuards check requests of a project's diagrams: those who work in it, its admins, and those who can only read
type ProjectGuards struct {
	User, Admin, Reader guard
}

// guards are who may make each kind of request of an owner's diagrams
type guards struct {
	// reader is who may only look, user who may draw, and admin who sees to what the owner keeps
	reader, user, admin guard
	// own guards deleting and moving, which the handler may narrow further
	own guard
	// labels guards renaming and deleting labels, which any member does where there are no projects' rules
	labels guard
	// watch and draw guard the live connection, whose checks are asked again and again, so they tell no one of changes
	watch, draw guard
}

// RegisterRoutes adds the diagrams of organizations, departments and teams (on each of their paths), and of projects
// when the instance has them. Everyone who works in the owner reads and draws its diagrams. project may be nil where
// the instance has no projects.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, project *ProjectGuards) {
	member := func(check guard) guard {
		return func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(check(h)) }
	}
	owned := func(user guard, admin guard) guards {
		return guards{reader: user, user: user, admin: admin, own: user, labels: user, watch: user, draw: user}
	}

	register := func(path string, pathName string, g guards) {
		s.register(router, prefix+path, pathName, g)
	}
	register("/api/organizations/{orgId}", "orgId", owned(member(s.Guard.OrgUserOnly), member(s.Guard.OrgAdminOnly)))
	register("/api/organizations/{orgId}/departments/{departmentId}", "departmentId",
		owned(member(s.Guard.DepartmentUserOnly), member(s.Guard.DepartmentAdminOnly)))
	team := owned(member(s.Guard.TeamUserOnly), member(func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h))
	}))
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		register(teamPath, "teamId", team)
	}

	if project != nil {
		path := "/api/projects/{projectId}"
		register(path, "projectId",
			guards{
				reader: project.Reader, user: project.User, admin: project.Admin, own: project.Admin, labels: project.Admin,
				watch: member(s.Guard.ProjectReaderOnly), draw: member(s.Guard.ProjectUserOnly),
			})
		// the address moves were made at before diagrams had other owners
		router.Handle("PUT "+prefix+path+"/diagrams/{diagramId}/project",
			project.Admin(s.handleDiagramMove("projectId")))
		itemDiagrams := prefix + path + "/items/{itemId}/diagrams"
		router.Handle("GET "+itemDiagrams, project.User(s.handleGetItemDiagrams()))
		router.Handle("PUT "+itemDiagrams+"/{diagramId}", project.User(s.handleItemDiagramAttach()))
		router.Handle("DELETE "+itemDiagrams+"/{diagramId}", project.User(s.handleItemDiagramDetach()))
	}

	// a wiki page names a diagram by its ID alone, so that it is found wherever the diagram is moved to
	router.Handle("GET "+prefix+"/api/diagrams/{diagramId}/location", s.Guard.UserOnly(s.handleGetDiagramLocation()))
	router.Handle("GET "+prefix+"/api/diagrams/{diagramId}/versions/{version}",
		s.Guard.UserOnly(s.handleGetViewableDiagramVersion()))
	if s.PublicLinks {
		shared := prefix + "/api/shared/diagrams/{token}"
		router.Handle("GET "+shared, s.handleGetSharedDiagram())
		router.Handle("GET "+shared+"/files/{fileId}", s.handleGetSharedDiagramFile())
	}
}

// exists reports whether the request's diagram is one of its owner's
func (s *Service) exists(pathName string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		_, err := s.DiagramDataSvc.GetDiagram(r.Context(), ownerScope(pathName, r.PathValue(pathName)),
			r.PathValue("diagramId"))

		return err == nil
	}
}

// register adds an owner's routes, path being the owner's and pathName the part of it holding its ID
func (s *Service) register(router *http.ServeMux, path string, pathName string, g guards) {
	user, admin, reader := g.user, g.admin, g.reader
	diagrams := path + "/diagrams"
	diagram := diagrams + "/{diagramId}"

	router.Handle("GET "+diagrams, user(s.handleGetDiagrams(pathName)))
	router.Handle("POST "+diagrams, user(s.handleDiagramCreate(pathName)))
	router.Handle("GET "+diagram, user(s.handleGetDiagram(pathName)))
	router.Handle("PUT "+diagram, user(s.handleDiagramUpdate(pathName)))
	router.Handle("DELETE "+diagram, g.own(s.handleDiagramDelete(pathName)))
	router.Handle("PUT "+diagram+"/details", user(s.handleDiagramDetails(pathName)))

	// a public link is made and taken away by the owner's admins, and read by anyone with it
	router.Handle("GET "+diagram+"/share", admin(s.handleGetDiagramShare(pathName)))
	router.Handle("POST "+diagram+"/share", admin(s.handleDiagramShareCreate(pathName)))
	router.Handle("DELETE "+diagram+"/share", admin(s.handleDiagramShareDelete(pathName)))

	templates := path + "/diagram-templates"
	router.Handle("GET "+templates, user(s.handleGetDiagramTemplates(pathName)))
	router.Handle("POST "+templates, admin(s.handleDiagramTemplateCreate(pathName)))
	router.Handle("PUT "+templates+"/{templateId}", admin(s.handleDiagramTemplateRename(pathName)))
	router.Handle("DELETE "+templates+"/{templateId}", admin(s.handleDiagramTemplateDelete(pathName)))

	labels := path + "/diagram-labels"
	router.Handle("GET "+labels, user(s.handleGetDiagramLabels(pathName)))
	router.Handle("POST "+labels, user(s.handleDiagramLabelCreate(pathName)))
	router.Handle("PUT "+labels+"/{labelId}", g.labels(s.handleDiagramLabelUpdate(pathName)))
	router.Handle("DELETE "+labels+"/{labelId}", g.labels(s.handleDiagramLabelDelete(pathName)))

	router.Handle("POST "+path+"/diagram-spec", user(s.handleDiagramSpecCreate(pathName)))
	router.Handle("POST "+path+"/diagram-sql", user(s.handleDiagramSQLCreate(pathName)))
	router.Handle("POST "+path+"/diagram-sql/tables", user(s.handleDiagramSQLTables(pathName)))
	router.Handle("POST "+path+"/diagram-import", user(s.handleDiagramImport(pathName)))
	router.Handle("POST "+path+"/diagram-mermaid", user(s.handleDiagramMermaidCreate(pathName)))
	router.Handle("POST "+path+"/diagram-drawio", user(s.handleDiagramDrawio(pathName)))
	router.Handle("POST "+diagram+"/sql", user(s.handleDiagramSQLMerge(pathName)))
	router.Handle("GET "+diagram+"/sql", user(s.handleDiagramSQLExport(pathName)))
	router.Handle("POST "+diagram+"/arrange", user(s.handleDiagramArrange(pathName)))
	router.Handle("POST "+diagram+"/mermaid", user(s.handleDiagramMermaidMerge(pathName)))

	router.Handle("GET "+diagram+"/versions", user(s.handleGetDiagramVersions(pathName)))
	router.Handle("POST "+diagram+"/versions", user(s.handleDiagramPublish(pathName)))
	version := diagram + "/versions/{version}"
	router.Handle("GET "+version, user(s.handleGetDiagramVersion(pathName)))
	router.Handle("POST "+version+"/restore", user(s.handleDiagramVersionRestore(pathName)))
	router.Handle("GET "+version+"/approvals", user(s.handleGetDiagramApproval(pathName)))
	router.Handle("PUT "+version+"/approval-rule", user(s.handleDiagramApprovalRule(pathName)))
	router.Handle("POST "+version+"/approvals", user(s.handleDiagramApprovalRequest(pathName)))
	router.Handle("DELETE "+version+"/approvals/{userId}", user(s.handleDiagramApproverRemove(pathName)))
	// those who can only read may be asked too
	router.Handle("PUT "+version+"/decision", reader(s.handleDiagramDecision(pathName)))

	comments := diagram + "/comments"
	router.Handle("GET "+comments, user(s.handleGetDiagramComments(pathName)))
	router.Handle("POST "+comments, user(s.handleDiagramCommentCreate(pathName)))
	router.Handle("PUT "+comments+"/{commentId}", user(s.handleDiagramCommentUpdate(pathName)))
	router.Handle("DELETE "+comments+"/{commentId}", user(s.handleDiagramCommentDelete(pathName)))
	router.Handle("PUT "+comments+"/{commentId}/resolved", user(s.handleDiagramCommentResolve(pathName)))
	router.Handle("POST "+comments+"/{commentId}/reactions", user(s.handleDiagramCommentReactionAdd(pathName)))
	router.Handle("DELETE "+comments+"/{commentId}/reactions/{reactionId}",
		user(s.handleDiagramCommentReactionDelete(pathName)))

	router.Handle("GET "+diagram+"/favorite", user(s.handleGetDiagramFavorite(pathName)))
	router.Handle("PUT "+diagram+"/favorite", reader(s.handleDiagramFavorite(pathName, true)))
	router.Handle("DELETE "+diagram+"/favorite", reader(s.handleDiagramFavorite(pathName, false)))
	router.Handle("GET "+diagram+"/watch", user(s.handleGetDiagramWatch(pathName)))
	// viewers can watch, as that changes nothing of the owner's
	router.Handle("PUT "+diagram+"/watch", reader(s.handleDiagramWatch(pathName, true)))
	router.Handle("DELETE "+diagram+"/watch", reader(s.handleDiagramWatch(pathName, false)))

	router.Handle("GET "+diagram+"/history", user(s.handleGetDiagramHistory(pathName)))
	router.Handle("GET "+diagram+"/history/{entryId}", user(s.handleGetDiagramHistoryEntry(pathName)))
	router.Handle("POST "+diagram+"/history/{entryId}/restore", user(s.handleDiagramHistoryRestore(pathName)))

	router.Handle("POST "+diagram+"/clone", user(s.handleDiagramClone(pathName)))
	router.Handle("POST "+diagram+"/move", g.own(s.handleDiagramMove(pathName)))
	if s.Owners != nil {
		router.Handle("GET "+path+"/diagram-targets", user(s.handleDiagramTargets(pathName)))
	}

	// a project's images are uploaded and read as its others are
	if pathName != "projectId" {
		// kept apart from any one diagram, as one being imported has its pictures before it exists
		files := path + "/diagram-files/images"
		if s.Images != nil {
			if s.ImageUploads {
				router.Handle("POST "+files, user(s.handleDiagramImageUpload(pathName)))
			}
			router.Handle("GET "+files+"/{imageId}", web.WithImageNotice(user(s.handleGetDiagramImage(pathName))))
		}
		if s.Owners != nil {
			router.Handle("GET "+diagram+"/mentionable", user(s.handleDiagramMentionable(pathName)))
		}
	}

	// those with a diagram open see one another, who may is checked as they connect
	if live, ok := s.DiagramLive.(Live); ok {
		router.Handle("GET "+diagram+"/live", live.ServeWs(diagramlive.Access{
			Read: g.watch, Write: g.draw, Exists: s.exists(pathName),
		}))
	}
}
