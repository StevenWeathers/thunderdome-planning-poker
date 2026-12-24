package workitems

import (
	"context"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// WorkItemDataSvc is what the work item handlers need of it
type WorkItemDataSvc interface {
	GetItemLookups(ctx context.Context, scope thunderdome.ItemScope) (*thunderdome.ItemLookups, error)
	CreateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup) error
	UpdateItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, entry *thunderdome.ItemLookup) error
	DeleteItemLookup(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, id string) error
	SetItemLookupHidden(ctx context.Context, scope thunderdome.ItemScope, kind thunderdome.ItemLookupKind, id string, hidden bool) error

	GetItemWorkflows(ctx context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ItemWorkflow, error)
	SetItemWorkflow(ctx context.Context, scope thunderdome.ItemScope, workflow thunderdome.ItemWorkflow) error
	GetProjectItemWorkflows(ctx context.Context, projectID string) ([]*thunderdome.ItemWorkflow, error)

	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
	GetItemAssignableUsers(ctx context.Context, projectID string) ([]*thunderdome.ItemAssignee, error)
	ListItems(ctx context.Context, projectID string, filter thunderdome.ItemFilter, limit int, offset int) ([]*thunderdome.Item, int, error)
	GetItem(ctx context.Context, projectID string, itemID string) (*thunderdome.Item, error)
	ExportItems(ctx context.Context, projectID string, itemIDs []string) ([]*thunderdome.ExportedItem, error)
	CreateItem(ctx context.Context, projectID string, userID string, input thunderdome.ItemInput) (*thunderdome.Item, error)
	UpdateItem(ctx context.Context, projectID string, itemID string, input thunderdome.ItemInput) (*thunderdome.Item, error)
	PatchItem(ctx context.Context, projectID string, itemID string, patch thunderdome.ItemPatch) (*thunderdome.Item, error)
	ChangeItems(ctx context.Context, projectID string, itemIDs []string, change thunderdome.ItemBulkChange) error
	GetWorkSummary(ctx context.Context, projectID string) (*thunderdome.ItemProgress, error)
	GetEpicTimeline(ctx context.Context, projectID string) (*thunderdome.EpicTimeline, error)
	DeleteItem(ctx context.Context, projectID string, itemID string, userID string, isAdmin bool) error
	RankItem(ctx context.Context, projectID string, itemID string, afterID string, beforeID string) error
	MoveItem(ctx context.Context, projectID string, itemID string, userID string, statusID string, afterID string, beforeID string) error
	ArchiveItem(ctx context.Context, projectID string, itemID string, userID string) error
	RestoreItem(ctx context.Context, projectID string, itemID string, userID string) error
	ListItemHistory(ctx context.Context, projectID string, itemID string, limit int, offset int) ([]*thunderdome.ItemHistoryEntry, int, error)

	ListItemRelations(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.ItemRelation, error)
	SearchItemRelationCandidates(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, search string) ([]*thunderdome.LinkedItem, error)
	AddItemRelation(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, relation string, otherID string) error
	RemoveItemRelation(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer, relationID string) error
	ListBlockedItems(ctx context.Context, projectID string) ([]string, error)
	GetTraceability(ctx context.Context, projectID string, releaseID string, viewer thunderdome.ItemViewer) (*thunderdome.Traceability, error)
	ListItemBlockers(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) (map[string][]*thunderdome.LinkedItem, error)
	GetDependencyGraph(ctx context.Context, projectID string, scope thunderdome.DependencyScope, viewer thunderdome.ItemViewer) (*thunderdome.DependencyGraph, error)
	GetSprintSkillGaps(ctx context.Context, projectID string, sprintID string, viewerID string, globalAdmin bool) (*thunderdome.SkillGaps, error)
	GetReleaseSkillGaps(ctx context.Context, projectID string, releaseID string, viewerID string, globalAdmin bool) (*thunderdome.SkillGaps, error)

	ListWork(ctx context.Context, viewer thunderdome.ItemViewer, view string, includeDone bool, limit int, offset int) ([]*thunderdome.FoundItem, int, error)
	SearchItems(ctx context.Context, viewer thunderdome.ItemViewer, search string, limit int, offset int) ([]*thunderdome.ItemSearchResult, int, error)
	QueryItems(ctx context.Context, viewer thunderdome.ItemViewer, input thunderdome.CrossItemQuery, limit int, offset int) ([]*thunderdome.CrossItem, int, error)
	ListQueryViews(ctx context.Context, userID string) ([]*thunderdome.QueryView, error)
	CreateQueryView(ctx context.Context, userID string, input thunderdome.QueryViewInput) (*thunderdome.QueryView, error)
	UpdateQueryView(ctx context.Context, userID string, viewID string, input thunderdome.QueryViewInput) (*thunderdome.QueryView, error)
	DeleteQueryView(ctx context.Context, userID string, viewID string) error

	IsItemWatched(ctx context.Context, projectID string, itemID string, userID string) (bool, error)
	SetItemWatch(ctx context.Context, projectID string, itemID string, userID string, watching bool) error

	ListItemLabels(ctx context.Context, projectID string) ([]string, error)
	GetProjectItemSkillCatalog(ctx context.Context, projectID string) (*thunderdome.ItemSkillCatalog, error)
	GetItemSkillHolders(ctx context.Context, projectID string, itemID string, viewerID string, globalAdmin bool) ([]*thunderdome.ItemSkillHolder, error)
	GetBoard(ctx context.Context, projectID string, boardID string) (*thunderdome.Board, error)
	GetItemApproval(ctx context.Context, projectID string, itemID string) (*thunderdome.ItemApproval, error)
	SetItemApproval(ctx context.Context, projectID string, itemID string, userID string, settings thunderdome.ItemApprovalSettings) error
	RequestItemApproval(ctx context.Context, projectID string, itemID string, userID string) error
	DecideItemApproval(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemApprovalDecisionInput) error
	SetRequirementApproval(ctx context.Context, projectID string, enabled bool) error
	ListItemViews(ctx context.Context, projectID string, userID string) ([]*thunderdome.ItemView, error)
	CreateItemView(ctx context.Context, projectID string, userID string, isAdmin bool, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error)
	UpdateItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string, input thunderdome.ItemViewInput) (*thunderdome.ItemView, error)
	DeleteItemView(ctx context.Context, projectID string, userID string, isAdmin bool, viewID string) error
	SearchItemReporters(ctx context.Context, projectID string, userID string, isAdmin bool, search string) ([]*thunderdome.ItemAssignee, error)

	ListItemAttachments(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemAttachment, int64, error)
	CreateItemAttachment(ctx context.Context, projectID string, itemID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteItemAttachment(ctx context.Context, projectID string, itemID string, attachmentID string, userID string, isAdmin bool) error

	CloneItem(ctx context.Context, projectID string, itemID string, userID string, title string) (*thunderdome.Item, error)
	PreviewItemClone(ctx context.Context, projectID string, itemID string,
		targetProjectID string) (*thunderdome.ItemMovePreview, error)
	CloneItemToProject(ctx context.Context, projectID string, itemID string, userID string, title string,
		targetProjectID string, mapping thunderdome.ItemMoveMapping, allowCreate bool) (*thunderdome.Item, error)
	PreviewItemMove(ctx context.Context, projectID string, itemID string, targetProjectID string) (*thunderdome.ItemMovePreview, error)
	MoveItemToProject(ctx context.Context, projectID string, itemID string, userID string, targetProjectID string, mapping thunderdome.ItemMoveMapping, allowCreate bool) (*thunderdome.Item, error)
	GetItemLocation(ctx context.Context, viewer thunderdome.ItemViewer, itemID string) (*thunderdome.ItemLocation, error)
	FindItemByKey(ctx context.Context, viewer thunderdome.ItemViewer, projectID string, key string) (*thunderdome.ItemLocation, error)
	CreateSessionWorkItem(ctx context.Context, projectID string, userID string, target thunderdome.IssueTarget, pathPrefix string) (*thunderdome.SessionWorkItem, error)
	SessionWorkItems(ctx context.Context, kind string, sessionID string, viewer thunderdome.ItemViewer) ([]*thunderdome.SessionWorkItem, error)
	UnlinkSessionWorkItem(ctx context.Context, target thunderdome.IssueTarget) error
	SetItemNiceToHave(ctx context.Context, projectID string, itemID string, userID string,
		niceToHave bool) (*thunderdome.Item, error)
	MoveItemOnHill(ctx context.Context, projectID string, itemID string, userID string,
		move thunderdome.HillMoveInput) (*thunderdome.Item, error)
	ListHillMoves(ctx context.Context, projectID string, itemID string) ([]*thunderdome.HillMove, error)
	SetItemPitch(ctx context.Context, projectID string, itemID string, userID string,
		patch thunderdome.ItemPitchPatch) (*thunderdome.Item, error)
	SetItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string) (*thunderdome.ItemFlag, error)
	ClearItemFlag(ctx context.Context, projectID string, itemID string, userID string, reason string) error
	ListOrganizationCustomFields(ctx context.Context, organizationID string) ([]*thunderdome.CustomField, error)
	CreateOrganizationCustomField(ctx context.Context, organizationID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateOrganizationCustomField(ctx context.Context, organizationID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteOrganizationCustomField(ctx context.Context, organizationID string, fieldID string) error
	ListTeamCustomFields(ctx context.Context, teamID string) ([]*thunderdome.CustomField, error)
	CreateTeamCustomField(ctx context.Context, teamID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateTeamCustomField(ctx context.Context, teamID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteTeamCustomField(ctx context.Context, teamID string, fieldID string) error
	GetProjectCustomFields(ctx context.Context, projectID string) ([]*thunderdome.CustomField, error)
	CreateProjectCustomField(ctx context.Context, projectID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	UpdateProjectCustomField(ctx context.Context, projectID string, fieldID string, input thunderdome.CustomFieldInput) (*thunderdome.CustomField, error)
	DeleteProjectCustomField(ctx context.Context, projectID string, fieldID string) error
	SetItemCustomFields(ctx context.Context, projectID string, itemID string, userID string,
		values map[string]any) (map[string]any, error)

	ListItemWebLinks(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemWebLink, error)
	CreateItemWebLink(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemWebLinkInput) (*thunderdome.ItemWebLink, error)
	DeleteItemWebLink(ctx context.Context, projectID string, itemID string, webLinkID string, userID string) error

	ListItemChecklist(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemChecklistEntry, error)
	AddItemChecklistEntries(ctx context.Context, projectID string, itemID string, userID string, texts []string) ([]*thunderdome.ItemChecklistEntry, error)
	UpdateItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string, patch thunderdome.ItemChecklistEntryPatch) (*thunderdome.ItemChecklistEntry, error)
	DeleteItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string) error
	ConvertItemChecklistEntry(ctx context.Context, projectID string, itemID string, entryID string, userID string) (*thunderdome.Item, error)
	ListItemAcceptanceCriteria(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemAcceptanceCriterion, error)
	AddItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemAcceptanceCriterionInput) (*thunderdome.ItemAcceptanceCriterion, error)
	UpdateItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string, userID string, patch thunderdome.ItemAcceptanceCriterionPatch) (*thunderdome.ItemAcceptanceCriterion, error)
	DeleteItemAcceptanceCriterion(ctx context.Context, projectID string, itemID string, criterionID string, userID string) error

	ListItemCodeLinks(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemCodeLink, error)
	RecordCodeEvent(ctx context.Context, projectID string, event thunderdome.CodeEvent) (thunderdome.CodeEventResult, error)
	GetCodeStatusRules(ctx context.Context, projectID string) (thunderdome.CodeStatusRules, error)
	SetCodeStatusRules(ctx context.Context, projectID string, rules thunderdome.CodeStatusRules) error
	GetCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error)
	RotateCodeWebhook(ctx context.Context, projectID string) (*thunderdome.CodeWebhook, error)
	DeleteCodeWebhook(ctx context.Context, projectID string) error
	GetCodeWebhookSecret(ctx context.Context, projectID string) (string, error)
	ListItemTemplates(ctx context.Context, projectID string) ([]*thunderdome.ItemTemplate, error)
	CreateItemTemplate(ctx context.Context, projectID string, input thunderdome.ItemTemplateInput) (*thunderdome.ItemTemplate, error)
	UpdateItemTemplate(ctx context.Context, projectID string, templateID string, input thunderdome.ItemTemplateInput) (*thunderdome.ItemTemplate, error)
	DeleteItemTemplate(ctx context.Context, projectID string, templateID string) error
	SubmitItemForm(ctx context.Context, projectID string, templateID string, userID string, submission thunderdome.ItemFormSubmission) (*thunderdome.Item, error)

	ListItemComments(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemComment, error)
	CreateItemComment(ctx context.Context, projectID string, itemID string, userID string, parentID string, content string) (*thunderdome.ItemComment, error)
	UpdateItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, content string) (*thunderdome.ItemComment, error)
	DeleteItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, isAdmin bool) error
	ReactToItemComment(ctx context.Context, projectID string, itemID string, commentID string, userID string, reaction string) error
	RemoveItemCommentReaction(ctx context.Context, projectID string, itemID string, commentID string, userID string, reactionID string) error

	ListItemWorklog(ctx context.Context, projectID string, itemID string) (*thunderdome.ItemWorklog, error)
	CreateItemWorklog(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.ItemWorklogInput) (*thunderdome.ItemWorklogEntry, error)
	UpdateItemWorklog(ctx context.Context, projectID string, itemID string, entryID string, userID string, input thunderdome.ItemWorklogInput) (*thunderdome.ItemWorklogEntry, error)
	DeleteItemWorklog(ctx context.Context, projectID string, itemID string, entryID string, userID string, isAdmin bool) error

	ListTimeCategories(ctx context.Context, projectID string, includeArchived bool) ([]*thunderdome.TimeCategory, error)
	CreateTimeCategory(ctx context.Context, projectID string, input thunderdome.TimeCategoryInput) (*thunderdome.TimeCategory, error)
	UpdateTimeCategory(ctx context.Context, projectID string, categoryID string, input thunderdome.TimeCategoryInput) (*thunderdome.TimeCategory, error)
	DeleteTimeCategory(ctx context.Context, projectID string, categoryID string) error
	ListTimeEntries(ctx context.Context, projectID string, filter thunderdome.TimeEntryFilter) ([]*thunderdome.TimeEntry, error)
	CreateTimeEntry(ctx context.Context, projectID string, userID string, input thunderdome.TimeEntryInput) (*thunderdome.TimeEntry, error)
	UpdateTimeEntry(ctx context.Context, projectID string, entryID string, userID string, input thunderdome.TimeEntryInput) (*thunderdome.TimeEntry, error)
	DeleteTimeEntry(ctx context.Context, projectID string, entryID string, userID string, isAdmin bool) error

	ListCeremonies(ctx context.Context, projectID string) ([]*thunderdome.ProjectCeremony, error)
	CreateCeremony(ctx context.Context, projectID string, userID string, input thunderdome.CeremonyInput) (*thunderdome.ProjectCeremony, error)
	UpdateCeremony(ctx context.Context, projectID string, ceremonyID string, input thunderdome.CeremonyInput) (*thunderdome.ProjectCeremony, error)
	DeleteCeremony(ctx context.Context, projectID string, ceremonyID string) error
	GetCeremony(ctx context.Context, projectID string, ceremonyID string) (*thunderdome.ProjectCeremony, error)
	CancelCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, day time.Time, userID string, cancelled bool) (*thunderdome.ProjectCeremony, error)
	ListPendingCeremonies(ctx context.Context, projectID string, userID string, now time.Time) ([]*thunderdome.PendingCeremonyOccurrence, error)
	ConfirmCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, userID string, day time.Time, minutes int, now time.Time) (*thunderdome.TimeEntry, error)
	SkipCeremonyOccurrence(ctx context.Context, projectID string, ceremonyID string, userID string, day time.Time, now time.Time) error
	ListTimeSuggestions(ctx context.Context, projectID string, userID string, now time.Time) ([]*thunderdome.TimeSuggestion, error)
	GetCeremonySettings(ctx context.Context, projectID string) (thunderdome.CeremonySettings, error)
	SetCeremonySettings(ctx context.Context, projectID string, settings thunderdome.CeremonySettings) error
	ConfirmTimeSuggestion(ctx context.Context, projectID string, userID string, sourceType string, sourceID string, confirmation thunderdome.TimeSuggestionConfirmation, now time.Time) (*thunderdome.TimeEntry, error)
	DismissTimeSuggestion(ctx context.Context, projectID string, userID string, sourceType string, sourceID string, now time.Time) error
}

