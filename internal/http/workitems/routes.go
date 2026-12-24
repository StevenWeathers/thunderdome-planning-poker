package workitems

import (
	"net/http"
)

// ProjectRoutes are the checks the routes of a project go through, which the rest of the app shares
type ProjectRoutes struct {
	// User lets those of the project through, Admin only its admins
	User  func(http.HandlerFunc) http.HandlerFunc
	Admin func(http.HandlerFunc) http.HandlerFunc
	// Announce tells those looking at the project that it changed
	Announce func(http.HandlerFunc) http.HandlerFunc
	// Drag guards moving work items by dragging them
	Drag func(http.HandlerFunc) http.HandlerFunc
}

// RegisterConnectionRoutes adds the routes of browsing a connected tool for issues
func (s *Service) RegisterConnectionRoutes(router *http.ServeMux, prefix string) {
	connections := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(h)))
	}
	router.Handle("POST "+prefix+"/api/users/{userId}/connections/{connectionId}/search", connections(s.Guard.EntityUserOnly(s.handleSearchConnectionIssues())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/projects", connections(s.Guard.EntityUserOnly(s.handleGetConnectionProjects())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/projects/{projectKey}/issue-types", connections(s.Guard.EntityUserOnly(s.handleGetConnectionProjectIssueTypes())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/containers", connections(s.Guard.EntityUserOnly(s.handleGetConnectionContainers())))
	router.Handle("GET "+prefix+"/api/users/{userId}/connections/{connectionId}/containers/{containerKey}/issue-types", connections(s.Guard.EntityUserOnly(s.handleGetConnectionIssueTypes())))
}

// RegisterSessionIssueRoutes adds the routes of the issues made from a session's records
func (s *Service) RegisterSessionIssueRoutes(router *http.ServeMux, base string, record string,
	userOnly func(http.HandlerFunc) http.HandlerFunc, session Session,
) {
	connections := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(h)))
	}
	router.Handle("GET "+base+"/issue-links", s.Guard.UserOnly(userOnly(s.handleGetSessionIssueLinks(session))))
	router.Handle("DELETE "+base+"/issue-links/{linkId}", connections(userOnly(s.handleDismissSessionIssueLink(session))))
	router.Handle("POST "+base+record+"/issues", connections(userOnly(s.handleCreateSessionIssue(session))))
}

// RegisterSessionWorkItemRoutes adds the routes of the work items made from a session's records
func (s *Service) RegisterSessionWorkItemRoutes(router *http.ServeMux, base string, record string,
	userOnly func(http.HandlerFunc) http.HandlerFunc, session Session,
) {
	router.Handle("GET "+base+"/work-items", s.Guard.UserOnly(userOnly(s.handleGetSessionWorkItems(session))))
	router.Handle("POST "+base+record+"/work-item", s.Guard.UserOnly(userOnly(s.handleCreateSessionWorkItem(session))))
	router.Handle("DELETE "+base+record+"/work-item", s.Guard.UserOnly(userOnly(s.handleUnlinkSessionWorkItem(session))))
}

// RegisterPokerImportRoute adds the route of importing issues as the stories of a game
func (s *Service) RegisterPokerImportRoute(router *http.ServeMux, prefix string, pokerSvc PokerImporter) {
	connections := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.SignedInOnly(s.Guard.RegisteredUserOnly(h)))
	}
	router.Handle("POST "+prefix+"/api/battles/{battleId}/imports", connections(s.handlePokerImport(pokerSvc)))
}

