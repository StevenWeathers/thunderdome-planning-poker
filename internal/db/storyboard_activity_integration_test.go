package db_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardActivities checks the activities that group neighbouring columns of a goal.
func TestStoryboardActivities(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner := insertUser(t, d)

	// a board with one goal whose columns are a, b, c, d, and a second goal with the column z
	type board struct {
		id, goal, other string
		columns         map[string]string
	}
	newBoard := func(t *testing.T) board {
		t.Helper()
		b := board{columns: map[string]string{}}
		b.id = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'activities') RETURNING id`, owner)
		b.goal = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, b.id)
		b.other = insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'other', 'a1') RETURNING id`, b.id)
		for i, name := range []string{"a", "b", "c", "d"} {
			b.columns[name] = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
				VALUES ($1, $2, $3, $4) RETURNING id`, b.id, b.goal, name, "a"+string(rune('0'+i)))
		}
		b.columns["z"] = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'z', 'a0') RETURNING id`, b.id, b.other)

		return b
	}

	// layout reads a goal's columns in order, those of an activity in brackets after its name: "a Buy[b c] d"
	layout := func(goal *thunderdome.StoryboardGoal) string {
		names := map[string]string{}
		for _, a := range goal.Activities {
			names[a.ID] = a.Name
		}
		var out []string
		open := ""
		for _, c := range goal.Columns {
			id := ""
			if c.ActivityID != nil {
				id = *c.ActivityID
			}
			if open != "" && open != id {
				out[len(out)-1] += "]"
			}
			name := c.Name
			if id != "" && id != open {
				name = names[id] + "[" + name
			}
			open = id
			out = append(out, name)
		}
		if open != "" {
			out[len(out)-1] += "]"
		}

		return strings.Join(out, " ")
	}
	layouts := func(boardID string) []string {
		var out []string
		for _, g := range svc.GetStoryboardGoals(boardID) {
			out = append(out, layout(g))
		}

		return out
	}
	create := func(t *testing.T, b board, name string, columns ...string) string {
		t.Helper()
		ids := make([]string, len(columns))
		for i, c := range columns {
			ids[i] = b.columns[c]
		}
		a, err := svc.CreateStoryboardActivity(ctx, b.id, name, ids)
		require.NoError(t, err)

		return a.ID
	}

	t.Run("an activity is added over neighbouring columns, renamed and removed keeping them", func(t *testing.T) {
		b := newBoard(t)
		id := create(t, b, "  Buy  ", "c", "b")
		assert.Equal(t, []string{"a Buy[b c] d", "z"}, layouts(b.id))

		require.NoError(t, svc.ReviseStoryboardActivity(ctx, b.id, id, "Pay"))
		assert.Equal(t, []string{"a Pay[b c] d", "z"}, layouts(b.id))

		require.NoError(t, svc.DeleteStoryboardActivity(ctx, b.id, id))
		assert.Equal(t, []string{"a b c d", "z"}, layouts(b.id))
	})

	t.Run("an activity needs a name and neighbouring columns of one goal in no activity", func(t *testing.T) {
		b := newBoard(t)
		create(t, b, "Buy", "a")
		for name, columns := range map[string][]string{
			"apart": {"b", "d"}, "two goals": {"b", "z"}, "taken": {"a", "b"}, "none": {},
		} {
			ids := []string{}
			for _, c := range columns {
				ids = append(ids, b.columns[c])
			}
			_, err := svc.CreateStoryboardActivity(ctx, b.id, "x", ids)
			assert.ErrorIs(t, err, thunderdome.ErrStoryboardActivityInvalid, name)
		}
		_, err := svc.CreateStoryboardActivity(ctx, b.id, "  ", []string{b.columns["b"]})
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardActivityInvalid)
	})

	t.Run("an activity of another storyboard can't be touched", func(t *testing.T) {
		b, o := newBoard(t), newBoard(t)
		id := create(t, b, "Buy", "a")

		assert.ErrorIs(t, svc.ReviseStoryboardActivity(ctx, o.id, id, "x"), thunderdome.ErrStoryboardActivityNotFound)
		assert.ErrorIs(t, svc.DeleteStoryboardActivity(ctx, o.id, id), thunderdome.ErrStoryboardActivityNotFound)
		assert.ErrorIs(t, svc.MoveStoryboardActivity(ctx, o.id, id, ""), thunderdome.ErrStoryboardActivityNotFound)
		assert.ErrorIs(t, svc.SetStoryboardColumnActivity(ctx, o.id, o.columns["a"], id), thunderdome.ErrStoryboardActivityNotFound)
		assert.ErrorIs(t, svc.SetStoryboardColumnActivity(ctx, o.id, b.columns["a"], ""), thunderdome.ErrStoryboardActivityNotFound)
		assert.Equal(t, []string{"Buy[a] b c d", "z"}, layouts(b.id))
	})

	t.Run("columns join and leave activities, staying next to each other", func(t *testing.T) {
		b := newBoard(t)
		id := create(t, b, "Buy", "b", "c")

		require.NoError(t, svc.SetStoryboardColumnActivity(ctx, b.id, b.columns["a"], id))
		assert.Equal(t, []string{"Buy[a b c] d", "z"}, layouts(b.id))
		require.NoError(t, svc.SetStoryboardColumnActivity(ctx, b.id, b.columns["b"], ""))
		assert.Equal(t, []string{"Buy[a c] b d", "z"}, layouts(b.id))
		require.NoError(t, svc.SetStoryboardColumnActivity(ctx, b.id, b.columns["d"], id))
		assert.Equal(t, []string{"Buy[a c d] b", "z"}, layouts(b.id))
		require.NoError(t, svc.SetStoryboardColumnActivity(ctx, b.id, b.columns["d"], ""))
		assert.Equal(t, []string{"Buy[a c] d b", "z"}, layouts(b.id))
	})

	t.Run("a column joining an activity of another goal brings its stories", func(t *testing.T) {
		b := newBoard(t)
		id := create(t, b, "Buy", "b")
		story := insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name, display_order)
			VALUES ($1, $2, $3, 'story', 'a0') RETURNING id`, b.id, b.other, b.columns["z"])

		require.NoError(t, svc.SetStoryboardColumnActivity(ctx, b.id, b.columns["z"], id))

		assert.Equal(t, []string{"a Buy[b z] c d", ""}, layouts(b.id))
		assert.Equal(t, b.goal, insert(`SELECT goal_id FROM thunderdome.storyboard_story WHERE id = $1`, story))
	})

	t.Run("moving a column into, out of and between activities", func(t *testing.T) {
		b := newBoard(t)
		create(t, b, "Buy", "a", "b")
		create(t, b, "Use", "c", "d")

		// between two columns of an activity joins it
		require.NoError(t, svc.MoveStoryboardColumn(b.id, owner, b.columns["a"], b.goal, b.columns["d"]))
		assert.Equal(t, []string{"Buy[b] Use[c a d]", "z"}, layouts(b.id))
		// away from its activity leaves it
		require.NoError(t, svc.MoveStoryboardColumn(b.id, owner, b.columns["a"], b.goal, b.columns["b"]))
		assert.Equal(t, []string{"a Buy[b] Use[c d]", "z"}, layouts(b.id))
		// the only column of an activity takes it along
		require.NoError(t, svc.MoveStoryboardColumn(b.id, owner, b.columns["b"], b.other, ""))
		assert.Equal(t, []string{"a Use[c d]", "z Buy[b]"}, layouts(b.id))
		// and the activity goes with its last column
		require.NoError(t, svc.MoveStoryboardColumn(b.id, owner, b.columns["b"], b.goal, b.columns["d"]))
		assert.Equal(t, []string{"a Use[c b d]", "z"}, layouts(b.id))
		assert.Equal(t, "1", insert(`SELECT count(*)::text FROM thunderdome.storyboard_activity WHERE storyboard_id = $1`, b.id))
	})

	t.Run("moving an activity moves its columns", func(t *testing.T) {
		b := newBoard(t)
		buy := create(t, b, "Buy", "a", "b")
		create(t, b, "Use", "c", "d")

		require.NoError(t, svc.MoveStoryboardActivity(ctx, b.id, buy, ""))
		assert.Equal(t, []string{"Use[c d] Buy[a b]", "z"}, layouts(b.id))
		// a place inside another activity is its start
		require.NoError(t, svc.MoveStoryboardActivity(ctx, b.id, buy, b.columns["d"]))
		assert.Equal(t, []string{"Buy[a b] Use[c d]", "z"}, layouts(b.id))
		assert.ErrorIs(t, svc.MoveStoryboardActivity(ctx, b.id, buy, b.columns["z"]), thunderdome.ErrStoryboardActivityInvalid)
	})

	t.Run("activities with no columns left are removed", func(t *testing.T) {
		b := newBoard(t)
		create(t, b, "Buy", "a")
		create(t, b, "Use", "b")
		count := func() string {
			return insert(`SELECT count(*)::text FROM thunderdome.storyboard_activity WHERE storyboard_id = $1`, b.id)
		}

		_, err := svc.DeleteStoryboardColumn(b.id, owner, b.columns["a"])
		require.NoError(t, err)
		assert.Equal(t, "1", count())
		_, err = svc.DeleteStoryboardGoal(b.id, owner, b.goal)
		require.NoError(t, err)
		assert.Equal(t, "0", count())
	})

	t.Run("activities are kept by duplicate, templates, snapshots and share links", func(t *testing.T) {
		b := newBoard(t)
		id := create(t, b, "Buy", "b", "c")
		want := []string{"a Buy[b c] d", "z"}

		copied, err := svc.DuplicateStoryboard(ctx, b.id, owner, "copy", "")
		require.NoError(t, err)
		assert.Equal(t, want, layouts(copied.ID))

		template := &thunderdome.StoryboardTemplate{Name: "activities", CreatedBy: owner}
		require.NoError(t, svc.CreateStoryboardTemplateFromStoryboard(ctx, b.id, template))
		fromTemplate := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'templated') RETURNING id`, owner)
		require.NoError(t, svc.ApplyStoryboardTemplate(ctx, fromTemplate, "", template.ID, false, false))
		assert.Equal(t, want, layouts(fromTemplate))

		snapshot, err := svc.CreateStoryboardSnapshot(ctx, b.id, owner, "with activities")
		require.NoError(t, err)
		require.NoError(t, svc.DeleteStoryboardActivity(ctx, b.id, id))
		create(t, b, "Later", "d")
		_, err = svc.RestoreStoryboardSnapshot(ctx, b.id, snapshot.ID)
		require.NoError(t, err)
		assert.Equal(t, want, layouts(b.id))

		token, _, err := svc.CreateStoryboardShare(ctx, b.id)
		require.NoError(t, err)
		shared, err := svc.GetSharedStoryboard(ctx, token)
		require.NoError(t, err)
		require.Len(t, shared.Goals[0].Activities, 1)
		assert.Equal(t, "Buy", shared.Goals[0].Activities[0].Name)
		require.NotNil(t, shared.Goals[0].Columns[1].ActivityID)
		assert.Equal(t, id, *shared.Goals[0].Columns[1].ActivityID)

		targets, err := svc.GetStoryboardTransferTargets(ctx, owner)
		require.NoError(t, err)
		assert.NotEmpty(t, targets)
	})

	t.Run("an import puts new columns in their activities", func(t *testing.T) {
		b := newBoard(t)
		create(t, b, "Buy", "a")
		row := func(activity string, column string) thunderdome.StoryboardImportRow {
			return thunderdome.StoryboardImportRow{Goal: "goal", Activity: activity, Column: column, Story: "s"}
		}

		result, err := svc.ImportStoryboardRows(ctx, b.id, owner, []thunderdome.StoryboardImportRow{
			row("buy", "pay"), row("Use", "search"), row("Buy", "search"), row("Buy", "b"), row("", "c"),
		}, false)

		require.NoError(t, err)
		assert.Equal(t, 3, result.Columns)
		// a column that was already there stays in no activity
		assert.Equal(t, []string{"Buy[a pay search] b c d Use[search]", "z"}, layouts(b.id))
	})

	t.Run("importing again keeps same named activities apart and columns single", func(t *testing.T) {
		b := newBoard(t)
		row := func(activity string, column string) thunderdome.StoryboardImportRow {
			return thunderdome.StoryboardImportRow{Goal: "new", Activity: activity, Column: column, Story: "s"}
		}
		rows := []thunderdome.StoryboardImportRow{row("Pay", "one"), row("", "two"), row("Pay", "three")}
		newLayout := func() string {
			all := layouts(b.id)
			return all[len(all)-1]
		}

		_, err := svc.ImportStoryboardRows(ctx, b.id, owner, rows, false)
		require.NoError(t, err)
		assert.Equal(t, "Pay[one] two Pay[three]", newLayout())

		// a name that no activity has, as after a rename, finds the column that is there
		result, err := svc.ImportStoryboardRows(ctx, b.id, owner,
			[]thunderdome.StoryboardImportRow{row("Checkout", "one"), row(strings.Repeat("x", 501), "two")}, false)
		require.NoError(t, err)
		assert.Zero(t, result.Columns)
		assert.Equal(t, []thunderdome.StoryboardImportIssue{{Row: 2, Code: thunderdome.StoryboardImportActivityDropped}},
			result.Warnings)
		assert.Equal(t, "Pay[one] two Pay[three]", newLayout())
	})

	// the old journey row is read from a snapshot taken before there were activities, and by the migration
	t.Run("the journey activity row becomes activities", func(t *testing.T) {
		b := newBoard(t)
		for column, text := range map[string]string{"a": "Buy", "b": " buy ", "c": "Use", "d": "Buy"} {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.storyboard_journey_cell (storyboard_id, column_id, row_kind, text)
				VALUES ($1, $2, 'activity', $3)`, b.id, b.columns[column], text)
			require.NoError(t, err)
		}
		snapshot := insert(`INSERT INTO thunderdome.storyboard_snapshot (storyboard_id, name, data)
			SELECT $1::uuid, 'old', jsonb_build_object(
				'goals', (SELECT jsonb_agg(to_jsonb(r)) FROM thunderdome.storyboard_goal r WHERE r.storyboard_id = $1),
				'columns', (SELECT jsonb_agg(to_jsonb(r) - 'activity_id') FROM thunderdome.storyboard_column r WHERE r.storyboard_id = $1),
				'stories', '[]'::jsonb, 'releases', '[]'::jsonb, 'labels', '[]'::jsonb,
				'journeyCells', (SELECT jsonb_agg(to_jsonb(r)) FROM thunderdome.storyboard_journey_cell r WHERE r.storyboard_id = $1))
			RETURNING id`, b.id)
		want := []string{"Buy[a b] Use[c] Buy[d]", "z"}

		migration, err := os.ReadFile("migrations/20270318120000_add_storyboard_activities.sql")
		require.NoError(t, err)
		_, statement, found := strings.Cut(string(migration), "-- the activity row of the journey")
		require.True(t, found)
		statement, _, found = strings.Cut(statement, "UPDATE thunderdome.storyboard_template")
		require.True(t, found)
		_, err = d.DB.Exec("-- the activity row of the journey" + statement)
		require.NoError(t, err)
		assert.Equal(t, want, layouts(b.id))
		journey, err := svc.GetStoryboardJourney(ctx, b.id)
		require.NoError(t, err)
		assert.Empty(t, journey.Cells)

		_, err = svc.RestoreStoryboardSnapshot(ctx, b.id, snapshot)
		require.NoError(t, err)
		assert.Equal(t, want, layouts(b.id))
		journey, err = svc.GetStoryboardJourney(ctx, b.id)
		require.NoError(t, err)
		assert.Empty(t, journey.Cells)
	})
}
