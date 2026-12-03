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

func TestWorkItemSprintCapacity(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	member := insertUser(t, d)
	viewer := insertUser(t, d)
	outsider := insertUser(t, d)
	for user, role := range map[string]string{author: "ADMIN", member: "MEMBER", viewer: "VIEWER"} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`,
			f.team, user, role)
		require.NoError(t, err)
	}

	sprint, err := items.CreateSprint(ctx, f.teamProject, author, thunderdome.SprintInput{
		Name: "Sprint 1", StartDate: "2027-01-04", EndDate: "2027-01-15",
	})
	require.NoError(t, err)

	t.Run("lists team members, not viewers, with nothing set", func(t *testing.T) {
		capacity, err := items.GetSprintCapacity(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.Equal(t, 10, capacity.WorkingDays)
		assert.Len(t, capacity.Members, 2)
		assert.Zero(t, capacity.Points)
		assert.Nil(t, capacity.AverageVelocity)
		for _, m := range capacity.Members {
			assert.False(t, m.Set)
			assert.NotEqual(t, viewer, m.User.ID)
		}
	})

	t.Run("totals what is set after time off and allocation", func(t *testing.T) {
		require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, author,
			thunderdome.SprintCapacityInput{Points: 20, Hours: 80, DaysOff: 2, AllocationPercent: 100}))
		require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, member,
			thunderdome.SprintCapacityInput{Points: 10, Hours: 40, AllocationPercent: 50}))
		// setting again replaces
		require.NoError(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, member,
			thunderdome.SprintCapacityInput{Points: 10, Hours: 40, AllocationPercent: 50}))

		capacity, err := items.GetSprintCapacity(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.InDelta(t, 21, capacity.Points, 0.001) // 16 + 5
		assert.InDelta(t, 84, capacity.Hours, 0.001)  // 64 + 20
	})

	t.Run("only members can be given capacity", func(t *testing.T) {
		for _, user := range []string{outsider, viewer} {
			assert.ErrorIs(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, user,
				thunderdome.SprintCapacityInput{AllocationPercent: 100}), thunderdome.ErrSprintCapacityMemberInvalid)
		}
	})

	t.Run("another project's sprint is not found", func(t *testing.T) {
		_, err := items.GetSprintCapacity(ctx, f.soloProject, sprint.ID)
		assert.ErrorIs(t, err, thunderdome.ErrSprintNotFound)
		assert.ErrorIs(t, items.SetSprintCapacity(ctx, f.soloProject, sprint.ID, author,
			thunderdome.SprintCapacityInput{AllocationPercent: 100}), thunderdome.ErrSprintNotFound)
	})

	t.Run("clears", func(t *testing.T) {
		require.NoError(t, items.ClearSprintCapacity(ctx, f.teamProject, sprint.ID, member))
		capacity, err := items.GetSprintCapacity(ctx, f.teamProject, sprint.ID)
		require.NoError(t, err)
		assert.InDelta(t, 16, capacity.Points, 0.001)
	})

	t.Run("a completed sprint is left as it was", func(t *testing.T) {
		require.NoError(t, items.StartSprint(ctx, f.teamProject, sprint.ID, "2027-01-04", "2027-01-15"))
		require.NoError(t, items.CompleteSprint(ctx, f.teamProject, sprint.ID, author, thunderdome.SprintUnfinishedBacklog, ""))
		assert.ErrorIs(t, items.SetSprintCapacity(ctx, f.teamProject, sprint.ID, member,
			thunderdome.SprintCapacityInput{AllocationPercent: 100}), thunderdome.ErrSprintCompleted)
		assert.ErrorIs(t, items.ClearSprintCapacity(ctx, f.teamProject, sprint.ID, author), thunderdome.ErrSprintCompleted)
	})
}
