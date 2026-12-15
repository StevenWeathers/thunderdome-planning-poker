package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiReportPages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, other := insertUser(t, d), insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)

	page := func(wiki, title string, by string) string {
		id, err := svc.CreatePage(ctx, wiki, by, nil, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	late, soon, later, undated, theirs := page(wikiID, "Late", author), page(wikiID, "Soon", other),
		page(wikiID, "Later", author), page(wikiID, "Undated", author), page(elsewhere, "Theirs", author)
	for id, days := range map[string]string{late: "-3 days", soon: "+10 days", later: "+90 days", theirs: "-3 days"} {
		_, err := d.DB.Exec(`UPDATE thunderdome.wiki_page SET review_by = CURRENT_DATE + $2::interval WHERE id = $1`, id, days)
		require.NoError(t, err)
	}
	ops, err := svc.CreateLabel(ctx, wikiID, "Ops")
	require.NoError(t, err)
	require.NoError(t, svc.SetPageLabels(ctx, wikiID, late, []string{ops.ID}))
	require.NoError(t, svc.SetPageLabels(ctx, wikiID, soon, []string{ops.ID}))

	titles := func(query thunderdome.WikiReportQuery) []string {
		rows, err := svc.ReportPages(ctx, wikiID, query)
		require.NoError(t, err)
		found := make([]string, len(rows))
		for i, row := range rows {
			found[i] = row.Title
		}

		return found
	}

	t.Run("every page of the wiki, the ones to be reviewed first and no other wiki's", func(t *testing.T) {
		assert.Equal(t, []string{"Late", "Soon", "Later", "Undated"}, titles(thunderdome.WikiReportQuery{}))
	})
	t.Run("by label, whatever the case", func(t *testing.T) {
		assert.Equal(t, []string{"Late", "Soon"}, titles(thunderdome.WikiReportQuery{Label: "oPs"}))
		assert.Empty(t, titles(thunderdome.WikiReportQuery{Label: "nothing"}))
	})
	t.Run("by review", func(t *testing.T) {
		assert.Equal(t, []string{"Late"}, titles(thunderdome.WikiReportQuery{Review: "overdue"}))
		assert.Equal(t, []string{"Soon"}, titles(thunderdome.WikiReportQuery{Review: "due"}))
		assert.Equal(t, []string{"Undated"}, titles(thunderdome.WikiReportQuery{Review: "none"}))
		assert.Equal(t, []string{"Late"}, titles(thunderdome.WikiReportQuery{Label: "ops", Review: "overdue"}))
	})
	t.Run("by owner, which is the reader", func(t *testing.T) {
		assert.Equal(t, []string{"Soon"}, titles(thunderdome.WikiReportQuery{Owner: "me", UserID: other}))
		assert.Empty(t, titles(thunderdome.WikiReportQuery{Owner: "me", UserID: ""}), "no account owns no pages")
	})
	t.Run("a row says what the page has", func(t *testing.T) {
		rows, err := svc.ReportPages(ctx, wikiID, thunderdome.WikiReportQuery{Label: "ops", Review: "overdue"})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.True(t, rows[0].ReviewOverdue)
		assert.NotEmpty(t, rows[0].ReviewBy)
		assert.NotEmpty(t, rows[0].OwnerName)
		assert.Equal(t, []string{"Ops"}, rows[0].Labels)
	})
	t.Run("a wiki with nothing in it lists nothing", func(t *testing.T) {
		rows, err := svc.ReportPages(ctx, "", thunderdome.WikiReportQuery{})
		require.NoError(t, err)
		assert.Empty(t, rows)
		_ = theirs
		_ = undated
	})
}
