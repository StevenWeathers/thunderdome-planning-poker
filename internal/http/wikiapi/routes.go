package wikiapi

import "net/http"

// RegisterRoutes adds the routes of the wikis of organizations, departments and teams, and those about pages of any
// wiki: searching, sharing, favorites, watches and embeds
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/link-targets", s.Guard.UserOnly(s.handleGetLinkTargets()))
	router.Handle("GET "+prefix+"/api/wiki-embeds/resolve", s.Guard.UserOnly(s.handleResolveWikiEmbed()))
	router.Handle("GET "+prefix+"/api/users/{userId}/wiki-search",
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleSearchUserWikiPages()))))
	// A shared page is read by anyone with its link, the token being the secret. Turning the setting off stops
	// every link.
	if s.Config.FeatureWikiPublicLinks {
		shared := prefix + "/api/shared/wiki-pages/{token}"
		router.Handle("GET "+shared, s.handleGetSharedWikiPage())
		router.Handle("GET "+shared+"/files/{fileId}", s.handleGetSharedWikiFile())
		router.Handle("GET "+shared+"/pages/{pageId}", s.handleGetSharedWikiPage())
		router.Handle("GET "+shared+"/pages/{pageId}/files/{fileId}", s.handleGetSharedWikiFile())
	}
	favorites := prefix + "/api/users/{userId}/wiki-favorites"
	router.Handle("GET "+favorites,
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserWikiFavorites()))))
	router.Handle("PUT "+favorites+"/{pageId}",
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiFavorite(true)))))
	router.Handle("DELETE "+favorites+"/{pageId}",
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiFavorite(false)))))
	watches := prefix + "/api/users/{userId}/wiki-watches"
	router.Handle("GET "+watches,
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserWikiWatches()))))
	router.Handle("PUT "+watches+"/{pageId}",
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiWatch(true)))))
	router.Handle("DELETE "+watches+"/{pageId}",
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiWatch(false)))))
	questionWatches := prefix + "/api/users/{userId}/wiki-question-watches/{questionId}"
	router.Handle("PUT "+questionWatches,
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiQuestionWatch(true)))))
	router.Handle("DELETE "+questionWatches,
		s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleUserWikiQuestionWatch(false)))))
	// outbound webhooks for the wikis, which are paid features as a project's are
	if s.Config.FeatureProjectWebhooks {
		orgAdmin := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) }
		s.registerWebhookRoutes(router, prefix+"/api/organizations/{orgId}/wiki", "orgId", orgAdmin)
		s.registerWebhookRoutes(router, prefix+"/api/organizations/{orgId}/departments/{departmentId}/wiki", "departmentId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) })
		for _, teamPath := range []string{
			"/api/teams/{teamId}",
			"/api/organizations/{orgId}/teams/{teamId}",
			"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
		} {
			s.registerWebhookRoutes(router, prefix+teamPath+"/wiki", "teamId",
				func(h http.HandlerFunc) http.HandlerFunc {
					return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
				})
		}
	}
	s.RegisterWikiRoutes(router, prefix+"/api/organizations/{orgId}/wiki", "orgId",
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.OrgAdminOnly(h)) })
	s.RegisterWikiRoutes(router, prefix+"/api/organizations/{orgId}/departments/{departmentId}/wiki", "departmentId",
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentUserOnly(h)) },
		func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.DepartmentAdminOnly(h)) })
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		s.RegisterWikiRoutes(router, prefix+teamPath+"/wiki", "teamId",
			func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.UserOnly(s.Guard.TeamUserOnly(h)) },
			func(h http.HandlerFunc) http.HandlerFunc {
				return s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)))
			})
	}
}

// RegisterRetroRoutes adds the route of publishing a completed retro as a wiki page
func (s *Service) RegisterRetroRoutes(router *http.ServeMux, prefix string) {
	router.Handle("POST "+prefix+"/api/retros/{retroId}/wiki-page",
		s.Guard.UserOnly(s.Guard.RetroUserOnly(s.handlePublishRetroWikiPage())))
}

// RegisterProjectRoutes adds the routes of projects' wikis, wrapped as the other project routes are by member and admin
func (s *Service) RegisterProjectRoutes(router *http.ServeMux, prefix string,
	projectUser func(http.HandlerFunc) http.HandlerFunc, projectAdmin func(http.HandlerFunc) http.HandlerFunc,
) {
	// viewers read, and an archived project's pages can't be changed
	s.RegisterWikiRoutes(router, prefix+"/api/projects/{projectId}/wiki", "projectId", projectUser, projectAdmin)
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/wiki-pages", projectUser(s.handleGetItemWikiPages()))
}

// RegisterConnectionRoutes adds the routes reading where a connection's pages can be published, wrapped by connections
// which the other routes of connections use too
func (s *Service) RegisterConnectionRoutes(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/spaces", connections(s.Guard.EntityUserOnly(s.handleGetConnectionSpaces())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/spaces/{spaceKey}/pages", connections(s.Guard.EntityUserOnly(s.handleGetConnectionSpacePages())))
}

// RegisterRetroPageRoute adds the route of publishing a completed retro to another tool
func (s *Service) RegisterRetroPageRoute(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("POST "+prefix+"/api/retros/{retroId}/pages", connections(s.Guard.RetroUserOnly(s.handlePublishRetroPage())))
}
