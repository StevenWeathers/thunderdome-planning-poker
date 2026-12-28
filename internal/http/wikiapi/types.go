package wikiapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// WikiDataSvc is what wikis need of it
type WikiDataSvc interface {
	// the outbound webhooks of a team, department or organization, which tell of what happens in its wiki
	ListWikiWebhooks(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.ProjectWebhook, error)
	CreateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, userID string, url string, events []string) (*thunderdome.ProjectWebhook, error)
	UpdateWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string, url string, events []string, active bool) (*thunderdome.ProjectWebhook, error)
	DeleteWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error
	RotateWikiWebhookSecret(ctx context.Context, scope thunderdome.WikiScope, webhookID string) (*thunderdome.ProjectWebhook, error)
	PingWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string) error
	ListWikiWebhookDeliveries(ctx context.Context, scope thunderdome.WikiScope, webhookID string, limit int, offset int) ([]*thunderdome.WebhookDelivery, int, error)
	RedeliverWikiWebhook(ctx context.Context, scope thunderdome.WikiScope, webhookID string, deliveryID string) error
	// WikiID gets the ID of the owner's wiki, empty when nothing has been written in it yet
	WikiID(ctx context.Context, scope thunderdome.WikiScope) (string, error)
	// EnsureWiki gets the ID of the owner's wiki, making it if there is none
	EnsureWiki(ctx context.Context, scope thunderdome.WikiScope) (string, error)
	// LinkedItems gets the work items a page names that the viewer can open, an empty viewer being a global admin
	LinkedItems(ctx context.Context, pageID string, viewerID string) ([]*thunderdome.WikiLinkedItem, error)
	// EmbeddedItems lists the work items a table in a page asks for that the viewer can open, ErrWikiEmbedProject when the
	// project it names is not one of the owner's or can't be opened
	EmbeddedItems(ctx context.Context, wikiID string, viewerID string, query thunderdome.WikiEmbedQuery,
	) ([]*thunderdome.WikiEmbeddedItem, error)
	// Diagrams lists the diagrams a page of the wiki can show, of those the viewer can open
	Diagrams(ctx context.Context, wikiID string, viewerID string) ([]*thunderdome.WikiDiagram, error)
	// Sketchboards lists the sketchboards a page of the wiki can show, of those the viewer can open
	Sketchboards(ctx context.Context, wikiID string, viewerID string) ([]*thunderdome.WikiSketchboard, error)
	// EmbedOptions lists the projects of the wiki's owner the viewer can open, and the names of what a project of them has
	// to filter a table by
	EmbedOptions(ctx context.Context, wikiID string, viewerID string, projectKey string,
	) (*thunderdome.WikiEmbedOptions, error)
	// ReportPages lists the pages of the wiki a properties report in a page asks for
	ReportPages(ctx context.Context, wikiID string, query thunderdome.WikiReportQuery,
	) ([]*thunderdome.WikiReportRow, error)
	GetPageShare(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiShare, error)
	CreatePageShare(ctx context.Context, wikiID string, pageID string, subpages bool) (string, error)
	DeletePageShare(ctx context.Context, wikiID string, pageID string) error
	// GetShareSettings and SetShareSettings are whether only admins may add pages under one whose public link covers its
	// sub pages
	GetShareSettings(ctx context.Context, wikiID string) (*thunderdome.WikiShareSettings, error)
	SetShareSettings(ctx context.Context, wikiID string, settings thunderdome.WikiShareSettings) error
	GetSharedPage(ctx context.Context, token string, pageID string) (*thunderdome.SharedWikiPage, error)
	ListComments(ctx context.Context, wikiID string, pageID string) ([]*thunderdome.WikiComment, error)
	AddAnchoredComment(ctx context.Context, wikiID string, pageID string, userID string, html string, parentID string, anchor *thunderdome.WikiCommentAnchor) error
	ResolveComment(ctx context.Context, wikiID string, userID string, commentID string, resolved bool) error
	EditComment(ctx context.Context, wikiID string, userID string, commentID string, html string, moderator bool) error
	DeleteComment(ctx context.Context, wikiID string, userID string, commentID string, moderator bool) error
	AddCommentReaction(ctx context.Context, wikiID string, userID string, commentID string, reaction string) error
	DeleteCommentReaction(ctx context.Context, wikiID string, userID string, reactionID string) error
	ListTemplates(ctx context.Context, wikiID string) ([]*thunderdome.WikiTemplateSummary, error)
	GetTemplate(ctx context.Context, wikiID string, templateID string) (*thunderdome.WikiTemplate, error)
	CreateTemplate(ctx context.Context, wikiID string, pageID string, name string) (string, error)
	// UpdateTemplate changes a template to the name and body, rendered as a page's is
	UpdateTemplate(ctx context.Context, wikiID string, templateID string, name string, input thunderdome.WikiPageInput) error
	DeleteTemplate(ctx context.Context, wikiID string, templateID string) error
	// ListWatchedPages and SetPageWatch are the pages a person is told of changes to, with those under them when chosen
	ListWatchedPages(ctx context.Context, userID string, viewerID string) ([]*thunderdome.WikiPageWatchEntry, error)
	ListLabels(ctx context.Context, wikiID string) ([]*thunderdome.WikiLabel, error)
	CreateLabel(ctx context.Context, wikiID string, name string) (*thunderdome.WikiLabel, error)
	RenameLabel(ctx context.Context, wikiID string, labelID string, name string) error
	DeleteLabel(ctx context.Context, wikiID string, labelID string) error
	SetPageLabels(ctx context.Context, wikiID string, pageID string, labelIDs []string) error
	SetPageOwner(ctx context.Context, wikiID string, pageID string, ownerID string) error
	SetPageReviewDate(ctx context.Context, wikiID string, pageID string, date string) error
	// SetPageVerification marks a page as checked by the user for a number of days, 0 for no end, and
	// ClearPageVerification takes it away. VerifyReport lists the pages that are unverified, expired or soon to expire.
	SetPageVerification(ctx context.Context, wikiID string, pageID string, userID string, days int) error
	ClearPageVerification(ctx context.Context, wikiID string, pageID string) error
	GetVerifySettings(ctx context.Context, wikiID string) (*thunderdome.WikiVerifySettings, error)
	SetVerifySettings(ctx context.Context, wikiID string, settings thunderdome.WikiVerifySettings) error
	VerifyReport(ctx context.Context, wikiID string, status string, label string) ([]*thunderdome.WikiVerifyReportRow, error)
	// GetDecision, SetDecision and RemoveDecision are what makes a page a decision record, and DecisionLog lists them
	GetDecision(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiDecision, error)
	SetDecision(ctx context.Context, wikiID string, pageID string, input thunderdome.WikiDecisionInput) error
	RemoveDecision(ctx context.Context, wikiID string, pageID string) error
	DecisionLog(ctx context.Context, wikiID string, query thunderdome.WikiDecisionQuery) ([]*thunderdome.WikiDecisionRow, error)
	// GetRunbook, SetRunbook and RemoveRunbook are what makes a page a runbook, RunbookList lists them and RunbookServices
	// the services of the catalog they can be for
	GetRunbook(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiRunbook, error)
	SetRunbook(ctx context.Context, wikiID string, pageID string, userID string, input thunderdome.WikiRunbookInput) error
	RemoveRunbook(ctx context.Context, wikiID string, pageID string) error
	RunbookList(ctx context.Context, wikiID string, query thunderdome.WikiRunbookQuery) ([]*thunderdome.WikiRunbookRow, error)
	RunbookServices(ctx context.Context, wikiID string) ([]thunderdome.WikiRunbookService, error)
	// GetApproval gets who signs a page off and what they decided, SetApproval chooses them and the rule, RequestApproval
	// asks them and DecideApproval is a reviewer's answer on the version of the page they read
	GetApproval(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiApproval, error)
	SetApproval(ctx context.Context, wikiID string, pageID string, userID string, settings thunderdome.WikiApprovalSettings) error
	RequestApproval(ctx context.Context, wikiID string, pageID string, userID string) error
	DecideApproval(ctx context.Context, wikiID string, pageID string, userID string, input thunderdome.WikiApprovalDecisionInput) error
	SetPageWatch(ctx context.Context, userID string, viewerID string, pageID string, watch thunderdome.WikiPageWatch) error
	// ListQuestions and GetQuestion read the questions asked in a wiki that the person can read, and CreateQuestion,
	// UpdateQuestion, DeleteQuestion and SetQuestionClosed ask and change them. The answers are added, changed and
	// removed, voted for, chosen as the answer, and made a wiki page. SetQuestionWatch is whether a person is told of the
	// answers to a question.
	ListQuestions(ctx context.Context, wikiID string, userID string, params thunderdome.WikiQuestionParams,
	) ([]*thunderdome.WikiQuestionSummary, int, error)
	GetQuestion(ctx context.Context, wikiID string, questionID string, userID string) (*thunderdome.WikiQuestion, error)
	CreateQuestion(ctx context.Context, wikiID string, userID string, input thunderdome.WikiQuestionInput) (string, error)
	UpdateQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool,
		input thunderdome.WikiQuestionInput) error
	DeleteQuestion(ctx context.Context, wikiID string, questionID string, userID string, admin bool) error
	SetQuestionClosed(ctx context.Context, wikiID string, questionID string, userID string, admin bool, closed bool) error
	AddAnswer(ctx context.Context, wikiID string, questionID string, userID string, html string) (string, error)
	EditAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool, html string) error
	DeleteAnswer(ctx context.Context, wikiID string, answerID string, userID string, admin bool) error
	VoteAnswer(ctx context.Context, wikiID string, answerID string, userID string, vote bool) error
	AcceptAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string, admin bool) error
	PromoteAnswer(ctx context.Context, wikiID string, questionID string, answerID string, userID string,
		target thunderdome.WikiPromoteTarget) (string, error)
	SetQuestionWatch(ctx context.Context, userID string, viewerID string, questionID string, watching bool) error
	ListFavoritePages(ctx context.Context, userID string, viewerID string) ([]*thunderdome.WikiPageLink, error)
	SetPageFavorite(ctx context.Context, userID string, viewerID string, pageID string, favorite bool) error
	SearchPages(ctx context.Context, viewerID string, params thunderdome.WikiSearchParams) (
		[]*thunderdome.WikiSearchResult, int, error)
	GetHome(ctx context.Context, wikiID string) (*thunderdome.WikiHome, error)
	// SetHomePage chooses the page a wiki opens on, none when the ID is empty
	SetHomePage(ctx context.Context, wikiID string, pageID string) error
	SetPagePinned(ctx context.Context, wikiID string, pageID string, userID string, pinned bool) error
	// RecordPageView notes that a person opened a page, and ListRecentPages lists those they opened last in a wiki
	RecordPageView(ctx context.Context, wikiID string, pageID string, userID string) error
	ListRecentPages(ctx context.Context, wikiID string, userID string) ([]*thunderdome.WikiRecentPage, error)
	SetPageDisplay(ctx context.Context, wikiID string, pageID string, display thunderdome.WikiPageDisplay) error
	PageLocation(ctx context.Context, pageID string) (*thunderdome.WikiItemPage, error)
	// ResolveLinks tells how links read to the viewer: open with a title, restricted or deleted. LinkTargets finds what
	// a link can be made to, of the kinds. BrokenLinks lists the links of a wiki's pages whose target is gone.
	ResolveLinks(ctx context.Context, refs []thunderdome.WikiLinkRef, viewerID string) ([]*thunderdome.WikiResolvedLink, error)
	LinkTargets(ctx context.Context, viewerID string, kinds []string, search string) ([]*thunderdome.WikiLinkTarget, error)
	BrokenLinks(ctx context.Context, wikiID string, limit int) ([]*thunderdome.WikiBrokenLink, error)
	// ItemPages gets the pages that name a work item, of those the viewer can read
	ItemPages(ctx context.Context, projectID string, itemID string, viewerID string) ([]*thunderdome.WikiItemPage, error)
	// Mentionable gets the people who can be mentioned in the wiki's pages: those who can read it
	Mentionable(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiMentionable, error)
	// RenderPage gets the HTML a page written this way would show, and what of its Markdown rich text couldn't hold
	RenderPage(input thunderdome.WikiPageInput) (string, []string, error)
	// ToMarkdown writes a rich text body as Markdown, and says what of it Markdown couldn't hold
	ToMarkdown(bodyHTML string) (string, []string, error)
	ListPages(ctx context.Context, wikiID string) ([]*thunderdome.WikiPageSummary, error)
	GetPage(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiPage, error)
	CreatePage(ctx context.Context, wikiID string, userID string, parentID *string, input thunderdome.WikiPageInput) (string, error)
	// ImportPages saves pages brought from another tool, each after the one it is under, all of them or none, under a
	// page of the wiki or at its top when under is nil
	ImportPages(ctx context.Context, wikiID string, userID string, under *string, pages []thunderdome.WikiImportPage) error
	UpdatePage(ctx context.Context, wikiID string, pageID string, userID string, version int, input thunderdome.WikiPageInput) error
	MovePage(ctx context.Context, wikiID string, pageID string, userID string, parentID *string, position int) error
	// ListChanges gets the wiki's pages by their last change, newest first, and how many there are with the filter
	ListChanges(ctx context.Context, wikiID string, filter thunderdome.WikiChangeFilter) ([]*thunderdome.WikiChange, int, error)
	ChangeAuthors(ctx context.Context, wikiID string, deleted bool) ([]*thunderdome.WikiChangeAuthor, error)
	// ExportFiles says what the images and files of the wiki with these IDs are, leaving out any that are gone
	ExportFiles(ctx context.Context, wikiID string, ids []string) ([]*thunderdome.WikiExportFile, error)
	// TransferTargets gets the owners above and below the wiki's owner, whose wikis a page can be sent to
	TransferTargets(ctx context.Context, scope thunderdome.WikiScope) ([]*thunderdome.WikiTarget, error)
	// TransferPage copies a page, and those below it when asked, to another wiki, trashing them here with a move
	TransferPage(ctx context.Context, transfer thunderdome.WikiTransfer) (string, error)
	// ClonePage copies a page to just after it, with those below it when asked, and gets the copy's ID
	ClonePage(ctx context.Context, wikiID string, pageID string, userID string, title string, withChildren bool) (string, error)
	SetPageLook(ctx context.Context, wikiID string, pageID string, look thunderdome.WikiPageLook) error
	// GetPageRestriction gets who can read and change a page, which the context's viewer must be able to read
	GetPageRestriction(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiRestriction, error)
	// SetPageRestriction restricts who can read and change a page, for an admin or its owner
	SetPageRestriction(ctx context.Context, wikiID string, pageID string, userID string, admin bool,
		input thunderdome.WikiRestrictionInput) error
	DeletePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error
	ListVersions(ctx context.Context, wikiID string, pageID string, limit int, offset int) ([]*thunderdome.WikiPageVersionSummary, error)
	GetVersion(ctx context.Context, wikiID string, pageID string, version int) (*thunderdome.WikiPageVersion, error)
	ListTrash(ctx context.Context, wikiID string) ([]*thunderdome.WikiTrashedPage, error)
	RestorePage(ctx context.Context, wikiID string, pageID string, userID string, admin bool) error
	PurgePage(ctx context.Context, wikiID string, pageID string) error
	CreateImage(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string, image thunderdome.ProjectImage, maxTotalBytes int64) (string, error)
	GetImage(ctx context.Context, wikiID string, imageID string) (*thunderdome.ProjectImage, error)
	// CreateAttachment stores a checked file in the owner's wiki, unless the files counting towards the same total
	// would then take up more than maxTotalBytes
	CreateAttachment(ctx context.Context, scope thunderdome.WikiScope, wikiID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (string, error)
	GetAttachment(ctx context.Context, wikiID string, fileID string) (*thunderdome.WikiAttachment, []byte, error)
}

