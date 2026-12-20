package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	member, outsider := insertUser(t, d), insertUser(t, d)

	teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('t') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		teamID, member)
	require.NoError(t, err)

	// a team's retro and a team's private storyboard, which only its members open, and a Planning Poker game anyone can
	retroID := insert(`INSERT INTO thunderdome.retro (owner_id, team_id, name) VALUES ($1, $2, 'Sprint retro') RETURNING id`,
		member, teamID)
	boardID := insert(`INSERT INTO thunderdome.storyboard (owner_id, team_id, name, join_code)
		VALUES ($1, $2, 'Secret board', 'code') RETURNING id`, member, teamID)
	gameID := insert(`INSERT INTO thunderdome.poker (owner_id, name) VALUES ($1, 'Open game') RETURNING id`, member)

	projectID := insert(`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('LNK', 'LNK', $1) RETURNING id`,
		teamID)
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	item, err := items.CreateItem(ctx, projectID, member, thunderdome.ItemInput{
		Title: "Linked work", TypeID: lookups.Types[0].ID, StatusID: lookups.Statuses[0].ID,
		PriorityID: lookups.Priorities[0].ID,
	})
	require.NoError(t, err)

	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)
	create := func(title string, body string) string {
		t.Helper()
		id, err := svc.CreatePage(ctx, wikiID, member, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}
	target := create("Target", "<p>here</p>")
	trashed := create("Trashed", "<p>gone</p>")
	missing := "00000000-0000-4000-8000-000000000001"
	link := func(path string, text string) string { return fmt.Sprintf(`<a href="%s">%s</a>`, path, text) }

	body := "<p>" + link("/team/t/wiki/"+target, "Target page") + link("/team/t/wiki/"+trashed, "Old page") +
		link("/retro/"+retroID, "Retro") + link("/storyboard/"+boardID, "Board") + link("/game/"+gameID, "Game") +
		link("/projects/"+projectID+"/items/"+item.ID, "The work") + link("/retro/"+missing, "Lost retro") + "</p>"
	pageID := create("Hub", body)
	require.NoError(t, svc.DeletePage(ctx, wikiID, trashed, member, true))

	resolve := func(viewer string) map[string]*thunderdome.WikiResolvedLink {
		t.Helper()
		links, err := svc.ResolveLinks(ctx, thunderdome.PageLinkRefs(body), viewer)
		require.NoError(t, err)
		byText := make(map[string]*thunderdome.WikiResolvedLink, len(links))
		for _, l := range links {
			byText[l.Text] = l
		}
		return byText
	}

	t.Run("a member opens what exists", func(t *testing.T) {
		links := resolve(member)
		assert.Equal(t, thunderdome.WikiLinkOK, links["Target page"].State)
		assert.Equal(t, "Target", links["Target page"].Title)
		assert.Equal(t, thunderdome.WikiLinkOK, links["Retro"].State)
		assert.Equal(t, "Sprint retro", links["Retro"].Title)
		assert.Equal(t, thunderdome.WikiLinkOK, links["Board"].State)
		assert.Equal(t, thunderdome.WikiLinkOK, links["Game"].State)
		assert.Equal(t, "Open game", links["Game"].Title)
		assert.Equal(t, thunderdome.WikiLinkOK, links["The work"].State)
		assert.Equal(t, "LNK-1 Linked work", links["The work"].Title)
	})

	t.Run("what is gone is deleted whoever asks", func(t *testing.T) {
		for _, viewer := range []string{member, outsider, ""} {
			links := resolve(viewer)
			assert.Equal(t, thunderdome.WikiLinkDeleted, links["Old page"].State)
			assert.Equal(t, thunderdome.WikiLinkDeleted, links["Lost retro"].State)
			assert.Empty(t, links["Old page"].Title)
		}
	})

	t.Run("an outsider is told nothing of what is restricted", func(t *testing.T) {
		links := resolve(outsider)
		for _, text := range []string{"Target page", "Retro", "Board", "The work"} {
			assert.Equal(t, thunderdome.WikiLinkRestricted, links[text].State, text)
			assert.Empty(t, links[text].Title, text)
		}
		assert.Equal(t, thunderdome.WikiLinkOK, links["Game"].State, "a game without a join code is open to anyone")
	})

	t.Run("a global admin opens everything that exists", func(t *testing.T) {
		links := resolve("")
		for _, text := range []string{"Target page", "Retro", "Board", "Game", "The work"} {
			assert.Equal(t, thunderdome.WikiLinkOK, links[text].State, text)
		}
	})

	t.Run("the broken links report lists links to what is gone", func(t *testing.T) {
		broken, err := svc.BrokenLinks(ctx, wikiID, 100)
		require.NoError(t, err)
		texts := make([]string, 0, len(broken))
		for _, b := range broken {
			assert.Equal(t, pageID, b.PageID)
			texts = append(texts, b.Text)
		}
		assert.ElementsMatch(t, []string{"Old page", "Lost retro"}, texts)

		limited, err := svc.BrokenLinks(ctx, wikiID, 1)
		require.NoError(t, err)
		assert.Len(t, limited, 1)
	})

	t.Run("the picker finds what the viewer can open", func(t *testing.T) {
		kinds := []string{thunderdome.WikiLinkItem, thunderdome.WikiLinkRetro, thunderdome.WikiLinkStoryboard, thunderdome.WikiLinkGame}
		titles := func(viewer string, search string, kinds []string) []string {
			found, err := svc.LinkTargets(ctx, viewer, kinds, search)
			require.NoError(t, err)
			out := make([]string, 0, len(found))
			for _, f := range found {
				out = append(out, f.Kind+":"+f.Title)
			}
			return out
		}
		assert.Equal(t, []string{"retro:Sprint retro"}, titles(member, "sprint", kinds))
		assert.Equal(t, []string{"storyboard:Secret board"}, titles(member, "secret", kinds))
		assert.Empty(t, titles(outsider, "secret", kinds), "a private board is not offered to who can't open it")
		assert.Empty(t, titles(outsider, "sprint", kinds))
		assert.Equal(t, []string{"game:Open game"}, titles(outsider, "open", kinds))
		assert.Equal(t, []string{"item:Linked work"}, titles(member, "lnk-1", kinds))
		assert.Equal(t, []string{"item:Linked work"}, titles(member, "linked", []string{thunderdome.WikiLinkItem}))
		assert.Empty(t, titles(member, "sprint", []string{thunderdome.WikiLinkItem}), "only the kinds asked for")
		assert.Empty(t, titles(outsider, "linked", kinds), "work items of a project that can't be opened are not offered")
		assert.Empty(t, titles(member, "", kinds))
	})

	t.Run("pages that link to a work item", func(t *testing.T) {
		found, err := svc.ItemPages(ctx, projectID, item.ID, member)
		require.NoError(t, err)
		require.Len(t, found, 1, "the address links to the item as its key would")
		assert.Equal(t, pageID, found[0].ID)
	})

	t.Run("a moved page is still linked to", func(t *testing.T) {
		parent := create("Parent", "<p>p</p>")
		require.NoError(t, svc.MovePage(ctx, wikiID, target, member, &parent, 0))
		links := resolve(member)
		assert.Equal(t, thunderdome.WikiLinkOK, links["Target page"].State)
	})
}
