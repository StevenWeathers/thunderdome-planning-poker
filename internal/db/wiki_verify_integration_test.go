package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiVerification(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, checker := insertUser(t, d), insertUser(t, d)
	// those told of a page must be able to read it, and be more than guests
	for _, id := range []string{author, checker} {
		_, err := d.DB.ExecContext(ctx, `INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, id)
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, id)
		require.NoError(t, err)
	}
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	page := func(title string) string {
		id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>0123456789</p>"})
		require.NoError(t, err)
		return id
	}
	status := func(id string) thunderdome.WikiVerification {
		got, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		return got.Verification
	}
	endsOn := func(id string, offset string) {
		_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_page SET verified_until = CURRENT_DATE + $2::int WHERE id = $1`, id, offset)
		require.NoError(t, err)
	}

	t.Run("a page starts unverified and is verified by someone for a time", func(t *testing.T) {
		id := page("Runbook")
		assert.Equal(t, thunderdome.WikiVerificationUnverified, status(id).Status)

		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30))
		got := status(id)
		assert.Equal(t, thunderdome.WikiVerificationVerified, got.Status)
		assert.Equal(t, checker, got.VerifiedByID)
		assert.NotEmpty(t, got.VerifiedAt)
		assert.NotEmpty(t, got.VerifiedUntil)

		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 0))
		got = status(id)
		assert.Equal(t, thunderdome.WikiVerificationVerified, got.Status)
		assert.Empty(t, got.VerifiedUntil, "0 days doesn't end")

		assert.ErrorIs(t, svc.SetPageVerification(ctx, wikiID, id, checker, -1), thunderdome.ErrWikiVerifyInvalid)
		assert.ErrorIs(t, svc.SetPageVerification(ctx, wikiID, id, checker, thunderdome.WikiVerifyMaxDays+1),
			thunderdome.ErrWikiVerifyInvalid)
		assert.ErrorIs(t, svc.SetPageVerification(ctx, wikiID, "00000000-0000-0000-0000-000000000000", checker, 1),
			thunderdome.ErrWikiPageNotFound)

		require.NoError(t, svc.ClearPageVerification(ctx, wikiID, id))
		assert.Equal(t, thunderdome.WikiVerificationUnverified, status(id).Status)
	})

	t.Run("it expires, and shows as expiring in the week before", func(t *testing.T) {
		id := page("Policy")
		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 90))
		endsOn(id, "0")
		assert.Equal(t, thunderdome.WikiVerificationExpiring, status(id).Status, "the last day it stands")
		endsOn(id, "7")
		assert.Equal(t, thunderdome.WikiVerificationExpiring, status(id).Status)
		endsOn(id, "8")
		assert.Equal(t, thunderdome.WikiVerificationVerified, status(id).Status)
		endsOn(id, "-1")
		assert.Equal(t, thunderdome.WikiVerificationExpired, status(id).Status)

		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		for _, p := range pages {
			if p.ID == id {
				assert.Equal(t, thunderdome.WikiVerificationExpired, p.Verification)
			}
		}
	})

	t.Run("a large edit clears it when the wiki says so", func(t *testing.T) {
		id := page("Handbook")
		edit := func(text string) {
			got, err := svc.GetPage(ctx, wikiID, id)
			require.NoError(t, err)
			require.NoError(t, svc.UpdatePage(ctx, wikiID, id, author, got.Version,
				thunderdome.WikiPageInput{Title: "Handbook", BodyHTML: "<p>" + text + "</p>"}))
		}
		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30))
		edit(strings.Repeat("x", 500))
		assert.Equal(t, thunderdome.WikiVerificationVerified, status(id).Status, "kept when nothing is set")

		require.NoError(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{ClearChars: new(100)}))
		settings, err := svc.GetVerifySettings(ctx, wikiID)
		require.NoError(t, err)
		require.NotNil(t, settings.ClearChars)
		assert.Equal(t, 100, *settings.ClearChars)

		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30))
		edit(strings.Repeat("x", 550))
		assert.Equal(t, thunderdome.WikiVerificationVerified, status(id).Status, "a small edit leaves it")
		edit(strings.Repeat("x", 800))
		assert.Equal(t, thunderdome.WikiVerificationUnverified, status(id).Status, "a large one, from when it was verified")

		require.NoError(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{ClearChars: new(0)}))
		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30))
		edit(strings.Repeat("x", 800))
		assert.Equal(t, thunderdome.WikiVerificationUnverified, status(id).Status, "0 is any save")

		assert.ErrorIs(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{ClearChars: new(-1)}),
			thunderdome.ErrWikiVerifyInvalid)
		require.NoError(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{}))
	})

	t.Run("a wiki can ask for sign off first", func(t *testing.T) {
		id := page("Standard")
		require.NoError(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{RequiresApproval: true}))
		assert.ErrorIs(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30), thunderdome.ErrWikiVerifyNeedsApproval)

		_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_page SET approval_status = 'approved' WHERE id = $1`, id)
		require.NoError(t, err)
		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 30))
		assert.Equal(t, thunderdome.WikiVerificationVerified, status(id).Status)
		require.NoError(t, svc.SetVerifySettings(ctx, wikiID, thunderdome.WikiVerifySettings{}))
	})

	t.Run("the report lists what is unverified, expired or soon to expire, expired first", func(t *testing.T) {
		report, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
		require.NoError(t, err)
		make := func(title string) string {
			id, err := svc.CreatePage(ctx, report, author, nil, thunderdome.WikiPageInput{Title: title})
			require.NoError(t, err)
			return id
		}
		fresh, soon, old, never := make("Fresh"), make("Soon"), make("Old"), make("Never")
		for id, days := range map[string]int{fresh: 60, soon: 30, old: 30} {
			require.NoError(t, svc.SetPageVerification(ctx, report, id, checker, days))
		}
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_page SET verified_until = CURRENT_DATE + 3 WHERE id = $1`, soon)
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.wiki_page SET verified_until = CURRENT_DATE - 2 WHERE id = $1`, old)
		require.NoError(t, err)
		label, err := svc.CreateLabel(ctx, report, "Ops")
		require.NoError(t, err)
		require.NoError(t, svc.SetPageLabels(ctx, report, never, []string{label.ID}))

		rows, err := svc.VerifyReport(ctx, report, "", "")
		require.NoError(t, err)
		var titles []string
		for _, row := range rows {
			titles = append(titles, row.Title+":"+row.Status)
		}
		assert.Equal(t, []string{"Old:expired", "Soon:expiring", "Never:unverified"}, titles, "fresh is left out")
		assert.NotEmpty(t, rows[0].VerifiedByName, "who checked it")

		rows, err = svc.VerifyReport(ctx, report, thunderdome.WikiVerifyReportExpired, "")
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, "Old", rows[0].Title)

		rows, err = svc.VerifyReport(ctx, report, "", "ops")
		require.NoError(t, err)
		require.Len(t, rows, 1, "by label, whatever the case")
		assert.Equal(t, []string{"Ops"}, rows[0].Labels)

		_, err = svc.VerifyReport(ctx, report, "nonsense", "")
		assert.ErrorIs(t, err, thunderdome.ErrWikiVerifyInvalid)
		rows, err = svc.VerifyReport(ctx, "", "", "")
		require.NoError(t, err)
		assert.Empty(t, rows)
	})

	t.Run("the owner is told of the end once for each date", func(t *testing.T) {
		notices := &notification.Service{DB: d.DB, Logger: d.Logger}
		count := func(kind string) int {
			listed, err := notices.GetUserNotifications(ctx, author, false, true)
			require.NoError(t, err)
			n := 0
			for _, item := range listed {
				if item.Type == kind {
					n++
				}
			}
			return n
		}
		// what the pages above left to be told of is told of first
		_, err := svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		before := map[string]int{
			thunderdome.NotificationTypeWikiPageVerifyExpiring: count(thunderdome.NotificationTypeWikiPageVerifyExpiring),
			thunderdome.NotificationTypeWikiPageVerifyExpired:  count(thunderdome.NotificationTypeWikiPageVerifyExpired),
		}
		id := page("Notified")
		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 90))
		told, err := svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "not while it is far off")

		endsOn(id, "5")
		told, err = svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		assert.Equal(t, before[thunderdome.NotificationTypeWikiPageVerifyExpiring]+1, count(thunderdome.NotificationTypeWikiPageVerifyExpiring))
		told, err = svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Zero(t, told, "told once")

		endsOn(id, "-1")
		told, err = svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told)
		assert.Equal(t, before[thunderdome.NotificationTypeWikiPageVerifyExpired]+1, count(thunderdome.NotificationTypeWikiPageVerifyExpired))
		told, err = svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Zero(t, told)

		require.NoError(t, svc.SetPageVerification(ctx, wikiID, id, checker, 90))
		endsOn(id, "-3")
		told, err = svc.NotifyVerifications(ctx)
		require.NoError(t, err)
		assert.Equal(t, 1, told, "verifying again starts over")
		assert.Equal(t, before[thunderdome.NotificationTypeWikiPageVerifyExpiring]+1, count(thunderdome.NotificationTypeWikiPageVerifyExpiring), "one that ended is told only as ended")
		assert.Equal(t, before[thunderdome.NotificationTypeWikiPageVerifyExpired]+1, count(thunderdome.NotificationTypeWikiPageVerifyExpired), "a newer notice replaces the last of the page")
	})
}
