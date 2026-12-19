package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestOrganizationMetrics(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &team.OrganizationService{DB: d.DB, Logger: d.Logger}

	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}

	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('org') RETURNING id`)
	otherOrgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('other') RETURNING id`)

	empty, err := svc.GetOrganizationMetrics(ctx, orgID)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.OrganizationMetrics{OrganizationID: orgID, OrganizationName: "org"}, empty)

	departmentID := insertID(t, d, `INSERT INTO thunderdome.organization_department (organization_id, name)
		VALUES ($1, 'dept') RETURNING id`, orgID)
	orgTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id)
		VALUES ('org team', $1) RETURNING id`, orgID)
	deptTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name, department_id)
		VALUES ('dept team', $1) RETURNING id`, departmentID)
	otherTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id)
		VALUES ('other team', $1) RETURNING id`, otherOrgID)

	userID := insertUser(t, d)
	for _, id := range []string{userID, insertUser(t, d)} {
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'MEMBER')`, orgID, id)
	}

	// each team has two recent sessions of a kind and one that is older, so a join across kinds would multiply
	for _, teamID := range []string{orgTeamID, deptTeamID, otherTeamID} {
		for _, age := range []int{0, 29, 31} {
			for _, table := range []string{"poker", "retro", "storyboard"} {
				exec(`INSERT INTO thunderdome.`+table+` (name, team_id, created_date)
					VALUES ('s', $1, NOW() - make_interval(days => $2))`, teamID, age)
			}
			exec(`INSERT INTO thunderdome.team_checkin (team_id, user_id, checkin_date)
				VALUES ($1, $2, CURRENT_DATE - $3::int)`, teamID, userID, age)
		}
	}

	project := `INSERT INTO thunderdome.project (name, project_key, organization_id, department_id, team_id, archived_at)
		VALUES ('p', $1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid,
			CASE WHEN $5 THEN NOW() END)`
	exec(project, "ORG", orgID, "", "", false)
	exec(project, "DEP", "", departmentID, "", false)
	exec(project, "TEA", "", "", orgTeamID, false)
	exec(project, "DTM", "", "", deptTeamID, false)
	exec(project, "OLD", orgID, "", "", true)
	exec(project, "OTH", otherOrgID, "", "", false)

	exec(`INSERT INTO thunderdome.estimation_scale (name, scale_type, organization_id, "values")
		VALUES ('custom', 'custom', $1, ARRAY['1'])`, orgID)
	exec(`INSERT INTO thunderdome.retro_template (name, organization_id, format)
		VALUES ('custom', $1, '{}')`, orgID)

	metrics, err := svc.GetOrganizationMetrics(ctx, orgID)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.OrganizationMetrics{
		OrganizationID:         orgID,
		OrganizationName:       "org",
		DepartmentCount:        1,
		TeamCount:              2,
		UserCount:              2,
		ProjectCount:           4,
		PokerCount:             6,
		RetroCount:             6,
		StoryboardCount:        6,
		TeamCheckinCount:       6,
		RecentPokerCount:       4,
		RecentRetroCount:       4,
		RecentStoryboardCount:  4,
		RecentTeamCheckinCount: 4,
		EstimationScaleCount:   1,
		RetroTemplateCount:     1,
	}, metrics)

	_, err = svc.GetOrganizationMetrics(ctx, userID)
	assert.EqualError(t, err, "no organization found with ID "+userID)
}
