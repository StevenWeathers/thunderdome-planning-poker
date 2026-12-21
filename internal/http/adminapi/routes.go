package adminapi

import "net/http"

// RegisterRoutes adds the routes of these handlers
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {

	// admin
	router.Handle("GET "+prefix+"/api/admin/stats", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAppStats())))
	router.Handle("GET "+prefix+"/api/admin/stats/overview", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleStatsOverview())))
	router.Handle("GET "+prefix+"/api/admin/stats/{area}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleStatsArea())))
	router.Handle("GET "+prefix+"/api/admin/stats/trends", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAppStatsTrends())))
	router.Handle("GET "+prefix+"/api/admin/storage", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetStorageTotals())))
	router.Handle("GET "+prefix+"/api/admin/storage/owners", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetStorageOwners())))
	router.Handle("GET "+prefix+"/api/admin/storage/limits", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetStorageLimits())))
	router.Handle("GET "+prefix+"/api/admin/admin-users", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleListAdminUsers())))
	router.Handle("GET "+prefix+"/api/admin/users", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetRegisteredUsers())))
	router.Handle("POST "+prefix+"/api/admin/users", s.Guard.UserOnly(s.Guard.AdminOnly(s.HandleUserCreate())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/promote", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleUserPromote())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/demote", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleUserDemote())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/disable", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleUserDisable())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/enable", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleUserEnable())))
	router.Handle("PATCH "+prefix+"/api/admin/users/{userId}/password", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminUpdateUserPassword())))
	router.Handle("GET "+prefix+"/api/admin/users/{userId}/memberships", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminUserMemberships())))
	router.Handle("GET "+prefix+"/api/admin/users/{userId}/support-tickets", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminUserSupportTickets())))
	router.Handle("GET "+prefix+"/api/admin/organizations", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetOrganizations())))
	router.Handle("GET "+prefix+"/api/admin/teams", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetTeams())))
	router.Handle("GET "+prefix+"/api/admin/apikeys", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetAPIKeys())))
	router.Handle("GET "+prefix+"/api/admin/search/users/email", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSearchRegisteredUsersByEmail())))
	// Admin support ticket routes
	router.Handle("GET "+prefix+"/api/admin/support-tickets", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleListSupportTickets())))
	router.Handle("GET "+prefix+"/api/admin/support-tickets/{ticketId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetSupportTicketByID())))
	router.Handle("PUT "+prefix+"/api/admin/support-tickets/{ticketId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleUpdateSupportTicket())))
	router.Handle("DELETE "+prefix+"/api/admin/support-tickets/{ticketId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeleteSupportTicket())))
	router.Handle("POST "+prefix+"/api/admin/support-tickets/{ticketId}/replies", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSupportTicketReply())))
	// What is public, and locking it
	router.Handle("GET "+prefix+"/api/admin/public-links", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleListPublicLinks())))
	router.Handle("PUT "+prefix+"/api/admin/public-links/{linkType}/{linkId}/lock", s.Guard.UserOnly(s.Guard.AdminOnly(s.handlePublicLinkLock())))
	router.Handle("DELETE "+prefix+"/api/admin/public-links/{linkType}/{linkId}/lock", s.Guard.UserOnly(s.Guard.AdminOnly(s.handlePublicLinkUnlock())))
	// system status
	router.Handle("GET "+prefix+"/api/admin/system", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetSystemStatus())))
	router.Handle("POST "+prefix+"/api/admin/system/test-email", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSendTestEmail())))
	router.Handle("GET "+prefix+"/api/admin/config", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetInstanceConfig())))
	// queued email
	router.Handle("GET "+prefix+"/api/admin/delivery", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeliveryOverview())))
	router.Handle("GET "+prefix+"/api/admin/delivery/{queue}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeliveryList())))
	router.Handle("POST "+prefix+"/api/admin/delivery/{queue}/{id}/retry", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeliveryRetry())))
	router.Handle("DELETE "+prefix+"/api/admin/delivery/{queue}/{id}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeliveryDiscard())))
	// alert
	router.Handle("GET "+prefix+"/api/alerts", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetAlerts())))
	router.Handle("POST "+prefix+"/api/alerts", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAlertCreate())))
	router.Handle("PUT "+prefix+"/api/alerts/{alertId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAlertUpdate())))
	router.Handle("DELETE "+prefix+"/api/alerts/{alertId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAlertDelete())))
	// maintenance
	router.Handle("GET "+prefix+"/api/maintenance/preview", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleCleanupPreview())))
	router.Handle("DELETE "+prefix+"/api/maintenance/clean-guests", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleCleanGuests())))
}

// RegisterCleanPokerRoute adds the route removing old Planning Poker games
func (s *Service) RegisterCleanPokerRoute(router *http.ServeMux, prefix string) {
	router.Handle("DELETE "+prefix+"/api/maintenance/clean-battles", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleCleanPokerGames())))
}

// RegisterCleanRetroRoute adds the route removing old retros
func (s *Service) RegisterCleanRetroRoute(router *http.ServeMux, prefix string) {
	router.Handle("DELETE "+prefix+"/api/maintenance/clean-retros", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleCleanRetros())))
}

// RegisterCleanStoryboardRoute adds the route removing old storyboards
func (s *Service) RegisterCleanStoryboardRoute(router *http.ServeMux, prefix string) {
	router.Handle("DELETE "+prefix+"/api/maintenance/clean-storyboards", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleCleanStoryboards())))
}

// RegisterUserSubscriptionRoutes adds the routes of a user's subscriptions
func (s *Service) RegisterUserSubscriptionRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/users/{userId}/subscriptions", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetEntityUserActiveSubs())))
	router.Handle("PATCH "+prefix+"/api/users/{userId}/subscriptions/{subscriptionId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleEntityUserUpdateSubscription())))
}

// RegisterSubscriptionRoutes adds the routes app admins manage subscriptions with
func (s *Service) RegisterSubscriptionRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/subscriptions/{subscriptionId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSubscriptionGetByID())))
	router.Handle("PUT "+prefix+"/api/subscriptions/{subscriptionId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSubscriptionUpdate())))
	router.Handle("DELETE "+prefix+"/api/subscriptions/{subscriptionId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSubscriptionDelete())))
	router.Handle("GET "+prefix+"/api/subscriptions", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetSubscriptions())))
	router.Handle("POST "+prefix+"/api/subscriptions", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleSubscriptionCreate())))
}
