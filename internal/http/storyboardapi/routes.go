package storyboardapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
)

// RegisterRoutes adds the routes of storyboards, their templates and color legends. Changes are announced through sb.
// Stories are sent to Planning Poker through pokerSvc where that feature is on.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, sb *storyboard.Service, pokerSvc *poker.Service) {
	router.Handle("POST "+prefix+"/api/users/{userId}/storyboards", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleStoryboardCreate())))
	router.Handle("GET "+prefix+"/api/users/{userId}/storyboards", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.handleGetUserStoryboards())))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users/{userId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handleStoryboardCreate()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/users/{userId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handleStoryboardCreate()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/users/{userId}/storyboards", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.Guard.EntityUserOnly(s.handleStoryboardCreate()))))
	router.Handle("GET "+prefix+"/api/storyboards", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetStoryboards())))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}", s.Guard.UserOnly(s.handleStoryboardGet()))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/estimation-scales", s.Guard.UserOnly(s.handleGetStoryboardEstimationScales()))

	// Storyboard color legend templates
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationColorLegendTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationColorLegendTemplateCreate()))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationColorLegendTemplateUpdate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationColorLegendTemplateDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamColorLegendTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateDelete())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamColorLegendTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateDelete())))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamColorLegendTemplates()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/color-legend-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateCreate())))))
	router.Handle("PUT "+prefix+"/api/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateUpdate())))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/color-legend-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamColorLegendTemplateDelete())))))

	router.Handle("GET "+prefix+"/api/storyboard-templates", s.Guard.UserOnly(s.handleGetPublicStoryboardTemplates()))
	router.Handle("GET "+prefix+"/api/admin/storyboard-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleGetAdminStoryboardTemplates())))
	router.Handle("POST "+prefix+"/api/admin/storyboard-templates", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminStoryboardTemplateCreate())))
	router.Handle("DELETE "+prefix+"/api/admin/storyboard-templates/{templateId}", s.Guard.UserOnly(s.Guard.AdminOnly(s.handleAdminStoryboardTemplateDelete())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationStoryboardTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationStoryboardTemplateCreate()))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/storyboard-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationStoryboardTemplateDelete()))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboardTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateCreate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateDelete())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/storyboard-templates/available", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetAvailableTeamStoryboardTemplates())))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboardTemplates()))))
	router.Handle("POST "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateCreate())))))
	router.Handle("DELETE "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateDelete())))))
	router.Handle("GET "+prefix+"/api/organizations/{orgId}/teams/{teamId}/storyboard-templates/available", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetAvailableTeamStoryboardTemplates())))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamStoryboardTemplates()))))
	router.Handle("POST "+prefix+"/api/teams/{teamId}/storyboard-templates", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateCreate())))))
	router.Handle("DELETE "+prefix+"/api/teams/{teamId}/storyboard-templates/{templateId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamStoryboardTemplateDelete())))))
	router.Handle("GET "+prefix+"/api/teams/{teamId}/storyboard-templates/available", s.Guard.UserOnly(s.Guard.TeamUserOnly(s.handleGetAvailableTeamStoryboardTemplates())))

	// A storyboard's view only link. The shared page is read by anyone with it, the token being the secret; with the
	// setting off none can be made or read, though they can still be removed.
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/share", s.Guard.UserOnly(s.handleGetStoryboardShare()))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/share", s.Guard.UserOnly(s.handleStoryboardShareCreate(sb)))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/share", s.Guard.UserOnly(s.handleStoryboardShareDelete(sb)))
	router.Handle("GET "+prefix+"/api/shared/storyboards/{token}", s.handleGetSharedStoryboard())
	// Storyboard operations
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}", s.Guard.UserOnly(s.handleStoryboardDelete(sb)))
	// Storyboard goal operations
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/goals", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardGoalAdd(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/goals/{goalId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardGoalUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/goals/{goalId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardGoalDelete(sb))))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/releases", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardReleaseAdd(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/releases/{releaseId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardReleaseUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/releases/{releaseId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardReleaseDelete(sb))))
	// Storyboard column operations
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/columns", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardColumnAdd(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/columns/{columnId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardColumnUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/columns/{columnId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardColumnDelete(sb))))
	// Storyboard activity operations
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/activities", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardActivityAdd(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/activities/{activityId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardActivityUpdate(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/activities/{activityId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardActivityDelete(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/activities/{activityId}/position", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardActivityMove(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/columns/{columnId}/activity", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardColumnActivityUpdate(sb))))
	// Storyboard story operations
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryAdd(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/name", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryNameUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/content", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryContentUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/color", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryColorUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/points", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryPointsUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/closed", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryClosedUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/status", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryStatusUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/link", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryLinkUpdate(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/move", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryMove(sb))))
	router.Handle("PUT "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/release", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryReleaseUpdate(sb))))
	// files attached to stories stay readable and removable when the feature is turned off
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleGetStoryboardStoryAttachments())))
	if s.Config.FeatureStoryboardAttachments {
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryAttachmentUpload(sb))))
	}
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleGetStoryboardStoryAttachment())))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryAttachmentDelete(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/stories/{storyId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoryDelete(sb))))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/history", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardHistory())))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/mentionable", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardMentionable())))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/import", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardImport(sb))))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/duplicate", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardDuplicate())))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/stories/transfer", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardStoriesTransfer(sb))))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/transfer-targets", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardTransferTargets())))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/archive", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardArchive())))
	router.Handle("GET "+prefix+"/api/storyboards/{storyboardId}/snapshots", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardSnapshots())))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/snapshots", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardSnapshotCreate(sb))))
	router.Handle("DELETE "+prefix+"/api/storyboards/{storyboardId}/snapshots/{snapshotId}", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardSnapshotDelete())))
	router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/snapshots/{snapshotId}/restore", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardSnapshotRestore(sb))))
	if s.Config.FeaturePoker {
		router.Handle("POST "+prefix+"/api/storyboards/{storyboardId}/poker", s.Guard.UserOnly(s.Guard.StoryboardUserOnly(s.handleStoryboardPokerSend(pokerSvc, sb))))
	}
}
