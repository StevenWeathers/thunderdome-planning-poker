package admin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// featureStatsTTL keeps the dashboard cheap on large instances, as every admin page load would otherwise recount
const featureStatsTTL = time.Minute

type featureStatsCache struct {
	mu      sync.Mutex
	expires time.Time
	stats   thunderdome.ApplicationStats
}

// addFeatureStats fills the counts of the Projects, wiki, planning, people and integration features.
// These are aggregate counts only, no user content or personal data.
func (d *Service) addFeatureStats(ctx context.Context, appStats *thunderdome.ApplicationStats) error {
	d.featureCache.mu.Lock()
	defer d.featureCache.mu.Unlock()

	if time.Now().Before(d.featureCache.expires) {
		copyFeatureStats(appStats, &d.featureCache.stats)
		return nil
	}

	var fs thunderdome.ApplicationStats
	err := d.DB.QueryRowContext(ctx, `
		SELECT
    (SELECT COUNT(*) FROM thunderdome.users WHERE email IS NOT NULL AND created_date > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.project WHERE created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.project_item),
    (SELECT COUNT(*) FROM thunderdome.project_item WHERE created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.project_sprint),
    (SELECT COUNT(*) FROM thunderdome.project_release),
    (SELECT COUNT(*) FROM thunderdome.item_custom_field),
    (SELECT COUNT(*) FROM thunderdome.item_query_view),
    (SELECT COUNT(*) FROM thunderdome.project_template),
    (SELECT COUNT(*) FROM thunderdome.project_item_template),
    (SELECT COUNT(*) FROM thunderdome.project_item_form_submission),
    (SELECT COUNT(*) FROM thunderdome.item_type WHERE organization_id IS NOT NULL),
    (SELECT COUNT(*) FROM thunderdome.project_item i JOIN thunderdome.item_type t ON t.id = i.type_id WHERE t.organization_id IS NOT NULL),
    (SELECT COUNT(*) FROM thunderdome.project_item_attachment),
    (SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_item_attachment),
    (SELECT COUNT(*) FROM thunderdome.wiki),
    (SELECT COUNT(*) FROM thunderdome.wiki_page WHERE deleted_at IS NULL),
    (SELECT COUNT(*) FROM thunderdome.wiki_page WHERE deleted_at IS NULL AND created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.diagram),
    (SELECT COUNT(*) FROM thunderdome.diagram WHERE created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.sketchboard),
    (SELECT COUNT(*) FROM thunderdome.sketchboard WHERE created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.roadmap),
    (SELECT COUNT(*) FROM thunderdome.catalog_service),
    (SELECT COUNT(*) FROM thunderdome.initiative),
    (SELECT COUNT(*) FROM thunderdome.objective),
    (SELECT COUNT(*) FROM thunderdome.team_agreement),
    (SELECT COUNT(*) FROM thunderdome.user_availability),
    (SELECT COUNT(*) FROM thunderdome.feedback_post),
    (SELECT COUNT(*) FROM thunderdome.project_item_incident),
    (SELECT COUNT(*) FROM thunderdome.project_webhook WHERE people_organization_id IS NULL),
    (SELECT COUNT(*) FROM thunderdome.project_code_webhook),
    (SELECT COUNT(*) FROM thunderdome.integration_connection),
    (SELECT COUNT(*) FROM thunderdome.organization_user_role),
    (SELECT COUNT(*) FROM thunderdome.organization_reporting_link WHERE ended_at IS NULL AND role_kind = 'reporting'),
    (SELECT COUNT(*) FROM thunderdome.organization_skill WHERE status = 'active'),
    (SELECT COUNT(*) FROM thunderdome.organization_member_skill),
    (SELECT COUNT(*) FROM thunderdome.organization_member_credential),
    (SELECT COUNT(*) FROM (
        SELECT user_id FROM thunderdome.organization_user WHERE disabled_date IS NOT NULL
        UNION SELECT user_id FROM thunderdome.department_user WHERE disabled_date IS NOT NULL
        UNION SELECT user_id FROM thunderdome.team_user WHERE disabled_date IS NOT NULL) disabled),
    (SELECT COUNT(*) FROM thunderdome.review_cycle),
    (SELECT COUNT(*) FROM thunderdome.review_pairing WHERE submitted_date IS NOT NULL),
    (SELECT COUNT(*) FROM thunderdome.one_on_one_meeting WHERE closed_at IS NOT NULL),
    (SELECT COUNT(*) FROM thunderdome.goal),
    (SELECT COUNT(*) FROM thunderdome.competency),
    (SELECT COUNT(*) FROM thunderdome.shoutout),
    (SELECT COUNT(*) FROM thunderdome.private_feedback),
    (SELECT COUNT(*) FROM thunderdome.project_webhook WHERE people_organization_id IS NOT NULL),
    (SELECT COUNT(*) FROM thunderdome.test_case),
    (SELECT COUNT(*) FROM thunderdome.test_case WHERE created_at > NOW() - INTERVAL '30 days'),
    (SELECT COUNT(*) FROM thunderdome.test_plan),
    (SELECT COUNT(*) FROM thunderdome.test_run),
    (SELECT COUNT(*) FROM thunderdome.test_result)
	`).Scan(
		&fs.RegisteredUserLast30DaysCount,
		&fs.ProjectLast30DaysCount,
		&fs.WorkItemCount,
		&fs.WorkItemLast30DaysCount,
		&fs.SprintCount,
		&fs.ReleaseCount,
		&fs.CustomFieldCount,
		&fs.SavedViewCount,
		&fs.ProjectTemplateCount,
		&fs.WorkItemTemplateCount,
		&fs.FormSubmissionCount,
		&fs.CustomItemTypeCount,
		&fs.CustomTypeWorkItemCount,
		&fs.AttachmentCount,
		&fs.AttachmentStorageBytes,
		&fs.WikiSpaceCount,
		&fs.WikiPageCount,
		&fs.WikiPageLast30DaysCount,
		&fs.DiagramCount,
		&fs.DiagramLast30DaysCount,
		&fs.SketchboardCount,
		&fs.SketchboardLast30DaysCount,
		&fs.RoadmapCount,
		&fs.ServiceCount,
		&fs.InitiativeCount,
		&fs.ObjectiveCount,
		&fs.WorkingAgreementCount,
		&fs.AvailabilityEntryCount,
		&fs.FeedbackPostCount,
		&fs.IncidentCount,
		&fs.ProjectWebhookCount,
		&fs.CodeWebhookCount,
		&fs.IntegrationConnectionCount,
		&fs.AssignedOrganizationRoleCount,
		&fs.ReportingLineCount,
		&fs.SkillCount,
		&fs.MemberSkillCount,
		&fs.CredentialRecordCount,
		&fs.DisabledMemberCount,
		&fs.ReviewCycleCount,
		&fs.SubmittedReviewCount,
		&fs.OneOnOneMeetingCount,
		&fs.PersonalGoalCount,
		&fs.CompetencyCount,
		&fs.ShoutoutCount,
		&fs.PrivateFeedbackCount,
		&fs.OrganizationWebhookCount,
		&fs.TestCaseCount,
		&fs.TestCaseLast30DaysCount,
		&fs.TestPlanCount,
		&fs.TestRunCount,
		&fs.TestResultCount,
	)
	if err != nil {
		return fmt.Errorf("unable to get feature stats: %w", err)
	}

	if fs.WorkItemCountsByType, err = d.countsByKey(ctx, `
		SELECT t.type_key, COUNT(*) FROM thunderdome.project_item i
		JOIN thunderdome.item_type t ON t.id = i.type_id
		WHERE t.organization_id IS NULL GROUP BY t.type_key`); err != nil {
		return fmt.Errorf("unable to get work item counts by type: %w", err)
	}
	if fs.IntegrationConnectionsByProvider, err = d.countsByKey(ctx, `
		SELECT provider, COUNT(*) FROM thunderdome.integration_connection GROUP BY provider`); err != nil {
		return fmt.Errorf("unable to get integration counts by provider: %w", err)
	}

	d.featureCache.stats = fs
	d.featureCache.expires = time.Now().Add(featureStatsTTL)
	copyFeatureStats(appStats, &fs)

	return nil
}

