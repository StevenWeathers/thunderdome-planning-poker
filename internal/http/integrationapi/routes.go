package integrationapi

import "net/http"

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc,
) {

	router.Handle("GET "+prefix+"/api/users/{userId}/jira-instances", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleGetUserJiraInstances()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/jira-instances", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleJiraInstanceCreate()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/jira-instances/{instanceId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleJiraInstanceUpdate()))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/jira-instances/{instanceId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleJiraInstanceDelete()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/jira-instances/{instanceId}/jql-story-search", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.SubscribedEntityUserOnly(s.handleJiraStoryJQLSearch()))))
	router.Handle("GET "+prefix+"/api/integration-providers", connections(s.handleGetIntegrationProviders()))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections", connections(s.Guard.EntityUserOnly(s.handleGetUserConnections())))
	router.Handle("POST "+prefix+"/api/users/{userId}/connections", connections(s.Guard.EntityUserOnly(s.handleCreateUserConnection())))
	router.Handle("PUT "+prefix+"/api/users/{userId}/connections/{connectionId}/token", connections(s.Guard.EntityUserOnly(s.handleReplaceUserConnectionToken())))
	router.Handle("POST "+prefix+"/api/users/{userId}/connections/{connectionId}/test", connections(s.Guard.EntityUserOnly(s.handleTestUserConnection())))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/connections/{connectionId}", connections(s.Guard.EntityUserOnly(s.handleDeleteUserConnection())))
}
