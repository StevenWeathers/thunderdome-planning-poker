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

// addFeatureStats fills the counts of the Projects, wiki, planning and integration features.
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
    (SELECT COUNT(*) FROM thunderdome.roadmap),
    (SELECT COUNT(*) FROM thunderdome.catalog_service),
    (SELECT COUNT(*) FROM thunderdome.initiative),
    (SELECT COUNT(*) FROM thunderdome.objective),
    (SELECT COUNT(*) FROM thunderdome.team_agreement),
    (SELECT COUNT(*) FROM thunderdome.user_availability),
    (SELECT COUNT(*) FROM thunderdome.feedback_post),
    (SELECT COUNT(*) FROM thunderdome.project_item_incident),
    (SELECT COUNT(*) FROM thunderdome.project_webhook),
    (SELECT COUNT(*) FROM thunderdome.project_code_webhook),
    (SELECT COUNT(*) FROM thunderdome.integration_connection)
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
	dst.IntegrationConnectionsByProvider = src.IntegrationConnectionsByProvider
}
