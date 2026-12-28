package thunderdome

import (
	"errors"
	"slices"
	"time"
)

// Notification types
const (
	NotificationTypeOrganizationInvite    = "ORGANIZATION_INVITE"
	NotificationTypeDepartmentInvite      = "DEPARTMENT_INVITE"
	NotificationTypeTeamInvite            = "TEAM_INVITE"
	NotificationTypeProjectInvite         = "PROJECT_INVITE"
	NotificationTypeTeamAdded             = "TEAM_ADDED"
	NotificationTypeOrgProfileRemoved     = "ORG_PROFILE_REMOVED"
	NotificationTypeOrgProfileReview      = "ORG_PROFILE_REVIEW"
	NotificationTypeOrgSkillRejected      = "ORG_SKILL_REJECTED"
	NotificationTypeOrgCredentialAdded    = "ORG_CREDENTIAL_ADDED"
	NotificationTypeOrgCredentialRemoved  = "ORG_CREDENTIAL_REMOVED"
	NotificationTypeOrgCredentialChanged  = "ORG_CREDENTIAL_CHANGED"
	NotificationTypeOrgCredentialExpiring = "ORG_CREDENTIAL_EXPIRING"
	// NotificationTypeReviewToShare tells a reporting lead that results await sharing, NotificationTypeReviewShared the
	// subject that theirs were, and NotificationTypeReviewReopened an author that their review was reopened
	NotificationTypeReviewToShare  = "REVIEW_RESULTS_TO_SHARE"
	NotificationTypeReviewShared   = "REVIEW_RESULTS_SHARED"
	NotificationTypeReviewReopened = "REVIEW_REOPENED"
	// NotificationTypeReviewPeers tells a reporting lead that named peers await approval
	NotificationTypeReviewPeers = "REVIEW_PEERS_NAMED"
	// NotificationTypeReviewDue and NotificationTypeReviewOverdue remind of reviews to write, the cycle being the
	// reference
	NotificationTypeReviewDue             = "REVIEW_DUE"
	NotificationTypeReviewOverdue         = "REVIEW_OVERDUE"
	NotificationTypeSupportTicketNew      = "SUPPORT_TICKET_NEW"
	NotificationTypeSupportTicketAssigned = "SUPPORT_TICKET_ASSIGNED"
	NotificationTypeSupportTicketReply    = "SUPPORT_TICKET_REPLY"
	// told to the submitter
	NotificationTypeSupportTicketAnswered = "SUPPORT_TICKET_ANSWERED"
	NotificationTypeSupportTicketResolved = "SUPPORT_TICKET_RESOLVED"
	NotificationTypeItemAssigned          = "ITEM_ASSIGNED"
	// NotificationTypeTestCaseAssigned tells a person a case of a test run is theirs to run, the run being the
	// reference and the case the target
	NotificationTypeTestCaseAssigned = "TEST_CASE_ASSIGNED"
	NotificationTypeItemMentioned    = "ITEM_MENTIONED"
	NotificationTypeItemReply        = "ITEM_REPLY"
	NotificationTypeItemComment      = "ITEM_COMMENT"
	NotificationTypeItemStatus       = "ITEM_STATUS"
	NotificationTypeItemArchived     = "ITEM_ARCHIVED"
	NotificationTypeItemRestored     = "ITEM_RESTORED"
	// NotificationTypeItemApprovalRequested asks a reviewer to sign off a requirement, and
	// NotificationTypeItemApprovalDecided tells those who asked of a decision, which its data says
	NotificationTypeItemApprovalRequested = "ITEM_APPROVAL_REQUESTED"
	NotificationTypeItemApprovalDecided   = "ITEM_APPROVAL_DECIDED"
	NotificationTypeStoryboardMentioned   = "STORYBOARD_MENTIONED"
	NotificationTypeStoryboardReply       = "STORYBOARD_REPLY"
	NotificationTypeSprintReviewMentioned = "SPRINT_REVIEW_MENTIONED"
	NotificationTypeSprintReviewReply     = "SPRINT_REVIEW_REPLY"
	NotificationTypeCheckinMentioned      = "CHECKIN_MENTIONED"
	NotificationTypeCheckinReply          = "CHECKIN_REPLY"
	// NotificationTypeCheckinParkingAssigned is about a parking lot item of a team's check-ins assigned to someone
	NotificationTypeCheckinParkingAssigned = "CHECKIN_PARKING_ASSIGNED"
	// NotificationTypeCheckinHelpOffered tells the author of a check-in that a teammate offered to help with its blocker
	NotificationTypeCheckinHelpOffered = "CHECKIN_HELP_OFFERED"
	// NotificationTypeCheckinReminder reminds a member to check in, the team being the reference
	NotificationTypeCheckinReminder = "CHECKIN_REMINDER"
	NotificationTypeRetroMentioned  = "RETRO_MENTIONED"
	NotificationTypeRetroReply      = "RETRO_REPLY"
	NotificationTypeRoadmapHealth   = "ROADMAP_HEALTH"
	NotificationTypeProjectHealth   = "PROJECT_HEALTH"
	// NotificationTypeDiagramPublished tells those who watch a diagram, which is the reference, of a new version of it
	NotificationTypeDiagramPublished = "DIAGRAM_PUBLISHED"
	// NotificationTypeSketchboardPublished tells those who watch a sketchboard, which is the reference, of a new version
	NotificationTypeSketchboardPublished = "SKETCHBOARD_PUBLISHED"
	// the sign off of a sketchboard version: a person asked to approve one, and their answer to the one who asked
	NotificationTypeSketchboardApprovalRequested = "SKETCHBOARD_APPROVAL_REQUESTED"
	NotificationTypeSketchboardApproved          = "SKETCHBOARD_APPROVED"
	NotificationTypeSketchboardChangesRequested  = "SKETCHBOARD_CHANGES_REQUESTED"
	// the comments on a sketchboard: one added to a board the person watches, a mention in one and a reply to theirs
	NotificationTypeSketchboardCommented        = "SKETCHBOARD_COMMENTED"
	NotificationTypeSketchboardCommentMentioned = "SKETCHBOARD_COMMENT_MENTIONED"
	NotificationTypeSketchboardCommentReply     = "SKETCHBOARD_COMMENT_REPLY"
	// the comments on a diagram: one added to a diagram the person watches, a mention in one and a reply to theirs
	NotificationTypeDiagramCommented        = "DIAGRAM_COMMENTED"
	NotificationTypeDiagramCommentMentioned = "DIAGRAM_COMMENT_MENTIONED"
	NotificationTypeDiagramCommentReply     = "DIAGRAM_COMMENT_REPLY"
	// the sign off of a diagram version: a person asked to approve one, and their answer to the one who asked
	NotificationTypeDiagramApprovalRequested = "DIAGRAM_APPROVAL_REQUESTED"
	NotificationTypeDiagramApproved          = "DIAGRAM_APPROVED"
	NotificationTypeDiagramChangesRequested  = "DIAGRAM_CHANGES_REQUESTED"
	NotificationTypeWikiMentioned            = "WIKI_MENTIONED"
	NotificationTypeWikiCommentMentioned     = "WIKI_COMMENT_MENTIONED"
	NotificationTypeWikiCommentReply         = "WIKI_COMMENT_REPLY"
	// the changes to a wiki page its watchers are told of
	NotificationTypeWikiPageUpdated   = "WIKI_PAGE_UPDATED"
	NotificationTypeWikiPageCommented = "WIKI_PAGE_COMMENTED"
	NotificationTypeWikiPageMoved     = "WIKI_PAGE_MOVED"
	NotificationTypeWikiPageDeleted   = "WIKI_PAGE_DELETED"
	// NotificationTypeWikiPageReviewDue tells a page's owner that the day it is to be reviewed by has come
	NotificationTypeWikiPageReviewDue = "WIKI_PAGE_REVIEW_DUE"
	// NotificationTypeWikiPageVerifyExpiring and NotificationTypeWikiPageVerifyExpired tell a page's owner that its
	// verification is about to end, and that it has
	NotificationTypeWikiPageVerifyExpiring = "WIKI_PAGE_VERIFY_EXPIRING"
	NotificationTypeWikiPageVerifyExpired  = "WIKI_PAGE_VERIFY_EXPIRED"
	// NotificationTypeWikiApprovalRequested asks a reviewer to sign off a page, and NotificationTypeWikiApprovalDecided
	// tells those who asked of a decision, which its data says
	NotificationTypeWikiApprovalRequested = "WIKI_APPROVAL_REQUESTED"
	NotificationTypeWikiApprovalDecided   = "WIKI_APPROVAL_DECIDED"
	// NotificationTypeAgreementAcknowledge asks a member to acknowledge their team's working agreement, and
	// NotificationTypeAgreementReviewDue tells them that it is due for review
	NotificationTypeAgreementAcknowledge = "TEAM_AGREEMENT_ACKNOWLEDGE"
	NotificationTypeAgreementReviewDue   = "TEAM_AGREEMENT_REVIEW_DUE"
	// NotificationTypeOrgReportingChanged tells a member that who they report to, or who reports to them, changed, and
	// NotificationTypeOrgReportsUnassigned tells admins that a lead left. The organization is the reference.
	NotificationTypeOrgReportingChanged  = "ORG_REPORTING_CHANGED"
	NotificationTypeOrgReportsUnassigned = "ORG_REPORTS_UNASSIGNED"
	// NotificationTypePrivateFeedbackReceived and NotificationTypePrivateFeedbackRequested are about private feedback, whose ID, or
	// that of the request, is the reference
	NotificationTypePrivateFeedbackReceived  = "PRIVATE_FEEDBACK_RECEIVED"
	NotificationTypePrivateFeedbackRequested = "PRIVATE_FEEDBACK_REQUESTED"
	// NotificationTypePrivateFeedbackShared is about feedback shared with who its recipient reports to
	NotificationTypePrivateFeedbackShared = "PRIVATE_FEEDBACK_SHARED"
	// NotificationTypePublicLinkLocked tells those who manage a wiki page, storyboard or roadmap, whose ID is the
	// reference, or the feedback portal of a project, that an admin locked public sharing of it
	NotificationTypePublicLinkLocked = "PUBLIC_LINK_LOCKED"
)