// IntegrationSvc is what the work item handlers need of it
type IntegrationSvc interface {
	Search(ctx context.Context, actor integration.Actor, connectionID string, query string, cursor string) (thunderdome.IssuePage, error)
	Issues(ctx context.Context, actor integration.Actor, connectionID string, keys []string) (thunderdome.Connection, []thunderdome.ExternalIssue, error)
	Projects(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	ProjectIssueTypes(ctx context.Context, actor integration.Actor, connectionID string, projectKey string) ([]thunderdome.IssueType, error)
	Containers(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	IssueTypes(ctx context.Context, actor integration.Actor, connectionID string, containerKey string) ([]thunderdome.IssueType, error)
	CreateIssue(ctx context.Context, actor integration.Actor, target thunderdome.IssueTarget, request integration.CreateIssueRequest) (thunderdome.IssueLink, error)
	SessionLinks(ctx context.Context, kind string, sessionID string) ([]*thunderdome.IssueLink, error)
	DismissLink(ctx context.Context, kind string, sessionID string, linkID string) error
	// WakeJobs has queued jobs run now, and SetStoriesNotifier gives what is told when a job changes a game's stories
	WakeJobs()
}

// OrganizationDataSvc is what the work item handlers need of it
type OrganizationDataSvc interface {
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)

	DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error)
}

// ProjectDataSvc is what the work item handlers need of it
type ProjectDataSvc interface {
	GetProjectByID(ctx context.Context, projectID string) (*thunderdome.Project, error)

	// Member-related operations
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
}

// TeamDataSvc is what the work item handlers need of it
type TeamDataSvc interface {
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}
