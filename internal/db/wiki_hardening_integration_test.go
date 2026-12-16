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

// TestWikiAccessHardening checks who decides a page's owner and its sign off, that a sign off and a verification go
// by what the page says, that a page taken from under the pages restricting it stays restricted, and that a wiki can
// leave adding to what its public links show to admins
func TestWikiAccessHardening(t *testing.T) {
	d := testDB(t)
	background := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('Core') RETURNING id`)
	member := func(name string, role string) string {
		id := insert(`INSERT INTO thunderdome.users (name, type) VALUES ($1, 'REGISTERED') RETURNING id`, name)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, $3)`, teamID, id, role)
		return id
	}
	teamAdmin, alice, bob, carol := member("admin", "ADMIN"), member("alice", "MEMBER"), member("bob", "MEMBER"),
		member("carol", "MEMBER")
	wikiID, err := svc.EnsureWiki(background, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)

	as := func(userID string, admin bool) context.Context {
		return thunderdome.WithWikiViewer(background, thunderdome.WikiViewer{UserID: userID, Admin: admin})
	}
	create := func(userID string, parent *string, title string, body string) string {
		t.Helper()
		id, err := svc.CreatePage(as(userID, userID == teamAdmin), wikiID, userID, parent,
			thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}
	page := func(ctx context.Context, id string) *thunderdome.WikiPage {
		t.Helper()
		found, err := svc.GetPage(ctx, wikiID, id)
		require.NoError(t, err)
		return found
	}
	save := func(userID string, id string, body string) {
		t.Helper()
		require.NoError(t, svc.UpdatePage(as(userID, false), wikiID, id, userID, page(background, id).Version,
			thunderdome.WikiPageInput{Title: "p", BodyHTML: body}))
	}

	t.Run("only its owner or an admin gives a page to someone", func(t *testing.T) {
		id := create(alice, nil, "Owned", "<p>text</p>")
		assert.ErrorIs(t, svc.SetPageOwner(as(bob, false), wikiID, id, bob), thunderdome.ErrWikiPageForbidden,
			"one who can change the page takes it")
		assert.Equal(t, alice, page(background, id).OwnerID)

		// so one who is let in to change a restricted page can't make it theirs to open up
		require.NoError(t, svc.SetPageRestriction(as(alice, false), wikiID, id, alice, false,
			thunderdome.WikiRestrictionInput{
				ReadRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob, CanEdit: true}},
			}))
		assert.ErrorIs(t, svc.SetPageOwner(as(bob, false), wikiID, id, bob), thunderdome.ErrWikiPageForbidden)

		require.NoError(t, svc.SetPageOwner(as(alice, false), wikiID, id, bob), "its owner")
		assert.Equal(t, bob, page(background, id).OwnerID)
		assert.ErrorIs(t, svc.SetPageOwner(as(teamAdmin, true), wikiID, id, alice), thunderdome.ErrWikiOwnerInvalid,
			"to one the page is restricted from, as alice is now")
		require.NoError(t, svc.SetPageOwner(as(teamAdmin, true), wikiID, id, teamAdmin), "an admin")
		assert.Equal(t, teamAdmin, page(background, id).OwnerID)
	})

	t.Run("only its owner or an admin says who signs a page off, and its owner doesn't approve it", func(t *testing.T) {
		id := create(alice, nil, "Signed", "<p>text</p>")
		settings := thunderdome.WikiApprovalSettings{ReviewerIDs: []string{bob}}
		assert.ErrorIs(t, svc.SetApproval(as(bob, false), wikiID, id, bob, settings), thunderdome.ErrWikiPageForbidden,
			"one who can change the page names themselves")
		require.NoError(t, svc.SetApproval(as(alice, false), wikiID, id, alice,
			thunderdome.WikiApprovalSettings{ReviewerIDs: []string{alice, bob}, Rule: thunderdome.WikiApprovalRuleMin, Min: 1}))
		require.NoError(t, svc.RequestApproval(as(alice, false), wikiID, id, alice))

		decide := func(ctx context.Context, userID string, decision string) error {
			return svc.DecideApproval(ctx, wikiID, id, userID, thunderdome.WikiApprovalDecisionInput{
				Version: page(background, id).Version, Decision: decision, Comment: "why",
			})
		}
		assert.ErrorIs(t, decide(as(alice, false), alice, thunderdome.WikiApprovalApprove),
			thunderdome.ErrWikiApprovalOwnPage)
		assert.Equal(t, thunderdome.WikiApprovalInReview, page(background, id).ApprovalStatus)
		require.NoError(t, decide(as(alice, false), alice, thunderdome.WikiApprovalRequestChanges),
			"its owner may still ask for changes")
		require.NoError(t, decide(as(alice, true), alice, thunderdome.WikiApprovalApprove), "an owner who is an admin")
		assert.Equal(t, thunderdome.WikiApprovalApproved, page(background, id).ApprovalStatus)
		require.NoError(t, decide(as(bob, false), bob, thunderdome.WikiApprovalApprove), "another reviewer")
	})

	t.Run("other words of the same length take a sign off and a verification back", func(t *testing.T) {
		clear := 5
		require.NoError(t, svc.SetVerifySettings(background, wikiID, thunderdome.WikiVerifySettings{ClearChars: &clear}))
		t.Cleanup(func() {
			require.NoError(t, svc.SetVerifySettings(background, wikiID, thunderdome.WikiVerifySettings{}))
		})
		id := create(alice, nil, "Payments", "<p>pay 100 to alice by friday</p>")
		require.NoError(t, svc.SetApproval(as(alice, false), wikiID, id, alice,
			thunderdome.WikiApprovalSettings{ReviewerIDs: []string{bob}, Tolerance: 5}))
		require.NoError(t, svc.RequestApproval(as(alice, false), wikiID, id, alice))
		require.NoError(t, svc.DecideApproval(as(bob, false), wikiID, id, bob, thunderdome.WikiApprovalDecisionInput{
			Version: page(background, id).Version, Decision: thunderdome.WikiApprovalApprove,
		}))
		require.NoError(t, svc.SetPageVerification(as(bob, false), wikiID, id, bob, 0))

		save(alice, id, "<p>pay 100 to alice by Friday</p>")
		got := page(background, id)
		assert.Equal(t, thunderdome.WikiApprovalApproved, got.ApprovalStatus, "a small change is within the tolerance")
		assert.Equal(t, thunderdome.WikiVerificationVerified, got.Verification.Status)

		save(alice, id, "<p>pay 900 to carol by friday</p>")
		got = page(background, id)
		assert.Equal(t, thunderdome.WikiApprovalInReview, got.ApprovalStatus, "as long as it was, and not what was approved")
		assert.True(t, got.ApprovalChanged)
		assert.Equal(t, thunderdome.WikiVerificationUnverified, got.Verification.Status)
	})

	t.Run("a page restored without the pages that restricted it stays restricted to who it was", func(t *testing.T) {
		top := create(alice, nil, "Private", "<p>top</p>")
		middle := create(alice, &top, "Middle", "<p>middle</p>")
		leaf := create(carol, &middle, "Leaf", "<p>leaf</p>")
		// alice lets bob and carol in at the top, and only bob further down, so carol is no longer let in to her page
		require.NoError(t, svc.SetPageRestriction(as(alice, false), wikiID, top, alice, false,
			thunderdome.WikiRestrictionInput{ReadRestricted: true, People: []thunderdome.WikiRestrictionPersonInput{
				{UserID: bob, CanEdit: true}, {UserID: carol},
			}}))
		require.NoError(t, svc.SetPageRestriction(as(alice, false), wikiID, middle, alice, false,
			thunderdome.WikiRestrictionInput{EditRestricted: true, ReadRestricted: true,
				People: []thunderdome.WikiRestrictionPersonInput{{UserID: bob}}}))

		require.NoError(t, svc.DeletePage(as(teamAdmin, true), wikiID, leaf, teamAdmin, true))
		require.NoError(t, svc.DeletePage(as(teamAdmin, true), wikiID, top, teamAdmin, true))
		require.NoError(t, svc.RestorePage(as(teamAdmin, true), wikiID, leaf, teamAdmin, true))

		got := page(background, leaf)
		assert.Nil(t, got.ParentID, "at the top, as the page it was under is in the trash")
		assert.True(t, got.RestrictedHere)
		assert.Equal(t, teamAdmin, got.OwnerID, "its owner wasn't let in to it, and would be as the owner")
		restriction, err := svc.GetPageRestriction(background, wikiID, leaf)
		require.NoError(t, err)
		assert.True(t, restriction.ReadRestricted)
		assert.True(t, restriction.EditRestricted)
		people := map[string]bool{}
		for _, person := range restriction.People {
			people[person.UserID] = person.CanEdit
		}
		assert.Equal(t, map[string]bool{alice: true, bob: false}, people, "those let in at every page above it")

		_, err = svc.GetPage(as(carol, false), wikiID, leaf)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = svc.GetPage(as(bob, false), wikiID, leaf)
		assert.NoError(t, err)
	})

	t.Run("a page left in the trash when the page above it is purged stays restricted", func(t *testing.T) {
		top := create(alice, nil, "Purged", "<p>top</p>")
		leaf := create(alice, &top, "Kept in trash", "<p>leaf</p>")
		require.NoError(t, svc.SetPageRestriction(as(alice, false), wikiID, top, alice, false,
			thunderdome.WikiRestrictionInput{ReadRestricted: true}))
		require.NoError(t, svc.DeletePage(as(alice, false), wikiID, leaf, alice, false))
		require.NoError(t, svc.DeletePage(as(alice, false), wikiID, top, alice, false))
		require.NoError(t, svc.PurgePage(as(teamAdmin, true), wikiID, top))

		trash, err := svc.ListTrash(as(bob, false), wikiID)
		require.NoError(t, err)
		for _, trashed := range trash {
			assert.NotEqual(t, leaf, trashed.ID, "its title isn't shown to those it was restricted from")
		}
		require.NoError(t, svc.RestorePage(as(alice, false), wikiID, leaf, alice, false))
		_, err = svc.GetPage(as(bob, false), wikiID, leaf)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		assert.Equal(t, alice, page(as(alice, false), leaf).OwnerID)
	})

	t.Run("a wiki can leave adding pages under a public link to admins", func(t *testing.T) {
		shared := create(alice, nil, "Handbook", "<p>public</p>")
		inside := create(alice, &shared, "Chapter", "<p>public too</p>")
		elsewhere := create(bob, nil, "Notes", "<p>private</p>")
		single := create(alice, nil, "One page", "<p>public</p>")
		_, err := svc.CreatePageShare(as(teamAdmin, true), wikiID, shared, true)
		require.NoError(t, err)
		_, err = svc.CreatePageShare(as(teamAdmin, true), wikiID, single, false)
		require.NoError(t, err)

		settings, err := svc.GetShareSettings(background, wikiID)
		require.NoError(t, err)
		assert.False(t, settings.AdminOnly, "off unless an admin turns it on")
		require.NoError(t, svc.MovePage(as(bob, false), wikiID, elsewhere, bob, &inside, 0))
		require.NoError(t, svc.MovePage(as(bob, false), wikiID, elsewhere, bob, nil, 0))

		require.NoError(t, svc.SetShareSettings(background, wikiID, thunderdome.WikiShareSettings{AdminOnly: true}))
		settings, err = svc.GetShareSettings(background, wikiID)
		require.NoError(t, err)
		assert.True(t, settings.AdminOnly)

		input := thunderdome.WikiPageInput{Title: "New", BodyHTML: "<p>new</p>"}
		_, err = svc.CreatePage(as(bob, false), wikiID, bob, &inside, input)
		assert.ErrorIs(t, err, thunderdome.ErrWikiSharedAdminOnly, "a new page")
		assert.ErrorIs(t, svc.MovePage(as(bob, false), wikiID, elsewhere, bob, &shared, 0),
			thunderdome.ErrWikiSharedAdminOnly, "a page moved in")
		_, err = svc.ClonePage(as(bob, false), wikiID, inside, bob, "", false)
		assert.ErrorIs(t, err, thunderdome.ErrWikiSharedAdminOnly, "a copy")

		// what is public already is no more so for being moved, and what the link doesn't cover isn't held back
		require.NoError(t, svc.MovePage(as(bob, false), wikiID, inside, bob, &shared, 0))
		_, err = svc.CreatePage(as(bob, false), wikiID, bob, &single, input)
		require.NoError(t, err, "under a link that covers only its page")
		_, err = svc.CreatePage(as(bob, false), wikiID, bob, nil, input)
		require.NoError(t, err)

		_, err = svc.CreatePage(as(teamAdmin, true), wikiID, teamAdmin, &inside, input)
		require.NoError(t, err, "an admin")
		require.NoError(t, svc.MovePage(as(teamAdmin, true), wikiID, elsewhere, teamAdmin, &shared, 0))
	})

	t.Run("the tree says which pages have a restriction of their own", func(t *testing.T) {
		top := create(alice, nil, "Has its own", "<p>top</p>")
		under := create(alice, &top, "Held to it", "<p>under</p>")
		require.NoError(t, svc.SetPageRestriction(as(alice, false), wikiID, top, alice, false,
			thunderdome.WikiRestrictionInput{EditRestricted: true}))
		pages, err := svc.ListPages(as(alice, false), wikiID)
		require.NoError(t, err)
		for _, found := range pages {
			switch found.ID {
			case top:
				assert.True(t, found.Restricted)
				assert.True(t, found.RestrictedHere)
			case under:
				assert.True(t, found.Restricted)
				assert.False(t, found.RestrictedHere)
			}
		}
	})
}
