package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiLabels(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	page := func(title string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	runbook, handbook := page("Runbook"), page("Handbook")

	t.Run("a label is made once, whatever the case, and named within the limit", func(t *testing.T) {
		ops, err := svc.CreateLabel(ctx, wikiID, "  Ops   team ")
		require.NoError(t, err)
		assert.Equal(t, "Ops team", ops.Name)
		_, err = svc.CreateLabel(ctx, wikiID, "OPS TEAM")
		assert.ErrorIs(t, err, thunderdome.ErrWikiLabelExists)
		_, err = svc.CreateLabel(ctx, elsewhere, "OPS TEAM")
		assert.NoError(t, err, "each wiki has its own")
		_, err = svc.CreateLabel(ctx, wikiID, "   ")
		assert.ErrorIs(t, err, thunderdome.ErrWikiLabelInvalid)
		_, err = svc.CreateLabel(ctx, wikiID, strings.Repeat("x", thunderdome.WikiLabelNameMaxLength+1))
		assert.ErrorIs(t, err, thunderdome.ErrWikiLabelInvalid)
	})

	t.Run("a wiki holds only so many", func(t *testing.T) {
		full, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.deptProject})
		require.NoError(t, err)
		for i := range thunderdome.WikiLabelsMax {
			_, err := svc.CreateLabel(ctx, full, "label "+strings.Repeat("a", i%20)+string(rune('a'+i/20)))
			require.NoError(t, err)
		}
		_, err = svc.CreateLabel(ctx, full, "one too many")
		assert.ErrorIs(t, err, thunderdome.ErrWikiLabelsFull)
	})

	labels, err := svc.ListLabels(ctx, wikiID)
	require.NoError(t, err)
	require.Len(t, labels, 1)
	ops := labels[0].ID
	docs, err := svc.CreateLabel(ctx, wikiID, "docs")
	require.NoError(t, err)

	t.Run("a page has labels of its own wiki, up to the limit", func(t *testing.T) {
		require.NoError(t, svc.SetPageLabels(ctx, wikiID, runbook, []string{ops, docs.ID, ops}))
		got, err := svc.GetPage(ctx, wikiID, runbook)
		require.NoError(t, err)
		require.Len(t, got.Labels, 2)
		assert.Equal(t, []string{"docs", "Ops team"}, []string{got.Labels[0].Name, got.Labels[1].Name})
		assert.ElementsMatch(t, []string{ops, docs.ID}, got.LabelIDs)

		other, err := svc.CreateLabel(ctx, elsewhere, "theirs")
		require.NoError(t, err)
		assert.ErrorIs(t, svc.SetPageLabels(ctx, wikiID, runbook, []string{other.ID}), thunderdome.ErrWikiLabelNotFound)
		assert.ErrorIs(t, svc.SetPageLabels(ctx, wikiID, runbook, []string{"nope"}), thunderdome.ErrWikiLabelNotFound)
		assert.ErrorIs(t, svc.SetPageLabels(ctx, elsewhere, runbook, []string{other.ID}), thunderdome.ErrWikiPageNotFound)
		tooMany := make([]string, thunderdome.WikiPageLabelsMax+1)
		for i := range tooMany {
			tooMany[i] = uuid.NewString()
		}
		assert.ErrorIs(t, svc.SetPageLabels(ctx, wikiID, runbook, tooMany), thunderdome.ErrWikiLabelsFull)
		got, err = svc.GetPage(ctx, wikiID, runbook)
		require.NoError(t, err)
		assert.Len(t, got.Labels, 2, "a refused change leaves the labels as they were")
	})

	t.Run("the list says which pages have each label", func(t *testing.T) {
		require.NoError(t, svc.SetPageLabels(ctx, wikiID, handbook, []string{docs.ID}))
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		byTitle := map[string][]string{}
		for _, p := range pages {
			byTitle[p.Title] = p.LabelIDs
		}
		assert.ElementsMatch(t, []string{ops, docs.ID}, byTitle["Runbook"])
		assert.Equal(t, []string{docs.ID}, byTitle["Handbook"])
		listed, err := svc.ListLabels(ctx, wikiID)
		require.NoError(t, err)
		counts := map[string]int{}
		for _, l := range listed {
			counts[l.Name] = l.Pages
		}
		assert.Equal(t, map[string]int{"Ops team": 1, "docs": 2}, counts)
	})

	t.Run("pages are searched by label", func(t *testing.T) {
		viewer := insertUser(t, d)
		_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'ADMIN' WHERE id = $1`, viewer)
		require.NoError(t, err)
		found, count, err := svc.SearchPages(ctx, "", thunderdome.WikiSearchParams{Search: "#docs", Limit: 10})
		require.NoError(t, err)
		ids := []string{}
		for _, r := range found {
			ids = append(ids, r.ID)
		}
		assert.Equal(t, 2, count)
		assert.ElementsMatch(t, []string{runbook, handbook}, ids)

		found, _, err = svc.SearchPages(ctx, "", thunderdome.WikiSearchParams{Search: "#docs #ops-team", Limit: 10})
		require.NoError(t, err)
		require.Len(t, found, 1, "every label named")
		assert.Equal(t, runbook, found[0].ID)
		found, _, err = svc.SearchPages(ctx, "", thunderdome.WikiSearchParams{Search: "#DOCS runbook", Limit: 10})
		require.NoError(t, err)
		require.Len(t, found, 1, "with words, whatever the case")
		found, _, err = svc.SearchPages(ctx, "", thunderdome.WikiSearchParams{Search: "#nothing", Limit: 10})
		require.NoError(t, err)
		assert.Empty(t, found)
	})

	t.Run("a rename and a delete reach every page", func(t *testing.T) {
		assert.ErrorIs(t, svc.RenameLabel(ctx, wikiID, docs.ID, "OPS team"), thunderdome.ErrWikiLabelExists)
		assert.ErrorIs(t, svc.RenameLabel(ctx, elsewhere, docs.ID, "x"), thunderdome.ErrWikiLabelNotFound)
		require.NoError(t, svc.RenameLabel(ctx, wikiID, docs.ID, "Documentation"))
		got, err := svc.GetPage(ctx, wikiID, handbook)
		require.NoError(t, err)
		assert.Equal(t, "Documentation", got.Labels[0].Name)

		assert.ErrorIs(t, svc.DeleteLabel(ctx, elsewhere, docs.ID), thunderdome.ErrWikiLabelNotFound)
		require.NoError(t, svc.DeleteLabel(ctx, wikiID, docs.ID))
		got, err = svc.GetPage(ctx, wikiID, handbook)
		require.NoError(t, err)
		assert.Empty(t, got.Labels)
		assert.ErrorIs(t, svc.DeleteLabel(ctx, wikiID, docs.ID), thunderdome.ErrWikiLabelNotFound)
	})
}

func TestWikiPageOwnerAndReview(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, colleague, stranger := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	for _, id := range []string{author, colleague} {
		_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, id)
		require.NoError(t, err)
	}
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Runbook"})
	require.NoError(t, err)

	t.Run("a page belongs to its creator until it is given to someone who can read it", func(t *testing.T) {
		got, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, author, got.OwnerID)
		assert.NotEmpty(t, got.OwnerName)

		assert.ErrorIs(t, svc.SetPageOwner(ctx, wikiID, id, stranger), thunderdome.ErrWikiOwnerInvalid)
		assert.ErrorIs(t, svc.SetPageOwner(ctx, wikiID, "00000000-0000-0000-0000-000000000000", colleague),
			thunderdome.ErrWikiPageNotFound)
		require.NoError(t, svc.SetPageOwner(ctx, wikiID, id, colleague))
		got, err = svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, colleague, got.OwnerID)
	})

	t.Run("an owner whose account is gone leaves the page to its creator", func(t *testing.T) {
		_, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.users WHERE id = $1`, colleague)
		require.NoError(t, err)
		got, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, author, got.OwnerID)
	})

	t.Run("a review date is set, shown overdue when it has passed, and taken away", func(t *testing.T) {
		got, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Empty(t, got.ReviewBy)
		assert.False(t, got.ReviewOverdue)

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2999-01-31"))
		got, err = svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Equal(t, "2999-01-31", got.ReviewBy)
		assert.False(t, got.ReviewOverdue)

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2020-01-31"))
		got, err = svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.True(t, got.ReviewOverdue)
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		assert.True(t, pages[0].ReviewOverdue)

		assert.ErrorIs(t, svc.SetPageReviewDate(ctx, wikiID, id, "next week"), thunderdome.ErrWikiReviewDateInvalid)
		assert.ErrorIs(t, svc.SetPageReviewDate(ctx, wikiID, "00000000-0000-0000-0000-000000000000", "2030-01-01"),
			thunderdome.ErrWikiPageNotFound)
		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, ""))
		got, err = svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		assert.Empty(t, got.ReviewBy)
	})

	t.Run("the owner is told once the day comes, once for each day", func(t *testing.T) {
		notices := &notification.Service{DB: d.DB, Logger: d.Logger}
		due := func() []*thunderdome.Notification {
			listed, err := notices.GetUserNotifications(ctx, author, false, true)
			require.NoError(t, err)
			var out []*thunderdome.Notification
			for _, n := range listed {
				if n.Type == thunderdome.NotificationTypeWikiPageReviewDue {
					out = append(out, n)
				}
			}
			return out
		}

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2999-01-31"))
		told, err := svc.NotifyDueReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "not before the day")

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2020-01-31"))
		told, err = svc.NotifyDueReviews(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		require.Len(t, due(), 1)
		assert.Equal(t, id, *due()[0].ReferenceID)
		told, err = svc.NotifyDueReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "told once for the day")

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2021-02-01"))
		told, err = svc.NotifyDueReviews(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told, "a new day is told again")

		require.NoError(t, svc.SetPageReviewDate(ctx, wikiID, id, "2020-01-31"))
		require.NoError(t, svc.DeletePage(ctx, wikiID, id, author, true))
		told, err = svc.NotifyDueReviews(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "a page in the trash isn't due")
	})
}

