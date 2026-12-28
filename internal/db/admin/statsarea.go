package admin

import (
	"context"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// statsTTL keeps the admin pages cheap on large instances, as every load would otherwise recount
const statsTTL = time.Minute

// cachedStats holds one load for statsTTL. Each has its own lock, so a slow one doesn't hold up the others.
type cachedStats[T any] struct {
	mu      sync.Mutex
	expires time.Time
	value   T
}

func (c *cachedStats[T]) get(load func() (T, error)) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Now().Before(c.expires) {
		return c.value, nil
	}
	value, err := load()
	if err != nil {
		return value, err
	}
	c.value, c.expires = value, time.Now().Add(statsTTL)

	return value, nil
}

// statCount is a count and the query of one number it is read with
type statCount struct {
	key   string
	query string
}

// areaCounts are the totals of each area
var areaCounts = map[string][]statCount{
	thunderdome.AdminStatsAreaUsers: {
		{"unregisteredUserCount", `SELECT COUNT(*) FROM thunderdome.users WHERE email IS NULL`},
		{"registeredUserCount", `SELECT COUNT(*) FROM thunderdome.users WHERE email IS NOT NULL`},
		{"registeredUserLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.users WHERE email IS NOT NULL AND created_date > NOW() - INTERVAL '30 days'`},
		{"userSubscriptionActiveCount", `SELECT COUNT(*) FROM thunderdome.subscription WHERE expires > CURRENT_TIMESTAMP AND active IS TRUE AND team_id IS NULL AND organization_id IS NULL`},
	},
	thunderdome.AdminStatsAreaOrganizations: {
		{"organizationCount", `SELECT COUNT(*) FROM thunderdome.organization`},
		{"departmentCount", `SELECT COUNT(*) FROM thunderdome.organization_department`},
		{"teamCount", `SELECT COUNT(*) FROM thunderdome.team`},
		{"orgSubscriptionActiveCount", `SELECT COUNT(*) FROM thunderdome.subscription WHERE expires > CURRENT_TIMESTAMP AND active IS TRUE AND organization_id IS NOT NULL`},
		{"teamSubscriptionActiveCount", `SELECT COUNT(*) FROM thunderdome.subscription WHERE expires > CURRENT_TIMESTAMP AND active IS TRUE AND team_id IS NOT NULL`},
		{"orgSSOConfiguredCount", `SELECT COUNT(*) FROM thunderdome.org_sso_config`},
		{"orgSSOActiveCount", `SELECT COUNT(*) FROM thunderdome.org_sso_config WHERE enabled`},
		{"orgSSORequiredCount", `SELECT COUNT(*) FROM thunderdome.org_sso_config WHERE enforced`},
		{"assignedOrganizationRoleCount", `SELECT COUNT(*) FROM thunderdome.organization_user_role`},
		{"reportingLineCount", `SELECT COUNT(*) FROM thunderdome.organization_reporting_link WHERE ended_at IS NULL AND role_kind = 'reporting'`},
		{"skillCount", `SELECT COUNT(*) FROM thunderdome.organization_skill WHERE status = 'active'`},
		{"memberSkillCount", `SELECT COUNT(*) FROM thunderdome.organization_member_skill`},
		{"credentialRecordCount", `SELECT COUNT(*) FROM thunderdome.organization_member_credential`},
		{"reviewCycleCount", `SELECT COUNT(*) FROM thunderdome.review_cycle`},
		{"submittedReviewCount", `SELECT COUNT(*) FROM thunderdome.review_pairing WHERE submitted_date IS NOT NULL`},
		{"oneOnOneMeetingCount", `SELECT COUNT(*) FROM thunderdome.one_on_one_meeting WHERE closed_at IS NOT NULL`},
		{"personalGoalCount", `SELECT COUNT(*) FROM thunderdome.goal`},
		{"competencyCount", `SELECT COUNT(*) FROM thunderdome.competency`},
		{"sketchboardCount", `SELECT COUNT(*) FROM thunderdome.sketchboard`},
		{"sketchboardLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.sketchboard WHERE created_at > NOW() - INTERVAL '30 days'`},
		{"teamCheckinsCount", `SELECT COUNT(*) FROM thunderdome.team_checkin`},
		{"teamHealthChecksCount", `SELECT COUNT(*) FROM thunderdome.health_check`},
		{"shoutoutCount", `SELECT COUNT(*) FROM thunderdome.shoutout`},
		{"privateFeedbackCount", `SELECT COUNT(*) FROM thunderdome.private_feedback`},
		{"disabledMemberCount", `SELECT COUNT(*) FROM (
			SELECT user_id FROM thunderdome.organization_user WHERE disabled_date IS NOT NULL
			UNION SELECT user_id FROM thunderdome.department_user WHERE disabled_date IS NOT NULL
			UNION SELECT user_id FROM thunderdome.team_user WHERE disabled_date IS NOT NULL) disabled`},
		{"healthCheckTemplateCount", `SELECT COUNT(*) FROM thunderdome.health_check_template`},
		{"publicHealthCheckTemplateCount", `SELECT COUNT(*) FROM thunderdome.health_check_template WHERE is_public IS TRUE`},
		{"organizationHealthCheckTemplateCount", `SELECT COUNT(*) FROM thunderdome.health_check_template WHERE organization_id IS NOT NULL`},
		{"teamHealthCheckTemplateCount", `SELECT COUNT(*) FROM thunderdome.health_check_template WHERE team_id IS NOT NULL`},
	},
	thunderdome.AdminStatsAreaPoker: {
		{"battleCount", `SELECT COUNT(*) FROM thunderdome.poker`},
		{"liveBattleCount", `SELECT COUNT(*) FROM thunderdome.poker WHERE voting_mode = 'sync'`},
		{"asyncBattleCount", `SELECT COUNT(*) FROM thunderdome.poker WHERE voting_mode = 'async'`},
		{"affinityBattleCount", `SELECT COUNT(*) FROM thunderdome.poker WHERE voting_mode = 'affinity'`},
		{"planCount", `SELECT COUNT(*) FROM thunderdome.poker_story`},
		{"estimationScaleCount", `SELECT COUNT(*) FROM thunderdome.estimation_scale`},
		{"publicEstimationScaleCount", `SELECT COUNT(*) FROM thunderdome.estimation_scale WHERE is_public IS TRUE`},
		{"organizationEstimationScaleCount", `SELECT COUNT(*) FROM thunderdome.estimation_scale WHERE organization_id IS NOT NULL`},
		{"teamEstimationScaleCount", `SELECT COUNT(*) FROM thunderdome.estimation_scale WHERE team_id IS NOT NULL`},
	},
	thunderdome.AdminStatsAreaRetros: {
		{"retroCount", `SELECT COUNT(*) FROM thunderdome.retro`},
		{"retroItemCount", `SELECT COUNT(*) FROM thunderdome.retro_item`},
		{"retroActionCount", `SELECT COUNT(*) FROM thunderdome.retro_action`},
		{"retroGroupCount", `SELECT COUNT(*) FROM (SELECT group_id FROM thunderdome.retro_item
			GROUP BY group_id HAVING COUNT(*) > 1 AND group_id IS NOT NULL) AS grouped`},
		{"retroTagCount", `SELECT COUNT(*) FROM thunderdome.retro_tag`},
		{"retroItemCommentCount", `SELECT COUNT(*) FROM thunderdome.retro_item_comment`},
		{"retroActionCommentCount", `SELECT COUNT(*) FROM thunderdome.retro_action_comment`},
		{"retroTemplateCount", `SELECT COUNT(*) FROM thunderdome.retro_template`},
		{"publicRetroTemplateCount", `SELECT COUNT(*) FROM thunderdome.retro_template WHERE is_public IS TRUE`},
		{"organizationRetroTemplateCount", `SELECT COUNT(*) FROM thunderdome.retro_template WHERE organization_id IS NOT NULL`},
		{"teamRetroTemplateCount", `SELECT COUNT(*) FROM thunderdome.retro_template WHERE team_id IS NOT NULL`},
	},
	thunderdome.AdminStatsAreaSprintReviews: {
		{"sprintReviewCount", `SELECT COUNT(*) FROM thunderdome.sprint_review`},
		{"sprintReviewItemCount", `SELECT COUNT(*) FROM thunderdome.sprint_review_item`},
		{"sprintReviewFeedbackCount", `SELECT COUNT(*) FROM thunderdome.sprint_review_feedback`},
	},
	thunderdome.AdminStatsAreaStoryboards: {
		{"storyboardCount", `SELECT COUNT(*) FROM thunderdome.storyboard`},
		{"storyboardGoalCount", `SELECT COUNT(*) FROM thunderdome.storyboard_goal`},
		{"storyboardColumnCount", `SELECT COUNT(*) FROM thunderdome.storyboard_column`},
		{"storyboardStoryCount", `SELECT COUNT(*) FROM thunderdome.storyboard_story`},
		{"storyboardPersonaCount", `SELECT COUNT(*) FROM thunderdome.storyboard_persona`},
		{"storyboardStoryCommentCount", `SELECT COUNT(*) FROM thunderdome.storyboard_story_comment`},
		{"colorLegendTemplateCount", `SELECT COUNT(*) FROM thunderdome.color_legend_template`},
		{"publicColorLegendTemplateCount", `SELECT COUNT(*) FROM thunderdome.color_legend_template WHERE is_public IS TRUE`},
		{"organizationColorLegendTemplateCount", `SELECT COUNT(*) FROM thunderdome.color_legend_template WHERE organization_id IS NOT NULL`},
		{"teamColorLegendTemplateCount", `SELECT COUNT(*) FROM thunderdome.color_legend_template WHERE team_id IS NOT NULL`},
		{"personaTemplateCount", `SELECT COUNT(*) FROM thunderdome.persona_template`},
		{"publicPersonaTemplateCount", `SELECT COUNT(*) FROM thunderdome.persona_template WHERE is_public IS TRUE`},
		{"organizationPersonaTemplateCount", `SELECT COUNT(*) FROM thunderdome.persona_template WHERE organization_id IS NOT NULL`},
		{"teamPersonaTemplateCount", `SELECT COUNT(*) FROM thunderdome.persona_template WHERE team_id IS NOT NULL`},
	},
	thunderdome.AdminStatsAreaProjects: {
		{"projectCount", `SELECT COUNT(*) FROM thunderdome.project`},
		{"projectLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.project WHERE created_at > NOW() - INTERVAL '30 days'`},
		{"workItemCount", `SELECT COUNT(*) FROM thunderdome.project_item`},
		{"workItemLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.project_item WHERE created_at > NOW() - INTERVAL '30 days'`},
		{"customItemTypeCount", `SELECT COUNT(*) FROM thunderdome.item_type WHERE organization_id IS NOT NULL`},
		{"customTypeWorkItemCount", `SELECT COUNT(*) FROM thunderdome.project_item i
			JOIN thunderdome.item_type t ON t.id = i.type_id WHERE t.organization_id IS NOT NULL`},
		{"sprintCount", `SELECT COUNT(*) FROM thunderdome.project_sprint`},
		{"releaseCount", `SELECT COUNT(*) FROM thunderdome.project_release`},
		{"customFieldCount", `SELECT COUNT(*) FROM thunderdome.item_custom_field`},
		{"savedViewCount", `SELECT COUNT(*) FROM thunderdome.item_query_view`},
		{"projectTemplateCount", `SELECT COUNT(*) FROM thunderdome.project_template`},
		{"workItemTemplateCount", `SELECT COUNT(*) FROM thunderdome.project_item_template`},
		{"formSubmissionCount", `SELECT COUNT(*) FROM thunderdome.project_item_form_submission`},
		{"attachmentCount", `SELECT COUNT(*) FROM thunderdome.project_item_attachment`},
		{"attachmentStorageBytes", `SELECT COALESCE(SUM(size), 0) FROM thunderdome.project_item_attachment`},
		{"wikiSpaceCount", `SELECT COUNT(*) FROM thunderdome.wiki`},
		{"wikiPageCount", `SELECT COUNT(*) FROM thunderdome.wiki_page WHERE deleted_at IS NULL`},
		{"wikiPageLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.wiki_page WHERE deleted_at IS NULL AND created_at > NOW() - INTERVAL '30 days'`},
		{"diagramCount", `SELECT COUNT(*) FROM thunderdome.diagram`},
		{"diagramLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.diagram WHERE created_at > NOW() - INTERVAL '30 days'`},
		{"roadmapCount", `SELECT COUNT(*) FROM thunderdome.roadmap`},
		{"serviceCount", `SELECT COUNT(*) FROM thunderdome.catalog_service`},
		{"initiativeCount", `SELECT COUNT(*) FROM thunderdome.initiative`},
		{"objectiveCount", `SELECT COUNT(*) FROM thunderdome.objective`},
		{"workingAgreementCount", `SELECT COUNT(*) FROM thunderdome.team_agreement`},
		{"availabilityEntryCount", `SELECT COUNT(*) FROM thunderdome.user_availability`},
		{"feedbackPostCount", `SELECT COUNT(*) FROM thunderdome.feedback_post`},
		{"incidentCount", `SELECT COUNT(*) FROM thunderdome.project_item_incident`},
		{"testCaseCount", `SELECT COUNT(*) FROM thunderdome.test_case`},
		{"testCaseLast30DaysCount", `SELECT COUNT(*) FROM thunderdome.test_case WHERE created_at > NOW() - INTERVAL '30 days'`},
		{"testPlanCount", `SELECT COUNT(*) FROM thunderdome.test_plan`},
		{"testRunCount", `SELECT COUNT(*) FROM thunderdome.test_run`},
		{"testResultCount", `SELECT COUNT(*) FROM thunderdome.test_result`},
	},
	thunderdome.AdminStatsAreaIntegrations: {
		{"integrationConnectionCount", `SELECT COUNT(*) FROM thunderdome.integration_connection`},
		{"organizationWebhookCount", `SELECT COUNT(*) FROM thunderdome.project_webhook WHERE people_organization_id IS NOT NULL`},
		{"projectWebhookCount", `SELECT COUNT(*) FROM thunderdome.project_webhook WHERE people_organization_id IS NULL`},
		{"codeWebhookCount", `SELECT COUNT(*) FROM thunderdome.project_code_webhook`},
	},
}

// liveCounts are the counts of an area that are never cached: the API Keys page pages by its count, which has to
// follow a delete
var liveCounts = map[string][]statCount{
	thunderdome.AdminStatsAreaUsers: {{"apikeyCount", "SELECT COUNT(*) FROM thunderdome.api_key"}},
}

// areaBreakdowns are the counts of an area that are split by a key
var areaBreakdowns = map[string]map[string]string{
	thunderdome.AdminStatsAreaProjects: {
		"workItemCountsByType": `SELECT t.type_key, COUNT(*) FROM thunderdome.project_item i
			JOIN thunderdome.item_type t ON t.id = i.type_id WHERE t.organization_id IS NULL GROUP BY t.type_key`,
	},
	thunderdome.AdminStatsAreaIntegrations: {
		"integrationConnectionsByProvider": `SELECT provider, COUNT(*) FROM thunderdome.integration_connection
			GROUP BY provider`,
	},
}

// activeFeature is where who is connected to a feature's sessions is kept, and what its counts are called
type activeFeature struct {
	table       string
	sessionID   string
	sessionsKey string
	usersKey    string
}

var activeFeatures = map[string]activeFeature{
	thunderdome.AdminStatsAreaPoker:  {"poker_user", "poker_id", "activeBattleCount", "activeBattleUserCount"},
	thunderdome.AdminStatsAreaRetros: {"retro_user", "retro_id", "activeRetroCount", "activeRetroUserCount"},
	thunderdome.AdminStatsAreaSprintReviews: {
		"sprint_review_user", "sprint_review_id", "activeSprintReviewCount", "activeSprintReviewUserCount",
	},
	thunderdome.AdminStatsAreaStoryboards: {
		"storyboard_user", "storyboard_id", "activeStoryboardCount", "activeStoryboardUserCount",
	},
}

// StatsArea gets the statistics of one area. Its totals are cached, what is active now and the
// live counts are not.
func (d *Service) StatsArea(ctx context.Context, name string) (*thunderdome.AdminStatsArea, error) {
	if _, ok := areaCounts[name]; !ok {
		return nil, thunderdome.ErrAdminStatsAreaNotFound
	}

	entry, _ := d.areaCache.LoadOrStore(name, &cachedStats[thunderdome.AdminStatsArea]{})
	totals, err := entry.(*cachedStats[thunderdome.AdminStatsArea]).get(func() (thunderdome.AdminStatsArea, error) {
		return d.areaTotals(ctx, name)
	})
	if err != nil {
		return nil, fmt.Errorf("get %s stats: %w", name, err)
	}

	area := &thunderdome.AdminStatsArea{Counts: maps.Clone(totals.Counts), Breakdowns: totals.Breakdowns}
	for _, stat := range liveCounts[name] {
		var value int64
		if err := d.DB.QueryRowContext(ctx, stat.query).Scan(&value); err != nil {
			return nil, fmt.Errorf("get %s: %w", stat.key, err)
		}
		area.Counts[stat.key] = value
	}
	if feature, ok := activeFeatures[name]; ok {
		active, err := d.activeSessions(ctx, feature)
		if err != nil {
			return nil, err
		}
		area.Counts[feature.sessionsKey] = int64(active.Sessions)
		area.Counts[feature.usersKey] = int64(active.Users)
	}

	return area, nil
}

func (d *Service) areaTotals(ctx context.Context, name string) (thunderdome.AdminStatsArea, error) {
	area := thunderdome.AdminStatsArea{Counts: map[string]int64{}, Breakdowns: map[string]map[string]int64{}}

	stats := areaCounts[name]
	queries := make([]string, len(stats))
	values := make([]int64, len(stats))
	dest := make([]any, len(stats))
	for i, stat := range stats {
		queries[i] = "(" + stat.query + ")"
		dest[i] = &values[i]
	}
	if err := d.DB.QueryRowContext(ctx, "SELECT "+strings.Join(queries, ", ")).Scan(dest...); err != nil {
		return area, fmt.Errorf("count query: %w", err)
	}
	for i, stat := range stats {
		area.Counts[stat.key] = values[i]
	}

	for key, query := range areaBreakdowns[name] {
		counts, err := d.countsByKey(ctx, query)
		if err != nil {
			return area, fmt.Errorf("%s query: %w", key, err)
		}
		area.Breakdowns[key] = make(map[string]int64, len(counts))
		for k, n := range counts {
			area.Breakdowns[key][k] = int64(n)
		}
	}

	return area, nil
}

func (d *Service) activeSessions(ctx context.Context, feature activeFeature) (thunderdome.ActiveSessions, error) {
	var active thunderdome.ActiveSessions
	if err := d.DB.QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT "+feature.sessionID+"), COUNT(DISTINCT user_id) FROM thunderdome."+feature.table+
			" WHERE active IS TRUE",
	).Scan(&active.Sessions, &active.Users); err != nil {
		return active, fmt.Errorf("get active %s: %w", feature.table, err)
	}

	return active, nil
}

// StatsOverview gets the headline statistics. The totals are cached, what is active now and open tickets are not.
func (d *Service) StatsOverview(ctx context.Context) (*thunderdome.AdminStatsOverview, error) {
	overview, err := d.overviewCache.get(func() (thunderdome.AdminStatsOverview, error) {
		var o thunderdome.AdminStatsOverview
		err := d.DB.QueryRowContext(ctx, `SELECT
			(SELECT COUNT(*) FROM thunderdome.users WHERE email IS NOT NULL),
			(SELECT COUNT(*) FROM thunderdome.users WHERE email IS NULL),
			(SELECT COUNT(*) FROM thunderdome.organization),
			(SELECT COUNT(*) FROM thunderdome.team),
			(SELECT COUNT(*) FROM thunderdome.project),
			(SELECT COUNT(*) FROM thunderdome.subscription WHERE expires > CURRENT_TIMESTAMP AND active IS TRUE)`,
		).Scan(&o.RegisteredUserCount, &o.UnregisteredUserCount, &o.OrganizationCount, &o.TeamCount, &o.ProjectCount,
			&o.ActiveSubscriptionCount)

		return o, err
	})
	if err != nil {
		return nil, fmt.Errorf("get stats overview: %w", err)
	}

	if err := d.DB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM thunderdome.support_ticket WHERE resolved_at IS NULL",
	).Scan(&overview.OpenSupportTicketCount); err != nil {
		return nil, fmt.Errorf("count open support tickets: %w", err)
	}

	for area, active := range map[string]*thunderdome.ActiveSessions{
		thunderdome.AdminStatsAreaPoker:         &overview.Active.Poker,
		thunderdome.AdminStatsAreaRetros:        &overview.Active.Retro,
		thunderdome.AdminStatsAreaSprintReviews: &overview.Active.SprintReview,
		thunderdome.AdminStatsAreaStoryboards:   &overview.Active.Storyboard,
	} {
		if *active, err = d.activeSessions(ctx, activeFeatures[area]); err != nil {
			return nil, err
		}
	}

	return &overview, nil
}
