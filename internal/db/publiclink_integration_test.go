package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/publiclink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestPublicLinkLock checks an admin's lock on public sharing against the database.
func TestPublicLinkLock(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	links := &publiclink.Service{DB: d.DB}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	boards := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	roadmaps := &roadmap.Service{DB: d.DB, Logger: d.Logger}
	notifications := &notification.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	user := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, type, email, verified)
			VALUES ($1, 'REGISTERED', $2, TRUE) RETURNING id`, name, name+"@example.com")
	}
	f := newProjectFixture(insert)
	admin, teamAdmin, member, facilitator := user("admin"), user("teamadmin"), user("member"), user("facilitator")
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN'), ($1, $3, 'MEMBER')`,
		f.soloTeam, teamAdmin, member)

	wikiID, err := wikis.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: f.soloTeam})
	require.NoError(t, err)
	page := func(title string, parent *string) string {
		id, err := wikis.CreatePage(ctx, wikiID, teamAdmin, parent,
			thunderdome.WikiPageInput{Title: title, BodyHTML: "<p>" + title + "</p>"})
		require.NoError(t, err)

		return id
	}
	home := page("Home handbook", nil)
	child := page("Child", &home)
	grandchild := page("Grandchild", &child)
	homeToken, err := wikis.CreatePageShare(ctx, wikiID, home, true)
	require.NoError(t, err)
	childToken, err := wikis.CreatePageShare(ctx, wikiID, child, false)
	require.NoError(t, err)

	boardID := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'Public map') RETURNING id`, member)
	exec(`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`, boardID, facilitator)
	boardToken, _, err := boards.CreateStoryboardShare(ctx, boardID)
	require.NoError(t, err)

	orgScope := thunderdome.RoadmapScope{OrganizationID: f.org}
	plan, err := roadmaps.CreateRoadmap(ctx, orgScope, admin, thunderdome.RoadmapInput{Name: "Plan 100%"})
	require.NoError(t, err)
	planToken, err := roadmaps.CreateRoadmapShare(ctx, orgScope, plan.ID)
	require.NoError(t, err)

	list := func(filter thunderdome.PublicLinkFilter) []*thunderdome.PublicLink {
		t.Helper()
		items, count, err := links.ListPublicLinks(ctx, filter, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, len(items), count)

		return items
	}
	names := func(filter thunderdome.PublicLinkFilter) []string {
		t.Helper()
		out := make([]string, 0)
		for _, item := range list(filter) {
			out = append(out, item.Name)
		}

		return out
	}
	yes, no := true, false

	t.Run("lists what is public with its owner", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"Home handbook", "Child", "Public map", "Plan 100%"},
			names(thunderdome.PublicLinkFilter{}))
		got := list(thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkWikiPage, Search: "handbook"})
		require.Len(t, got, 1)
		assert.Equal(t, thunderdome.PublicLink{Type: thunderdome.PublicLinkWikiPage, ID: home, Name: "Home handbook",
			OwnerType: thunderdome.PublicLinkOwnerTeam, OwnerName: "solo", Token: homeToken, Subpages: true}, *got[0])
		board := list(thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkStoryboard})
		require.Len(t, board, 1)
		assert.Equal(t, thunderdome.PublicLinkOwnerUser, board[0].OwnerType)
		assert.Equal(t, "member", board[0].OwnerName)
		assert.Equal(t, []string{"Plan 100%"}, names(thunderdome.PublicLinkFilter{Search: "100%"}), "% is itself")
		assert.Equal(t, []string{"Plan 100%"}, names(thunderdome.PublicLinkFilter{Type: thunderdome.PublicLinkRoadmap}))
		assert.Empty(t, names(thunderdome.PublicLinkFilter{Locked: &yes}))

		items, count, err := links.ListPublicLinks(ctx, thunderdome.PublicLinkFilter{}, 1, 10)
		require.NoError(t, err)
		assert.Empty(t, items)
		assert.Equal(t, 4, count)
	})

	t.Run("a locked page isn't served, by its link or one above it", func(t *testing.T) {
		require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkWikiPage, child, admin, "abuse"))

		_, err := wikis.GetSharedPage(ctx, childToken, "")
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = wikis.GetSharedPage(ctx, homeToken, child)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = wikis.GetSharedPage(ctx, homeToken, grandchild)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "reached only through the locked page")
		shared, err := wikis.GetSharedPage(ctx, homeToken, "")
		require.NoError(t, err)
		require.Len(t, shared.Tree, 1)

		_, err = wikis.CreatePageShare(ctx, wikiID, child, false)
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)
		share, err := wikis.GetPageShare(ctx, wikiID, child)
		require.NoError(t, err)
		require.NotNil(t, share.Lock)
		assert.Equal(t, "abuse", share.Lock.Reason)
		assert.Equal(t, childToken, share.Token, "the lock leaves the token")

		locked := list(thunderdome.PublicLinkFilter{Locked: &yes})
		require.Len(t, locked, 1)
		assert.Equal(t, "admin", locked[0].LockedByName)
		require.NotNil(t, locked[0].Lock)
		assert.Equal(t, "abuse", locked[0].Lock.Reason)
		assert.Len(t, list(thunderdome.PublicLinkFilter{Locked: &no}), 3)
	})

	t.Run("what is locked isn't marked as public", func(t *testing.T) {
		for id, public := range map[string]bool{home: true, child: false} {
			got, err := wikis.GetPage(ctx, wikiID, id)
			require.NoError(t, err)
			assert.Equal(t, public, got.Shared)
		}
	})

	t.Run("a lock outlasts the token being removed", func(t *testing.T) {
		require.NoError(t, wikis.DeletePageShare(ctx, wikiID, child))
		got := list(thunderdome.PublicLinkFilter{Locked: &yes})
		require.Len(t, got, 1)
		assert.Empty(t, got[0].Token)

		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkWikiPage, child))
		assert.Empty(t, list(thunderdome.PublicLinkFilter{Locked: &yes}))
		share, err := wikis.GetPageShare(ctx, wikiID, child)
		require.NoError(t, err)
		assert.Nil(t, share.Lock)
		assert.Empty(t, share.Token, "unlocking restores nothing")
		shared, err := wikis.GetSharedPage(ctx, homeToken, grandchild)
		require.NoError(t, err)
		assert.Len(t, shared.Tree, 3)
	})

	t.Run("a locked storyboard and roadmap", func(t *testing.T) {
		require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkStoryboard, boardID, admin, "spam"))
		require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkRoadmap, plan.ID, admin, "leak"))

		_, err := boards.GetSharedStoryboard(ctx, boardToken)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNotFound)
		_, _, err = boards.CreateStoryboardShare(ctx, boardID)
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)
		token, lock, err := boards.GetStoryboardShare(ctx, boardID)
		require.NoError(t, err)
		assert.Equal(t, boardToken, token)
		require.NotNil(t, lock)
		assert.Equal(t, "spam", lock.Reason)

		_, err = roadmaps.GetSharedRoadmap(ctx, planToken)
		assert.ErrorIs(t, err, thunderdome.ErrRoadmapNotFound)
		_, err = roadmaps.CreateRoadmapShare(ctx, orgScope, plan.ID)
		assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)
		_, lock, err = roadmaps.GetRoadmapShare(ctx, orgScope, plan.ID)
		require.NoError(t, err)
		require.NotNil(t, lock)
		assert.Equal(t, "leak", lock.Reason)

		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkStoryboard, boardID))
		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkRoadmap, plan.ID))
		_, err = boards.GetSharedStoryboard(ctx, boardToken)
		assert.NoError(t, err)
		_, err = roadmaps.GetSharedRoadmap(ctx, planToken)
		assert.NoError(t, err)
	})

	t.Run("there is nothing to lock", func(t *testing.T) {
		assert.ErrorIs(t, links.LockPublicLink(ctx, thunderdome.PublicLinkRoadmap, boardID, admin, "no"),
			thunderdome.ErrPublicLinkNotFound)
		assert.ErrorIs(t, links.UnlockPublicLink(ctx, "retro", boardID), thunderdome.ErrPublicLinkNotFound)
	})

	t.Run("those who manage it are told while it is locked", func(t *testing.T) {
		listed := func(userID string) []*thunderdome.Notification {
			t.Helper()
			items, err := notifications.GetUserNotifications(ctx, userID, true, true)
			require.NoError(t, err)

			return items
		}
		told := func(linkType string, id string) []string {
			t.Helper()
			require.NoError(t, links.LockPublicLink(ctx, linkType, id, admin, "abuse"))
			notice, err := notifications.NotifyPublicLinkLocked(ctx, linkType, id, admin)
			require.NoError(t, err)
			out := make([]string, 0)
			for _, u := range notice.Recipients {
				out = append(out, u.ID)
			}

			return out
		}

		assert.ElementsMatch(t, []string{teamAdmin}, told(thunderdome.PublicLinkWikiPage, home))
		assert.ElementsMatch(t, []string{member, facilitator}, told(thunderdome.PublicLinkStoryboard, boardID))

		orgAdmin := user("orgadmin")
		exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
			f.org, orgAdmin)
		orgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('org team', $1) RETURNING id`, f.org)
		teamBoard := insert(`INSERT INTO thunderdome.storyboard (owner_id, team_id, name)
			VALUES ($1, $2, 'Team map') RETURNING id`, member, orgTeam)
		assert.ElementsMatch(t, []string{orgAdmin}, told(thunderdome.PublicLinkStoryboard, teamBoard),
			"nobody on the team can manage it, so those above are told")
		exec(`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`, teamBoard, orgAdmin)
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, orgTeam, member)
		assert.ElementsMatch(t, []string{member, orgAdmin}, told(thunderdome.PublicLinkStoryboard, teamBoard),
			"a facilitator who administers the team without being on it")

		got := listed(teamAdmin)
		require.Len(t, got, 1)
		assert.Equal(t, thunderdome.NotificationTypePublicLinkLocked, got[0].Type)
		assert.Equal(t, "Home handbook", got[0].Data["name"])
		assert.Equal(t, "abuse", got[0].Data["reason"])

		require.NoError(t, links.UnlockPublicLink(ctx, thunderdome.PublicLinkWikiPage, home))
		assert.Empty(t, listed(teamAdmin))
	})

	t.Run("a move to another wiki keeps the lock and a copy doesn't", func(t *testing.T) {
		require.NoError(t, links.LockPublicLink(ctx, thunderdome.PublicLinkWikiPage, grandchild, admin, "abuse"))
		to := thunderdome.WikiScope{OrganizationID: f.org}
		toWiki, err := wikis.EnsureWiki(ctx, to)
		require.NoError(t, err)
		transfer := func(move bool) string {
			t.Helper()
			id, err := wikis.TransferPage(ctx, thunderdome.WikiTransfer{
				SourceWikiID: wikiID, PageID: grandchild, DestWikiID: toWiki, DestScope: to, UserID: teamAdmin,
				IncludeChildren: true, Move: move, Admin: true,
			})
			require.NoError(t, err)

			return id
		}
		copied, err := wikis.GetPageShare(ctx, toWiki, transfer(false))
		require.NoError(t, err)
		assert.Nil(t, copied.Lock)
		moved, err := wikis.GetPageShare(ctx, toWiki, transfer(true))
		require.NoError(t, err)
		require.NotNil(t, moved.Lock)
		assert.Equal(t, "abuse", moved.Lock.Reason)
	})
}
