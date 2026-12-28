package thunderdome

import "time"

// ApplicationStats includes counts of different data points of the application
type ApplicationStats struct {
	UnregisteredCount                    int `json:"unregisteredUserCount"`
	RegisteredCount                      int `json:"registeredUserCount"`
	APIKeyCount                          int `json:"apikeyCount"`
	PokerCount                           int `json:"battleCount"`
	LivePokerCount                       int `json:"liveBattleCount"`
	AsyncPokerCount                      int `json:"asyncBattleCount"`
	AffinityPokerCount                   int `json:"affinityBattleCount"`
	ActivePokerCount                     int `json:"activeBattleCount"`
	ActivePokerUserCount                 int `json:"activeBattleUserCount"`
	PokerStoryCount                      int `json:"planCount"`
	OrganizationCount                    int `json:"organizationCount"`
	DepartmentCount                      int `json:"departmentCount"`
	TeamCount                            int `json:"teamCount"`
	TeamCheckinsCount                    int `json:"teamCheckinsCount"`
	TeamHealthChecksCount                int `json:"teamHealthChecksCount"`
	RetroCount                           int `json:"retroCount"`
	ActiveRetroCount                     int `json:"activeRetroCount"`
	ActiveRetroUserCount                 int `json:"activeRetroUserCount"`
	RetroItemCount                       int `json:"retroItemCount"`
	RetroActionCount                     int `json:"retroActionCount"`
	SprintReviewCount                    int `json:"sprintReviewCount"`
	ActiveSprintReviewCount              int `json:"activeSprintReviewCount"`
	ActiveSprintReviewUserCount          int `json:"activeSprintReviewUserCount"`
	SprintReviewItemCount                int `json:"sprintReviewItemCount"`
	SprintReviewFeedbackCount            int `json:"sprintReviewFeedbackCount"`
	StoryboardCount                      int `json:"storyboardCount"`
	ActiveStoryboardCount                int `json:"activeStoryboardCount"`
	ActiveStoryboardUserCount            int `json:"activeStoryboardUserCount"`
	StoryboardGoalCount                  int `json:"storyboardGoalCount"`
	StoryboardColumnCount                int `json:"storyboardColumnCount"`
	StoryboardStoryCount                 int `json:"storyboardStoryCount"`
	StoryboardPersonaCount               int `json:"storyboardPersonaCount"`
	EstimationScaleCount                 int `json:"estimationScaleCount"`
	PublicEstimationScaleCount           int `json:"publicEstimationScaleCount"`
	OrganizationEstimationScaleCount     int `json:"organizationEstimationScaleCount"`
	TeamEstimationScaleCount             int `json:"teamEstimationScaleCount"`
	UserSubscriptionActiveCount          int `json:"userSubscriptionActiveCount"`
	TeamSubscriptionActiveCount          int `json:"teamSubscriptionActiveCount"`
	OrgSubscriptionActiveCount           int `json:"orgSubscriptionActiveCount"`
	OrgSSOConfiguredCount                int `json:"orgSSOConfiguredCount"`
	OrgSSOActiveCount                    int `json:"orgSSOActiveCount"`
	OrgSSORequiredCount                  int `json:"orgSSORequiredCount"`
	RetroTemplateCount                   int `json:"retroTemplateCount"`
	OrganizationRetroTemplateCount       int `json:"organizationRetroTemplateCount"`
	TeamRetroTemplateCount               int `json:"teamRetroTemplateCount"`
	PublicRetroTemplateCount             int `json:"publicRetroTemplateCount"`
	ColorLegendTemplateCount             int `json:"colorLegendTemplateCount"`
	PublicColorLegendTemplateCount       int `json:"publicColorLegendTemplateCount"`
	OrganizationColorLegendTemplateCount int `json:"organizationColorLegendTemplateCount"`
	TeamColorLegendTemplateCount         int `json:"teamColorLegendTemplateCount"`
	PersonaTemplateCount                 int `json:"personaTemplateCount"`
	PublicPersonaTemplateCount           int `json:"publicPersonaTemplateCount"`
	OrganizationPersonaTemplateCount     int `json:"organizationPersonaTemplateCount"`
	TeamPersonaTemplateCount             int `json:"teamPersonaTemplateCount"`
	RetroGroupCount                      int `json:"retroGroupCount"`
	RetroTagCount                        int `json:"retroTagCount"`
	RetroItemCommentCount                int `json:"retroItemCommentCount"`
	RetroActionCommentCount              int `json:"retroActionCommentCount"`
	StoryboardStoryCommentCount          int `json:"storyboardStoryCommentCount"`
	HealthCheckTemplateCount             int `json:"healthCheckTemplateCount"`
	PublicHealthCheckTemplateCount       int `json:"publicHealthCheckTemplateCount"`
	OrganizationHealthCheckTemplateCount int `json:"organizationHealthCheckTemplateCount"`
	TeamHealthCheckTemplateCount         int `json:"teamHealthCheckTemplateCount"`
	ProjectCount                         int `json:"projectCount"`
	OpenSupportTicketCount               int `json:"openSupportTicketCount"`

	// Counts below are aggregate only. "Last30Days" fields count rows created in the last 30 days.
	RegisteredUserLast30DaysCount int `json:"registeredUserLast30DaysCount"`
	ProjectLast30DaysCount        int `json:"projectLast30DaysCount"`
	WorkItemCount                 int `json:"workItemCount"`
	WorkItemLast30DaysCount       int `json:"workItemLast30DaysCount"`
	// WorkItemCountsByType is keyed by the key of a built-in item type, e.g. "bug". Custom types are only counted
	// in CustomItemTypeCount and CustomTypeWorkItemCount, as their names are user content.
	WorkItemCountsByType          map[string]int `json:"workItemCountsByType"`
	CustomItemTypeCount           int            `json:"customItemTypeCount"`
	CustomTypeWorkItemCount       int            `json:"customTypeWorkItemCount"`
	SprintCount                   int            `json:"sprintCount"`
	ReleaseCount                  int            `json:"releaseCount"`
	CustomFieldCount              int            `json:"customFieldCount"`
	SavedViewCount                int            `json:"savedViewCount"`
	ProjectTemplateCount          int            `json:"projectTemplateCount"`
	WorkItemTemplateCount         int            `json:"workItemTemplateCount"`
	FormSubmissionCount           int            `json:"formSubmissionCount"`
	AttachmentCount               int            `json:"attachmentCount"`
	AttachmentStorageBytes        int64          `json:"attachmentStorageBytes"`
	WikiSpaceCount                int            `json:"wikiSpaceCount"`
	WikiPageCount                 int            `json:"wikiPageCount"`
	WikiPageLast30DaysCount       int            `json:"wikiPageLast30DaysCount"`
	DiagramCount                  int            `json:"diagramCount"`
	DiagramLast30DaysCount        int            `json:"diagramLast30DaysCount"`
	SketchboardCount              int            `json:"sketchboardCount"`
	SketchboardLast30DaysCount    int            `json:"sketchboardLast30DaysCount"`
	RoadmapCount                  int            `json:"roadmapCount"`
	ServiceCount                  int            `json:"serviceCount"`
	InitiativeCount               int            `json:"initiativeCount"`
	ObjectiveCount                int            `json:"objectiveCount"`
	WorkingAgreementCount         int            `json:"workingAgreementCount"`
	AvailabilityEntryCount        int            `json:"availabilityEntryCount"`
	FeedbackPostCount             int            `json:"feedbackPostCount"`
	IncidentCount                 int            `json:"incidentCount"`
	ProjectWebhookCount           int            `json:"projectWebhookCount"`
	CodeWebhookCount              int            `json:"codeWebhookCount"`
	IntegrationConnectionCount    int            `json:"integrationConnectionCount"`
	AssignedOrganizationRoleCount int            `json:"assignedOrganizationRoleCount"`
	ReportingLineCount            int            `json:"reportingLineCount"`
	SkillCount                    int            `json:"skillCount"`
	MemberSkillCount              int            `json:"memberSkillCount"`
	CredentialRecordCount         int            `json:"credentialRecordCount"`
	DisabledMemberCount           int            `json:"disabledMemberCount"`
	ReviewCycleCount              int            `json:"reviewCycleCount"`
	SubmittedReviewCount          int            `json:"submittedReviewCount"`
	OneOnOneMeetingCount          int            `json:"oneOnOneMeetingCount"`
	PersonalGoalCount             int            `json:"personalGoalCount"`
	CompetencyCount               int            `json:"competencyCount"`
	ShoutoutCount                 int            `json:"shoutoutCount"`
	PrivateFeedbackCount          int            `json:"privateFeedbackCount"`
	OrganizationWebhookCount      int            `json:"organizationWebhookCount"`
	TestCaseCount                 int            `json:"testCaseCount"`
	TestCaseLast30DaysCount       int            `json:"testCaseLast30DaysCount"`
	TestPlanCount                 int            `json:"testPlanCount"`
	TestRunCount                  int            `json:"testRunCount"`
	TestResultCount               int            `json:"testResultCount"`
	// IntegrationConnectionsByProvider is keyed by provider, e.g. "jira_cloud", "linear"
	IntegrationConnectionsByProvider map[string]int `json:"integrationConnectionsByProvider"`
}

