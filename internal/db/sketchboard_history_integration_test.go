package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboardHistory(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, other := insertUser(t, d), insertUser(t, d)
	scope := thunderdome.SketchboardScope{TeamID: f.team}
	rect := func(id string, x float64, text string) *thunderdome.SketchElement {
		return &thunderdome.SketchElement{ID: id, Type: "rect", Style: "clean", X: x, W: 10, H: 10, Text: text}
	}
	create := func(t *testing.T) string {
		b, err := boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "History"},
			thunderdome.SketchboardContent{})
		require.NoError(t, err)
		return b.ID
	}
	save := func(t *testing.T, id string, user string, upsert []*thunderdome.SketchElement, remove ...string) int {
		revision, err := boards.SaveSketchboardElements(ctx, scope, id, user,
			thunderdome.SketchboardChange{Upsert: upsert, Remove: remove})
		require.NoError(t, err)
		return revision
	}
	history := func(t *testing.T, id string) []*thunderdome.SketchboardHistoryEntry {
		entries, err := boards.ListSketchboardHistory(ctx, scope, id)
		require.NoError(t, err)
		return entries
	}

	t.Run("one person's changes made together are one entry", func(t *testing.T) {
		id := create(t)
		save(t, id, author, []*thunderdome.SketchElement{rect("a", 0, "")})
		save(t, id, author, []*thunderdome.SketchElement{rect("a", 5, ""), rect("b", 0, "")})
		// saving what is there changes nothing
		save(t, id, author, []*thunderdome.SketchElement{rect("b", 0, "")})

		entries := history(t, id)
		require.Len(t, entries, 2)
		assert.Equal(t, thunderdome.SketchboardHistoryEdited, entries[0].Kind)
		assert.Equal(t, thunderdome.SketchboardChanges{Added: 2}, entries[0].Changes)
		assert.Equal(t, thunderdome.SketchboardHistoryCreated, entries[1].Kind)

		save(t, id, other, []*thunderdome.SketchElement{rect("a", 9, ""), rect("b", 0, "hello")})
		entries = history(t, id)
		require.Len(t, entries, 3)
		assert.Equal(t, thunderdome.SketchboardChanges{Moved: 1, Changed: 1}, entries[0].Changes)

		// a removal doesn't swallow what was there
		save(t, id, other, nil, "a")
		entries = history(t, id)
		require.Len(t, entries, 4)
		assert.Equal(t, thunderdome.SketchboardChanges{Removed: 1}, entries[0].Changes)
	})

	t.Run("an entry that is undone goes", func(t *testing.T) {
		id := create(t)
		save(t, id, author, []*thunderdome.SketchElement{rect("a", 0, "")})
		save(t, id, other, []*thunderdome.SketchElement{rect("a", 5, "")})
		require.Len(t, history(t, id), 3)
		save(t, id, other, []*thunderdome.SketchElement{rect("a", 0, "")})
		assert.Len(t, history(t, id), 2)
	})

	t.Run("earlier states are shown and restored", func(t *testing.T) {
		id := create(t)
		save(t, id, author, []*thunderdome.SketchElement{rect("a", 0, "first")})
		first := history(t, id)[0]
		save(t, id, other, []*thunderdome.SketchElement{rect("a", 0, "second"), rect("b", 1, "")})
		_, err := boards.SetSketchboardBackground(ctx, scope, id, other, "blue")
		require.NoError(t, err)
		revision := save(t, id, other, nil, "a")

		entry, err := boards.GetSketchboardHistoryEntry(ctx, scope, id, first.ID)
		require.NoError(t, err)
		assert.Empty(t, entry.Content.Background)
		require.Len(t, entry.Content.Elements, 1)
		assert.Equal(t, "first", entry.Content.Elements[0].Text)

		restored, err := boards.RestoreSketchboardHistory(ctx, scope, id, author, first.ID)
		require.NoError(t, err)
		assert.Equal(t, revision+1, restored.Revision)
		assert.Equal(t, []string{"b"}, restored.Change.Remove)
		require.Len(t, restored.Change.Upsert, 1)
		require.NotNil(t, restored.Background)
		board, err := boards.GetSketchboard(ctx, scope, id, 0)
		require.NoError(t, err)
		assert.Empty(t, board.Background)
		assert.Equal(t, 1, board.ElementCount)
		assert.Equal(t, "first", board.Elements[0].Text)
		assert.Equal(t, thunderdome.SketchboardHistoryRestored, history(t, id)[0].Kind)

		// what is already so is left alone
		again, err := boards.RestoreSketchboardHistory(ctx, scope, id, author, first.ID)
		require.NoError(t, err)
		assert.Equal(t, restored.Revision, again.Revision)
		assert.Empty(t, again.Change.Upsert)

		_, err = boards.GetSketchboardHistoryEntry(ctx, thunderdome.SketchboardScope{TeamID: f.org}, id, first.ID)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
	})

	t.Run("versions are published from what is saved and never change", func(t *testing.T) {
		id := create(t)
		revision := save(t, id, author, []*thunderdome.SketchElement{rect("a", 0, "one")})
		_, err := boards.PublishSketchboard(ctx, scope, id, author, "", revision-1)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardChanged)
		version, err := boards.PublishSketchboard(ctx, scope, id, author, "first draft", revision)
		require.NoError(t, err)
		assert.Equal(t, 1, version)
		save(t, id, author, []*thunderdome.SketchElement{rect("a", 0, "two")})

		list, err := boards.ListSketchboardVersions(ctx, scope, id)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, "first draft", list[0].Note)
		assert.Nil(t, list[0].Content)
		found, err := boards.GetSketchboardVersion(ctx, scope, id, 1)
		require.NoError(t, err)
		assert.Equal(t, "one", found.Content.Elements[0].Text)
		_, err = boards.GetSketchboardVersion(ctx, scope, id, 2)
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardVersionNotFound)

		restored, err := boards.RestoreSketchboardVersion(ctx, scope, id, author, 1)
		require.NoError(t, err)
		require.Len(t, restored.Change.Upsert, 1)
		assert.Equal(t, "one", restored.Change.Upsert[0].Text)
	})

	t.Run("pictures of the past are known and move along", func(t *testing.T) {
		from, to := "0f8fad5b-d9cb-469f-a165-70867728950e", "7c9e6679-7425-40de-944b-e07fc1f90ae7"
		id := create(t)
		revision := save(t, id, author, []*thunderdome.SketchElement{{ID: "i", Type: "image", Style: "clean", Image: from}})
		_, err := boards.PublishSketchboard(ctx, scope, id, author, "", revision)
		require.NoError(t, err)
		save(t, id, other, nil, "i")

		images, err := boards.SketchboardImages(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, []string{from}, images)

		org := thunderdome.SketchboardScope{OrganizationID: f.org}
		require.NoError(t, boards.MoveSketchboard(ctx, scope, id, org, author, map[string]string{from: to}))
		images, err = boards.SketchboardImages(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, []string{to}, images)
	})
}
