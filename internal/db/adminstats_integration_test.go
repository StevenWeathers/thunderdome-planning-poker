package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
)

func TestAppStatsFeatureCounts(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	before, err := (&admin.Service{DB: d.DB, Logger: d.Logger}).GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, before.WorkItemCount)
	assert.Equal(t, int64(0), before.AttachmentStorageBytes)
	assert.NotNil(t, before.WorkItemCountsByType)
	assert.NotNil(t, before.IntegrationConnectionsByProvider)

	userID := insertID(t, d, `INSERT INTO thunderdome.users (name, email, type)
		VALUES ('stats', 'stats@example.com', 'REGISTERED') RETURNING id`)
	insertID(t, d, `INSERT INTO thunderdome.integration_connection
		(user_id, provider, name, base_url, api_url, secret, secret_version)
		VALUES ($1, 'linear', 'l', 'https://linear.app', 'https://api.linear.app', 'x', 1) RETURNING id`, userID)

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('team') RETURNING id`)
	projectID := insertID(t, d, `INSERT INTO thunderdome.project (name, project_key, team_id)
		VALUES ('p', 'STA', $1) RETURNING id`, teamID)
	statusID := insertID(t, d, `SELECT id FROM thunderdome.item_status LIMIT 1`)
	customTypeID := insertID(t, d, `INSERT INTO thunderdome.item_type (name, type_key, organization_id)
		VALUES ('Secret Name', 'secret', $1) RETURNING id`, orgID)
	bugTypeID := insertID(t, d, `SELECT id FROM thunderdome.item_type WHERE type_key = 'bug' AND organization_id IS NULL`)
	for i, typeID := range []string{customTypeID, customTypeID, bugTypeID} {
		insertID(t, d, `INSERT INTO thunderdome.project_item (project_id, item_key, rank, status_id, title, type_id, created_by)
			VALUES ($1, $2::varchar, $2::text, $3, 'item', $4, $5) RETURNING id`, projectID, "STA-"+string(rune('1'+i)), statusID, typeID, userID)
	}

	newCase := insertID(t, d, `INSERT INTO thunderdome.test_case (project_id, title)
		VALUES ($1, 'new') RETURNING id`, projectID)
	insertID(t, d, `INSERT INTO thunderdome.test_case (project_id, title, created_at)
		VALUES ($1, 'old', NOW() - INTERVAL '31 days') RETURNING id`, projectID)
	planID := insertID(t, d, `INSERT INTO thunderdome.test_plan (project_id, name) VALUES ($1, 'plan') RETURNING id`,
		projectID)
	runID := insertID(t, d, `INSERT INTO thunderdome.test_run (project_id, plan_id) VALUES ($1, $2) RETURNING id`,
		projectID, planID)
	for range 3 {
		insertID(t, d, `INSERT INTO thunderdome.test_result
			(project_id, run_id, case_id, status, title, preconditions, steps, case_revision)
			VALUES ($1, $2, $3, 'passed', 'new', '', '[]', 1) RETURNING id`, projectID, runID, newCase)
	}

	// a fresh service has an empty cache, so it sees the new rows
	svc := &admin.Service{DB: d.DB, Logger: d.Logger}
	after, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, after.RegisteredUserLast30DaysCount)
	assert.Equal(t, 1, after.IntegrationConnectionCount)
	assert.Equal(t, map[string]int{"linear": 1}, after.IntegrationConnectionsByProvider)
	assert.Equal(t, 3, after.WorkItemCount)
	assert.Equal(t, map[string]int{"bug": 1}, after.WorkItemCountsByType, "custom type names are not exposed")
	assert.Equal(t, 1, after.CustomItemTypeCount)
	assert.Equal(t, 2, after.CustomTypeWorkItemCount)
	assert.Equal(t, []int{2, 1, 1, 1, 3}, []int{after.TestCaseCount, after.TestCaseLast30DaysCount,
		after.TestPlanCount, after.TestRunCount, after.TestResultCount})

	_, err = d.DB.Exec(`DELETE FROM thunderdome.integration_connection`)
	require.NoError(t, err)
	cached, err := svc.GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, cached.IntegrationConnectionCount, "served from the cache within the TTL")
}

func TestAppStatsPeopleCounts(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	lead := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('lead', 'REGISTERED') RETURNING id`)
	report := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('report', 'REGISTERED') RETURNING id`)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('people org') RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('t', $1) RETURNING id`, orgID)
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
		VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`, orgID, lead, report)
	// disabled in two places is still one person
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role, disabled_date) VALUES ($1, $2, 'MEMBER', NOW())`,
		teamID, report)
	exec(`UPDATE thunderdome.organization_user SET disabled_date = NOW() WHERE user_id = $1`, report)

	roleID := insertID(t, d, `INSERT INTO thunderdome.organization_role (organization_id, name)
		VALUES ($1, 'Lead') RETURNING id`, orgID)
	exec(`INSERT INTO thunderdome.organization_user_role (organization_id, user_id, role_id) VALUES ($1, $2, $3)`,
		orgID, lead, roleID)
	exec(`INSERT INTO thunderdome.organization_reporting_link
		(organization_id, user_id, lead_id, role_name, role_kind, ended_at)
		VALUES ($1, $2, $3, 'Lead', 'reporting', NULL), ($1, $3, $2, 'Lead', 'support', NOW()), ($1, $2, $3, 'Mentor', 'support', NULL)`, orgID, report, lead)
	skillID := insertID(t, d, `INSERT INTO thunderdome.organization_skill (organization_id, name)
		VALUES ($1, 'Go') RETURNING id`, orgID)
	exec(`INSERT INTO thunderdome.organization_skill (organization_id, name, status) VALUES ($1, 'Old', 'retired')`, orgID)
	exec(`INSERT INTO thunderdome.organization_member_skill (organization_id, user_id, skill_id) VALUES ($1, $2, $3)`,
		orgID, lead, skillID)
	exec(`INSERT INTO thunderdome.organization_member_credential (organization_id, user_id, kind, name)
		VALUES ($1, $2, 'course', 'Safety')`, orgID, lead)

	cycleID := insertID(t, d, `INSERT INTO thunderdome.review_cycle
		(organization_id, scope, name, period_kind, start_date, end_date, due_dates, content)
		VALUES ($1, 'organization', 'Q1', 'quarter', '2027-01-01', '2027-03-31', '{}', '[]') RETURNING id`, orgID)
	exec(`INSERT INTO thunderdome.review_pairing (cycle_id, review_type, reviewer_id, subject_id, submitted_date)
		VALUES ($1, 'self', $2, $2, NOW()), ($1, 'self', $3, $3, NULL)`, cycleID, lead, report)
	oneOnOneID := insertID(t, d, `INSERT INTO thunderdome.one_on_one (organization_id, first_user_id, second_user_id, basis)
		VALUES ($1, $2, $3, 'agreed') RETURNING id`, orgID, lead, report)
	exec(`INSERT INTO thunderdome.one_on_one_meeting (one_on_one_id, meeting_date, closed_at)
		VALUES ($1, '2027-01-01', NOW()), ($1, '2027-01-08', NULL)`, oneOnOneID)
	exec(`INSERT INTO thunderdome.goal (organization_id, user_id, title, period_kind, period_start, period_end)
		VALUES ($1, $2, 'g', 'quarter', '2027-01-01', '2027-03-31')`, orgID, lead)
	exec(`INSERT INTO thunderdome.competency (organization_id, name, levels) VALUES ($1, 'c', '[]')`, orgID)
	exec(`INSERT INTO thunderdome.shoutout (organization_id, author_id, message) VALUES ($1, $2, 'thanks')`, orgID, lead)
	exec(`INSERT INTO thunderdome.private_feedback (author_id, recipient_id, message) VALUES ($1, $2, 'note')`,
		lead, report)
	exec(`INSERT INTO thunderdome.project_webhook (people_organization_id, url, secret, secret_version, events)
		VALUES ($1, 'https://example.com', 'x', 1, '{}')`, orgID)

	stats, err := (&admin.Service{DB: d.DB, Logger: d.Logger}).GetAppStats(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, stats.AssignedOrganizationRoleCount)
	assert.Equal(t, 1, stats.ReportingLineCount, "ended and support links are not counted")
	assert.Equal(t, 1, stats.SkillCount, "retired skills are not counted")
	assert.Equal(t, 1, stats.MemberSkillCount)
	assert.Equal(t, 1, stats.CredentialRecordCount)
	assert.Equal(t, 1, stats.DisabledMemberCount)
	assert.Equal(t, 1, stats.ReviewCycleCount)
	assert.Equal(t, 1, stats.SubmittedReviewCount)
	assert.Equal(t, 1, stats.OneOnOneMeetingCount, "the open meeting has not been held")
	assert.Equal(t, 1, stats.PersonalGoalCount)
	assert.Equal(t, 1, stats.CompetencyCount)
	assert.Equal(t, 1, stats.ShoutoutCount)
	assert.Equal(t, 1, stats.PrivateFeedbackCount)
	assert.Equal(t, 1, stats.OrganizationWebhookCount)
	assert.Equal(t, 0, stats.ProjectWebhookCount, "organization webhooks are counted apart")
}
