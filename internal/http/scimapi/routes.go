package scimapi

import "net/http"

// basePath is where SCIM is served, under the API so its requests are limited like the rest
const basePath = "/api/scim/v2"

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	base := prefix + basePath
	router.Handle("GET "+base+"/ServiceProviderConfig", s.provider(s.handleServiceProviderConfig()))
	router.Handle("GET "+base+"/ResourceTypes", s.provider(s.handleResourceTypes()))
	router.Handle("GET "+base+"/Schemas", s.provider(s.handleSchemas()))
	router.Handle("GET "+base+"/Users", s.provider(s.handleUserList()))
	router.Handle("POST "+base+"/Users", s.provider(s.handleUserCreate()))
	router.Handle("GET "+base+"/Users/{id}", s.provider(s.handleUserGet()))
	router.Handle("PUT "+base+"/Users/{id}", s.provider(s.handleUserReplace()))
	router.Handle("PATCH "+base+"/Users/{id}", s.provider(s.handleUserPatch()))
	router.Handle("DELETE "+base+"/Users/{id}", s.provider(s.handleUserDelete()))
	router.Handle("GET "+base+"/Groups", s.provider(s.handleGroupList()))

	// an API key can't mint the identity provider's token or approve its changes
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.OrgAdminOnly(h)))
	}
	subscribed := func(h http.HandlerFunc) http.HandlerFunc {
		return admin(s.Guard.SubscribedOrgOnly(h))
	}
	org := prefix + "/api/organizations/{orgId}/scim"
	router.Handle("GET "+org, subscribed(s.handleGetSCIM()))
	router.Handle("PUT "+org, subscribed(s.handleSaveSCIM()))
	// turning it off needs no subscription, so that a lapsed one leaves nothing that can't be undone
	router.Handle("DELETE "+org, admin(s.handleTurnOffSCIM()))
	router.Handle("POST "+org+"/token", subscribed(s.handleCreateToken()))
	router.Handle("GET "+org+"/preview", subscribed(s.handlePreview()))
	router.Handle("POST "+org+"/apply", subscribed(s.handleApply()))
	router.Handle("POST "+org+"/approve", subscribed(s.handleApprove()))
	router.Handle("GET "+org+"/waiting", subscribed(s.handleWaiting()))
	router.Handle("GET "+org+"/log", subscribed(s.handleLog()))
	router.Handle("GET "+org+"/synced-fields", admin(s.handleSyncedFields()))
}