// RegisterScopeRoutes adds the routes of the types, statuses, workflows and custom fields of organizations, departments and
// teams
func (s *Service) RegisterScopeRoutes(router *http.ServeMux, prefix string) {
	// Work item types, statuses and priorities
	orgPath := prefix + "/api/organizations/{orgId}"
	deptPath := orgPath + "/departments/{departmentId}"
	router.Handle("GET "+orgPath+"/item-lookups", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationItemLookups()))))
	router.Handle("GET "+orgPath+"/custom-fields", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationCustomFields()))))
	router.Handle("POST "+orgPath+"/custom-fields", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationCustomFieldCreate()))))
	router.Handle("PUT "+orgPath+"/custom-fields/{fieldId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationCustomFieldUpdate()))))
	router.Handle("DELETE "+orgPath+"/custom-fields/{fieldId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationCustomFieldDelete()))))
	router.Handle("POST "+orgPath+"/item-lookups/{kind}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationItemLookupCreate()))))
	router.Handle("PUT "+orgPath+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationItemLookupUpdate()))))
	router.Handle("DELETE "+orgPath+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationItemLookupDelete()))))
	router.Handle("PUT "+orgPath+"/item-lookups/{kind}/{lookupId}/hidden", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationItemLookupHidden()))))
	router.Handle("GET "+deptPath+"/item-lookups", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentItemLookups()))))
	router.Handle("POST "+deptPath+"/item-lookups/{kind}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentItemLookupCreate()))))
	router.Handle("PUT "+deptPath+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentItemLookupUpdate()))))
	router.Handle("DELETE "+deptPath+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentItemLookupDelete()))))
	router.Handle("PUT "+deptPath+"/item-lookups/{kind}/{lookupId}/hidden", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentItemLookupHidden()))))
	// Work item workflow rules, which are a premium feature like custom lookups
	router.Handle("GET "+orgPath+"/item-workflow", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgUserOnly(s.handleGetOrganizationItemWorkflows()))))
	router.Handle("PUT "+orgPath+"/item-workflow/{typeId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.OrgAdminOnly(s.handleOrganizationItemWorkflowSave()))))
	router.Handle("GET "+deptPath+"/item-workflow", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentUserOnly(s.handleGetDepartmentItemWorkflows()))))
	router.Handle("PUT "+deptPath+"/item-workflow/{typeId}", s.Guard.UserOnly(s.Guard.SubscribedOrgOnly(s.Guard.DepartmentAdminOnly(s.handleDepartmentItemWorkflowSave()))))
	// a team's own subscription counts as well as its organization's, as it does for the team's projects
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath
		router.Handle("GET "+path+"/item-workflow", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamItemWorkflows()))))
		router.Handle("PUT "+path+"/item-workflow/{typeId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamItemWorkflowSave())))))
		router.Handle("GET "+path+"/custom-fields", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamCustomFields()))))
		router.Handle("POST "+path+"/custom-fields", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCustomFieldCreate())))))
		router.Handle("PUT "+path+"/custom-fields/{fieldId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCustomFieldUpdate())))))
		router.Handle("DELETE "+path+"/custom-fields/{fieldId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamCustomFieldDelete())))))
		router.Handle("GET "+path+"/item-lookups", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.handleGetTeamItemLookups()))))
		router.Handle("POST "+path+"/item-lookups/{kind}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamItemLookupCreate())))))
		router.Handle("PUT "+path+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamItemLookupUpdate())))))
		router.Handle("DELETE "+path+"/item-lookups/{kind}/{lookupId}", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamItemLookupDelete())))))
		router.Handle("PUT "+path+"/item-lookups/{kind}/{lookupId}/hidden", s.Guard.UserOnly(s.Guard.SubscribedTeamOnly(s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(s.handleTeamItemLookupHidden())))))
	}
}

