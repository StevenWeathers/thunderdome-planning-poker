package db_test

import (
	"context"
	"testing"
	"time"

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

	t.Run("takes its unfinished scopes and tasks into and out of a cycle", func(t *testing.T) {
		bet := add("Gift cards", "pitch", "")
		open := add("Buy one", "story", bet.ID)
		openTask := add("Price it", "sub-task", open.ID)
		finished := add("Research", "story", bet.ID)
		var done string
		for _, entry := range lookups.Statuses {
			if entry.Category == thunderdome.ItemCategoryDone {
				done = entry.ID
				break
			}
		}
		_, err := items.PatchItem(ctx, p.ID, finished.ID, thunderdome.ItemPatch{StatusID: &done, ActorID: user})
		require.NoError(t, err)
		sprintOf := func(id string) string {
			item, err := items.GetItem(ctx, p.ID, id)
			require.NoError(t, err)
			if item.SprintID == nil {
				return ""
			}

			return *item.SprintID
		}
		stateOf := func() string {
			item, err := items.GetItem(ctx, p.ID, bet.ID)
			require.NoError(t, err)

			return item.Pitch.State
		}
		next := insertID(t, d,
			`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Two') RETURNING id`, p.ID)

		// bet before it is ready, as any other way into a cycle is
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, next, false, "", ""))
		assert.Equal(t, next, sprintOf(open.ID))
		assert.Equal(t, next, sprintOf(openTask.ID))
		assert.Empty(t, sprintOf(finished.ID))
		assert.Equal(t, thunderdome.PitchStateBet, stateOf())

		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, "", false, "", ""))
		assert.Empty(t, sprintOf(open.ID))
		assert.Empty(t, sprintOf(openTask.ID))
		assert.Equal(t, thunderdome.PitchStateShaping, stateOf(), "it has no problem or appetite")

		describe := "<p>No way to give one</p>"
		_, err = items.PatchItem(ctx, p.ID, bet.ID, thunderdome.ItemPatch{Description: &describe, ActorID: user})
		require.NoError(t, err)
		_, err = items.SetItemPitch(ctx, p.ID, bet.ID, user,
			thunderdome.ItemPitchPatch{Appetite: value(thunderdome.PitchAppetiteBig)})
		require.NoError(t, err)
		_, err = items.PatchItem(ctx, p.ID, bet.ID, thunderdome.ItemPatch{SprintID: &next, ActorID: user})
		require.NoError(t, err)
		assert.Equal(t, next, sprintOf(openTask.ID))
		_, err = items.SetItemPitch(ctx, p.ID, bet.ID, user,
			thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateNotBet)})
		assert.ErrorIs(t, err, thunderdome.ErrPitchInCycle)
		none := ""
		_, err = items.PatchItem(ctx, p.ID, bet.ID, thunderdome.ItemPatch{SprintID: &none, ActorID: user})
		require.NoError(t, err)
		assert.Empty(t, sprintOf(openTask.ID))
		assert.Equal(t, thunderdome.PitchStateReady, stateOf())

		saved, err := items.SetItemPitch(ctx, p.ID, bet.ID, user,
			thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateNotBet)})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.PitchStateNotBet, saved.Pitch.State)
		_, err = items.SetItemPitch(ctx, p.ID, bet.ID, user,
			thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateReady)})
		assert.ErrorIs(t, err, thunderdome.ErrPitchInvalid)

		// a new one can't be passed over before it is ready
		early := add("Not shaped", "pitch", "")
		_, err = items.SetItemPitch(ctx, p.ID, early.ID, user,
			thunderdome.ItemPitchPatch{State: value(thunderdome.PitchStateNotBet)})
		assert.ErrorIs(t, err, thunderdome.ErrPitchNotReady)
	})

	t.Run("leaves alone what was moved elsewhere when a sprint is completed and reopened", func(t *testing.T) {
		bet := add("Returns", "pitch", "")
		stays := add("Label", "story", bet.ID)
		leaves := add("Refund", "story", bet.ID)
		sprint := func(name string) string {
			return insertID(t, d,
				`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, $2) RETURNING id`, p.ID, name)
		}
		first, next, elsewhere := sprint("Three"), sprint("Four"), sprint("Elsewhere")
		sprintOf := func(id string) string {
			item, err := items.GetItem(ctx, p.ID, id)
			require.NoError(t, err)
			if item.SprintID == nil {
				return ""
			}

			return *item.SprintID
		}
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, first, false, "", ""))
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{leaves.ID}, elsewhere, false, "", ""))
		require.NoError(t, items.StartSprint(ctx, p.ID, first, "2027-01-04", "2027-01-15"))

		_, err := items.CompleteSprint(ctx, p.ID, first, user, thunderdome.SprintUnfinishedMove, next,
			thunderdome.SprintExtension{ItemID: bet.ID, TargetSprintID: next})
		require.NoError(t, err)
		assert.Equal(t, next, sprintOf(stays.ID))
		assert.Equal(t, elsewhere, sprintOf(leaves.ID))

		require.NoError(t, items.ReopenSprint(ctx, p.ID, first, user))
		assert.Equal(t, first, sprintOf(stays.ID))
		assert.Equal(t, elsewhere, sprintOf(leaves.ID))
		require.NoError(t, completeSprint(items, ctx, p.ID, first, user, thunderdome.SprintUnfinishedBacklog, ""))
	})

	t.Run("takes its work along when an import puts it in a sprint", func(t *testing.T) {
		imported := add("Imported", "pitch", "")
		under := add("Under it", "story", imported.ID)
		sprintID := insertID(t, d,
			`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Imported') RETURNING id`, p.ID)
		_, err := d.DB.ExecContext(ctx,
			`UPDATE thunderdome.project_item SET sprint_id = $2 WHERE id = $1`, imported.ID, sprintID)
		require.NoError(t, err)
		importID := insertID(t, d,
			`INSERT INTO thunderdome.project_import (project_id, user_id, provider, base_url, container_key, state,
				structures) VALUES ($1, $2, 'csv', '', '', 'running', '{}') RETURNING id`, p.ID, user)
		_, err = d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.project_import_item (import_id, position, source_key, data, item_id, state)
			VALUES ($1, 1, 'A', '{}', $2, 'created')`, importID, imported.ID)
		require.NoError(t, err)

		require.NoError(t, items.WriteImportSprintRecords(ctx,
			thunderdome.ProjectImport{ID: importID, ProjectID: p.ID, UserID: user}))

		moved, err := items.GetItem(ctx, p.ID, under.ID)
		require.NoError(t, err)
		require.NotNil(t, moved.SprintID)
		assert.Equal(t, sprintID, *moved.SprintID)
	})

	t.Run("counts its appetite from when work first begins on it, anew with each bet", func(t *testing.T) {
		bet := add("Search", "pitch", "")
		scope := add("Index", "story", bet.ID)
		task := add("Choose a ranker", "sub-task", scope.ID)
		var doing, todo string
		for _, entry := range lookups.Statuses {
			if entry.Category == thunderdome.ItemCategoryInProgress && doing == "" {
				doing = entry.ID
			}
			if entry.Category == thunderdome.ItemCategoryToDo && todo == "" {
				todo = entry.ID
			}
		}
		move := func(status string) {
			_, err := items.PatchItem(ctx, p.ID, task.ID, thunderdome.ItemPatch{StatusID: &status, ActorID: user})
			require.NoError(t, err)
		}
		startedAt := func() *time.Time {
			item, err := items.GetItem(ctx, p.ID, bet.ID)
			require.NoError(t, err)

			return item.Pitch.StartedAt
		}
		sprintID := insertID(t, d,
			`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Five') RETURNING id`, p.ID)
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, sprintID, false, "", ""))
		assert.Nil(t, startedAt())

		move(doing)
		first := startedAt()
		require.NotNil(t, first)
		move(todo)
		move(doing)
		assert.True(t, first.Equal(*startedAt()), "the first start counts")

		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, "", false, "", ""))
		assert.Nil(t, startedAt())
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, sprintID, false, "", ""))
		again := startedAt()
		require.NotNil(t, again, "work already under way counts at once")
		assert.True(t, again.After(*first))
		move(todo)
	})

	t.Run("starts counting for work already under way that comes under it", func(t *testing.T) {
		bet := add("Imports", "pitch", "")
		scope := add("Parse files", "story", "")
		var doing string
		for _, entry := range lookups.Statuses {
			if entry.Category == thunderdome.ItemCategoryInProgress {
				doing = entry.ID
				break
			}
		}
		sprintID := insertID(t, d,
			`INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 'Six') RETURNING id`, p.ID)
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, sprintID, false, "", ""))
		_, err := items.PatchItem(ctx, p.ID, scope.ID, thunderdome.ItemPatch{StatusID: &doing, ActorID: user})
		require.NoError(t, err)

		_, err = items.PatchItem(ctx, p.ID, scope.ID, thunderdome.ItemPatch{ParentID: &bet.ID, ActorID: user})
		require.NoError(t, err)

		saved, err := items.GetItem(ctx, p.ID, bet.ID)
		require.NoError(t, err)
		assert.NotNil(t, saved.Pitch.StartedAt)
	})

	t.Run("marks which scopes can be cut", func(t *testing.T) {
		bet := add("Exports", "pitch", "")
		scope := add("CSV", "story", bet.ID)
		task := add("Escape commas", "sub-task", scope.ID)

		marked, err := items.SetItemNiceToHave(ctx, p.ID, scope.ID, user, true)
		require.NoError(t, err)
		assert.True(t, marked.NiceToHave)
		_, err = items.SetItemNiceToHave(ctx, p.ID, task.ID, user, true)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotScope)
		_, err = items.SetItemNiceToHave(ctx, p.ID, other.ID, user, true)
		assert.ErrorIs(t, err, thunderdome.ErrItemNotScope)

		clone, err := items.CloneItem(ctx, p.ID, scope.ID, user, "")
		require.NoError(t, err)
		copied, err := items.GetItem(ctx, p.ID, clone.ID)
		require.NoError(t, err)
		assert.True(t, copied.NiceToHave)

		var entries int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'niceToHave'`,
			scope.ID).Scan(&entries))
		assert.Equal(t, 1, entries)

		template, err := items.CreateProjectTemplate(ctx, p.ID, user,
			thunderdome.ProjectTemplateInput{Name: "Cuttable", ItemIDs: []string{scope.ID}})
		require.NoError(t, err)
		made := &thunderdome.Project{ProjectKey: "CUT", Name: "cut", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, made, template.ID, user, true))
		found, _, err := items.ListItems(ctx, made.ID, thunderdome.ItemFilter{}, 10, 0)
		require.NoError(t, err)
		kept := map[string]bool{}
		for _, item := range found {
			kept[item.Title] = item.NiceToHave
		}
		assert.Equal(t, map[string]bool{"Exports": false, "CSV": true}, kept)
	})

	t.Run("keeps the appetite lengths a project sets", func(t *testing.T) {
		saved, err := projects.SetAppetiteSettings(ctx, p.ID, thunderdome.AppetiteSettings{SmallAppetiteWeeks: 3})
		require.NoError(t, err)
		assert.Equal(t, thunderdome.AppetiteSettings{BigAppetiteWeeks: 6, SmallAppetiteWeeks: 3}, saved)
		_, err = projects.SetAppetiteSettings(ctx, p.ID, thunderdome.AppetiteSettings{BigAppetiteWeeks: 30})
		assert.ErrorIs(t, err, thunderdome.ErrAppetiteSettingsInvalid)
	})

	t.Run("breaks the circuit on bets a sprint leaves unfinished", func(t *testing.T) {
		statuses := map[string]string{}
		for _, entry := range lookups.Statuses {
			statuses[entry.Key] = entry.ID
		}
		move := func(item *thunderdome.Item, key string) {
			status := statuses[key]
			_, err := items.PatchItem(ctx, p.ID, item.ID, thunderdome.ItemPatch{StatusID: &status, ActorID: user})
			require.NoError(t, err)
		}
		sprint := func(name string) string {
			return insertID(t, d,
				`INSERT INTO thunderdome.project_sprint (project_id, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
				p.ID, name, f.team)
		}
		found := func(item *thunderdome.Item) *thunderdome.Item {
			saved, err := items.GetItem(ctx, p.ID, item.ID)
			require.NoError(t, err)

			return saved
		}
		sprintOf := func(item *thunderdome.Item) string {
			if id := found(item).SprintID; id != nil {
				return *id
			}

			return ""
		}
		now, next := sprint("Seven"), sprint("Eight")
		lost := add("Lost bet", "pitch", "")
		lostDone := add("Built", "story", lost.ID)
		lostOpen := add("Half built", "story", lost.ID)
		lostTask := add("Its task", "sub-task", lostOpen.ID)
		longer := add("Longer bet", "pitch", "")
		longerOpen := add("Still going", "story", longer.ID)
		won := add("Won bet", "pitch", "")
		wonOpen := add("Never needed", "story", won.ID)
		bug := add("A bug", "story", "")
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user,
			[]string{lost.ID, longer.ID, won.ID, bug.ID}, now, false, "", ""))
		require.NoError(t, items.StartSprint(ctx, p.ID, now, "2027-05-03", "2027-06-11"))
		move(lostDone, "done")
		move(longerOpen, "in-progress")
		move(won, "done")
		started := found(longer).Pitch.StartedAt
		require.NotNil(t, started)

		preview, err := items.GetSprintDropPreview(ctx, p.ID, now)
		require.NoError(t, err)
		var listed []string
		for _, bet := range preview.Bets {
			listed = append(listed, bet.ID)
		}
		assert.ElementsMatch(t, []string{lost.ID, longer.ID}, listed)
		_, err = items.CompleteSprint(ctx, p.ID, now, user, thunderdome.SprintUnfinishedMove, next,
			thunderdome.SprintExtension{ItemID: won.ID, TargetSprintID: next})
		assert.ErrorIs(t, err, thunderdome.ErrSprintInvalid, "a finished bet isn't extended")

		kept, err := items.CompleteSprint(ctx, p.ID, now, user, thunderdome.SprintUnfinishedMove, next,
			thunderdome.SprintExtension{ItemID: longer.ID, TargetSprintID: next})
		require.NoError(t, err)
		assert.Empty(t, kept)

		dropped := found(lost)
		assert.Nil(t, dropped.SprintID)
		assert.Equal(t, thunderdome.PitchStateShaping, dropped.Pitch.State)
		assert.Equal(t, pitch.StatusID, dropped.StatusID, "it stays open")
		assert.Equal(t, statuses["done"], found(lostDone).StatusID)
		assert.Equal(t, statuses["wont-do"], found(lostOpen).StatusID)
		assert.Equal(t, statuses["wont-do"], found(lostTask).StatusID)
		assert.Equal(t, statuses["wont-do"], found(wonOpen).StatusID)
		assert.Equal(t, now, sprintOf(won))
		assert.Equal(t, next, sprintOf(longer))
		assert.Equal(t, next, sprintOf(longerOpen))
		assert.True(t, started.Equal(*found(longer).Pitch.StartedAt), "the same bet carries on")
		assert.Equal(t, next, sprintOf(bug))

		require.NoError(t, items.ReopenSprint(ctx, p.ID, now, user))
		for _, item := range []*thunderdome.Item{lost, longer, won, bug} {
			assert.Equal(t, now, sprintOf(item), item.Title)
		}
		assert.Equal(t, statuses["in-progress"], found(longerOpen).StatusID)
		assert.Equal(t, lostOpen.StatusID, found(lostOpen).StatusID)
		assert.Equal(t, wonOpen.StatusID, found(wonOpen).StatusID)
		assert.Equal(t, now, sprintOf(longerOpen), "carried in when bet")
		assert.True(t, started.Equal(*found(longer).Pitch.StartedAt))
	})

	t.Run("keeps a dropped bet open and out of the way of what was decided since", func(t *testing.T) {
		_, err := d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.project_setting (project_id, close_parent_when_done) VALUES ($1, TRUE)
			ON CONFLICT (project_id) DO UPDATE SET close_parent_when_done = TRUE`, p.ID)
		require.NoError(t, err)
		sprint := func(name string) string {
			return insertID(t, d,
				`INSERT INTO thunderdome.project_sprint (project_id, name, team_id) VALUES ($1, $2, $3) RETURNING id`,
				p.ID, name, f.team)
		}
		// the sprint reopened above is still running
		_, err = d.DB.ExecContext(ctx,
			`UPDATE thunderdome.project_sprint SET completed_at = NOW()
			WHERE project_id = $1 AND started_at IS NOT NULL AND completed_at IS NULL`, p.ID)
		require.NoError(t, err)
		now, later := sprint("Nine"), sprint("Ten")
		bet := add("Dropped then bet again", "pitch", "")
		add("Only scope", "story", bet.ID)
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, now, false, "", ""))
		require.NoError(t, items.StartSprint(ctx, p.ID, now, "2027-07-05", "2027-08-13"))
		_, err = items.CompleteSprint(ctx, p.ID, now, user, thunderdome.SprintUnfinishedBacklog, "")
		require.NoError(t, err)

		saved, err := items.GetItem(ctx, p.ID, bet.ID)
		require.NoError(t, err)
		assert.Equal(t, bet.StatusID, saved.StatusID, "closing its work doesn't close it")

		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, later, false, "", ""))
		require.NoError(t, items.SetItemsSprint(ctx, p.ID, user, []string{bet.ID}, "", false, "", ""))
		require.NoError(t, items.ReopenSprint(ctx, p.ID, now, user))

		saved, err = items.GetItem(ctx, p.ID, bet.ID)
		require.NoError(t, err)
		assert.Nil(t, saved.SprintID)
	})

	t.Run("keeps where a dot is on the hill and how it got there", func(t *testing.T) {
		scope := add("Figure out sync", "story", "")
		task := add("Read the docs", "sub-task", scope.ID)
		at := func(position int, note string) thunderdome.HillMoveInput {
			return thunderdome.HillMoveInput{Position: &position, Note: note}
		}
		status := func(key string) {
			for _, entry := range lookups.Statuses {
				if entry.Key == key {
					_, err := items.PatchItem(ctx, p.ID, scope.ID,
						thunderdome.ItemPatch{StatusID: &entry.ID, ActorID: user})
					require.NoError(t, err)
				}
			}
		}

		_, err := items.MoveItemOnHill(ctx, p.ID, scope.ID, user, at(30, ""))
		assert.ErrorIs(t, err, thunderdome.ErrHillChartsOff, "off unless asked for")
		_, err = d.DB.ExecContext(ctx,
			`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1 AND feature = 'hillCharts'`, p.ID)
		require.NoError(t, err)

		moved, err := items.MoveItemOnHill(ctx, p.ID, scope.ID, user, at(30, "spiked it"))
		require.NoError(t, err)
		assert.Equal(t, 30, moved.HillPosition)
		assert.Equal(t, scope.StatusID, moved.StatusID)
		_, err = items.MoveItemOnHill(ctx, p.ID, task.ID, user, at(30, ""))
		assert.ErrorIs(t, err, thunderdome.ErrItemNotOnHill)
		_, err = items.MoveItemOnHill(ctx, p.ID, pitch.ID, user, at(30, ""))
		assert.ErrorIs(t, err, thunderdome.ErrItemNotOnHill)

		status("done")
		_, err = items.MoveItemOnHill(ctx, p.ID, scope.ID, user, at(40, ""))
		assert.ErrorIs(t, err, thunderdome.ErrItemDone)
		_, err = items.PatchItem(ctx, p.ID, scope.ID, thunderdome.ItemPatch{StatusID: &scope.StatusID, ActorID: user})
		require.NoError(t, err)
		_, err = items.MoveItemOnHill(ctx, p.ID, scope.ID, user, at(55, ""))
		require.NoError(t, err)

		moves, err := items.ListHillMoves(ctx, p.ID, scope.ID)
		require.NoError(t, err)
		require.Len(t, moves, 2)
		assert.Equal(t, []int{55, 30}, []int{moves[0].Position, moves[1].Position})
		assert.Equal(t, "spiked it", moves[1].Note)

		clone, err := items.CloneItem(ctx, p.ID, scope.ID, user, "")
		require.NoError(t, err)
		copied, err := items.GetItem(ctx, p.ID, clone.ID)
		require.NoError(t, err)
		assert.Zero(t, copied.HillPosition)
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