// The notifications about a question asked in a wiki, which its ID is the reference of: a new answer, told to those
// who watch the question, an answer chosen as the one, told to who wrote it, and a mention in a question or answer
const (
	NotificationTypeWikiQuestionAnswered  = "WIKI_QUESTION_ANSWERED"
	NotificationTypeWikiAnswerAccepted    = "WIKI_ANSWER_ACCEPTED"
	NotificationTypeWikiQuestionMentioned = "WIKI_QUESTION_MENTIONED"
)

// WikiQuestionNotificationTypes are the notifications about a wiki question, which their reference ID names
var WikiQuestionNotificationTypes = []string{
	NotificationTypeWikiQuestionAnswered, NotificationTypeWikiAnswerAccepted, NotificationTypeWikiQuestionMentioned,
}

// WikiNotificationTypes are the notifications about a wiki page, which their reference ID names
var WikiNotificationTypes = []string{
	NotificationTypeWikiMentioned, NotificationTypeWikiCommentMentioned, NotificationTypeWikiCommentReply,
	NotificationTypeWikiPageUpdated, NotificationTypeWikiPageCommented, NotificationTypeWikiPageMoved,
	NotificationTypeWikiPageDeleted, NotificationTypeWikiPageReviewDue, NotificationTypeWikiPageVerifyExpiring,
	NotificationTypeWikiPageVerifyExpired, NotificationTypeWikiApprovalRequested, NotificationTypeWikiApprovalDecided,
}

