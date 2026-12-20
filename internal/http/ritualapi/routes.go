package ritualapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
)

// RegisterRoutes adds the routes of shoutouts, company values, check-ins, kudos, parking lots and working agreements.
// Changes to a team's check-in page are announced through sb.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, sb *checkin.Service) {
	s.registerShoutoutRoutes(router, prefix)
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoDelete(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/users/{userId}/last", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinDelete(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinComment(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/help", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpOffer(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/help/me", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpWithdraw(sb))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentEdit(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentDelete(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionAdd(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionDelete(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/summary", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}/status", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotStatus(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleParkingLotDelete(sb)))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoDelete(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/users/{userId}/last", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinDelete(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinComment(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/help", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpOffer(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/help/me", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpWithdraw(sb))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentEdit(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentDelete(sb))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionAdd(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionDelete(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotCreate(sb))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/summary", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}/status", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotStatus(sb))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleParkingLotDelete(sb)))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinsGet())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCreate(sb))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudosGet())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/kudos", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoCreate(sb))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoGet())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/kudos/{kudoId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamKudoDelete(sb))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/checkins/users/{userId}/last", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinLastByUser())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinDelete(sb))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinComment(sb))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/help", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpOffer(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/help/me", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinHelpWithdraw(sb))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentEdit(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentDelete(sb))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionAdd(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/checkins/{checkinId}/comments/{commentId}/reactions/{reactionId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleCheckinCommentReactionDelete(sb))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotList())))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/parking-lot", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotCreate(sb))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/parking-lot/summary", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotSummary())))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}/status", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleParkingLotStatus(sb))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/parking-lot/{itemId}", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleParkingLotDelete(sb)))))

	// the team's active sprints, shown on its check-in page
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		router.Handle("GET "+prefix+teamPath+"/sprint-summary", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleSprintSummary())))
	}

	// the guided stand-up of a team, which its members step through together
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		router.Handle("GET "+prefix+teamPath+"/standup", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleStandupGet())))
		router.Handle("POST "+prefix+teamPath+"/standup", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleStandupStart(sb))))
		router.Handle("PUT "+prefix+teamPath+"/standup", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleStandupStep(sb))))
		router.Handle("DELETE "+prefix+teamPath+"/standup", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleStandupEnd(sb))))
	}

	// when a team is reminded to check in, which its admins choose
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		router.Handle("GET "+prefix+teamPath+"/checkin-reminder", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleCheckinReminderGet()))))
		router.Handle("PUT "+prefix+teamPath+"/checkin-reminder", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleCheckinReminderSave()))))
	}

	// working agreements, which members write together and admins choose the review settings of
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath + "/agreement"
		router.Handle("GET "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamAgreement())))
		router.Handle("PUT "+path, s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamAgreementSave())))
		router.Handle("GET "+path+"/versions", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetTeamAgreementVersions())))
		router.Handle("POST "+path+"/acknowledge", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamAgreementAcknowledge())))
		router.Handle("POST "+path+"/review", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleTeamAgreementReview())))
		router.Handle("PUT "+path+"/settings", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamAgreementSettings()))))
	}
}

// RegisterHealthCheckRoutes adds the routes of team health checks and their templates
func (s *Service) RegisterHealthCheckRoutes(router *http.ServeMux, prefix string) {
	router.Handle("GET "+prefix+"/api/admin/health-check-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetAdminHealthCheckTemplates())))
	router.Handle("POST "+prefix+"/api/admin/health-check-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminHealthCheckTemplateCreate())))
	router.Handle("PUT "+prefix+"/api/admin/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminHealthCheckTemplateUpdate())))
	router.Handle("DELETE "+prefix+"/api/admin/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminHealthCheckTemplateDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationHealthCheckTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationHealthCheckTemplateCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationHealthCheckTemplateUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationHealthCheckTemplateDelete()))))

	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthChecks()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckCreate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheck()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckDelete()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}/close", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckClose()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-checks/{healthCheckId}/response", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckRespond()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/available", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetAvailableHealthCheckTemplates()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheckTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateDelete())))))

	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthChecks()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckCreate()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheck()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckDelete()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}/close", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckClose()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-checks/{healthCheckId}/response", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckRespond()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/available", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetAvailableHealthCheckTemplates()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheckTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateDelete())))))

	router.Handle("GET "+prefix+"/api/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthChecks()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/health-checks", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckCreate()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheck()))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckUpdate()))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckDelete()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}/close", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckClose()))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-checks/{healthCheckId}/response", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleTeamHealthCheckRespond()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/health-check-templates/available", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetAvailableHealthCheckTemplates()))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamHealthCheckTemplates()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/health-check-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/health-check-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamHealthCheckTemplateDelete())))))
}