// DailyStat is one metric as recorded for one UTC day. It holds a count only, never anything about a person.
type DailyStat struct {
	Day    string `json:"day"`
	Metric string `json:"metric"`
	Value  int64  `json:"value"`
	// Estimated is set on days filled in afterwards from what still existed, so deleted records are not counted
	Estimated bool `json:"estimated"`
}

// DailyStatMetrics are the metrics recorded each day. The total and new counts of each kind of record are named by
// the kind with _total and _new, and the active users are registered users active within that many days.
var DailyStatMetrics = []string{
	"users_registered_total", "users_registered_new",
	"users_guest_total", "users_guest_new",
	"organizations_total", "organizations_new",
	"teams_total", "teams_new",
	"projects_total", "projects_new",
	"games_total", "games_new",
	"retros_total", "retros_new",
	"sprint_reviews_total", "sprint_reviews_new",
	"storyboards_total", "storyboards_new",
	"work_items_total", "work_items_new",
	"wiki_pages_total", "wiki_pages_new",
	"diagrams_total", "diagrams_new",
	"sketchboards_total", "sketchboards_new",
	"active_users_1d", "active_users_7d", "active_users_30d",
}

// CleanupPreview is what a maintenance cleanup would delete now
type CleanupPreview struct {
	// DaysOld is the configured age past which records are deleted
	DaysOld int `json:"daysOld"`
	// Cutoff is the time records last active before are deleted
	Cutoff time.Time `json:"cutoff"`
	Count  int       `json:"count"`
}