// DiagramNotificationTypes are the notifications about a diagram, which their reference ID names
var DiagramNotificationTypes = []string{
	NotificationTypeDiagramPublished, NotificationTypeDiagramCommented, NotificationTypeDiagramCommentMentioned,
	NotificationTypeDiagramCommentReply, NotificationTypeDiagramApprovalRequested, NotificationTypeDiagramApproved,
	NotificationTypeDiagramChangesRequested,
}

// The notifications about a risk
const (
	NotificationTypeRiskAssigned         = "RISK_ASSIGNED"
	NotificationTypeRiskReviewDue        = "RISK_REVIEW_DUE"
	NotificationTypeRiskCommented        = "RISK_COMMENTED"
	NotificationTypeRiskCommentMentioned = "RISK_COMMENT_MENTIONED"
	NotificationTypeRiskCommentReply     = "RISK_COMMENT_REPLY"
	// those of a risk someone watches
	NotificationTypeRiskWatchedCommented = "RISK_WATCHED_COMMENTED"
	NotificationTypeRiskRated            = "RISK_RATED"
	NotificationTypeRiskClosed           = "RISK_CLOSED"
	NotificationTypeRiskReopened         = "RISK_REOPENED"
)

// RiskNotificationTypes are the notifications about a risk, which their reference ID names
var RiskNotificationTypes = []string{
	NotificationTypeRiskAssigned, NotificationTypeRiskReviewDue, NotificationTypeRiskCommented,
	NotificationTypeRiskCommentMentioned, NotificationTypeRiskCommentReply, NotificationTypeRiskWatchedCommented,
	NotificationTypeRiskRated, NotificationTypeRiskClosed, NotificationTypeRiskReopened,
}

