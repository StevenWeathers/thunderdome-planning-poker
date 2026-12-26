package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSketchboard(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	element := func(id string, z int, text string) *thunderdome.SketchElement {
		return &thunderdome.SketchElement{ID: id, Type: "note", W: 140, H: 120, Z: z, Style: "clean", Text: text}
	}
	create := func(t *testing.T, scope thunderdome.SketchboardScope) *thunderdome.Sketchboard {
		b, err := boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "Ideas"})
		require.NoError(t, err)
		return b
	}

	t.Run("each kind of owner has its own boards", func(t *testing.T) {
		scopes := []thunderdome.SketchboardScope{
			{OrganizationID: f.org}, {DepartmentID: f.dept}, {TeamID: f.team}, {ProjectID: f.teamProject},
		}
		made := make([]*thunderdome.Sketchboard, len(scopes))
		for i, scope := range scopes {
			made[i] = create(t, scope)
		}
		for i, scope := range scopes {
			list, err := boards.ListSketchboards(ctx, scope)
			require.NoError(t, err)
			require.Len(t, list, 1)
			assert.Equal(t, made[i].ID, list[0].ID)

			// nothing of another owner's can be read, changed or removed through this one
			other := made[(i+1)%len(made)].ID
			_, err = boards.GetSketchboard(ctx, scope, other, 0)
			assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
			_, err = boards.SaveSketchboardElements(ctx, scope, other, author,
				thunderdome.SketchboardChange{Upsert: []*thunderdome.SketchElement{element("x", 1, "")}})
			assert.ErrorIs(t, err, thunderdome.ErrSketchboardNotFound)
			assert.ErrorIs(t, boards.DeleteSketchboard(ctx, scope, other), thunderdome.ErrSketchboardNotFound)
		}
	})

	t.Run("elements are added, changed, ordered and removed", func(t *testing.T) {
		scope := thunderdome.SketchboardScope{TeamID: f.team}
		b := create(t, scope)

		revision, err := boards.SaveSketchboardElements(ctx, scope, b.ID, author, thunderdome.SketchboardChange{
			Upsert: []*thunderdome.SketchElement{element("top", 2, "second"), element("low", 1, "first")},
		})
		require.NoError(t, err)
		assert.Equal(t, 2, revision)

		revision, err = boards.SaveSketchboardElements(ctx, scope, b.ID, author, thunderdome.SketchboardChange{
			Upsert: []*thunderdome.SketchElement{element("low", 3, "raised")}, Remove: []string{"gone"},
		})
		require.NoError(t, err)
		assert.Equal(t, 3, revision)

		saved, err := boards.GetSketchboard(ctx, scope, b.ID, 0)
		require.NoError(t, err)
		require.Len(t, saved.Elements, 2)
		assert.Equal(t, "top", saved.Elements[0].ID)
		assert.Equal(t, "raised", saved.Elements[1].Text)
		assert.Equal(t, 2, saved.ElementCount)

		preview, err := boards.GetSketchboard(ctx, scope, b.ID, 1)
		require.NoError(t, err)
		assert.Len(t, preview.Elements, 1)

		_, err = boards.SaveSketchboardElements(ctx, scope, b.ID, author,
			thunderdome.SketchboardChange{Remove: []string{"top", "low"}})
		require.NoError(t, err)
		saved, err = boards.GetSketchboard(ctx, scope, b.ID, 0)
		require.NoError(t, err)
		assert.Empty(t, saved.Elements)
		assert.Zero(t, saved.ElementCount)
	})

	t.Run("a board and an owner hold only so much", func(t *testing.T) {
		scope := thunderdome.SketchboardScope{DepartmentID: f.dept}
		b := create(t, scope)
		full := make([]*thunderdome.SketchElement, thunderdome.SketchboardMaxElements)
		for i := range full {
			full[i] = element(fmt.Sprintf("e%d", i), i, "")
		}
		_, err := boards.SaveSketchboardElements(ctx, scope, b.ID, author, thunderdome.SketchboardChange{Upsert: full})
		require.NoError(t, err)
		_, err = boards.SaveSketchboardElements(ctx, scope, b.ID, author,
			thunderdome.SketchboardChange{Upsert: []*thunderdome.SketchElement{element("more", 1, "")}})
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardFull)
		kept, err := boards.GetSketchboard(ctx, scope, b.ID, 1)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.SketchboardMaxElements, kept.ElementCount)

		_, err = d.DB.Exec(`INSERT INTO thunderdome.sketchboard (department_id, name)
			SELECT $1, 'filler' FROM generate_series(1, $2::int)`, f.dept, thunderdome.SketchboardsMax)
		require.NoError(t, err)
		_, err = boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "one too many"})
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardLimitReached)
	})
}
