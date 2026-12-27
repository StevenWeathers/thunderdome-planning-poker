package projectapi

import (
	"context"
	"io"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DiagramDataSvc stores the diagrams of projects
type DiagramDataSvc interface {
	ListDiagramTemplates(ctx context.Context, projectID string) ([]*thunderdome.DiagramTemplate, error)
	CreateDiagramTemplate(ctx context.Context, projectID string, diagramID string, userID string, name string) error
	RenameDiagramTemplate(ctx context.Context, projectID string, templateID string, name string) error
	DeleteDiagramTemplate(ctx context.Context, projectID string, templateID string) error
	GetDiagramShare(ctx context.Context, projectID string, diagramID string) (*thunderdome.DiagramShare, error)
	CreateDiagramShare(ctx context.Context, projectID string, diagramID string, version int) (string, error)
	DeleteDiagramShare(ctx context.Context, projectID string, diagramID string) error
	GetSharedDiagram(ctx context.Context, token string) (*thunderdome.SharedDiagram, error)
	ListDiagrams(ctx context.Context, projectID string, userID string) ([]*thunderdome.Diagram, error)
	GetDiagramApproval(ctx context.Context, projectID string, diagramID string,
		version int) (*thunderdome.DiagramApproval, error)
	SetDiagramApprovalRule(ctx context.Context, projectID string, diagramID string, version int, min int) error
	RequestDiagramApproval(ctx context.Context, projectID string, diagramID string, userID string, version int,
		approverIDs []string) error
	DecideDiagramApproval(ctx context.Context, projectID string, diagramID string, userID string, version int,
		decision string, note string) error
	RemoveDiagramApprover(ctx context.Context, projectID string, diagramID string, version int, approverID string,
		isAdmin bool) error
	DropForeignDiagramLinks(ctx context.Context, projectID string, data *thunderdome.DiagramData) error
	IsDiagramFavorite(ctx context.Context, projectID string, diagramID string, userID string) (bool, error)
	SetDiagramFavorite(ctx context.Context, projectID string, diagramID string, userID string, favorite bool) error
	GetDiagram(ctx context.Context, projectID string, diagramID string) (*thunderdome.Diagram, error)
	CreateDiagram(ctx context.Context, projectID string, userID string, name string,
		data thunderdome.DiagramData) (*thunderdome.Diagram, error)
	UpdateDiagram(ctx context.Context, projectID string, diagramID string, userID string, name string,
		data thunderdome.DiagramData, revision int) (*thunderdome.Diagram, error)
	DeleteDiagram(ctx context.Context, projectID string, diagramID string) error
	IsDiagramWatched(ctx context.Context, projectID string, diagramID string, userID string) (bool, error)
	SetDiagramWatch(ctx context.Context, projectID string, diagramID string, userID string, watching bool) error
	ListDiagramComments(ctx context.Context, projectID string, diagramID string) ([]*thunderdome.DiagramComment, error)
	AddDiagramComment(ctx context.Context, projectID string, diagramID string, userID string, html string,
		parentID string, targetID string) error
	UpdateDiagramComment(ctx context.Context, projectID string, diagramID string, userID string, commentID string,
		html string) error
	DeleteDiagramComment(ctx context.Context, projectID string, diagramID string, userID string, commentID string,
		isAdmin bool) error
	ResolveDiagramComment(ctx context.Context, projectID string, diagramID string, userID string, commentID string,
		resolved bool) error
	AddDiagramCommentReaction(ctx context.Context, projectID string, diagramID string, userID string, commentID string,
		reaction string) error
	RemoveDiagramCommentReaction(ctx context.Context, projectID string, diagramID string, userID string,
		reactionID string) error
	ListDiagramHistory(ctx context.Context, projectID string, diagramID string) ([]*thunderdome.DiagramHistoryEntry, error)
	GetDiagramHistoryEntry(ctx context.Context, projectID string, diagramID string,
		entryID string) (*thunderdome.DiagramHistoryEntry, error)
	RestoreDiagramHistory(ctx context.Context, projectID string, diagramID string, userID string, entryID string) error
	RestoreDiagramVersion(ctx context.Context, projectID string, diagramID string, userID string, version int) error
	GetViewableDiagramVersion(ctx context.Context, viewerID string, diagramID string,
		version int) (*thunderdome.DiagramVersion, error)
	ListDiagramLabels(ctx context.Context, projectID string) ([]*thunderdome.DiagramLabel, error)
	CreateDiagramLabel(ctx context.Context, projectID string, name string, color string) (*thunderdome.DiagramLabel, error)
	UpdateDiagramLabel(ctx context.Context, projectID string, labelID string, name string, color string) error
	DeleteDiagramLabel(ctx context.Context, projectID string, labelID string) error
	CloneDiagram(ctx context.Context, projectID string, diagramID string, userID string, targetID string, name string,
		version int) (*thunderdome.Diagram, error)
	MoveDiagram(ctx context.Context, projectID string, diagramID string, targetID string) error
	FindDiagram(ctx context.Context, viewerID string, diagramID string) (string, error)
	SetDiagramDetails(ctx context.Context, projectID string, diagramID string, description string, labelIDs []string) error
	ListItemDiagrams(ctx context.Context, projectID string, itemID string) ([]*thunderdome.ItemDiagram, error)
	AttachDiagram(ctx context.Context, projectID string, itemID string, diagramID string, userID string) error
	DetachDiagram(ctx context.Context, projectID string, itemID string, diagramID string) error
	ApplyDiagramOps(ctx context.Context, projectID string, diagramID string, userID string,
		ops []thunderdome.DiagramOp) (int, error)
	PublishDiagram(ctx context.Context, projectID string, diagramID string, userID string, note string,
		revision int) (int, error)
	ListDiagramVersions(ctx context.Context, projectID string, diagramID string) ([]*thunderdome.DiagramVersion, error)
	GetDiagramVersion(ctx context.Context, projectID string, diagramID string,
		version int) (*thunderdome.DiagramVersion, error)
}

// WorkItemDataSvc is what these handlers need of it
type WorkItemDataSvc interface {
	CheckGameItems(ctx context.Context, projectID string, userID string, itemIDs []string) error

	ListProjectTemplates(ctx context.Context, scope thunderdome.ItemScope) ([]*thunderdome.ProjectTemplate, error)
	CreateProjectTemplate(ctx context.Context, projectID string, userID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error)
	ReplaceProjectTemplate(ctx context.Context, projectID string, templateID string, input thunderdome.ProjectTemplateInput) (*thunderdome.ProjectTemplate, error)
	UpdateProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string, name string) (*thunderdome.ProjectTemplate, error)
	DeleteProjectTemplate(ctx context.Context, scope thunderdome.ItemScope, templateID string) error
	CreateProjectFromTemplate(ctx context.Context, project *thunderdome.Project, templateID string, userID string, waiveSubscription bool) error
	ExportProject(ctx context.Context, projectID string, w io.Writer) error
	GetItemIncident(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) (*thunderdome.Incident, error)
	UpdateItemIncident(ctx context.Context, projectID string, itemID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.IncidentInput) (*thunderdome.Incident, error)
	ListIncidentServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) ([]thunderdome.IncidentService, error)
	ListIncidentRunbooks(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]thunderdome.IncidentRunbook, error)
	ListIncidentEvents(ctx context.Context, projectID string, itemID string) ([]*thunderdome.IncidentEvent, error)
	AddIncidentEvent(ctx context.Context, projectID string, itemID string, userID string, input thunderdome.IncidentEventInput) (*thunderdome.IncidentEvent, error)
	UpdateIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string, patch thunderdome.IncidentEventPatch) (*thunderdome.IncidentEvent, error)
	DeleteIncidentEvent(ctx context.Context, projectID string, itemID string, eventID string) error
	ListIncidentActions(ctx context.Context, projectID string, itemID string, viewer thunderdome.ItemViewer) ([]*thunderdome.IncidentAction, error)
	CreateIncidentAction(ctx context.Context, projectID string, itemID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.IncidentActionInput) (*thunderdome.IncidentAction, error)
	GetIncidentReport(ctx context.Context, projectID string, days int, viewer thunderdome.ItemViewer) (*thunderdome.IncidentReport, error)

	ListReleases(ctx context.Context, projectID string) ([]*thunderdome.Release, error)
	GetRelease(ctx context.Context, projectID string, releaseID string) (*thunderdome.Release, error)
	CreateRelease(ctx context.Context, projectID string, userID string, input thunderdome.ReleaseInput) (*thunderdome.Release, error)
	UpdateRelease(ctx context.Context, projectID string, releaseID string, input thunderdome.ReleaseInput) (*thunderdome.Release, error)
	DeleteRelease(ctx context.Context, projectID string, releaseID string, userID string) error
	ShipRelease(ctx context.Context, projectID string, releaseID string, userID string, unfinished string, targetID string, publishNotes bool) error
	ReopenRelease(ctx context.Context, projectID string, releaseID string) error
	GetReleaseNotes(ctx context.Context, projectID string, releaseID string) (*thunderdome.ReleaseNotes, error)
	SaveReleaseNotes(ctx context.Context, projectID string, releaseID string, userID string, input thunderdome.ReleaseNotesInput) (*thunderdome.ReleaseNotes, error)
	PublishReleaseNotes(ctx context.Context, projectID string, releaseID string, userID string) (*thunderdome.ReleaseNotes, error)
	UnpublishReleaseNotes(ctx context.Context, projectID string, releaseID string) (*thunderdome.ReleaseNotes, error)
	ListReleaseNotesItems(ctx context.Context, projectID string, releaseID string) ([]*thunderdome.ReleaseNotesItemGroup, error)
	SetItemsRelease(ctx context.Context, projectID string, userID string, itemIDs []string, releaseID string, includeChildren bool, isAdmin bool) error

	ListSprints(ctx context.Context, projectID string, teamID string) ([]*thunderdome.Sprint, error)
	GetSprint(ctx context.Context, projectID string, sprintID string) (*thunderdome.Sprint, error)
	CreateSprint(ctx context.Context, projectID string, userID string, input thunderdome.SprintInput) (*thunderdome.Sprint, error)
	UpdateSprint(ctx context.Context, projectID string, sprintID string, input thunderdome.SprintInput) (*thunderdome.Sprint, error)
	DeleteSprint(ctx context.Context, projectID string, sprintID string, userID string) error
	StartSprint(ctx context.Context, projectID string, sprintID string, startDate string, endDate string) error
	CompleteSprint(ctx context.Context, projectID string, sprintID string, userID string, unfinished string, targetID string,
		extend ...thunderdome.SprintExtension) ([]*thunderdome.SprintDropItem, error)
	DropSprint(ctx context.Context, projectID string, sprintID string, userID string, statusID string,
		extend ...thunderdome.SprintExtension) ([]*thunderdome.SprintDropItem, error)
	GetSprintDropPreview(ctx context.Context, projectID string, sprintID string) (*thunderdome.SprintDropPreview, error)
	ListSprintReport(ctx context.Context, projectID string, sprintID string) ([]*thunderdome.SprintReportItem, error)
	ReopenSprint(ctx context.Context, projectID string, sprintID string, userID string) error
	GetSprintCapacity(ctx context.Context, projectID string, sprintID string) (*thunderdome.SprintCapacity, error)
	SetSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string, input thunderdome.SprintCapacityInput) error
	ClearSprintCapacity(ctx context.Context, projectID string, sprintID string, userID string) error
	SetItemsCooldown(ctx context.Context, projectID string, userID string, itemIDs []string, sprintID string, includeChildren bool, afterID string, beforeID string) error
	SetItemsSprint(ctx context.Context, projectID string, userID string, itemIDs []string, sprintID string, includeChildren bool, afterID string, beforeID string) error
	ListProjectLabels(ctx context.Context, projectID string) ([]*thunderdome.ProjectLabel, error)
	CreateProjectLabel(ctx context.Context, projectID string, input thunderdome.ProjectLabelInput) (*thunderdome.ProjectLabel, error)
	UpdateProjectLabel(ctx context.Context, projectID string, labelID string, userID string, input thunderdome.ProjectLabelInput) (*thunderdome.ProjectLabel, error)
	DeleteProjectLabel(ctx context.Context, projectID string, labelID string, userID string) error
	MergeProjectLabels(ctx context.Context, projectID string, targetID string, sourceIDs []string, userID string) (*thunderdome.ProjectLabel, error)
	ListBoards(ctx context.Context, projectID string) ([]*thunderdome.Board, error)
	CreateBoard(ctx context.Context, projectID string, input thunderdome.BoardInput) (*thunderdome.Board, error)
	UpdateBoard(ctx context.Context, projectID string, boardID string, input thunderdome.BoardInput) (*thunderdome.Board, error)
	SetDefaultBoard(ctx context.Context, projectID string, boardID string) error
	DeleteBoard(ctx context.Context, projectID string, boardID string) error
	GetBoardLimits(ctx context.Context, projectID string, boardID string) (thunderdome.BoardLimits, error)
	SetBoardLimits(ctx context.Context, projectID string, boardID string, limits thunderdome.BoardLimits) error
	GetBoardSettings(ctx context.Context, projectID string, boardID string) (thunderdome.BoardSettings, error)
	SetBoardSettings(ctx context.Context, projectID string, boardID string, settings thunderdome.BoardSettings) error
	GetProjectAutomation(ctx context.Context, projectID string) (thunderdome.ProjectAutomation, error)
	SetProjectAutomation(ctx context.Context, projectID string, automation thunderdome.ProjectAutomation) error

	CreateImage(ctx context.Context, projectID string, userID string, image thunderdome.ProjectImage,
		maxTotalBytes int64) (string, error)
	GetImage(ctx context.Context, projectID string, imageID string) (*thunderdome.ProjectImage, error)

	GetProjectDefinition(ctx context.Context, projectID string) (*thunderdome.ProjectDefinition, error)
	CreateDefinitionCriterion(ctx context.Context, projectID string, userID string, input thunderdome.DefinitionCriterionInput) (*thunderdome.DefinitionCriterion, error)
	UpdateDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string, text string) (*thunderdome.DefinitionCriterion, error)
	DeleteDefinitionCriterion(ctx context.Context, projectID string, criterionID string, userID string) error
	SetDefinitionRules(ctx context.Context, projectID string, rules []*thunderdome.DefinitionRule) error

	GetProjectScoring(ctx context.Context, projectID string) (*thunderdome.ScoringModel, error)
	SetProjectScoring(ctx context.Context, projectID string, input thunderdome.ScoringModelInput) (*thunderdome.ScoringModel, error)
	DeleteProjectScoring(ctx context.Context, projectID string) error
	RankItemsByScore(ctx context.Context, projectID string) (int, error)
	ListProjectWebhooks(ctx context.Context, projectID string) ([]*thunderdome.ProjectWebhook, error)
	CreateProjectWebhook(ctx context.Context, projectID string, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateProjectWebhook(ctx context.Context, projectID string, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteProjectWebhook(ctx context.Context, projectID string, webhookID string) error
	RotateProjectWebhookSecret(ctx context.Context, projectID string, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingProjectWebhook(ctx context.Context, projectID string, webhookID string) error
	ListWebhookDeliveries(ctx context.Context, projectID string, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverWebhook(ctx context.Context, projectID string, webhookID string, deliveryID string) error
	GetBoard(ctx context.Context, projectID string, boardID string) (*thunderdome.Board, error)
	// AddItemsToGame adds stories for the items the user can open
	AddItemsToGame(ctx context.Context, pokerID string, userID string, itemIDs []string,
		itemLink func(projectID string, itemID string) string) error
}

// CatalogDataSvc is what these handlers need of it
type CatalogDataSvc interface {
	ListServices(ctx context.Context, scope thunderdome.CatalogScope, filter thunderdome.CatalogFilter) ([]*thunderdome.CatalogService, error)
	GetService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, viewer thunderdome.ItemViewer) (*thunderdome.CatalogServiceDetail, error)
	CreateService(ctx context.Context, scope thunderdome.CatalogScope, userID string, input thunderdome.CatalogServiceInput) (*thunderdome.CatalogService, error)
	UpdateService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, input thunderdome.CatalogServiceInput) (*thunderdome.CatalogService, error)
	DeleteService(ctx context.Context, scope thunderdome.CatalogScope, serviceID string) error
	ListCandidates(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, viewer thunderdome.ItemViewer, kind string, text string) ([]thunderdome.CatalogRelated, error)
	AddRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, userID string, viewer thunderdome.ItemViewer, kind string, targetID string) error
	RemoveRelated(ctx context.Context, scope thunderdome.CatalogScope, serviceID string, kind string, targetID string) error
	ListProjectServices(ctx context.Context, projectID string, viewer thunderdome.ItemViewer) ([]*thunderdome.CatalogService, error)
}

