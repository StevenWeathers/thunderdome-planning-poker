package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemTeamSprints(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	project := f.orgProject

	red := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('red', $1) RETURNING id`, f.org)
	blue := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('blue', $1) RETURNING id`, f.org)
	for _, team := range []string{red, blue} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.project_team (project_id, team_id) VALUES ($1, $2)`, project, team)
		require.NoError(t, err)
	}
	redMember, blueMember := insertUser(t, d), insertUser(t, d)
	for team, user := range map[string]string{red: redMember, blue: blueMember} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			team, user)
		require.NoError(t, err)
	}

	create := func(name string, team string) *thunderdome.Sprint {
		sprint, err := items.CreateSprint(ctx, project, author, thunderdome.SprintInput{Name: name, TeamID: team})
		require.NoError(t, err)

		return sprint
	}
	start := func(sprint *thunderdome.Sprint) error {
		return items.StartSprint(ctx, project, sprint.ID, "2027-01-04", "2027-01-17")
	}

	redOne, redTwo := create("Red 1", red), create("Red 2", red)
	blueOne := create("Blue 1", blue)
	whole := create("Whole 1", "")
	require.NotNil(t, redOne.TeamID)
	assert.Equal(t, red, *redOne.TeamID)
	assert.Equal(t, "red", redOne.TeamName)
	assert.Nil(t, whole.TeamID)

	t.Run("a sprint belongs to a team of the project", func(t *testing.T) {
		_, err := items.CreateSprint(ctx, project, author, thunderdome.SprintInput{Name: "Away", TeamID: f.soloTeam})
		assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid)
	})

	t.Run("one sprint runs at a time for each team and for those without", func(t *testing.T) {
		require.NoError(t, start(redOne))
		require.NoError(t, start(blueOne))
		require.NoError(t, start(whole))

		assert.ErrorIs(t, start(redTwo), thunderdome.ErrSprintActive)
	})

	t.Run("a started sprint keeps its team, a planned one can change", func(t *testing.T) {
		_, err := items.UpdateSprint(ctx, project, redOne.ID, thunderdome.SprintInput{
			Name: "Red 1", TeamID: blue, StartDate: "2027-01-04", EndDate: "2027-01-17",
		})
		assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid)

		moved, err := items.UpdateSprint(ctx, project, redTwo.ID, thunderdome.SprintInput{Name: "Red 2", TeamID: blue})
		require.NoError(t, err)
		assert.Equal(t, "blue", moved.TeamName)
		_, err = items.UpdateSprint(ctx, project, redTwo.ID, thunderdome.SprintInput{Name: "Red 2", TeamID: red})
		require.NoError(t, err)
	})

	t.Run("lists the sprints of one team", func(t *testing.T) {
		names := func(team string) []string {
			sprints, err := items.ListSprints(ctx, project, team)
			require.NoError(t, err)
			result := make([]string, 0, len(sprints))
			for _, sprint := range sprints {
				result = append(result, sprint.Name)
			}

			return result
		}

		assert.Len(t, names(""), 4)
		assert.ElementsMatch(t, []string{"Red 1", "Red 2"}, names(red))
		assert.Equal(t, []string{"Whole 1"}, names(thunderdome.SprintFilterNoTeam))
	})

	t.Run("capacity lists the members of the team", func(t *testing.T) {
		capacity, err := items.GetSprintCapacity(ctx, project, redOne.ID)
		require.NoError(t, err)
		require.Len(t, capacity.Members, 1)
		assert.Equal(t, redMember, capacity.Members[0].User.ID)
	})

	t.Run("a team completes its sprint and starts the next", func(t *testing.T) {
		require.NoError(t, completeSprint(items, ctx, project, redOne.ID, author, thunderdome.SprintUnfinishedBacklog, ""))
		require.NoError(t, start(redTwo))

		// the sprint of another team was left running
		running, err := items.GetSprint(ctx, project, blueOne.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.SprintActive, running.State)

		velocity, err := items.ListVelocity(ctx, project, red)
		require.NoError(t, err)
		assert.Len(t, velocity, 1)
		velocity, err = items.ListVelocity(ctx, project, blue)
		require.NoError(t, err)
		assert.Empty(t, velocity)

		// Red 2 runs now, so Red 1 can't be reopened
		assert.ErrorIs(t, items.ReopenSprint(ctx, project, redOne.ID, author), thunderdome.ErrSprintActive)
	})
}
