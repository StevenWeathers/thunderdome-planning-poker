package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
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
		b, err := boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "Ideas"}, thunderdome.SketchboardContent{})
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
			list, err := boards.ListSketchboards(ctx, scope, author, "")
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
		_, err = boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "one too many"}, thunderdome.SketchboardContent{})
		assert.ErrorIs(t, err, thunderdome.ErrSketchboardLimitReached)
	})
}

func TestSketchboardImagesAreKeptWhileShown(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &sketchboard.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}
	const room = 1 << 20

	// one the board shows and one nothing does, each uploaded longer than a day ago
	show := func(t *testing.T, scope thunderdome.SketchboardScope, upload func() string, age string) (string, string) {
		shown, unused := upload(), upload()
		b, err := boards.CreateSketchboard(ctx, scope, author, thunderdome.SketchboardInput{Name: "Pictures"}, thunderdome.SketchboardContent{})
		require.NoError(t, err)
		_, err = boards.SaveSketchboardElements(ctx, scope, b.ID, author, thunderdome.SketchboardChange{
			Upsert: []*thunderdome.SketchElement{{ID: "i", Type: "image", W: 10, H: 10, Style: "clean", Image: shown}},
		})
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.`+age+` SET created_at = NOW() - INTERVAL '2 days'`)
		require.NoError(t, err)
		return shown, unused
	}

	t.Run("a project's", func(t *testing.T) {
		upload := func() string {
			id, err := items.CreateImage(ctx, f.teamProject, author, picture, room)
			require.NoError(t, err)
			return id
		}
		shown, unused := show(t, thunderdome.SketchboardScope{ProjectID: f.teamProject}, upload, "project_image")
		// an upload tidies up first
		upload()

		_, err := items.GetImage(ctx, f.teamProject, shown)
		assert.NoError(t, err)
		_, err = items.GetImage(ctx, f.teamProject, unused)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})

	for name, scope := range map[string]thunderdome.SketchboardScope{
		"a team's": {TeamID: f.team}, "a department's": {DepartmentID: f.dept}, "an organization's": {OrganizationID: f.org},
	} {
		t.Run(name, func(t *testing.T) {
			wikiScope := thunderdome.WikiScope(scope)
			wikiID, err := wikis.EnsureWiki(ctx, wikiScope)
			require.NoError(t, err)
			upload := func() string {
				id, err := wikis.CreateImage(ctx, wikiScope, wikiID, author, picture, room)
				require.NoError(t, err)
				return id
			}
			shown, unused := show(t, scope, upload, "wiki_file")
			upload()

			_, err = wikis.GetImage(ctx, wikiID, shown)
			assert.NoError(t, err)
			_, err = wikis.GetImage(ctx, wikiID, unused)
			assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
		})
	}
}
