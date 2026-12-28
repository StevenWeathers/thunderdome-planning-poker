package strategy

import "net/http"

// RegisterPlanningRoutes adds the routes of objectives and initiatives, which are part of the projects feature
func (s *Service) RegisterPlanningRoutes(router *http.ServeMux, prefix string) {
	// The objectives of an organization, department and team (on each of its paths). Everyone who can see the owner
	// reads them, its admins change them and the objective's owner or those admins check in, which needs a
	// subscription where the instance asks for one, as reading what a subscription made does not.
	objectiveRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
		admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
		paidMember func(http.HandlerFunc) http.HandlerFunc,
	) {
		router.Handle("GET "+path, read(s.handleGetObjectives(pathName)))
		router.Handle("POST "+path, paid(s.handleObjectiveCreate(pathName)))
		router.Handle("GET "+path+"/{objectiveId}", read(s.handleGetObjective(pathName)))
		router.Handle("PUT "+path+"/{objectiveId}", paid(s.handleObjectiveUpdate(pathName)))
		router.Handle("DELETE "+path+"/{objectiveId}", admin(s.handleObjectiveDelete(pathName)))
		router.Handle("POST "+path+"/{objectiveId}/updates", paidMember(s.handleObjectiveCheckIn(pathName)))
		router.Handle("POST "+path+"/{objectiveId}/key-results", paid(s.handleKeyResultCreate(pathName)))
		router.Handle("PUT "+path+"/{objectiveId}/key-results/{keyResultId}", paid(s.handleKeyResultUpdate(pathName)))
		router.Handle("DELETE "+path+"/{objectiveId}/key-results/{keyResultId}", admin(s.handleKeyResultDelete(pathName)))
		router.Handle("GET "+path+"/{objectiveId}/key-results/{keyResultId}/candidates", admin(s.handleGetKeyResultCandidates(pathName)))
		router.Handle("POST "+path+"/{objectiveId}/key-results/{keyResultId}/related", paid(s.handleKeyResultRelatedAdd(pathName)))
		router.Handle("DELETE "+path+"/{objectiveId}/key-results/{keyResultId}/related/{targetId}", admin(s.handleKeyResultRelatedRemove(pathName)))
	}
	objectiveParentRoute := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc) {
		router.Handle("GET "+path, read(s.handleGetObjectiveParents(pathName)))
	}
	orgObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgUserOnly(h)) }
	objectiveRoutes(prefix+"/api/organizations/{orgId}/objectives", "orgId", orgObjectiveRead,
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(h)))
		},
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(h)))
		})
	objectiveParentRoute(prefix+"/api/organizations/{orgId}/objective-parents", "orgId", orgObjectiveRead)
	departmentObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentUserOnly(h)) }
	objectiveRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/objectives", "departmentId",
		departmentObjectiveRead,
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(h)))
		},
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentUserOnly(h)))
		})
	objectiveParentRoute(prefix+"/api/organizations/{orgId}/departments/{departmentId}/objective-parents",
		"departmentId", departmentObjectiveRead)
	teamObjectiveRead := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.TeamUserOnly(h)) }
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		objectiveRoutes(prefix+teamPath+"/objectives", "teamId", teamObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
			},
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h))))
			},
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(h)))
			})
		objectiveParentRoute(prefix+teamPath+"/objective-parents", "teamId", teamObjectiveRead)
	}
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/objectives",
		s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleGetProjectItemObjectives())))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/initiatives",
		s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleGetProjectItemInitiatives())))

	// The initiatives and planning board of an organization, department and team (on each of its paths). Everyone who
	// can see the owner reads them and its admins change them, which needs a subscription where the instance asks for
	// one, as reading what a subscription made does not.
	initiativeRoutes := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc,
		admin func(http.HandlerFunc) http.HandlerFunc, paid func(http.HandlerFunc) http.HandlerFunc,
	) {
		router.Handle("GET "+path, read(s.handleGetInitiatives(pathName)))
		router.Handle("POST "+path, paid(s.handleInitiativeCreate(pathName)))
		router.Handle("GET "+path+"/{initiativeId}", read(s.handleGetInitiative(pathName)))
		router.Handle("PUT "+path+"/{initiativeId}", paid(s.handleInitiativeUpdate(pathName)))
		router.Handle("DELETE "+path+"/{initiativeId}", admin(s.handleInitiativeDelete(pathName)))
		router.Handle("GET "+path+"/{initiativeId}/candidates", admin(s.handleGetInitiativeCandidates(pathName)))
		router.Handle("POST "+path+"/{initiativeId}/items", paid(s.handleInitiativeItemAdd(pathName)))
		router.Handle("PUT "+path+"/{initiativeId}/items/{itemId}", paid(s.handleInitiativeItemPlace(pathName)))
		router.Handle("DELETE "+path+"/{initiativeId}/items/{itemId}", admin(s.handleInitiativeItemRemove(pathName)))
		router.Handle("PUT "+path+"/{initiativeId}/teams/{planTeamId}", paid(s.handleInitiativeTeamPlace(pathName)))
		router.Handle("DELETE "+path+"/{initiativeId}/teams/{planTeamId}", admin(s.handleInitiativeTeamRemove(pathName)))
		if s.Risks {
			router.Handle("GET "+path+"/{initiativeId}/risks", read(s.handleGetInitiativeRisks(pathName)))
			router.Handle("POST "+path+"/{initiativeId}/risks", paid(s.handleInitiativeRiskAdd(pathName)))
			router.Handle("DELETE "+path+"/{initiativeId}/risks/{riskId}", admin(s.handleInitiativeRiskRemove(pathName)))
		}
	}
	initiativePlanRoute := func(path string, pathName string, read func(http.HandlerFunc) http.HandlerFunc) {
		router.Handle("GET "+path, read(s.handleGetInitiativePlan(pathName)))
	}
	initiativeRoutes(prefix+"/api/organizations/{orgId}/initiatives", "orgId", orgObjectiveRead,
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(h)))
		})
	initiativePlanRoute(prefix+"/api/organizations/{orgId}/initiative-plan", "orgId", orgObjectiveRead)
	initiativeRoutes(prefix+"/api/organizations/{orgId}/departments/{departmentId}/initiatives", "departmentId",
		departmentObjectiveRead,
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc {
			return s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(h)))
		})
	initiativePlanRoute(prefix+"/api/organizations/{orgId}/departments/{departmentId}/initiative-plan",
		"departmentId", departmentObjectiveRead)
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		initiativeRoutes(prefix+teamPath+"/initiatives", "teamId", teamObjectiveRead,
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
			},
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h))))
			})
		initiativePlanRoute(prefix+teamPath+"/initiative-plan", "teamId", teamObjectiveRead)
	}

}