func (d *Service) countsByKey(ctx context.Context, query string) (map[string]int, error) {
	counts := make(map[string]int)
	rows, err := d.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			return nil, err
		}
		counts[key] = n
	}

	return counts, rows.Err()
}

func copyFeatureStats(dst, src *thunderdome.ApplicationStats) {
	dst.RegisteredUserLast30DaysCount = src.RegisteredUserLast30DaysCount
	dst.ProjectLast30DaysCount = src.ProjectLast30DaysCount
	dst.WorkItemCount = src.WorkItemCount
	dst.WorkItemLast30DaysCount = src.WorkItemLast30DaysCount
	dst.WorkItemCountsByType = src.WorkItemCountsByType
	dst.SprintCount = src.SprintCount
	dst.ReleaseCount = src.ReleaseCount
	dst.CustomFieldCount = src.CustomFieldCount
	dst.SavedViewCount = src.SavedViewCount
	dst.ProjectTemplateCount = src.ProjectTemplateCount
	dst.WorkItemTemplateCount = src.WorkItemTemplateCount
	dst.FormSubmissionCount = src.FormSubmissionCount
	dst.CustomItemTypeCount = src.CustomItemTypeCount
	dst.CustomTypeWorkItemCount = src.CustomTypeWorkItemCount
	dst.AttachmentCount = src.AttachmentCount
	dst.AttachmentStorageBytes = src.AttachmentStorageBytes
	dst.WikiSpaceCount = src.WikiSpaceCount
	dst.WikiPageCount = src.WikiPageCount
	dst.WikiPageLast30DaysCount = src.WikiPageLast30DaysCount
	dst.DiagramCount = src.DiagramCount
	dst.DiagramLast30DaysCount = src.DiagramLast30DaysCount
	dst.SketchboardCount = src.SketchboardCount
	dst.SketchboardLast30DaysCount = src.SketchboardLast30DaysCount
	dst.RoadmapCount = src.RoadmapCount
	dst.ServiceCount = src.ServiceCount
	dst.InitiativeCount = src.InitiativeCount
	dst.ObjectiveCount = src.ObjectiveCount
	dst.WorkingAgreementCount = src.WorkingAgreementCount
	dst.AvailabilityEntryCount = src.AvailabilityEntryCount
	dst.FeedbackPostCount = src.FeedbackPostCount
	dst.IncidentCount = src.IncidentCount
	dst.ProjectWebhookCount = src.ProjectWebhookCount
	dst.CodeWebhookCount = src.CodeWebhookCount
	dst.IntegrationConnectionCount = src.IntegrationConnectionCount
	dst.AssignedOrganizationRoleCount = src.AssignedOrganizationRoleCount
	dst.ReportingLineCount = src.ReportingLineCount
	dst.SkillCount = src.SkillCount
	dst.MemberSkillCount = src.MemberSkillCount
	dst.CredentialRecordCount = src.CredentialRecordCount
	dst.DisabledMemberCount = src.DisabledMemberCount
	dst.ReviewCycleCount = src.ReviewCycleCount
	dst.SubmittedReviewCount = src.SubmittedReviewCount
	dst.OneOnOneMeetingCount = src.OneOnOneMeetingCount
	dst.PersonalGoalCount = src.PersonalGoalCount
	dst.CompetencyCount = src.CompetencyCount
	dst.ShoutoutCount = src.ShoutoutCount
	dst.PrivateFeedbackCount = src.PrivateFeedbackCount
	dst.OrganizationWebhookCount = src.OrganizationWebhookCount
	dst.TestCaseCount = src.TestCaseCount
	dst.TestCaseLast30DaysCount = src.TestCaseLast30DaysCount
	dst.TestPlanCount = src.TestPlanCount
	dst.TestRunCount = src.TestRunCount
	dst.TestResultCount = src.TestResultCount
	dst.IntegrationConnectionsByProvider = src.IntegrationConnectionsByProvider
}