// SketchboardNotificationTypes are the notifications about a sketchboard, which their reference ID names
var SketchboardNotificationTypes = []string{
	NotificationTypeSketchboardPublished, NotificationTypeSketchboardCommented,
	NotificationTypeSketchboardCommentMentioned, NotificationTypeSketchboardCommentReply,
	NotificationTypeSketchboardApprovalRequested, NotificationTypeSketchboardApproved,
	NotificationTypeSketchboardChangesRequested,
}

// ProjectNotificationTypes are the notifications about a project, which their reference ID names
var ProjectNotificationTypes = []string{NotificationTypeProjectHealth}

// RetroNotificationTypes are the notifications about a retro comment, whose reference ID names the retro
var RetroNotificationTypes = []string{NotificationTypeRetroMentioned, NotificationTypeRetroReply}

// CheckinNotificationTypes are the notifications about a team's check-ins, a comment or a parking lot item, whose
// reference ID names the team
var CheckinNotificationTypes = []string{
	NotificationTypeCheckinMentioned, NotificationTypeCheckinReply, NotificationTypeCheckinParkingAssigned,
	NotificationTypeCheckinReminder, NotificationTypeCheckinHelpOffered,
}

// ReviewReminderNotificationTypes are the reminders of reviews to write, whose reference ID names the cycle
var ReviewReminderNotificationTypes = []string{NotificationTypeReviewDue, NotificationTypeReviewOverdue}

// AgreementNotificationTypes are the notifications about a team's working agreement, whose reference ID names the team
var AgreementNotificationTypes = []string{NotificationTypeAgreementAcknowledge, NotificationTypeAgreementReviewDue}

// TeamNotificationTypes are the notifications for the members of the team their reference ID names
var TeamNotificationTypes = slices.Concat(CheckinNotificationTypes, AgreementNotificationTypes)

// ItemNotificationTypes are the notifications about a work item, which their reference ID names
var ItemNotificationTypes = []string{
	NotificationTypeItemAssigned, NotificationTypeItemMentioned, NotificationTypeItemReply,
	NotificationTypeItemComment, NotificationTypeItemStatus, NotificationTypeItemArchived,
	NotificationTypeItemRestored, NotificationTypeItemApprovalRequested, NotificationTypeItemApprovalDecided,
}