func TestWikiLabelsOwnerReviewCarriedOver(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, cloner := insertUser(t, d), insertUser(t, d)
	for _, id := range []string{author, cloner} {
		_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, id)
		require.NoError(t, err)
	}
	from := thunderdome.WikiScope{ProjectID: f.teamProject}
	to := thunderdome.WikiScope{TeamID: f.team}
	fromWiki, err := svc.EnsureWiki(ctx, from)
	require.NoError(t, err)
	toWiki, err := svc.EnsureWiki(ctx, to)
	require.NoError(t, err)
	runbook, err := svc.CreatePage(ctx, fromWiki, author, nil, thunderdome.WikiPageInput{Title: "Runbook"})
	require.NoError(t, err)
	ops, err := svc.CreateLabel(ctx, fromWiki, "Ops")
	require.NoError(t, err)
	require.NoError(t, svc.SetPageLabels(ctx, fromWiki, runbook, []string{ops.ID}))
	require.NoError(t, svc.SetPageReviewDate(ctx, fromWiki, runbook, "2999-05-05"))
	require.NoError(t, svc.SetPageOwner(ctx, fromWiki, runbook, author))

	t.Run("a clone keeps the labels and review date, and its owner is whoever cloned it", func(t *testing.T) {
		id, err := svc.ClonePage(ctx, fromWiki, runbook, cloner, "", false)
		require.NoError(t, err)
		got, err := svc.GetPage(ctx, fromWiki, id)
		require.NoError(t, err)
		require.Len(t, got.Labels, 1)
		assert.Equal(t, ops.ID, got.Labels[0].ID, "the same labels, as it is the same wiki")
		assert.Equal(t, "2999-05-05", got.ReviewBy)
		assert.Equal(t, cloner, got.OwnerID)
	})

	t.Run("a copy in another wiki has the labels of the same name there, and its owner is who copied it", func(t *testing.T) {
		theirs, err := svc.CreateLabel(ctx, toWiki, "ops")
		require.NoError(t, err)
		id, err := svc.TransferPage(ctx, thunderdome.WikiTransfer{
			SourceWikiID: fromWiki, PageID: runbook, DestWikiID: toWiki, DestScope: to, UserID: cloner,
			MaxImagesBytes: 1000, MaxAttachmentsBytes: 1000, AttachmentsAllowed: true,
		})
		require.NoError(t, err)
		got, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		require.Len(t, got.Labels, 1)
		assert.Equal(t, theirs.ID, got.Labels[0].ID, "an existing label is used, whatever the case")
		assert.Equal(t, "2999-05-05", got.ReviewBy)
		assert.Equal(t, cloner, got.OwnerID)
	})

	t.Run("a label the other wiki lacks is made there", func(t *testing.T) {
		infra, err := svc.CreateLabel(ctx, fromWiki, "Infra")
		require.NoError(t, err)
		require.NoError(t, svc.SetPageLabels(ctx, fromWiki, runbook, []string{infra.ID}))
		id, err := svc.TransferPage(ctx, thunderdome.WikiTransfer{
			SourceWikiID: fromWiki, PageID: runbook, DestWikiID: toWiki, DestScope: to, UserID: cloner, Move: true, Admin: true,
			MaxImagesBytes: 1000, MaxAttachmentsBytes: 1000, AttachmentsAllowed: true,
		})
		require.NoError(t, err)
		got, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		require.Len(t, got.Labels, 1)
		assert.Equal(t, "Infra", got.Labels[0].Name)
		assert.NotEqual(t, infra.ID, got.Labels[0].ID)
	})
}
