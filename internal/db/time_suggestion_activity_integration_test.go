package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// suggestions follow what the app itself writes when a retro or storyboard is worked on
func TestTimeSuggestionsFollowActivity(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	retros := &retro.Service{DB: d.DB, Logger: d.Logger}
	boards := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	sam := insertUser(t, d)
	created := &thunderdome.Project{ProjectKey: "ACTV", Name: "activity", TeamID: &f.team}
	require.NoError(t, projects.CreateProject(ctx, created))

	list := func() []*thunderdome.TimeSuggestion {
		suggestions, err := items.ListTimeSuggestions(ctx, created.ID, sam, time.Now().UTC())
		require.NoError(t, err)
		return suggestions
	}
	old := time.Now().UTC().AddDate(0, 0, -30)

	t.Run("a retro keeps the time it was completed when it is edited later", func(t *testing.T) {
		id := insertID(t, d, `INSERT INTO thunderdome.retro (owner_id, name, phase, created_date)
			VALUES ($1, 'Sprint retro', 'action', NOW() - interval '1 hour') RETURNING id`, sam)
		insertID(t, d, `INSERT INTO thunderdome.project_retro (retro_id, project_id) VALUES ($1, $2) RETURNING retro_id`, id, created.ID)
		insertID(t, d, `INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		edit := func(name string) {
			require.NoError(t, retros.EditRetro(id, name, "", "", 3, "visible", false, false,
				thunderdome.RetroFlowSettings{}))
		}

		_, err := retros.RetroAdvancePhase(id, "completed")
		require.NoError(t, err)
		require.Len(t, list(), 1)
		completed := list()[0].EndedAt

		edit("Renamed")
		require.Len(t, list(), 1)
		assert.True(t, list()[0].EndedAt.Equal(completed))

		// completed long ago, so an edit today doesn't bring it back
		_, err = d.DB.Exec(`UPDATE thunderdome.retro SET completed_date = $2 WHERE id = $1`, id, old)
		require.NoError(t, err)
		edit("Renamed again")
		assert.Empty(t, list())

		// reopened it is no longer completed, and completing it again is a new time
		_, err = retros.RetroAdvancePhase(id, "action")
		require.NoError(t, err)
		assert.Empty(t, list())
		_, err = retros.RetroAdvancePhase(id, "completed")
		require.NoError(t, err)
		assert.Len(t, list(), 1)
	})

	t.Run("a storyboard worked on today is suggested and survives cleanup", func(t *testing.T) {
		id := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name, created_date, updated_date)
			VALUES ($1, 'Old board', $2, $2) RETURNING id`, sam, old)
		insertID(t, d, `INSERT INTO thunderdome.project_storyboard (storyboard_id, project_id) VALUES ($1, $2) RETURNING storyboard_id`, id, created.ID)
		insertID(t, d, `INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2) RETURNING user_id`, id, sam)
		suggested := func() bool {
			for _, suggestion := range list() {
				if suggestion.SourceID == id {
					return true
				}
			}
			return false
		}
		require.False(t, suggested())

		require.NoError(t, boards.TouchStoryboard(ctx, id))

		assert.True(t, suggested())
		_, err := boards.CleanStoryboards(ctx, 14)
		require.NoError(t, err)
		assert.True(t, suggested())
	})
}