// StoryboardNotificationTypes are the notifications about a storyboard story comment, which their reference ID
// names the storyboard of
var StoryboardNotificationTypes = []string{NotificationTypeStoryboardMentioned, NotificationTypeStoryboardReply}

// SprintReviewNotificationTypes are the notifications about Sprint Review feedback, whose reference ID names the review
var SprintReviewNotificationTypes = []string{NotificationTypeSprintReviewMentioned, NotificationTypeSprintReviewReply}

// Item email preference groups, what a person chooses to be emailed about work items
const (
	ItemEmailAssigned  = "assigned"
	ItemEmailMentioned = "mentioned"
	ItemEmailWatched   = "watched"
	ItemEmailReplies   = "replies"
	ItemEmailRoadmaps  = "roadmaps"
	ItemEmailWiki      = "wiki"
)

// ItemEmailGroup is the preference that decides whether a work item notification of the type is emailed.
// Changes to watched items (status, comments, archiving and restoring) share one.
func ItemEmailGroup(notificationType string) string {
	switch notificationType {
	// emailed by what sends it, not from the queue
	case NotificationTypeCheckinReminder:
		return ""
	case NotificationTypeItemAssigned, NotificationTypeCheckinParkingAssigned, NotificationTypeItemApprovalRequested,
		NotificationTypeDiagramApprovalRequested, NotificationTypeSketchboardApprovalRequested, NotificationTypeAgreementAcknowledge, NotificationTypeAgreementReviewDue, NotificationTypeReviewDue,
		NotificationTypeReviewOverdue, NotificationTypeRiskAssigned, NotificationTypeRiskReviewDue,
		NotificationTypeTestCaseAssigned:
		return ItemEmailAssigned
	case NotificationTypeItemMentioned, NotificationTypeStoryboardMentioned, NotificationTypeCheckinMentioned,
		NotificationTypeRetroMentioned, NotificationTypeWikiMentioned, NotificationTypeWikiCommentMentioned,
		NotificationTypeWikiQuestionMentioned, NotificationTypeDiagramCommentMentioned,
		NotificationTypeSketchboardCommentMentioned, NotificationTypeRiskCommentMentioned,
		NotificationTypeSprintReviewMentioned:
		return ItemEmailMentioned
	case NotificationTypeItemReply, NotificationTypeStoryboardReply, NotificationTypeCheckinReply, NotificationTypeCheckinHelpOffered,
		NotificationTypeRetroReply, NotificationTypeWikiCommentReply, NotificationTypeDiagramCommentReply,
		NotificationTypeSketchboardCommentReply, NotificationTypeRiskCommentReply, NotificationTypeSprintReviewReply,
		NotificationTypeDiagramApproved, NotificationTypeDiagramChangesRequested,
		NotificationTypeSketchboardApproved, NotificationTypeSketchboardChangesRequested:
		return ItemEmailReplies
	case NotificationTypeRoadmapHealth:
		return ItemEmailRoadmaps
	case NotificationTypeWikiPageUpdated, NotificationTypeWikiPageCommented, NotificationTypeWikiPageMoved,
		NotificationTypeWikiPageDeleted, NotificationTypeWikiPageReviewDue, NotificationTypeWikiPageVerifyExpiring,
		NotificationTypeWikiPageVerifyExpired, NotificationTypeWikiApprovalRequested, NotificationTypeWikiApprovalDecided,
		NotificationTypeWikiQuestionAnswered, NotificationTypeWikiAnswerAccepted:
		return ItemEmailWiki
	default:
		return ItemEmailWatched
	}
}