// RegisterProjectRoutes adds the routes of the work items of a project, and of the users who hold them
func (s *Service) RegisterProjectRoutes(router *http.ServeMux, prefix string, wrap ProjectRoutes) {
	router.Handle("GET "+prefix+"/api/projects/{projectId}/work-summary", wrap.User(s.handleGetProjectWorkSummary()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/epic-timeline", wrap.User(s.handleGetProjectEpicTimeline()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-options", wrap.User(s.handleGetProjectItemOptions()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-workflow", wrap.User(s.handleGetProjectItemWorkflows()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-workflow/{typeId}", wrap.Admin(s.handleProjectItemWorkflowSave()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-lookups", wrap.Admin(s.handleGetProjectItemLookups()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/item-lookups/{kind}", wrap.Admin(s.handleProjectItemLookupCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}", wrap.Admin(s.handleProjectItemLookupUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}", wrap.Admin(s.handleProjectItemLookupDelete()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-lookups/{kind}/{lookupId}/hidden", wrap.Admin(s.handleProjectItemLookupHidden()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/assignable-users", wrap.User(s.handleGetProjectAssignableUsers()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-labels", wrap.User(s.handleGetProjectItemLabels()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-skills", wrap.User(s.handleGetProjectItemSkills()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/requirement-approval", wrap.Admin(s.handleSetRequirementApproval()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/approval", wrap.User(s.handleGetItemApproval()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/approval", wrap.User(s.handleItemApprovalSet()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/approval/request", wrap.User(s.handleItemApprovalRequest()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/approval/decision", wrap.User(s.handleItemApprovalDecide()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-views", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleGetItemViews())))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/item-views", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleItemViewCreate())))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-views/{viewId}", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleItemViewUpdate())))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-views/{viewId}", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleItemViewDelete())))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-templates", wrap.User(s.handleGetItemTemplates()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/item-templates", wrap.Admin(s.handleItemTemplateCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-templates/{templateId}", wrap.Admin(s.handleItemTemplateUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/item-templates/{templateId}", wrap.Admin(s.handleItemTemplateDelete()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/item-forms/{templateId}", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(wrap.Announce(s.handleItemFormSubmit()))))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/reporter-candidates", wrap.User(s.handleGetProjectReporterCandidates()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items", wrap.User(s.handleGetProjectItems()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items", wrap.User(s.handleProjectItemCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/item-bulk", wrap.User(s.handleProjectItemBulk()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/item-export", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectItemExport())))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}", wrap.User(s.handleGetProjectItem()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/skill-holders", wrap.User(s.handleGetItemSkillHolders()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}", wrap.User(s.handleProjectItemUpdate()))
	router.Handle("PATCH "+prefix+"/api/projects/{projectId}/items/{itemId}", wrap.User(s.handleProjectItemPatch()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}", wrap.User(s.handleProjectItemDelete()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/rank", wrap.User(wrap.Drag(s.handleProjectItemRank())))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/move", wrap.User(wrap.Drag(s.handleProjectItemMove())))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/history", wrap.User(s.handleGetProjectItemHistory()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/archive", wrap.User(s.handleProjectItemArchive()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/restore", wrap.User(s.handleProjectItemRestore()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/links", wrap.User(s.handleGetProjectItemLinks()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/links", wrap.User(s.handleProjectItemLinkCreate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/links/{linkId}", wrap.User(s.handleProjectItemLinkDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/link-candidates", wrap.User(s.handleGetProjectItemLinkCandidates()))
	router.Handle("GET "+prefix+"/api/users/{userId}/work-items", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetUserWorkItems()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/item-search", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleSearchUserWorkItems()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/item-query", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleQueryUserItems()))))
	router.Handle("GET "+prefix+"/api/users/{userId}/item-query-views", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleGetQueryViews()))))
	router.Handle("POST "+prefix+"/api/users/{userId}/item-query-views", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleQueryViewCreate()))))
	router.Handle("PUT "+prefix+"/api/users/{userId}/item-query-views/{viewId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleQueryViewUpdate()))))
	router.Handle("DELETE "+prefix+"/api/users/{userId}/item-query-views/{viewId}", s.Guard.UserOnly(s.Guard.EntityUserOnly(s.Guard.RegisteredUserOnly(s.handleQueryViewDelete()))))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/releases/{releaseId}/skill-gaps", wrap.User(s.handleGetProjectReleaseSkillGaps()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/sprints/{sprintId}/skill-gaps", wrap.User(s.handleGetProjectSprintSkillGaps()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/blocked-items", wrap.User(s.handleGetProjectBlockedItems()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/traceability", wrap.User(s.handleGetProjectTraceability()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/traceability/export", wrap.User(s.handleProjectTraceabilityExport()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-blockers", wrap.User(s.handleGetProjectItemBlockers()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/dependency-graph", wrap.User(s.handleGetProjectDependencyGraph()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", wrap.User(s.handleGetProjectItemWatch()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectItemWatch(true))))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/watch", s.Guard.UserOnly(s.Guard.ProjectReaderOnly(s.handleProjectItemWatch(false))))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/comments", wrap.User(s.handleGetItemComments()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/comments", wrap.User(s.handleItemCommentCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}", wrap.User(s.handleItemCommentUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}", wrap.User(s.handleItemCommentDelete()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions", wrap.User(s.handleItemCommentReactionAdd()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions/{reactionId}", wrap.User(s.handleItemCommentReactionDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments", wrap.User(s.handleGetItemAttachments()))
	if s.AttachmentsEnabled {
		router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments", wrap.User(s.handleItemAttachmentUpload()))
	}
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments/{attachmentId}", wrap.User(s.handleGetItemAttachment()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/attachments/{attachmentId}", wrap.User(s.handleItemAttachmentDelete()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/clone", wrap.User(s.handleProjectItemClone()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/clone-preview",
		wrap.User(s.handleGetProjectItemClonePreview()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/move-preview", wrap.User(s.handleGetProjectItemMovePreview()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/project", wrap.Admin(s.handleProjectItemMoveToProject()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/item-keys/{itemKey}", s.Guard.UserOnly(s.handleGetProjectItemByKey()))
	router.Handle("GET "+prefix+"/api/work-items/{itemId}/location", s.Guard.UserOnly(s.handleGetItemLocation()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/flag", wrap.User(s.handleItemFlagSet()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/pitch", wrap.User(s.handleSetItemPitch()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/nice-to-have", wrap.User(s.handleSetItemNiceToHave()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/hill-position", wrap.User(s.handleMoveItemOnHill()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/hill-moves", wrap.User(s.handleGetItemHillMoves()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/custom-fields", wrap.User(s.handleGetProjectCustomFields()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/custom-fields", wrap.Admin(s.handleProjectCustomFieldCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/custom-fields/{fieldId}", wrap.Admin(s.handleProjectCustomFieldUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/custom-fields/{fieldId}", wrap.Admin(s.handleProjectCustomFieldDelete()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/custom-fields", wrap.User(s.handleItemCustomFieldsSet()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/flag", wrap.User(s.handleItemFlagClear()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links", wrap.User(s.handleGetItemWebLinks()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links", wrap.User(s.handleItemWebLinkCreate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/web-links/{webLinkId}", wrap.User(s.handleItemWebLinkDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist", wrap.User(s.handleGetItemChecklist()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist", wrap.User(s.handleItemChecklistAdd()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}", wrap.User(s.handleItemChecklistUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}", wrap.User(s.handleItemChecklistDelete()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/checklist/{entryId}/convert", wrap.User(s.handleItemChecklistConvert()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria", wrap.User(s.handleGetItemAcceptanceCriteria()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria", wrap.User(s.handleItemAcceptanceAdd()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId}", wrap.User(s.handleItemAcceptanceUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId}", wrap.User(s.handleItemAcceptanceDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/code-links", wrap.User(s.handleGetItemCodeLinks()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/code-webhook", wrap.Admin(s.handleGetCodeWebhook()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/code-webhook", wrap.Admin(s.handleCodeWebhookRotate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/code-webhook", wrap.Admin(s.handleCodeWebhookDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/code-webhook/status-rules", wrap.Admin(s.handleGetCodeStatusRules()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/code-webhook/status-rules", wrap.Admin(s.handleSetCodeStatusRules()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/webhooks/code", s.handleCodeWebhook())
	router.Handle("GET "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog", wrap.User(s.handleGetItemWorklog()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog", wrap.User(s.handleItemWorklogCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog/{worklogId}", wrap.User(s.handleItemWorklogUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/items/{itemId}/worklog/{worklogId}", wrap.User(s.handleItemWorklogDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/time-categories", wrap.User(s.handleGetTimeCategories()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/time-categories", wrap.Admin(s.handleTimeCategoryCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/time-categories/{categoryId}", wrap.Admin(s.handleTimeCategoryUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/time-categories/{categoryId}", wrap.Admin(s.handleTimeCategoryDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/time-entries", wrap.User(s.handleGetTimeEntries()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/time-entries", wrap.User(s.handleTimeEntryCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/time-entries/{entryId}", wrap.User(s.handleTimeEntryUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/time-entries/{entryId}", wrap.User(s.handleTimeEntryDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/ceremonies", wrap.User(s.handleGetCeremonies()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/ceremonies", wrap.Admin(s.handleCeremonyCreate()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}", wrap.Admin(s.handleCeremonyUpdate()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}", wrap.Admin(s.handleCeremonyDelete()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}/occurrences", wrap.User(s.handleGetCeremonyOccurrences()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}/cancellations/{date}", wrap.Admin(s.handleCeremonyOccurrenceCancel()))
	router.Handle("DELETE "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}/cancellations/{date}", wrap.Admin(s.handleCeremonyOccurrenceRestore()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/ceremony-occurrences/pending", wrap.User(s.handleGetPendingCeremonies()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}/occurrences/{date}/confirm", wrap.User(s.handleCeremonyOccurrenceConfirm()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/ceremonies/{ceremonyId}/occurrences/{date}/skip", wrap.User(s.handleCeremonyOccurrenceSkip()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/time-suggestions", wrap.User(s.handleGetTimeSuggestions()))
	router.Handle("GET "+prefix+"/api/projects/{projectId}/ceremony-settings", wrap.User(s.handleGetCeremonySettings()))
	router.Handle("PUT "+prefix+"/api/projects/{projectId}/ceremony-settings", wrap.Admin(s.handleSetCeremonySettings()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/time-suggestions/{sourceType}/{sourceId}/confirm", wrap.User(s.handleTimeSuggestionConfirm()))
	router.Handle("POST "+prefix+"/api/projects/{projectId}/time-suggestions/{sourceType}/{sourceId}/dismiss", wrap.User(s.handleTimeSuggestionDismiss()))
}
