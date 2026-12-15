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

// TestWikiRestrictions checks that a page restricted to some is found by no one else, by every way the wiki has of
// finding a page, and can't be changed by those who may only read it
func TestWikiRestrictions(t *testing.T) {
	d := testDB(t)
	background := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	registered := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
	}

	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('Core') RETURNING id`)
	teamAdmin, alice, bob, carol := registered("admin"), registered("alice"), registered("bob"), registered("carol")
	outsider := registered("outsider")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, teamID, teamAdmin)
	for _, id := range []string{alice, bob, carol} {
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
	}
	scope := thunderdome.WikiScope{TeamID: teamID}
	wikiID, err := svc.EnsureWiki(background, scope)
	require.NoError(t, err)

	// asking as someone, who is an admin of the wiki's owner when admin says so
	as := func(userID string, admin bool) context.Context {
		return thunderdome.WithWikiViewer(background, thunderdome.WikiViewer{UserID: userID, Admin: admin})
	}
	create := func(userID string, parent *string, title string, body string) string {
		t.Helper()
		id, err := svc.CreatePage(background, wikiID, userID, parent, thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}

	open := create(alice, nil, "Open page", "<p>everyone reads</p>")
	secret := create(alice, nil, "Secret plans", "<p>quokka launch</p>")
	child := create(carol, &secret, "Secret child", "<p>quokka details</p>")
	link := create(carol, nil, "Links", `<p><a href="/teams/`+teamID+`/wiki/`+secret+`">plans</a></p>`)
	locked := create(alice, nil, "Locked page", "<p>readable</p>")
	comment := func() string {
		require.NoError(t, svc.AddComment(as(alice, false), wikiID, secret, alice, "<p>private note</p>", ""))
		comments, err := svc.ListComments(as(alice, false), wikiID, secret)
		require.NoError(t, err)
		require.Len(t, comments, 1)
		return comments[0].ID
	}()

	// carol watches the secret page and has it as a favorite before it is restricted
	require.NoError(t, svc.SetPageWatch(background, carol, carol, secret, thunderdome.WikiPageWatch{Watching: true}))
	require.NoError(t, svc.SetPageFavorite(background, carol, carol, secret, true))
	require.NoError(t, svc.SetPagePinned(background, wikiID, secret, alice, true))
	require.NoError(t, svc.SetHomePage(background, wikiID, secret))
	require.NoError(t, svc.RecordPageView(background, wikiID, secret, carol))
	_, err = svc.CreatePageShare(background, wikiID, secret, true)
	require.NoError(t, err)

	restrict := func(userID string, admin bool, id string, input thunderdome.WikiRestrictionInput) error {
		return svc.SetPageRestriction(as(userID, admin), wikiID, id, userID, admin, input)
	}

	t.Run("only an admin or the owner restricts, and only to those who can read the wiki", func(t *testing.T) {
		input := thunderdome.WikiRestrictionInput{
			ReadRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob, CanEdit: true}},
		}
		assert.ErrorIs(t, restrict(carol, false, secret, input), thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, restrict(alice, false, secret, thunderdome.WikiRestrictionInput{
			ReadRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: outsider}},
		}), thunderdome.ErrWikiRestrictionInvalid, "someone who can't read the wiki")
		assert.ErrorIs(t, restrict(alice, false, secret, thunderdome.WikiRestrictionInput{
			ReadRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob}, {UserID: bob}},
		}), thunderdome.ErrWikiRestrictionInvalid, "someone twice")

		require.NoError(t, restrict(alice, false, secret, input))
		got, err := svc.GetPageRestriction(as(alice, false), wikiID, secret)
		require.NoError(t, err)
		assert.True(t, got.ReadRestricted)
		assert.False(t, got.EditRestricted)
		require.Len(t, got.People, 1)
		assert.Equal(t, bob, got.People[0].UserID)
		assert.True(t, got.People[0].CanEdit)
		assert.Nil(t, got.Inherited)

		// the page below is held to it
		inherited, err := svc.GetPageRestriction(as(alice, false), wikiID, child)
		require.NoError(t, err)
		require.NotNil(t, inherited.Inherited)
		assert.Equal(t, secret, inherited.Inherited.ID)
	})

	t.Run("a restricted page is found by nothing for those who can't read it", func(t *testing.T) {
		titles := func(ctx context.Context) []string {
			pages, err := svc.ListPages(ctx, wikiID)
			require.NoError(t, err)
			out := make([]string, 0, len(pages))
			for _, page := range pages {
				out = append(out, page.Title)
			}
			return out
		}
		everything := []string{"Open page", "Secret plans", "Secret child", "Links", "Locked page"}
		assert.ElementsMatch(t, []string{"Open page", "Links", "Locked page"}, titles(as(carol, false)))
		assert.ElementsMatch(t, everything, titles(as(alice, false)), "its owner")
		assert.ElementsMatch(t, everything, titles(as(bob, false)), "someone listed")
		assert.ElementsMatch(t, everything, titles(as(teamAdmin, true)), "an admin of the wiki's owner")
		assert.ElementsMatch(t, everything, titles(as("", false)), "a global admin")
		assert.ElementsMatch(t, everything, titles(background), "the system's own work")

		for _, id := range []string{secret, child} {
			_, err := svc.GetPage(as(carol, false), wikiID, id)
			assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
			_, err = svc.ListVersions(as(carol, false), wikiID, id, 10, 0)
			assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
			_, err = svc.GetVersion(as(carol, false), wikiID, id, 1)
			assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
			_, err = svc.GetPageRestriction(as(carol, false), wikiID, id)
			assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		}
		page, err := svc.GetPage(as(bob, false), wikiID, child)
		require.NoError(t, err)
		assert.True(t, page.Restricted)
		assert.False(t, page.ReadOnly)

		// the page that links to it doesn't say so to those who can't read it
		page, err = svc.GetPage(as(carol, false), wikiID, open)
		require.NoError(t, err)
		assert.Empty(t, page.Backlinks)
		backlinks, err := svc.GetPage(as(bob, false), wikiID, secret)
		require.NoError(t, err)
		require.Len(t, backlinks.Backlinks, 1)
		assert.Equal(t, link, backlinks.Backlinks[0].ID)
		hidden, err := svc.GetPage(as(carol, false), wikiID, link)
		require.NoError(t, err)
		assert.False(t, hidden.Restricted)

		_, err = svc.ListComments(as(carol, false), wikiID, secret)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.AddComment(as(carol, false), wikiID, secret, carol, "<p>hi</p>", ""),
			thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.EditComment(as(carol, false), wikiID, carol, comment, "<p>x</p>", true),
			thunderdome.ErrWikiCommentNotFound)
		assert.ErrorIs(t, svc.AddCommentReaction(as(carol, false), wikiID, carol, comment, "👍"),
			thunderdome.ErrWikiCommentNotFound)
		assert.ErrorIs(t, svc.ResolveComment(as(carol, false), wikiID, carol, comment, true),
			thunderdome.ErrWikiCommentNotFound)
		comments, err := svc.ListComments(as(bob, false), wikiID, secret)
		require.NoError(t, err)
		assert.Len(t, comments, 1)
	})

	t.Run("search, changes, the home page, favorites and watches leave it out", func(t *testing.T) {
		search := func(viewer string) []string {
			found, count, err := svc.SearchPages(background, viewer, thunderdome.WikiSearchParams{Search: "quokka", Limit: 10})
			require.NoError(t, err)
			require.Len(t, found, count)
			out := make([]string, 0, len(found))
			for _, result := range found {
				out = append(out, result.Title)
			}
			return out
		}
		assert.Empty(t, search(carol))
		assert.Empty(t, search(outsider))
		assert.ElementsMatch(t, []string{"Secret plans", "Secret child"}, search(bob))
		assert.ElementsMatch(t, []string{"Secret plans", "Secret child"}, search(alice))
		assert.ElementsMatch(t, []string{"Secret plans", "Secret child"}, search(teamAdmin),
			"an admin of the wiki's owner, found from its owner")
		assert.ElementsMatch(t, []string{"Secret plans", "Secret child"}, search(""))

		changes := func(ctx context.Context) ([]string, int) {
			found, count, err := svc.ListChanges(ctx, wikiID, thunderdome.WikiChangeFilter{Limit: 50})
			require.NoError(t, err)
			out := make([]string, 0, len(found))
			for _, change := range found {
				out = append(out, change.Title)
			}
			return out, count
		}
		seen, count := changes(as(carol, false))
		assert.NotContains(t, seen, "Secret plans")
		assert.NotContains(t, seen, "Secret child")
		assert.Equal(t, len(seen), count, "the count is of the pages that can be read")
		seen, count = changes(as(bob, false))
		assert.Contains(t, seen, "Secret plans")
		assert.Equal(t, len(seen), count)
		authors, err := svc.ChangeAuthors(as(carol, false), wikiID, false)
		require.NoError(t, err)
		for _, author := range authors {
			assert.NotEqual(t, "private", author.Name)
		}

		home, err := svc.GetHome(as(carol, false), wikiID)
		require.NoError(t, err)
		assert.Empty(t, home.HomePageID)
		assert.Empty(t, home.PinnedIDs)
		home, err = svc.GetHome(as(bob, false), wikiID)
		require.NoError(t, err)
		assert.Equal(t, secret, home.HomePageID)
		assert.Equal(t, []string{secret}, home.PinnedIDs)
		recent, err := svc.ListRecentPages(as(carol, false), wikiID, carol)
		require.NoError(t, err)
		assert.Empty(t, recent)

		favorites, err := svc.ListFavoritePages(background, carol, carol)
		require.NoError(t, err)
		assert.Empty(t, favorites)
		watched, err := svc.ListWatchedPages(background, carol, carol)
		require.NoError(t, err)
		for _, entry := range watched {
			assert.NotEqual(t, secret, entry.ID)
			assert.NotEqual(t, child, entry.ID, "carol made it, and wrote it before it was restricted")
		}
		assert.ErrorIs(t, svc.SetPageFavorite(background, carol, carol, child, true), thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.SetPageWatch(background, carol, carol, child, thunderdome.WikiPageWatch{Watching: true}),
			thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.SetPageOwner(as(alice, false), wikiID, secret, carol), thunderdome.ErrWikiOwnerInvalid,
			"an owner must be able to read the page")

		report, err := svc.ReportPages(as(carol, false), wikiID, thunderdome.WikiReportQuery{Review: thunderdome.WikiReportNone})
		require.NoError(t, err)
		for _, row := range report {
			assert.NotEqual(t, "Secret plans", row.Title)
		}
	})

	t.Run("restricting ends the public link, and a restricted page can't be shared or made a template", func(t *testing.T) {
		share, err := svc.GetPageShare(background, wikiID, secret)
		require.NoError(t, err)
		assert.Empty(t, share.Token)
		_, err = svc.CreatePageShare(background, wikiID, child, false)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageRestricted)
		_, err = svc.CreateTemplate(background, wikiID, secret, "Plans")
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageRestricted)
		_, err = svc.CreateTemplate(background, wikiID, child, "Child")
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageRestricted)
		_, err = svc.CreateTemplate(background, wikiID, open, "Open")
		require.NoError(t, err)

		// a public link above covers what is below it, except for what is restricted
		token, err := svc.CreatePageShare(background, wikiID, open, true)
		require.NoError(t, err)
		moved := create(alice, &open, "Under open", "<p>under</p>")
		shared, err := svc.GetSharedPage(background, token, "")
		require.NoError(t, err)
		require.Len(t, shared.Tree, 2)
		require.NoError(t, svc.MovePage(as(alice, false), wikiID, secret, alice, &open, 0))
		shared, err = svc.GetSharedPage(background, token, "")
		require.NoError(t, err)
		assert.Len(t, shared.Tree, 2, "the restricted page is not in the shared tree")
		_, err = svc.GetSharedPage(background, token, secret)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = svc.GetSharedPage(background, token, child)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		require.NoError(t, svc.MovePage(as(alice, false), wikiID, secret, alice, nil, 0))
		_ = moved
	})

	t.Run("those who may only read can't change, move or delete the page", func(t *testing.T) {
		require.NoError(t, restrict(alice, false, locked, thunderdome.WikiRestrictionInput{
			EditRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob, CanEdit: true}},
		}))
		page, err := svc.GetPage(as(carol, false), wikiID, locked)
		require.NoError(t, err, "it can still be read")
		assert.True(t, page.ReadOnly)
		assert.True(t, page.Restricted)
		page, err = svc.GetPage(as(bob, false), wikiID, locked)
		require.NoError(t, err)
		assert.False(t, page.ReadOnly)

		input := thunderdome.WikiPageInput{Title: "Locked page", BodyHTML: "<p>changed</p>"}
		assert.ErrorIs(t, svc.UpdatePage(as(carol, false), wikiID, locked, carol, page.Version, input),
			thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.MovePage(as(carol, false), wikiID, locked, carol, &open, 0), thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.DeletePage(as(carol, false), wikiID, locked, carol, true), thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.SetPageLook(as(carol, false), wikiID, locked, thunderdome.WikiPageLook{Icon: "📄"}),
			thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.SetPageDisplay(as(carol, false), wikiID, locked,
			thunderdome.WikiPageDisplay{ChildrenSort: thunderdome.WikiChildrenSortManual, ShowChildren: true}),
			thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.SetPageLabels(as(carol, false), wikiID, locked, nil), thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.SetPageReviewDate(as(carol, false), wikiID, locked, "2030-01-01"),
			thunderdome.ErrWikiPageForbidden)
		_, err = svc.CreatePage(as(carol, false), wikiID, carol, &locked, thunderdome.WikiPageInput{Title: "Under"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageForbidden, "a page can't be added under it")
		assert.ErrorIs(t, restrict(carol, false, locked, thunderdome.WikiRestrictionInput{}), thunderdome.ErrWikiPageForbidden)

		require.NoError(t, svc.UpdatePage(as(bob, false), wikiID, locked, bob, page.Version, input))
		require.NoError(t, svc.AddComment(as(carol, false), wikiID, locked, carol, "<p>fine</p>", ""),
			"anyone who can read may comment")
		require.NoError(t, svc.UpdatePage(as(teamAdmin, true), wikiID, locked, teamAdmin, page.Version+1, input))
		require.NoError(t, svc.UpdatePage(as(alice, false), wikiID, locked, alice, page.Version+2, input), "its owner")
	})

	t.Run("a page can't be deleted along with one below it that its person may not change", func(t *testing.T) {
		require.NoError(t, restrict(teamAdmin, true, child, thunderdome.WikiRestrictionInput{
			EditRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob, CanEdit: true}},
		}))
		parent := create(carol, nil, "Parent", "<p>p</p>")
		under := create(carol, &parent, "Under parent", "<p>u</p>")
		require.NoError(t, restrict(carol, false, under, thunderdome.WikiRestrictionInput{
			EditRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob, CanEdit: true}},
		}))
		// carol made both, so it is hers to change as its owner
		require.NoError(t, svc.DeletePage(as(carol, false), wikiID, parent, carol, true))
		require.NoError(t, svc.RestorePage(as(carol, false), wikiID, parent, carol, true))

		require.NoError(t, svc.SetPageOwner(as(teamAdmin, true), wikiID, under, bob))
		assert.ErrorIs(t, svc.DeletePage(as(alice, false), wikiID, parent, alice, true), thunderdome.ErrWikiPageForbidden,
			"alice may change the parent but not what is under it")
		assert.ErrorIs(t, svc.DeletePage(as(carol, false), wikiID, parent, carol, true), thunderdome.ErrWikiPageForbidden)
		require.NoError(t, svc.DeletePage(as(teamAdmin, true), wikiID, parent, teamAdmin, true))

		trash, err := svc.ListTrash(as(alice, false), wikiID)
		require.NoError(t, err)
		assert.Len(t, trash, 1)
		require.NoError(t, svc.RestorePage(as(teamAdmin, true), wikiID, parent, teamAdmin, true))
	})

	t.Run("a copy of a restricted page is as restricted", func(t *testing.T) {
		clone, err := svc.ClonePage(as(alice, false), wikiID, secret, alice, "Plans again", true)
		require.NoError(t, err)
		_, err = svc.GetPage(as(carol, false), wikiID, clone)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		got, err := svc.GetPageRestriction(as(bob, false), wikiID, clone)
		require.NoError(t, err)
		assert.True(t, got.ReadRestricted)
		_, err = svc.GetPage(as(bob, false), wikiID, clone)
		require.NoError(t, err)
		_, err = svc.ClonePage(as(carol, false), wikiID, secret, carol, "", false)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)

		// carol can copy what she reads, which leaves the restricted pages below it behind
		other := create(alice, nil, "Other", "<p>x</p>")
		hiddenUnder := create(alice, &other, "Hidden under", "<p>hidden</p>")
		require.NoError(t, restrict(alice, false, hiddenUnder, thunderdome.WikiRestrictionInput{ReadRestricted: true}))
		copied, err := svc.ClonePage(as(carol, false), wikiID, other, carol, "", true)
		require.NoError(t, err)
		pages, err := svc.ListPages(as(teamAdmin, true), wikiID)
		require.NoError(t, err)
		under := 0
		for _, page := range pages {
			if page.ParentID != nil && *page.ParentID == copied {
				under++
			}
		}
		assert.Zero(t, under, "the restricted page was not copied")
	})

	t.Run("a page held to one above it can't leave the wiki", func(t *testing.T) {
		otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('Other') RETURNING id`)
		otherWiki, err := svc.EnsureWiki(background, thunderdome.WikiScope{TeamID: otherTeam})
		require.NoError(t, err)
		transfer := thunderdome.WikiTransfer{
			SourceWikiID: wikiID, PageID: child, DestWikiID: otherWiki, DestScope: thunderdome.WikiScope{TeamID: otherTeam},
			UserID: alice, Admin: true,
		}
		_, err = svc.TransferPage(as(alice, true), transfer)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageRestricted)

		transfer.PageID = secret
		transfer.UserID = carol
		_, err = svc.TransferPage(as(carol, false), transfer)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "one who can't read it")
		transfer.UserID = alice
		copied, err := svc.TransferPage(as(alice, false), transfer)
		require.NoError(t, err)
		got, err := svc.GetPageRestriction(as(alice, true), otherWiki, copied)
		require.NoError(t, err)
		assert.True(t, got.ReadRestricted, "it takes its restriction with it")
		assert.Len(t, got.People, 2, "those it lets in, and the one who sent it")
	})

	t.Run("those who can no longer read a page are not told of it", func(t *testing.T) {
		var before int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.notification WHERE user_id = $1`, carol).Scan(&before))
		require.NoError(t, svc.SetPageWatch(background, bob, bob, secret, thunderdome.WikiPageWatch{Watching: true}))
		page, err := svc.GetPage(as(alice, false), wikiID, secret)
		require.NoError(t, err)
		require.NoError(t, svc.UpdatePage(as(alice, false), wikiID, secret, alice, page.Version,
			thunderdome.WikiPageInput{Title: "Secret plans", BodyHTML: `<p>new text</p>`}))

		var after int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.notification WHERE user_id = $1`, carol).Scan(&after))
		assert.Equal(t, before, after, "carol watches it but can't read it")
		var told int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.notification WHERE user_id = $1 AND reference_id = $2`, bob, secret).Scan(&told))
		assert.Equal(t, 1, told, "bob can")
	})

	t.Run("lifting the restriction opens the page again", func(t *testing.T) {
		require.NoError(t, restrict(alice, false, secret, thunderdome.WikiRestrictionInput{}))
		_, err := svc.GetPage(as(carol, false), wikiID, secret)
		require.NoError(t, err)
		kept, err := svc.GetPage(as(alice, false), wikiID, child)
		require.NoError(t, err)
		assert.True(t, kept.ReadOnly, "it has a restriction of its own, on who changes it")
		got, err := svc.GetPageRestriction(as(carol, false), wikiID, secret)
		require.NoError(t, err)
		assert.False(t, got.ReadRestricted)
		assert.Empty(t, got.People)
	})
}
