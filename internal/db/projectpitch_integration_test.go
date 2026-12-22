package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectPitches(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)

	create := func(key string, enabled ...string) *thunderdome.Project {
		p := &thunderdome.Project{ProjectKey: key, Name: key, TeamID: &f.team, EnabledFeatures: enabled}
		require.NoError(t, projects.CreateProject(ctx, p))

		return p
	}
	p := create("PIT", thunderdome.ProjectFeaturePitches)
	lookups, err := items.GetProjectItemLookups(ctx, p.ID)
	require.NoError(t, err)
	typeOf := func(key string) *thunderdome.ItemLookup {
		for _, entry := range lookups.Types {
			if entry.Key == key {
				return entry
			}
		}
		t.Fatalf("no type %s", key)

		return nil
	}
	pitchType := typeOf("pitch")
	assert.True(t, pitchType.IsPitch)
	assert.False(t, pitchType.Hidden)

	add := func(title string, typeKey string, parentID string) *thunderdome.Item {
		input := thunderdome.ItemInput{Title: title, TypeID: typeOf(typeKey).ID, ParentID: parentID}
		require.NoError(t, input.Normalize())
		item, err := items.CreateItem(ctx, p.ID, user, input)
		require.NoError(t, err)

		return item
	}
	pitch := add("Faster checkout", "pitch", "")
	scope := add("Saved cards", "story", pitch.ID)
	task := add("Store a card", "sub-task", scope.ID)
	other := add("Unrelated", "story", "")

	require.NotNil(t, pitch.Pitch)
	assert.Equal(t, thunderdome.PitchStateShaping, pitch.Pitch.State)
	assert.Nil(t, other.Pitch)

	set := func(patch thunderdome.ItemPitchPatch) (*thunderdome.Item, error) {
		return items.SetItemPitch(ctx, p.ID, pitch.ID, user, patch)
	}
	value := func(v string) *string { return &v }
	problem := func(html string) error {
		_, err := items.PatchItem(ctx, p.ID, pitch.ID, thunderdome.ItemPatch{Description: &html, ActorID: user})

		return err
	}

	t.Run("is ready only with a problem and an appetite", func(t *testing.T) {
		_, err := set(thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateReady)})
		assert.ErrorIs(t, err, thunderdome.ErrPitchNotReady)

		require.NoError(t, problem("<p>Checkout is slow</p>"))
		saved, err := set(thunderdome.ItemPitchPatch{
			Solution: value("<p>Remember the zebra card</p>"), Appetite: value(thunderdome.PitchAppetiteBig),
			State: value(thunderdome.PitchStateReady),
		})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateReady, saved.Pitch.State)
		assert.Equal(t, "<p>Remember the zebra card</p>", saved.Pitch.Solution)
	})

	t.Run("goes back to shaping when either is cleared", func(t *testing.T) {
		require.NoError(t, problem("<p></p>"))
		saved, err := items.GetItem(ctx, p.ID, pitch.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateShaping, saved.Pitch.State)

		require.NoError(t, problem("<p>Checkout is slow</p>"))
		_, err = set(thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateReady)})
		require.NoError(t, err)
		saved, err = set(thunderdome.ItemPitchPatch{Appetite: value("")})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateShaping, saved.Pitch.State)
		_, err = set(thunderdome.ItemPitchPatch{
			Appetite: value(thunderdome.PitchAppetiteSmall), State: value(thunderdome.PitchStateReady),
		})
		require.NoError(t, err)
	})

	t.Run("comes back shaping when it lost its problem as another type", func(t *testing.T) {
		retype := func(key string) {
			id := typeOf(key).ID
			_, err := items.PatchItem(ctx, p.ID, pitch.ID, thunderdome.ItemPatch{TypeID: &id, ActorID: user})
			require.NoError(t, err)
		}
		retype("epic")
		require.NoError(t, problem(""))
		retype("pitch")
		saved, err := items.GetItem(ctx, p.ID, pitch.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateShaping, saved.Pitch.State)

		require.NoError(t, problem("<p>Checkout is slow</p>"))
		_, err = set(thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateReady)})
		require.NoError(t, err)
	})

	t.Run("records no change of state on a first save", func(t *testing.T) {
		fresh := add("Fresh", "pitch", "")
		_, err := items.SetItemPitch(ctx, p.ID, fresh.ID, user,
			thunderdome.ItemPitchPatch{Appetite: value(thunderdome.PitchAppetiteSmall)})
		require.NoError(t, err)

		var states int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'betState'`,
			fresh.ID).Scan(&states))
		assert.Zero(t, states)
		_, err = d.DB.ExecContext(ctx, `DELETE FROM thunderdome.project_item WHERE id = $1`, fresh.ID)
		require.NoError(t, err)
	})

	t.Run("is searched and in history", func(t *testing.T) {
		found, _, err := items.ListItems(ctx, p.ID, thunderdome.ItemFilter{Search: "zebra"}, 10, 0)
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, pitch.ID, found[0].ID)
		assert.Equal(t, thunderdome.PitchStateReady, found[0].Pitch.State)

		var fields int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT COUNT(DISTINCT field) FROM thunderdome.project_item_history
			WHERE item_id = $1 AND field IN ('solution', 'appetite', 'betState')`, pitch.ID).Scan(&fields))
		assert.Equal(t, 3, fields)
	})

	shown := func() []string {
		found, _, err := items.ListItems(ctx, p.ID, thunderdome.ItemFilter{HideUnbetPitches: true}, 20, 0)
		require.NoError(t, err)
		ids := make([]string, 0, len(found))
		for _, item := range found {
			ids = append(ids, item.ID)
		}

		return ids
	}

	t.Run("is left off backlogs with all under it until bet", func(t *testing.T) {
		assert.ElementsMatch(t, []string{other.ID}, shown())

		sprintID := insertID(t, d,
			`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'One') RETURNING id`, p.ID)
		_, err := items.PatchItem(ctx, p.ID, pitch.ID, thunderdome.ItemPatch{SprintID: &sprintID, ActorID: user})
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{pitch.ID, scope.ID, task.ID, other.ID}, shown())

		saved, err := items.GetItem(ctx, p.ID, pitch.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateBet, saved.Pitch.State)

		assert.ErrorIs(t, problem(""), thunderdome.ErrPitchInCycle)
		_, err = set(thunderdome.ItemPitchPatch{Appetite: value("")})
		assert.ErrorIs(t, err, thunderdome.ErrPitchInCycle)
		_, err = set(thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateShaping)})
		assert.ErrorIs(t, err, thunderdome.ErrPitchInCycle)
	})

	t.Run("is copied by a clone, to be shaped", func(t *testing.T) {
		clone, err := items.CloneItem(ctx, p.ID, pitch.ID, user, "")
		require.NoError(t, err)
		require.NotNil(t, clone.Pitch)
		assert.Equal(t, "<p>Remember the zebra card</p>", clone.Pitch.Solution)
		assert.Equal(t, thunderdome.PitchStateShaping, clone.Pitch.State)
	})

	t.Run("is kept by a template", func(t *testing.T) {
		template, err := items.CreateProjectTemplate(ctx, p.ID, user,
			thunderdome.ProjectTemplateInput{Name: "Shaped", ItemIDs: []string{pitch.ID}})
		require.NoError(t, err)
		copied := &thunderdome.Project{ProjectKey: "CPY", Name: "copy", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, copied, template.ID, user, true))
		found, _, err := items.ListItems(ctx, copied.ID, thunderdome.ItemFilter{}, 10, 0)
		require.NoError(t, err)
		require.Len(t, found, 1)
		made, err := items.GetItem(ctx, copied.ID, found[0].ID)
		require.NoError(t, err)
		assert.Equal(t, "<p>Remember the zebra card</p>", made.Pitch.Solution)
	})

	t.Run("moves to a project without pitches, and is read only there", func(t *testing.T) {
		plain := create("PLN")
		offered, err := items.GetProjectItemLookups(ctx, plain.ID)
		require.NoError(t, err)
		for _, entry := range offered.Types {
			assert.Equal(t, entry.IsPitch, entry.Hidden, entry.Key)
		}

		// an epic can't become a pitch there
		epic := add("Big theme", "epic", "")
		var plainPitch string
		for _, entry := range offered.Types {
			if entry.IsPitch {
				plainPitch = entry.ID
			}
		}
		_, err = items.MoveItemToProject(ctx, p.ID, epic.ID, user, plain.ID, thunderdome.ItemMoveMapping{
			Types: map[string]thunderdome.ItemMoveChoice{typeOf("epic").ID: {ID: plainPitch}},
		}, false)
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveInvalid)

		moved, err := items.MoveItemToProject(ctx, p.ID, pitch.ID, user, plain.ID, thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)
		require.NotNil(t, moved.Pitch)
		assert.Equal(t, "<p>Remember the zebra card</p>", moved.Pitch.Solution)
		_, err = items.SetItemPitch(ctx, plain.ID, moved.ID, user, thunderdome.ItemPitchPatch{Solution: value("x")})
		assert.ErrorIs(t, err, thunderdome.ErrPitchesOff)
		_, err = items.CloneItem(ctx, plain.ID, moved.ID, user, "")
		assert.ErrorIs(t, err, thunderdome.ErrPitchesOff)
		// with pitches off it is an ordinary item
		found, _, err := items.ListItems(ctx, plain.ID, thunderdome.ItemFilter{HideUnbetPitches: true}, 10, 0)
		require.NoError(t, err)
		assert.Len(t, found, 3)
	})
}
