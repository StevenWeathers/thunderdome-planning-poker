package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ProjectUser lets in those who may work in a project, saying who else is looking when they change it
func (s *Service) ProjectUser(h http.HandlerFunc) http.HandlerFunc {
	return s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.DefinitionOverride(s.AnnounceChange(h))))
}

// ProjectAdmin lets in a project's admins
func (s *Service) ProjectAdmin(h http.HandlerFunc) http.HandlerFunc {
	return s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.AnnounceChange(h)))
}

// ProjectAdminAnyState lets in a project's admins, even when it is archived
func (s *Service) ProjectAdminAnyState(h http.HandlerFunc) http.HandlerFunc {
	return s.Guard.UserOnly(s.Guard.ProjectAdminOnlyAnyState(s.AnnounceChange(h)))
}

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	// storyboard(s)
	if s.Config.FeatureStoryboard {

		// Persona Templates
		router.Handle("GET "+prefix+"/api/admin/persona-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetAdminPersonaTemplates())))
		router.Handle("POST "+prefix+"/api/admin/persona-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminPersonaTemplateCreate())))
		router.Handle("PUT "+prefix+"/api/admin/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminPersonaTemplateUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminPersonaTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationPersonaTemplateCreate()))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationPersonaTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationPersonaTemplateDelete()))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamPersonaTemplates()))))
		router.Handle("POST "+prefix+"/api/teams/{teamId}/persona-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateCreate())))))
		router.Handle("PUT "+prefix+"/api/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateUpdate())))))
		router.Handle("DELETE "+prefix+"/api/teams/{teamId}/persona-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPersonaTemplateDelete())))))
		router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/persona-templates", s.Guard.UserOnly(s.handleGetStoryboardPersonaTemplates()))
	}

	if s.Config.FeatureProject {
		// Projects
		// Organization projects
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/projects", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationProjects())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/projects-in-trouble", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationProjectsInTrouble())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/projects", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectCreate())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/projects/{projectId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/projects/{projectId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectDelete())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/projects/{projectId}/archive", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectArchive())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/projects/{projectId}/archive", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectRestore())))

		// Department projects (nested under organization)
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentProjects())))
		router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectCreate())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectDelete())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectArchive())))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/projects/{projectId}/archive", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectRestore())))

		// Team projects
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			path := prefix + teamPath + "/projects"
			router.Handle("GET "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamProjects())))
			router.Handle("POST "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectCreate()))))
			router.Handle("PUT "+path+"/{projectId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectUpdate()))))
			router.Handle("DELETE "+path+"/{projectId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectDelete()))))
			router.Handle("PUT "+path+"/{projectId}/archive", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectArchive()))))
			router.Handle("DELETE "+path+"/{projectId}/archive", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectRestore()))))
			router.Handle("GET "+prefix+teamPath+"/project-templates", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamProjectTemplates())))
			router.Handle("PUT "+prefix+teamPath+"/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectTemplateUpdate())))))
			router.Handle("DELETE "+prefix+teamPath+"/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamProjectTemplateDelete()))))
		}

		// Project templates are saved from a project, kept by the organization, department or team that owns it. Using
		// and removing one is not a premium feature, so that what a subscription made stays after it ends.
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/project-templates", s.Guard.UserOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationProjectTemplates())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.OrgAdminOnly(s.handleOrganizationProjectTemplateDelete())))
		router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates", s.Guard.UserOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentProjectTemplates())))
		router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectTemplateUpdate()))))
		router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/project-templates/{templateId}", s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentProjectTemplateDelete())))

		// A shared roadmap is read by anyone with its link, the token being the secret
		router.Handle("GET "+prefix+"/api/shared/roadmaps/{token}", s.handleGetSharedRoadmap())

		// Roadmaps of an organization, department, team (on each of its paths) or project. Everyone who can see the
		// owner reads them, its admins change them.
		roadmapRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			write func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(s.handleGetRoadmaps(pathName)))
			router.Handle("POST "+path, write(s.handleRoadmapCreate(pathName)))
			router.Handle("GET "+path+"/{roadmapId}", read(s.handleGetRoadmap(pathName)))
			router.Handle("PUT "+path+"/{roadmapId}", write(s.announceRoadmapChange(s.handleRoadmapUpdate(pathName))))
			router.Handle("DELETE "+path+"/{roadmapId}", write(s.announceRoadmapChange(s.handleRoadmapDelete(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/items", read(s.handleGetRoadmapItems(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/items", write(s.announceRoadmapChange(s.handleRoadmapItemAdd(pathName))))
			router.Handle("PUT "+path+"/{roadmapId}/items/order", write(s.announceRoadmapChange(s.handleRoadmapItemsReorder(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/candidates", write(s.handleGetRoadmapCandidates(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/items/{roadmapItemId}", write(s.announceRoadmapChange(s.handleRoadmapItemRemove(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/watch", read(s.handleGetRoadmapWatch(pathName)))
			router.Handle("PUT "+path+"/{roadmapId}/watch", read(s.handleRoadmapWatch(pathName, true)))
			router.Handle("DELETE "+path+"/{roadmapId}/watch", read(s.handleRoadmapWatch(pathName, false)))
			router.Handle("GET "+path+"/{roadmapId}/events", read(s.handleGetRoadmapEvents(pathName)))
			router.Handle("GET "+path+"/{roadmapId}/updates", read(s.handleGetRoadmapUpdates(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/updates", write(s.announceRoadmapChange(s.handleRoadmapUpdatePost(pathName))))
			router.Handle("GET "+path+"/{roadmapId}/share", write(s.handleGetRoadmapShare(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/share", write(s.handleRoadmapShareCreate(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/share", write(s.handleRoadmapShareDelete(pathName)))
			router.Handle("GET "+path+"/{roadmapId}/views", read(s.handleGetRoadmapViews(pathName)))
			router.Handle("POST "+path+"/{roadmapId}/views", read(s.handleRoadmapViewCreate(pathName)))
			router.Handle("DELETE "+path+"/{roadmapId}/views/{viewId}", read(s.handleRoadmapViewDelete(pathName)))
		}
		roadmapRoutes(prefix+"/api/organizations/{orgId}/roadmaps", "orgId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) })
		roadmapRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/roadmaps", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) })
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			roadmapRoutes(prefix+teamPath+"/roadmaps", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.TeamUserOnly(h)) },
				func(h http.HandlerFunc) http.HandlerFunc {
					return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
				})
		}
		roadmapRoutes(prefix+"/api/projects/{projectId}/roadmaps", "projectId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.ProjectReaderOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.ProjectAdminOnly(h)) })

		// The service catalogs of an organization, department and team (on each of its paths). Everyone who can see the
		// owner reads them and its admins change them, which needs a subscription where the instance asks for one, as
		// using what a subscription made does not.
		catalogRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
			admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
		) {
			router.Handle("GET "+path, read(s.handleGetCatalogServices(pathName)))
			router.Handle("POST "+path, paid(s.handleCatalogServiceCreate(pathName)))
			router.Handle("GET "+path+"/{serviceId}", read(s.handleGetCatalogService(pathName)))
			router.Handle("PUT "+path+"/{serviceId}", paid(s.handleCatalogServiceUpdate(pathName)))
			router.Handle("DELETE "+path+"/{serviceId}", admin(s.handleCatalogServiceDelete(pathName)))
			router.Handle("GET "+path+"/{serviceId}/candidates/{kind}", admin(s.handleGetCatalogCandidates(pathName)))
			router.Handle("POST "+path+"/{serviceId}/related/{kind}", paid(s.handleCatalogRelatedAdd(pathName)))
			router.Handle("DELETE "+path+"/{serviceId}/related/{kind}/{targetId}", admin(s.handleCatalogRelatedRemove(pathName)))
		}
		catalogRoutes(prefix+"/api/organizations/{orgId}/services", "orgId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(h)))
			})
		catalogRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/services", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(h)))
			})
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			catalogRoutes(prefix+teamPath+"/services", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.TeamUserOnly(h)) },
				func(h http.HandlerFunc) http.HandlerFunc {
					return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
				},
				func(h http.HandlerFunc) http.HandlerFunc {
					return s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h))))
				})
		}
		router.Handle("GET "+prefix+"/api/projects/{projectId}/services",
			s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleGetProjectCatalogServices())))
		// reading everything a project holds works in either state, and tells nobody who looks at the project
		router.Handle("GET "+prefix+"/api/projects/{projectId}/export", s.Guard.UserOnly(s.Guard.ProjectAdminOnlyAnyState(s.handleProjectExport())))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/archive", s.ProjectAdminAnyState(s.handleProjectArchive()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/archive", s.ProjectAdminAnyState(s.handleProjectRestore()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}", s.ProjectUser(s.handleGetProjectByID()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/updates", s.ProjectUser(s.handleGetProjectUpdates()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/updates", s.ProjectAdmin(s.handleProjectUpdatePost()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/updates/{updateId}", s.ProjectAdmin(s.handleProjectUpdateDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/watch", s.ProjectUser(s.handleGetProjectWatch()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/watch", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectWatch(true))))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/watch", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectWatch(false))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/favorite", s.ProjectUser(s.handleGetProjectFavorite()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/favorite", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectFavorite(true))))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/favorite", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectFavorite(false))))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/estimation-scales", s.ProjectUser(s.handleGetProjectEstimationScales()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/retro-templates", s.ProjectUser(s.handleGetProjectRetroTemplates()))

		// Project teams
		router.Handle("GET "+prefix+"/api/projects/{projectId}/teams", s.ProjectUser(s.handleGetProjectTeams()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/available-teams", s.ProjectAdmin(s.handleGetAvailableProjectTeams()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/teams/{teamId}", s.ProjectAdmin(s.handleProjectAddTeam()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/teams/{teamId}", s.ProjectAdmin(s.handleProjectRemoveTeam()))
		// the lookups and workflow rules a project sets for itself, below those of its owner
		router.Handle("POST "+prefix+"/api/projects/{projectId}/project-templates", s.ProjectAdmin(s.handleProjectTemplateCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/project-templates/{templateId}", s.ProjectAdmin(s.handleProjectTemplateReplace()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/labels", s.ProjectUser(s.handleGetProjectLabels()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/labels", s.ProjectAdmin(s.handleProjectLabelCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/labels/{labelId}", s.ProjectAdmin(s.handleProjectLabelUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/labels/{labelId}", s.ProjectAdmin(s.handleProjectLabelDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/labels/{labelId}/merge", s.ProjectAdmin(s.handleProjectLabelMerge()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/board-limits", s.ProjectUser(s.handleGetBoardLimits()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/board-limits", s.ProjectAdmin(s.handleSetBoardLimits()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/board-settings", s.ProjectUser(s.handleGetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/board-settings", s.ProjectAdmin(s.handleSetBoardSettings()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards", s.ProjectUser(s.handleGetProjectBoards()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/boards", s.ProjectAdmin(s.handleProjectBoardCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}", s.ProjectUser(s.handleGetProjectBoard()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}", s.ProjectAdmin(s.handleProjectBoardUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/boards/{boardId}", s.ProjectAdmin(s.handleProjectBoardDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/boards/{boardId}/default", s.ProjectAdmin(s.handleProjectBoardDefault()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}/limits", s.ProjectUser(s.handleGetBoardLimits()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}/limits", s.ProjectAdmin(s.handleSetBoardLimits()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/boards/{boardId}/settings", s.ProjectUser(s.handleGetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/boards/{boardId}/settings", s.ProjectAdmin(s.handleSetBoardSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/features", s.ProjectAdmin(s.handleSetProjectFeatures()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/sprint-settings", s.ProjectAdmin(s.handleSetSprintSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/cycle-settings", s.ProjectAdmin(s.handleSetCycleSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/cooldown-settings", s.ProjectAdmin(s.handleSetCooldownSettings()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/appetite-settings", s.ProjectAdmin(s.handleSetAppetiteSettings()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/automation", s.ProjectUser(s.handleGetProjectAutomation()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/automation", s.ProjectAdmin(s.handleSetProjectAutomation()))
		// importing holds the person's token for a while, so API keys can't start one
		projectImport := func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(s.Guard.ProjectAdminOnly(h))))
		}
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports", projectImport(s.handleProjectImportStart()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports/file", projectImport(s.handleProjectImportFileStart()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/current", projectImport(s.handleProjectImportCurrent()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/{importId}", projectImport(s.handleProjectImportGet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/imports/{importId}", projectImport(s.handleProjectImportCancel()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/imports/{importId}/mapping", projectImport(s.handleProjectImportMappingGet()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/imports/{importId}/mapping", projectImport(s.handleProjectImportMappingSave()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/imports/{importId}/run", projectImport(s.handleProjectImportRun()))
		diagrams := prefix + "/api/projects/{projectId}/diagrams"
		// a diagram's public link is made and taken away by the project's admins, and read by anyone with it
		router.Handle("GET "+diagrams+"/{diagramId}/share", s.ProjectAdmin(s.handleGetProjectDiagramShare()))
		router.Handle("POST "+diagrams+"/{diagramId}/share", s.ProjectAdmin(s.handleProjectDiagramShareCreate()))
		router.Handle("DELETE "+diagrams+"/{diagramId}/share", s.ProjectAdmin(s.handleProjectDiagramShareDelete()))
		if s.Config.FeatureDiagramPublicLinks {
			shared := prefix + "/api/shared/diagrams/{token}"
			router.Handle("GET "+shared, s.handleGetSharedDiagram())
			router.Handle("GET "+shared+"/files/{fileId}", s.handleGetSharedDiagramFile())
		}
		templates := prefix + "/api/projects/{projectId}/diagram-templates"
		router.Handle("GET "+templates, s.ProjectUser(s.handleGetProjectDiagramTemplates()))
		router.Handle("POST "+templates, s.ProjectAdmin(s.handleProjectDiagramTemplateCreate()))
		router.Handle("PUT "+templates+"/{templateId}", s.ProjectAdmin(s.handleProjectDiagramTemplateRename()))
		router.Handle("DELETE "+templates+"/{templateId}", s.ProjectAdmin(s.handleProjectDiagramTemplateDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagram-spec",
			s.ProjectUser(s.handleProjectDiagramSpecCreate()))
		diagramSQL := prefix + "/api/projects/{projectId}/diagram-sql"
		router.Handle("POST "+diagramSQL, s.ProjectUser(s.handleProjectDiagramSQLCreate()))
		router.Handle("POST "+diagramSQL+"/tables", s.ProjectUser(s.handleProjectDiagramSQLTables()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagrams/{diagramId}/sql",
			s.ProjectUser(s.handleProjectDiagramSQLMerge()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/diagrams/{diagramId}/sql",
			s.ProjectUser(s.handleProjectDiagramSQLExport()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagrams/{diagramId}/arrange",
			s.ProjectUser(s.handleProjectDiagramArrange()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagram-import", s.ProjectUser(s.handleProjectDiagramImport()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagram-mermaid",
			s.ProjectUser(s.handleProjectDiagramMermaidCreate()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/diagrams/{diagramId}/mermaid",
			s.ProjectUser(s.handleProjectDiagramMermaidMerge()))
		router.Handle("GET "+diagrams, s.ProjectUser(s.handleGetProjectDiagrams()))
		router.Handle("POST "+diagrams, s.ProjectUser(s.handleProjectDiagramCreate()))
		router.Handle("GET "+diagrams+"/{diagramId}", s.ProjectUser(s.handleGetProjectDiagram()))
		router.Handle("PUT "+diagrams+"/{diagramId}", s.ProjectUser(s.handleProjectDiagramUpdate()))
		router.Handle("DELETE "+diagrams+"/{diagramId}", s.ProjectAdmin(s.handleProjectDiagramDelete()))
		router.Handle("GET "+diagrams+"/{diagramId}/versions", s.ProjectUser(s.handleGetProjectDiagramVersions()))
		router.Handle("POST "+diagrams+"/{diagramId}/versions", s.ProjectUser(s.handleProjectDiagramPublish()))
		router.Handle("GET "+diagrams+"/{diagramId}/versions/{version}", s.ProjectUser(s.handleGetProjectDiagramVersion()))
		router.Handle("POST "+diagrams+"/{diagramId}/versions/{version}/restore",
			s.ProjectUser(s.handleProjectDiagramVersionRestore()))
		router.Handle("PUT "+diagrams+"/{diagramId}/details", s.ProjectUser(s.handleProjectDiagramDetails()))
		comments := diagrams + "/{diagramId}/comments"
		router.Handle("GET "+comments, s.ProjectUser(s.handleGetProjectDiagramComments()))
		router.Handle("POST "+comments, s.ProjectUser(s.handleProjectDiagramCommentCreate()))
		router.Handle("PUT "+comments+"/{commentId}", s.ProjectUser(s.handleProjectDiagramCommentUpdate()))
		router.Handle("DELETE "+comments+"/{commentId}", s.ProjectUser(s.handleProjectDiagramCommentDelete()))
		router.Handle("PUT "+comments+"/{commentId}/resolved", s.ProjectUser(s.handleProjectDiagramCommentResolve()))
		router.Handle("POST "+comments+"/{commentId}/reactions", s.ProjectUser(s.handleProjectDiagramCommentReactionAdd()))
		router.Handle("DELETE "+comments+"/{commentId}/reactions/{reactionId}",
			s.ProjectUser(s.handleProjectDiagramCommentReactionDelete()))
		version := diagrams + "/{diagramId}/versions/{version}"
		router.Handle("GET "+version+"/approvals", s.ProjectUser(s.handleGetProjectDiagramApproval()))
		router.Handle("PUT "+version+"/approval-rule", s.ProjectUser(s.handleProjectDiagramApprovalRule()))
		router.Handle("POST "+version+"/approvals", s.ProjectUser(s.handleProjectDiagramApprovalRequest()))
		router.Handle("DELETE "+version+"/approvals/{userId}", s.ProjectUser(s.handleProjectDiagramApproverRemove()))
		// those who can only read the project may be asked too
		router.Handle("PUT "+version+"/decision", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectDiagramDecision())))
		favorite := diagrams + "/{diagramId}/favorite"
		router.Handle("GET "+favorite, s.ProjectUser(s.handleGetProjectDiagramFavorite()))
		router.Handle("PUT "+favorite, s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectDiagramFavorite(true))))
		router.Handle("DELETE "+favorite, s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectDiagramFavorite(false))))
		watch := diagrams + "/{diagramId}/watch"
		router.Handle("GET "+watch, s.ProjectUser(s.handleGetProjectDiagramWatch()))
		// viewers can watch, as that changes nothing of the project
		router.Handle("PUT "+watch, s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectDiagramWatch(true))))
		router.Handle("DELETE "+watch, s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectDiagramWatch(false))))
		router.Handle("GET "+diagrams+"/{diagramId}/history", s.ProjectUser(s.handleGetProjectDiagramHistory()))
		router.Handle("GET "+diagrams+"/{diagramId}/history/{entryId}", s.ProjectUser(s.handleGetProjectDiagramHistoryEntry()))
		router.Handle("POST "+diagrams+"/{diagramId}/history/{entryId}/restore",
			s.ProjectUser(s.handleProjectDiagramHistoryRestore()))
		router.Handle("POST "+diagrams+"/{diagramId}/clone", s.ProjectUser(s.handleProjectDiagramClone()))
		router.Handle("PUT "+diagrams+"/{diagramId}/project", s.ProjectAdmin(s.handleProjectDiagramMove()))
		router.Handle("GET "+prefix+"/api/diagrams/{diagramId}/location", s.Guard.UserOnly(s.handleGetDiagramLocation()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/transfer-targets",
			s.ProjectUser(s.handleGetProjectTransferTargets()))
		diagramLabels := prefix + "/api/projects/{projectId}/diagram-labels"
		router.Handle("GET "+diagramLabels, s.ProjectUser(s.handleGetProjectDiagramLabels()))
		router.Handle("POST "+diagramLabels, s.ProjectUser(s.handleProjectDiagramLabelCreate()))
		router.Handle("PUT "+diagramLabels+"/{labelId}", s.ProjectAdmin(s.handleProjectDiagramLabelUpdate()))
		router.Handle("DELETE "+diagramLabels+"/{labelId}", s.ProjectAdmin(s.handleProjectDiagramLabelDelete()))
		// a wiki page names a diagram by its ID alone, so that it is found wherever the diagram is moved to
		router.Handle("GET "+prefix+"/api/diagrams/{diagramId}/versions/{version}",
			s.Guard.UserOnly(s.handleGetViewableDiagramVersion()))
		itemDiagrams := prefix + "/api/projects/{projectId}/items/{itemId}/diagrams"
		router.Handle("GET "+itemDiagrams, s.ProjectUser(s.handleGetItemDiagrams()))
		router.Handle("PUT "+itemDiagrams+"/{diagramId}", s.ProjectUser(s.handleItemDiagramAttach()))
		router.Handle("DELETE "+itemDiagrams+"/{diagramId}", s.ProjectUser(s.handleItemDiagramDetach()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases", s.ProjectUser(s.handleGetProjectReleases()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases", s.ProjectAdmin(s.handleProjectReleaseCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}", s.ProjectUser(s.handleGetProjectRelease()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/releases/{releaseId}", s.ProjectAdmin(s.handleProjectReleaseUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/releases/{releaseId}", s.ProjectAdmin(s.handleProjectReleaseDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases/{releaseId}/release", s.ProjectAdmin(s.handleProjectReleaseShip()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases/{releaseId}/reopen", s.ProjectAdmin(s.handleProjectReleaseReopen()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/notes", s.ProjectUser(s.handleGetReleaseNotes()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/releases/{releaseId}/notes", s.ProjectAdmin(s.handleReleaseNotesSave()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/releases/{releaseId}/notes/publish", s.ProjectAdmin(s.handleReleaseNotesPublish()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/releases/{releaseId}/notes/publish", s.ProjectAdmin(s.handleReleaseNotesUnpublish()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/notes/work-items", s.ProjectUser(s.handleGetReleaseNotesItems()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-release", s.ProjectUser(s.handleProjectItemRelease()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints", s.ProjectUser(s.handleGetProjectSprints()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints", s.ProjectUser(s.handleProjectSprintCreate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", s.ProjectUser(s.handleGetProjectSprint()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", s.ProjectUser(s.handleProjectSprintUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/sprints/{sprintId}", s.ProjectAdmin(s.handleProjectSprintDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/start", s.ProjectUser(s.handleProjectSprintStart()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/complete", s.ProjectUser(s.handleProjectSprintComplete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/reopen", s.ProjectUser(s.handleProjectSprintReopen()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/drop-preview", s.ProjectUser(s.handleGetProjectSprintDropPreview()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/report", s.ProjectUser(s.handleGetProjectSprintReport()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity", s.ProjectUser(s.handleGetProjectSprintCapacity()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity/{userId}", s.ProjectUser(s.handleProjectSprintCapacitySet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/capacity/{userId}", s.ProjectUser(s.handleProjectSprintCapacityClear()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-sprint", s.ProjectUser(s.GuardDrag(s.handleProjectItemSprint())))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/incident-services", s.ProjectUser(s.handleGetIncidentServices()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/runbooks", s.ProjectUser(s.handleGetIncidentRunbooks()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/incidents/report", s.ProjectUser(s.handleGetProjectIncidentReport()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident", s.ProjectUser(s.handleGetItemIncident()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/incident", s.ProjectUser(s.handleItemIncidentUpdate()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events", s.ProjectUser(s.handleGetIncidentEvents()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events", s.ProjectUser(s.handleIncidentEventAdd()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events/{eventId}", s.ProjectUser(s.handleIncidentEventUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/events/{eventId}", s.ProjectUser(s.handleIncidentEventDelete()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/actions", s.ProjectUser(s.handleGetIncidentActions()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/incident/actions", s.ProjectUser(s.handleIncidentActionAdd()))
		// images already uploaded stay readable when uploads are turned off
		if s.Config.FeatureProjectImageUploads {
			router.Handle("POST "+prefix+"/api/projects/{projectId}/images", s.ProjectUser(s.handleProjectImageUpload()))
		}
		// attachments already uploaded stay readable and removable when files go back into the database
		router.Handle("GET "+prefix+"/api/projects/{projectId}/definition", s.ProjectUser(s.handleGetProjectDefinition()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/definition/criteria", s.ProjectAdmin(s.handleDefinitionCriterionCreate()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/definition/criteria/{criterionId}", s.ProjectAdmin(s.handleDefinitionCriterionUpdate()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/definition/criteria/{criterionId}", s.ProjectAdmin(s.handleDefinitionCriterionDelete()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/definition/rules", s.ProjectAdmin(s.handleDefinitionRulesSave()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/scoring", s.ProjectUser(s.handleGetProjectScoring()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/scoring", s.ProjectAdmin(s.handleProjectScoringSet()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/scoring", s.ProjectAdmin(s.handleProjectScoringDelete()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/scoring/rank", s.ProjectAdmin(s.handleProjectScoringRank()))
		if s.Config.FeatureProjectWebhooks {
			webhooks := prefix + "/api/projects/{projectId}/outbound-webhooks"
			router.Handle("GET "+webhooks, s.ProjectAdmin(s.handleGetProjectWebhooks()))
			router.Handle("POST "+webhooks, s.ProjectAdmin(s.handleProjectWebhookCreate()))
			router.Handle("PUT "+webhooks+"/{webhookId}", s.ProjectAdmin(s.handleProjectWebhookUpdate()))
			router.Handle("DELETE "+webhooks+"/{webhookId}", s.ProjectAdmin(s.handleProjectWebhookDelete()))
			router.Handle("POST "+webhooks+"/{webhookId}/secret", s.ProjectAdmin(s.handleProjectWebhookRotate()))
			router.Handle("POST "+webhooks+"/{webhookId}/ping", s.ProjectAdmin(s.handleProjectWebhookPing()))
			router.Handle("GET "+webhooks+"/{webhookId}/deliveries", s.ProjectAdmin(s.handleGetProjectWebhookDeliveries()))
			router.Handle("POST "+webhooks+"/{webhookId}/deliveries/{deliveryId}/redeliver", s.ProjectAdmin(s.handleProjectWebhookRedeliver()))
		}
		// code hosts prove they know the project's secret instead of signing in
		// stories made from work items show these to whoever joins the game, those without access are told so
		router.Handle("GET "+prefix+"/api/projects/{projectId}/images/{imageId}",
			s.Guard.UserOnly(web.WithImageNotice(s.Guard.ProjectUserOnly(s.handleGetProjectImage()))))

		// Project members and invites
		router.Handle("GET "+prefix+"/api/projects/{projectId}/available-users", s.ProjectAdmin(s.handleGetProjectAvailableUsers()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/users", s.ProjectUser(s.handleGetProjectUsers()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/users", s.ProjectAdmin(s.handleProjectAddUser()))
		router.Handle("PUT "+prefix+"/api/projects/{projectId}/users/{userId}", s.ProjectAdmin(s.handleProjectUpdateUser()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/users/{userId}", s.ProjectAdmin(s.handleProjectRemoveUser()))
		router.Handle("GET "+prefix+"/api/projects/{projectId}/invites", s.ProjectAdmin(s.handleGetProjectUserInvites()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/invites", s.ProjectAdmin(s.handleProjectInviteUser()))
		router.Handle("DELETE "+prefix+"/api/projects/{projectId}/invites/{inviteId}", s.ProjectAdmin(s.handleDeleteProjectUserInvite()))
		router.Handle("POST "+prefix+"/api/projects/{projectId}/invites/{inviteId}/resend", s.ProjectAdmin(s.handleResendProjectUserInvite()))
		router.Handle("GET "+prefix+"/api/auth/invite/project/{inviteId}", s.InviteByCode(thunderdome.InviteKindProject, true, s.handleGetProjectInviteByID()))
		router.Handle("GET "+prefix+"/api/users/{userId}/projects", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetUserProjects())))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/projects/{projectId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleLeaveProject())))
		router.Handle("POST "+prefix+"/api/users/{userId}/invite/project/{inviteId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.InviteByCode(thunderdome.InviteKindProject, false, s.handleUserProjectInvite())))))
		router.Handle("DELETE "+prefix+"/api/users/{userId}/invite/project/{inviteId}", s.Guard.UserOnly(s.Guard.RegisteredUserOnly(s.OwnInvites(s.InviteByCode(thunderdome.InviteKindProject, false, s.handleRejectUserProjectInvite())))))

		// Project storyboards
		if s.Config.FeatureStoryboard {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/storyboards", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleGetProjectStoryboards())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/storyboards", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleCreateProjectStoryboard())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/storyboards/{storyboardId}", s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.handleProjectStoryboardRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/storyboards/{storyboardId}", s.ProjectUser(s.handleLinkProjectStoryboard()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-storyboards", s.ProjectUser(s.handleGetLinkableProjectStoryboards()))
		}

		// Project retros
		if s.Config.FeatureRetro {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/retros", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleGetProjectRetros())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/retros", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleCreateProjectRetro())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/retros/{retroId}", s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.handleProjectRetroRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/retros/{retroId}", s.ProjectUser(s.handleLinkProjectRetro()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-retros", s.ProjectUser(s.handleGetLinkableProjectRetros()))
		}

		// Project Planning Poker games
		if s.Config.FeaturePoker {
			router.Handle("GET "+prefix+"/api/projects/{projectId}/poker", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleGetProjectPokerGames())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/poker", s.Guard.UserOnly(s.Guard.ProjectUserOnly(s.handleCreateProjectPokerGame())))
			router.Handle("DELETE "+prefix+"/api/projects/{projectId}/poker/{gameId}", s.Guard.UserOnly(s.Guard.ProjectAdminOnly(s.handleProjectPokerGameRemove())))
			router.Handle("POST "+prefix+"/api/projects/{projectId}/poker/{gameId}", s.ProjectUser(s.handleLinkProjectPokerGame()))
			router.Handle("GET "+prefix+"/api/projects/{projectId}/linkable-poker", s.ProjectUser(s.handleGetLinkableProjectPoker()))
		}

		// General project operations (admin)
		router.Handle("GET "+prefix+"/api/admin/projects", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminGetProjects())))
		router.Handle("GET "+prefix+"/api/admin/projects/{projectId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminGetProjectByID())))
		router.Handle("POST "+prefix+"/api/admin/projects", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminProjectCreate())))
		router.Handle("PUT "+prefix+"/api/admin/projects/{projectId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminProjectUpdate())))
		router.Handle("DELETE "+prefix+"/api/admin/projects/{projectId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminProjectDelete())))
	}
}