// IntegrationSvc is what wikis need of it
type IntegrationSvc interface {
	Spaces(ctx context.Context, actor integration.Actor, connectionID string, query string) ([]thunderdome.Container, error)
	Pages(ctx context.Context, actor integration.Actor, connectionID string, spaceKey string, query string) ([]thunderdome.PageParent, error)
	PublishPage(ctx context.Context, actor integration.Actor, connectionID string, page thunderdome.NewPage) (thunderdome.PublishedPage, error)
	// ReadSpace reads the pages of a wiki space, to be imported
	ReadSpace(ctx context.Context, actor integration.Actor, connectionID string, spaceKey string, max int) (wikiimport.Source, error)
	// WikiPages lists the pages a connection can read, to choose which to import into a wiki
	WikiPages(ctx context.Context, actor integration.Actor, connectionID string) ([]wikiimport.NotionPage, error)
	// ReadWikiPages reads the pages chosen, and those under them, to be imported into a wiki
	ReadWikiPages(ctx context.Context, actor integration.Actor, connectionID string, pageIDs []string) (wikiimport.Source, error)
}

// OrganizationDataSvc is what wikis need of it
type OrganizationDataSvc interface {
	OrganizationUserRole(ctx context.Context, userID string, orgID string) (string, error)
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)

	DepartmentUserRole(ctx context.Context, userID string, orgID string, departmentID string) (string, string, error)
}

// TeamDataSvc is what wikis need of it
type TeamDataSvc interface {
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
	TeamUserRolesByUserID(ctx context.Context, userID string, teamID string) (*thunderdome.UserTeamRoleInfo, error)
}

// ProjectDataSvc is what wikis need of it
type ProjectDataSvc interface {
	// Member-related operations
	IsUserProjectMember(ctx context.Context, userID, projectID string) (bool, string, error)
}

// SprintReviewDataSvc is what wikis need of it
type SprintReviewDataSvc interface {
	Get(ctx context.Context, reviewID string, userID string) (*thunderdome.SprintReview, error)
	ActionRights(ctx context.Context, reviewID string, userID string) (facilitator bool, member bool, err error)
}

// RetroDataSvc is what wikis need of it
type RetroDataSvc interface {
	RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error)
}

// WorkItemDataSvc is what wikis need of it
type WorkItemDataSvc interface {
	GetProjectItemLookups(ctx context.Context, projectID string) (*thunderdome.ItemLookups, error)
}

// SubscriptionDataSvc is what wikis need of it
type SubscriptionDataSvc interface {
}
