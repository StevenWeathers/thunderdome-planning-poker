package pokerapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
)

// RegisterConnectionRoutes adds the route allowing a connection to change things in its tool, wrapped by connections
// which the other routes of connections use too
func (s *Service) RegisterConnectionRoutes(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle("PUT "+prefix+"/api/users/{userId}/connections/{connectionId}/access", connections(s.Guard.EntityUserOnly(s.handleSetUserConnectionAccess())))
}

// RegisterEstimateRoutes adds the routes of sending a game's estimates to another tool, and of the images copied into
// its stories
func (s *Service) RegisterEstimateRoutes(router *http.ServeMux, prefix string,
	connections func(http.HandlerFunc) http.HandlerFunc, pokerSvc *poker.Service,
) {
	sync := prefix + "/api/battles/{battleId}/estimate-sync"
	// copied into stories, so shown to whoever is in the game
	router.Handle("GET "+prefix+"/api/battles/{battleId}/images/{imageId}", s.Guard.UserOnly(s.handleGetPokerImage()))
	router.Handle("GET "+sync, connections(s.handleGetPokerEstimates(pokerSvc)))
	router.Handle("PUT "+sync, connections(s.handleSetPokerEstimates(pokerSvc)))
	router.Handle("GET "+sync+"/stories/{planId}/fields", connections(s.handleGetPokerEstimateFields(pokerSvc)))
	router.Handle("PUT "+sync+"/stories/{planId}/field", connections(s.handleSetPokerEstimateField(pokerSvc)))
	router.Handle("POST "+sync+"/stories/{planId}/send", connections(s.handleSendPokerEstimate(pokerSvc)))
}

// RegisterRoutes adds the routes of games, their stories, estimation scales and default settings. Changes to a game are
// announced through pokerSvc.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, pokerSvc *poker.Service) {
	router.Handle("POST "+prefix+"/api/users/{userId}/battles", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handlePokerCreate())))
	router.Handle("GET "+prefix+"/api/users/{userId}/battles", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetUserGames())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handlePokerCreate()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handlePokerCreate()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/users/{userId}/battles", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handlePokerCreate()))))
	router.Handle("GET "+prefix+"/api/battles", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetPokerGames())))
	router.Handle("GET "+prefix+"/api/battles/{battleId}", s.Guard.UserOnly(s.handleGetPokerGame()))
	router.Handle("PATCH "+prefix+"/api/battles/{battleId}/end", s.Guard.UserOnly(s.handlePokerEndGame(pokerSvc)))
	router.Handle("POST "+prefix+"/api/battles/{battleId}/copy", s.Guard.UserOnly(s.handlePokerCopy()))
	router.Handle("DELETE "+prefix+"/api/battles/{battleId}", s.Guard.UserOnly(s.handlePokerDelete(pokerSvc)))
	router.Handle("POST "+prefix+"/api/battles/{battleId}/plans", s.Guard.UserOnly(s.handlePokerStoryAdd(pokerSvc)))
	router.Handle("PUT "+prefix+"/api/battles/{battleId}/plans/{planId}", s.Guard.UserOnly(s.handlePokerStoryUpdate(pokerSvc)))
	router.Handle("DELETE "+prefix+"/api/battles/{battleId}/plans/{planId}", s.Guard.UserOnly(s.handlePokerStoryDelete(pokerSvc)))
	router.Handle("GET "+prefix+"/api/estimation-scales/public", s.Guard.UserOnly(s.handleGetPublicEstimationScales()))
	router.Handle("GET "+prefix+"/api/estimation-scales/public/{scaleId}", s.Guard.UserOnly(s.handleGetPublicEstimationScale()))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationEstimationScales()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationEstimationScaleCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationEstimationScaleUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationEstimationScaleDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamEstimationScales()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleDelete())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamEstimationScales()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleDelete())))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamEstimationScales()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/estimation-scales", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleCreate())))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleUpdate())))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamEstimationScaleDelete())))))
	router.Handle("GET "+prefix+"/api/admin/estimation-scales", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetEstimationScales())))
	router.Handle("POST "+prefix+"/api/admin/estimation-scales", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleEstimationScaleCreate())))
	router.Handle("PUT "+prefix+"/api/admin/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleEstimationScaleUpdate())))
	router.Handle("DELETE "+prefix+"/api/admin/estimation-scales/{scaleId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleEstimationScaleDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationPokerSettings()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleCreateOrganizationPokerSettings()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationPokerSettingsUpdate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentPokerSettings()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleCreateDepartmentPokerSettings()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentPokerSettingsUpdate()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamPokerSettings()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleCreateTeamPokerSettings())))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/poker-settings", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamPokerSettingsUpdate())))))
	router.Handle("GET "+prefix+"/api/admin/poker-settings/{id}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetPokerSettingsByID())))
	router.Handle("DELETE "+prefix+"/api/admin/poker-settings/{id}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleDeletePokerSettings())))
}
