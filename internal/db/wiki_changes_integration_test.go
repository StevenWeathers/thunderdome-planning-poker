package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiChanges(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, editor := insertUser(t, d), insertUser(t, d)
	_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET name = 'Author' WHERE id = $1`, author)
	require.NoError(t, err)
	_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET name = 'Editor' WHERE id = $1`, editor)
	require.NoError(t, err)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)

	create := func(parent *string, title string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, parent, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	// each as "kind title by name", newest first
	changes := func(filter thunderdome.WikiChangeFilter) ([]string, int) {
		if filter.Limit == 0 {
			filter.Limit = 20
		}
		found, count, err := svc.ListChanges(ctx, wikiID, filter)
		require.NoError(t, err)
		lines := make([]string, 0, len(found))
		for _, change := range found {
			lines = append(lines, change.Kind+" "+change.Title+" by "+change.UserName)
		}
		return lines, count
	}

	first := create(nil, "First")
	second := create(nil, "Second")
	third := create(nil, "Third")
	lines, count := changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, []string{"created Third by Author", "created Second by Author", "created First by Author"}, lines)
	assert.Equal(t, 3, count)

	require.NoError(t, svc.UpdatePage(ctx, wikiID, first, editor, 1, thunderdome.WikiPageInput{Title: "First"}))
	lines, _ = changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, "edited First by Editor", lines[0])

	// left where it is, a page hasn't moved
	require.NoError(t, svc.MovePage(ctx, wikiID, second, editor, nil, 1))
	lines, _ = changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, "edited First by Editor", lines[0])
	require.NoError(t, svc.MovePage(ctx, wikiID, second, editor, &third, 0))
	lines, _ = changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, "moved Second by Editor", lines[0])

	// those deleted with a page are left to it, and only asked for by those who see the trash
	require.NoError(t, svc.DeletePage(ctx, wikiID, third, author, true))
	lines, count = changes(thunderdome.WikiChangeFilter{Deleted: true})
	assert.Equal(t, []string{"deleted Third by Author", "edited First by Editor"}, lines)
	assert.Equal(t, 2, count)
	lines, _ = changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, []string{"edited First by Editor"}, lines)

	authors, err := svc.ChangeAuthors(ctx, wikiID, false)
	require.NoError(t, err)
	assert.Equal(t, []*thunderdome.WikiChangeAuthor{{ID: editor, Name: "Editor"}}, authors)
	authors, err = svc.ChangeAuthors(ctx, wikiID, true)
	require.NoError(t, err)
	assert.Equal(t, []*thunderdome.WikiChangeAuthor{{ID: author, Name: "Author"}, {ID: editor, Name: "Editor"}}, authors)

	require.NoError(t, svc.RestorePage(ctx, wikiID, third, editor, true))
	lines, _ = changes(thunderdome.WikiChangeFilter{})
	assert.Equal(t, []string{"restored Third by Editor", "moved Second by Editor", "edited First by Editor"}, lines)

	lines, count = changes(thunderdome.WikiChangeFilter{UserID: author})
	assert.Empty(t, lines)
	assert.Zero(t, count)
	lines, count = changes(thunderdome.WikiChangeFilter{UserID: editor, Limit: 1, Offset: 2})
	assert.Equal(t, []string{"edited First by Editor"}, lines)
	assert.Equal(t, 3, count)

	_, err = d.DB.ExecContext(ctx,
		`UPDATE thunderdome.wiki_page SET changed_at = '2026-01-10T12:00:00Z' WHERE id = $1`, first)
	require.NoError(t, err)
	from := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	lines, _ = changes(thunderdome.WikiChangeFilter{From: &from, To: &to})
	assert.Equal(t, []string{"edited First by Editor"}, lines)
	lines, _ = changes(thunderdome.WikiChangeFilter{From: &to})
	assert.Len(t, lines, 2)

	// a page moved in from another wiki is told of as moved
	elsewhere := thunderdome.WikiScope{ProjectID: f.soloProject}
	otherID, err := svc.EnsureWiki(ctx, elsewhere)
	require.NoError(t, err)
	_, err = svc.TransferPage(ctx, thunderdome.WikiTransfer{
		SourceWikiID: wikiID, PageID: first, DestWikiID: otherID, DestScope: elsewhere,
		Move: true, UserID: editor, Admin: true,
	})
	require.NoError(t, err)
	moved, _, err := svc.ListChanges(ctx, otherID, thunderdome.WikiChangeFilter{Limit: 20})
	require.NoError(t, err)
	require.Len(t, moved, 1)
	assert.Equal(t, thunderdome.WikiChangeMoved, moved[0].Kind)
	assert.Equal(t, "Editor", moved[0].UserName)
}
