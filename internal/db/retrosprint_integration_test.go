package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRetroSprint(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}

	userID := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('sprinters') RETURNING id`)
	otherTeamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('others') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, userID)
	require.NoError(t, err)
	newProject := func(key string, team string) string {
		return insertID(t, d, `INSERT INTO thunderdome.project (project_key, name, team_id)
			VALUES ($1, $1, $2) RETURNING id`, key, team)
	}
	mine := newProject("MINE", teamID)
	hidden := newProject("HID", otherTeamID)
	newSprint := func(projectID, name, set string) string {
		id := insertID(t, d, `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, $2) RETURNING id`,
			projectID, name)
		if set != "" {
			_, err := d.DB.Exec(`UPDATE thunderdome.project_sprint SET `+set+` WHERE id = $1`, id)
			require.NoError(t, err)
		}
		return id
	}
	planned := newSprint(mine, "planned", "")
	older := newSprint(mine, "older", "started_at = NOW() - INTERVAL '30 days', completed_at = NOW() - INTERVAL '20 days'")
	newer := newSprint(mine, "newer", "started_at = NOW() - INTERVAL '20 days', completed_at = NOW() - INTERVAL '1 day'")
	active := newSprint(mine, "active", "started_at = NOW(), end_date = '2030-01-02'")
	theirs := newSprint(hidden, "theirs", "")
	newRetro := func() string {
		return insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, template_id)
			VALUES ($1, 'retro', (SELECT id FROM thunderdome.retro_template LIMIT 1)) RETURNING id`, userID)
	}
	names := func(choices []*thunderdome.SprintChoice) []string {
		out := make([]string, 0, len(choices))
		for _, c := range choices {
			out = append(out, c.Name)
		}
		return out
	}

	t.Run("lists the sprints of projects the viewer can open, active and recently completed first", func(t *testing.T) {
		choices, err := projects.ListSprintChoices(ctx, userID, "", "")
		require.NoError(t, err)
		assert.Equal(t, []string{"active", "newer", "older", "planned"}, names(choices))
		assert.Equal(t, "MINE", choices[0].ProjectName)
		assert.Equal(t, teamID, choices[0].TeamID)
		assert.Equal(t, thunderdome.SprintActive, choices[0].State)
		assert.Equal(t, "2030-01-02", choices[0].EndDate)
	})

	t.Run("narrows to a team or a project", func(t *testing.T) {
		choices, err := projects.ListSprintChoices(ctx, "", otherTeamID, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"theirs"}, names(choices))

		choices, err = projects.ListSprintChoices(ctx, "", "", hidden)
		require.NoError(t, err)
		assert.Equal(t, []string{"theirs"}, names(choices))
	})

	t.Run("links a retro to the sprint and its project, one sprint at a time", func(t *testing.T) {
		retroID := newRetro()

		require.NoError(t, projects.SetRetroSprint(ctx, retroID, mine, active))
		require.NoError(t, projects.SetRetroSprint(ctx, retroID, mine, newer))
		sprint, shown, err := projects.GetRetroSprint(ctx, retroID)
		require.NoError(t, err)
		require.NotNil(t, sprint)
		assert.True(t, shown)
		assert.Equal(t, newer, sprint.ID)
		assert.Equal(t, mine, sprint.ProjectID)

		require.NoError(t, projects.SetRetroSprint(ctx, retroID, hidden, theirs))
		sprint, _, err = projects.GetRetroSprint(ctx, retroID)
		require.NoError(t, err)
		assert.Equal(t, theirs, sprint.ID)

		require.NoError(t, projects.SetRetroSprint(ctx, retroID, "", ""))
		sprint, _, err = projects.GetRetroSprint(ctx, retroID)
		require.NoError(t, err)
		assert.Nil(t, sprint)
		var linked int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_retro WHERE retro_id = $1`,
			retroID).Scan(&linked))
		assert.Equal(t, 2, linked, "clearing keeps the projects")
	})

	t.Run("refuses another project's sprint", func(t *testing.T) {
		err := projects.SetRetroSprint(ctx, newRetro(), mine, theirs)
		assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid)
	})

	t.Run("filters and names the project's retros by sprint", func(t *testing.T) {
		linked, unlinked := newRetro(), newRetro()
		require.NoError(t, projects.SetRetroSprint(ctx, linked, mine, planned))
		require.NoError(t, projects.AssociateRetro(ctx, mine, unlinked))

		retros, err := projects.ListRetros(ctx, mine, planned, 10, 0)
		require.NoError(t, err)
		require.Len(t, retros, 1)
		assert.Equal(t, linked, retros[0].ID)
		assert.Equal(t, planned, retros[0].SprintID)
		assert.Equal(t, "planned", retros[0].SprintName)

		all, err := projects.ListRetros(ctx, mine, "", 10, 0)
		require.NoError(t, err)
		assert.Greater(t, len(all), 1)
	})

	t.Run("offers facilitated retros without a sprint to link", func(t *testing.T) {
		with, without := newRetro(), newRetro()
		for _, id := range []string{with, without} {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.retro_facilitator (retro_id, user_id) VALUES ($1, $2)`, id, userID)
			require.NoError(t, err)
		}
		require.NoError(t, projects.SetRetroSprint(ctx, with, mine, older))
		require.NoError(t, projects.AssociateRetro(ctx, mine, without))

		linkable, count, err := projects.GetLinkableSessions(ctx, thunderdome.ProjectSessionSprintlessRetro, mine,
			userID, "", 10, 0)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		assert.Equal(t, without, linkable[0].ID)
	})

	t.Run("keeps the retro when its sprint is deleted", func(t *testing.T) {
		retroID := newRetro()
		gone := newSprint(mine, "gone", "")
		require.NoError(t, projects.SetRetroSprint(ctx, retroID, mine, gone))

		_, err := d.DB.Exec(`DELETE FROM thunderdome.project_sprint WHERE id = $1`, gone)
		require.NoError(t, err)

		sprint, _, err := projects.GetRetroSprint(ctx, retroID)
		require.NoError(t, err)
		assert.Nil(t, sprint)
	})

	t.Run("hides and refuses sprints of a project with sprints or retros off", func(t *testing.T) {
		for _, feature := range []string{thunderdome.ProjectFeatureSprints, thunderdome.ProjectFeatureRetros} {
			retroID := newRetro()
			require.NoError(t, projects.SetRetroSprint(ctx, retroID, mine, active))
			_, err := d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
				mine, feature)
			require.NoError(t, err)

			sprint, shown, err := projects.GetRetroSprint(ctx, retroID)
			require.NoError(t, err)
			assert.NotNil(t, sprint, feature)
			assert.False(t, shown, feature)
			_, err = projects.GetSprintChoice(ctx, active)
			assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid, feature)
			choices, err := projects.ListSprintChoices(ctx, userID, "", "")
			require.NoError(t, err)
			assert.Empty(t, choices, feature)

			_, err = d.DB.Exec(`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, mine)
			require.NoError(t, err)
		}
	})
}