// ItemEmailPreferences are what a person wants emailed about work items
type ItemEmailPreferences struct {
	Assigned  bool `json:"assigned"`
	Mentioned bool `json:"mentioned"`
	Watched   bool `json:"watched"`
	Replies   bool `json:"replies"`
	// Roadmaps is the status updates of the roadmaps a person follows or administers
	Roadmaps bool `json:"roadmaps"`
	// Wiki is the changes to the wiki pages a person watches
	Wiki bool `json:"wiki"`
	// WikiAutoWatch is whether a person starts watching the wiki pages they write, comment on or are mentioned in
	WikiAutoWatch bool `json:"wikiAutoWatch"`
	// Retros is the overview emailed when a retro the person joined is completed
	Retros bool `json:"retros"`
	// SprintReviews is the summary emailed when a Sprint Review the person joined is completed
	SprintReviews bool `json:"sprintReviews"`
	// Digests is the summaries of the teams a person is on, which each team schedules
	Digests bool `json:"digests"`
}

// QueuedItemEmail is a work item notification waiting to be emailed, with what the email says
type QueuedItemEmail struct {
	ID          string
	Type        string
	UserName    string
	UserEmail   string
	Actor       string
	ItemID      string
	ItemKey     string
	ItemTitle   string
	ProjectID   string
	ProjectName string
	// Status is the name of the status an item changed to, when that is what it is about
	Status string
	// RoadmapID, RoadmapName and Health are of a roadmap's status update, which has no item or project. The IDs of
	// the roadmap's owner say where it is.
	RoadmapID, RoadmapName, Health                             string
	OwnerProjectID, OwnerTeamID, OwnerDepartmentID, OwnerOrgID string
	// StoryboardID, StoryboardName, StoryID and StoryName are of a storyboard story comment, which has no item or project
	StoryboardID, StoryboardName, StoryID, StoryName string
	// CheckinTeamID and CheckinTeamName are of a team check-in comment or a working agreement, whose owner IDs say where the team is.
	// CheckinID and CheckinDate are the check-in it is on and the day of it.
	CheckinTeamID, CheckinTeamName, CheckinID, CheckinDate string
	// RetroID and RetroName are of a retro comment. RetroItemID or RetroActionID is the feedback item or action item
	// it is on.
	RetroID, RetroName, RetroItemID, RetroActionID string
	// SketchboardID and SketchboardName are of a sketchboard, whose owner IDs say where it is
	SketchboardID, SketchboardName string
	// DiagramID, DiagramName and Version are of a diagram that was published, whose project is above
	DiagramID, DiagramName, Version string
	// PageID and PageTitle are of a wiki page. The IDs of the wiki's owner say where it is.
	PageID, PageTitle string
	// CredentialName, CredentialExpiry and OrganizationName are of a certification about to expire, on the profile of
	// ProfileUserID in the organization OwnerOrgID names
	CredentialName, CredentialExpiry, OrganizationName, ProfileUserID string
	// RiskID and RiskTitle are of a risk, whose owner IDs say where it is
	RiskID, RiskTitle string
	// TestCaseTitle and TestCaseID are of a test case assigned in a run, whose ID is TestRunID
	TestRunID, TestCaseID, TestCaseTitle string
	// ReviewCycleName is of a reminder of reviews to write
	ReviewCycleName string
	// SprintReviewID and SprintReviewName are of Sprint Review feedback, SprintReviewItemID the item it is on
	SprintReviewID, SprintReviewName, SprintReviewItemID string
}

// NotificationLimit is the most notifications returned to a user, and so the most that can be marked read at once
const NotificationLimit = 100

// ErrInviteNotFound is returned when an invite doesn't exist or has expired
var ErrInviteNotFound = errors.New("INVITE_NOT_FOUND")

// Notification tells a user about something that happened or awaits them
type Notification struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	// ReferenceID identifies what the notification is about, such as the invite or team. Not every type has one.
	ReferenceID *string `json:"referenceId"`
	// Data holds the details to display, which depend on the type
	Data        map[string]string `json:"data"`
	Read        bool              `json:"read"`
	CreatedDate time.Time         `json:"createdDate"`
	ExpireDate  time.Time         `json:"expireDate"`
}

// UserInvite is an invite as shown to the person invited
type UserInvite struct {
	InviteID   string    `json:"inviteId"`
	InviteType string    `json:"inviteType"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	ExpireDate time.Time `json:"expireDate"`
}