// PersonaTemplateDataSvc is what these handlers need of it
type PersonaTemplateDataSvc interface {
	GetPersonaTemplates(ctx context.Context, organizationID string, teamID string) ([]*thunderdome.PersonaTemplate, error)
	GetStoryboardPersonaTemplates(ctx context.Context, storyboardID string, subscriptionsEnabled bool) ([]*thunderdome.PersonaTemplate, error)
	CreatePersonaTemplate(ctx context.Context, template *thunderdome.PersonaTemplate) error
	UpdatePersonaTemplate(ctx context.Context, template *thunderdome.PersonaTemplate) error
	DeletePersonaTemplate(ctx context.Context, organizationID string, teamID string, templateID string) error
}

// StoryboardDataSvc is what these handlers need of it
type StoryboardDataSvc interface {
	CreateStoryboard(ctx context.Context, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	TeamCreateStoryboard(ctx context.Context, TeamID string, ownerID string, storyboardName string, joinCode string, facilitatorCode string, estimationScaleID string, colorLegend []*thunderdome.Color) (*thunderdome.Storyboard, error)
	ConfirmStoryboardFacilitator(storyboardID string, userID string) error
}

// ProjectDataSvc is what these handlers need of it
type ProjectDataSvc interface {
	IsUserProjectMember(ctx context.Context, userID string, projectID string) (bool, string, error)
	ListOpenProjects(ctx context.Context, viewerID string, excludeID string,
		feature string) ([]*thunderdome.ProjectChoice, error)
	// Basic CRUD operations
	CreateProject(ctx context.Context, project *thunderdome.Project) error
	GetProjectByID(ctx context.Context, projectID string) (*thunderdome.Project, error)
	UpdateProject(ctx context.Context, project *thunderdome.Project) error
	DeleteProject(ctx context.Context, projectID string) error
	ListProjects(ctx context.Context, limit int, offset int) ([]*thunderdome.Project, int, error)
	// Status updates say how a project is going, the latest being its health. Those who follow them are told of each.
	ListProjectUpdates(ctx context.Context, projectID string) ([]*thunderdome.ProjectUpdate, error)
	CreateProjectUpdate(ctx context.Context, projectID string, userID string, input thunderdome.ProjectUpdateInput) (*thunderdome.ProjectUpdate, error)
	DeleteProjectUpdate(ctx context.Context, projectID string, updateID string) error
	IsProjectWatched(ctx context.Context, projectID string, userID string) (bool, error)
	SetProjectWatch(ctx context.Context, projectID string, userID string, watching bool) error
	IsProjectFavorite(ctx context.Context, projectID string, userID string) (bool, error)
	SetProjectFavorite(ctx context.Context, projectID string, userID string, favorite bool) error
	ProjectUpdateAudience(ctx context.Context, projectID string, admins bool) ([]string, error)
	// An archived project is read only, and left out of lists and the work across projects, until it is restored
	ArchiveProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string, userID string) error
	RestoreProject(ctx context.Context, owner thunderdome.ProjectOwnerFilter, projectID string) error
	GetProjectScope(ctx context.Context, projectID string) (*thunderdome.ProjectScope, error)
	GetProjectContext(ctx context.Context, projectID string, userID string) (*thunderdome.ProjectContext, error)
	SetProjectFeatures(ctx context.Context, projectID string, disabled []string) error
	SetCycleSettings(ctx context.Context, projectID string, settings thunderdome.CycleSettings) error
	SetSprintSettings(ctx context.Context, projectID string, settings thunderdome.SprintSettings) error
	SetCooldownSettings(ctx context.Context, projectID string, settings thunderdome.CooldownSettings) error
	SetAppetiteSettings(ctx context.Context, projectID string, settings thunderdome.AppetiteSettings) (thunderdome.AppetiteSettings, error)
	GetUserProjects(ctx context.Context, userID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.UserProject, int, error)
	GetProjectUsers(ctx context.Context, projectID string, limit int, offset int) ([]*thunderdome.ProjectUser, int, error)
	ProjectAddUser(ctx context.Context, projectID string, userID string, role string) error
	ProjectUpdateUser(ctx context.Context, projectID string, userID string, role string) error
	ProjectRemoveUser(ctx context.Context, projectID string, userID string) error
	ProjectRefuseDisabled(ctx context.Context, projectID string, userID string, email string) error
	ProjectInviteUser(ctx context.Context, projectID string, email string, role string) (string, error)
	ProjectGetUserInvites(ctx context.Context, projectID string) ([]thunderdome.ProjectUserInvite, error)
	ProjectDeleteUserInvite(ctx context.Context, projectID string, inviteID string) error
	ProjectRenewUserInvite(ctx context.Context, projectID string, inviteID string) (thunderdome.ProjectUserInvite, error)

	GetLinkableSessions(ctx context.Context, kind thunderdome.ProjectSessionKind, projectID string, userID string, search string, limit int, offset int) ([]*thunderdome.ProjectSession, int, error)

	// Teams taking part in organization and department projects
	GetProjectTeams(ctx context.Context, projectID string, userID string) ([]*thunderdome.ProjectTeam, error)
	GetAvailableProjectTeams(ctx context.Context, projectID string) ([]*thunderdome.ProjectTeam, error)
	ProjectAddTeam(ctx context.Context, projectID string, teamID string) error
	ProjectRemoveTeam(ctx context.Context, projectID string, teamID string) error
	GetProjectAvailableUsers(ctx context.Context, projectID string) ([]*thunderdome.ProjectUser, error)

	// Organization-scoped operations
	GetOrganizationProjectsInTrouble(ctx context.Context, organizationID string, viewerID string) ([]*thunderdome.TroubledProject, error)
	GetProjectsByOrganization(ctx context.Context, organizationID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateOrganizationProject(ctx context.Context, project *thunderdome.Project) error
	DeleteOrganizationProject(ctx context.Context, orgID string, projectID string) error

	// Department-scoped operations
	GetProjectsByDepartment(ctx context.Context, departmentID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateDepartmentProject(ctx context.Context, project *thunderdome.Project) error
	DeleteDepartmentProject(ctx context.Context, deptID string, projectID string) error

	// Team-scoped operations
	GetProjectsByTeam(ctx context.Context, teamID string, viewerID string, limit int, offset int, opts thunderdome.ProjectListOptions) ([]*thunderdome.Project, int, error)
	UpdateTeamProject(ctx context.Context, project *thunderdome.Project) error
	DeleteTeamProject(ctx context.Context, teamID string, projectID string) error
	ListStoryboards(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Storyboard, error)
	RemoveStoryboard(ctx context.Context, projectID string, storyboardID string) error

	// Project associated Retros
	AssociateRetro(ctx context.Context, projectID string, retroID string) error
	ListRetros(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Retro, error)
	RemoveRetro(ctx context.Context, projectID string, retroID string) error
	ListPokerGames(ctx context.Context, projectId string, limit int, offset int) ([]*thunderdome.Poker, error)
	RemovePokerGame(ctx context.Context, projectID string, pokerID string) error
	// Project associated Poker Games
	AssociatePoker(ctx context.Context, projectID string, pokerID string) error
	ProjectUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.ProjectUserInvite, error)
	// Project associated Storyboards
	AssociateStoryboard(ctx context.Context, projectID string, storyboardID string) error
}

// PokerDataSvc is what these handlers need of it
type PokerDataSvc interface {
	// ConfirmFacilitator confirms a user as a facilitator for a Planning Poker game
	ConfirmFacilitator(pokerID string, userID string) error
	// AddFacilitatorsByEmail adds facilitators to a Planning Poker game by email
	AddFacilitatorsByEmail(ctx context.Context, pokerID string, facilitatorEmails []string) ([]string, error)
	// GetOrganizationEstimationScales retrieves a list of estimation scales for an organization
	GetOrganizationEstimationScales(ctx context.Context, orgID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// GetTeamEstimationScales retrieves a list of estimation scales for a team
	GetTeamEstimationScales(ctx context.Context, teamID string, limit, offset int) ([]*thunderdome.EstimationScale, int, error)
	// CreateGame creates a new Planning Poker game
	CreateGame(ctx context.Context, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// TeamCreateGame creates a new Planning Poker game for a team
	TeamCreateGame(ctx context.Context, teamID string, facilitatorID string, name string, estimationScaleID string, pointValuesAllowed []string, stories []*thunderdome.Story, autoFinishVoting bool, pointAverageRounding string, joinCode string, facilitatorCode string, hideVoterIdentity bool, votingMode string, voteTimer thunderdome.PokerVoteTimer) (*thunderdome.Poker, error)
	// GetDefaultPublicEstimationScale retrieves the default public estimation scale
	GetDefaultPublicEstimationScale(ctx context.Context) (*thunderdome.EstimationScale, error)
	// GetEstimationScale retrieves an estimation scale by its ID
	GetEstimationScale(ctx context.Context, scaleID string) (*thunderdome.EstimationScale, error)
}

// RetroTemplateDataSvc is what these handlers need of it
type RetroTemplateDataSvc interface {
	// GetTemplatesByOrganization retrieves all templates for a specific organization
	GetTemplatesByOrganization(ctx context.Context, organizationID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplatesByTeam retrieves all templates for a specific team
	GetTemplatesByTeam(ctx context.Context, teamID string) ([]*thunderdome.RetroTemplate, error)
	// GetTemplateByID retrieves a specific template by its ID
	GetTemplateByID(ctx context.Context, templateID string) (*thunderdome.RetroTemplate, error)
	// GetDefaultPublicTemplate retrieves the default public template
	GetDefaultPublicTemplate(ctx context.Context) (*thunderdome.RetroTemplate, error)
}

// RetroDataSvc is what these handlers need of it
type RetroDataSvc interface {
	RetroConfirmFacilitator(retroID string, userID string) error
	CreateRetro(ctx context.Context, ownerID, teamID string, retroName, joinCode, facilitatorCode string, maxVotes int, brainstormVisibility string, phaseAutoAdvance bool, allowCumulativeVoting bool, hideVotesDuringVoting bool, skipPrimeDirective bool, templateID string, flow thunderdome.RetroFlowSettings) (*thunderdome.Retro, error)
}

// OrganizationDataSvc is what these handlers need of it
type OrganizationDataSvc interface {
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
}

// TeamDataSvc is what these handlers need of it
type TeamDataSvc interface {
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}

// UserDataSvc is what these handlers need of it
type UserDataSvc interface {
	GetUserByEmail(ctx context.Context, email string) (*thunderdome.User, error)
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Email is what these handlers need of it
type Email interface {
	SendProjectInvite(projectName string, userEmail string, code string) error
	SendProjectAdded(projectName string, userEmail string, projectID string) error
}

// IntegrationSvc is what these handlers need of it
type IntegrationSvc interface {
	StartImport(ctx context.Context, actor integration.Actor, projectID string, connectionID string, containerKey string) (thunderdome.ProjectImport, error)
	StartFileImport(ctx context.Context, actor integration.Actor, projectID string, source thunderdome.ProjectImport, items []thunderdome.ImportItem) (thunderdome.ProjectImport, error)
	GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error)
	CancelImport(ctx context.Context, projectID string, importID string) error
	StartImportRun(ctx context.Context, projectID string, importID string, canCreate bool) error
	CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error)
	ImportMappingOptions(ctx context.Context, projectID string, importID string, canCreate bool) (thunderdome.ImportMappingOptions, error)
	SaveImportMapping(ctx context.Context, projectID string, importID string, canCreate bool, mapping thunderdome.ImportMapping) (thunderdome.ImportPreview, error)
}

// NotificationDataSvc is what these handlers need of it
type NotificationDataSvc interface {
	NotifyRoadmapUpdate(ctx context.Context, roadmapID string, actorID string, health string, admins bool) error
	NotifyProjectUpdate(ctx context.Context, projectID string, actorID string, health string, userIDs []string) error
}

// RoadmapDataSvc is what these handlers need of it
type RoadmapDataSvc interface {
	ListRoadmaps(ctx context.Context, scope thunderdome.RoadmapScope) ([]*thunderdome.Roadmap, error)
	GetRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (*thunderdome.Roadmap, error)
	CreateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, userID string, input thunderdome.RoadmapInput) (*thunderdome.Roadmap, error)
	UpdateRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, input thunderdome.RoadmapInput) (*thunderdome.Roadmap, error)
	DeleteRoadmap(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error
	ListRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, viewer thunderdome.ItemViewer) ([]*thunderdome.RoadmapItem, error)
	AddRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, viewer thunderdome.ItemViewer, input thunderdome.RoadmapItemInput) (*thunderdome.RoadmapItem, error)
	RemoveRoadmapItem(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, roadmapItemID string) error
	ReorderRoadmapItems(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, ids []string) error
	ListRoadmapProjectIDs(ctx context.Context, roadmapID string) ([]string, error)
	ListRoadmapCandidates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, viewer thunderdome.ItemViewer, text string, limit int) ([]*thunderdome.RoadmapItem, error)
	RecordRoadmapEvent(ctx context.Context, roadmapID string, userID string, kind string, subject string) error
	IsRoadmapWatched(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string) (bool, error)
	SetRoadmapWatch(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, watching bool) error
	ListRoadmapEvents(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) ([]*thunderdome.RoadmapEvent, error)
	ListRoadmapUpdates(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) ([]*thunderdome.RoadmapUpdate, error)
	CreateRoadmapUpdate(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, input thunderdome.RoadmapUpdateInput) (*thunderdome.RoadmapUpdate, error)
	GetRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (string, *thunderdome.ShareLock, error)
	CreateRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) (string, error)
	DeleteRoadmapShare(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string) error
	GetSharedRoadmap(ctx context.Context, token string) (*thunderdome.SharedRoadmap, error)
	ListRoadmapViews(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string) ([]*thunderdome.RoadmapSavedView, error)
	CreateRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, input thunderdome.RoadmapSavedViewInput) (*thunderdome.RoadmapSavedView, error)
	DeleteRoadmapView(ctx context.Context, scope thunderdome.RoadmapScope, roadmapID string, userID string, viewID string) error
}

// ScopeFeatureDataSvc is what these handlers need of it
type ScopeFeatureDataSvc interface {
	GetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string) (thunderdome.ScopeFeatureSettings, error)
	SetScopeFeatures(ctx context.Context, kind thunderdome.ScopeFeatureKind, id string, hidden []string) error
}
