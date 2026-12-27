package db_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sessionlink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// linkFixture is a retro of a team with a wiki page, diagram and sketchboard of the team's to link
type linkFixture struct {
	projectFixture
	d       *db.Service
	svc     *sessionlink.Service
	insert  func(query string, args ...any) string
	exec    func(query string, args ...any)
	member  string
	admin   string
	outside string
	wiki    string
	page    string
	diagram string
	board   string
	retro   thunderdome.LinkSession
}

func newLinkFixture(t *testing.T) *linkFixture {
	t.Helper()
	d := testDB(t)
	f := &linkFixture{d: d, svc: &sessionlink.Service{DB: d.DB, Logger: d.Logger}}
	f.insert = func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f.exec = func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f.projectFixture = newProjectFixture(f.insert)
	f.member, f.admin, f.outside = insertUser(t, d), insertUser(t, d), insertUser(t, d)
	f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, f.member)
	f.exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'ADMIN')`, f.team, f.admin)
	f.wiki = f.insert(`INSERT INTO thunderdome.wiki (team_id) VALUES ($1) RETURNING id`, f.team)
	f.page = f.newPage("Runbook")
	f.diagram = f.insert(`INSERT INTO thunderdome.diagram (team_id, name, data) VALUES ($1, 'Flow', '{}') RETURNING id`,
		f.team)
	f.board = f.insert(`INSERT INTO thunderdome.sketchboard (team_id, name) VALUES ($1, 'Sketch') RETURNING id`, f.team)
	f.retro = thunderdome.LinkSession{Type: thunderdome.SessionTypeRetro, ID: f.insert(
		`INSERT INTO thunderdome.retro (owner_id, name, team_id) VALUES ($1, 'Sprint 1', $2) RETURNING id`,
		f.member, f.team)}

	return f
}

func (f *linkFixture) newPage(title string) string {
	return f.insert(`INSERT INTO thunderdome.wiki_page (wiki_id, title, created_by) VALUES ($1, $2, $3) RETURNING id`, f.wiki, title,
		f.admin)
}

func (f *linkFixture) viewer(userID string) thunderdome.SessionLinkViewer {
	return thunderdome.SessionLinkViewer{UserID: userID, Kinds: thunderdome.SessionLinkKinds}
}

func (f *linkFixture) link(t *testing.T, kind string, id string) {
	t.Helper()
	require.NoError(t, f.svc.Link(context.Background(), f.retro, f.member, f.viewer(f.member), kind, id))
}

func (f *linkFixture) list(t *testing.T, viewer thunderdome.SessionLinkViewer) *thunderdome.SessionLinkList {
	t.Helper()
	list, err := f.svc.List(context.Background(), f.retro, viewer)
	require.NoError(t, err)

	return list
}

func titles(list *thunderdome.SessionLinkList) []string {
	found := make([]string, 0)
	for _, link := range list.Links {
		found = append(found, link.Title)
	}

	return found
}

func TestSessionLinks(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	f.link(t, thunderdome.SessionLinkWikiPage, f.page)
	f.link(t, thunderdome.SessionLinkDiagram, f.diagram)
	f.link(t, thunderdome.SessionLinkSketchboard, f.board)
	// linking again changes nothing
	f.link(t, thunderdome.SessionLinkWikiPage, f.page)

	t.Run("those who can open them are told of them", func(t *testing.T) {
		list := f.list(t, f.viewer(f.member))
		assert.Equal(t, []string{"Runbook", "Flow", "Sketch"}, titles(list))
		assert.Zero(t, list.Restricted)
		assert.Equal(t, "/team/"+f.team+"/wiki/"+f.page, list.Links[0].Path)
		assert.Equal(t, "/diagrams/"+f.diagram, list.Links[1].Path)
		assert.Equal(t, "/sketchboards/"+f.board, list.Links[2].Path)
		assert.Equal(t, "integration", list.Links[0].OwnerName)
	})

	t.Run("others are only told how many", func(t *testing.T) {
		list := f.list(t, f.viewer(f.outside))
		assert.Empty(t, list.Links)
		assert.Equal(t, 3, list.Restricted)
	})

	t.Run("a global admin is told of them all", func(t *testing.T) {
		assert.Len(t, f.list(t, f.viewer("")).Links, 3)
	})

	t.Run("a restricted page is only counted", func(t *testing.T) {
		f.exec(`INSERT INTO thunderdome.wiki_page_restriction (page_id, wiki_id, read_restricted) VALUES ($1, $2, TRUE)`,
			f.page, f.wiki)
		defer f.exec(`DELETE FROM thunderdome.wiki_page_restriction WHERE page_id = $1`, f.page)

		list := f.list(t, f.viewer(f.member))
		assert.Equal(t, []string{"Flow", "Sketch"}, titles(list))
		assert.Equal(t, 1, list.Restricted)
	})

	t.Run("a trashed page is hidden until restored", func(t *testing.T) {
		f.exec(`UPDATE thunderdome.wiki_page SET deleted_at = NOW() WHERE id = $1`, f.page)
		list := f.list(t, f.viewer(f.member))
		assert.Equal(t, []string{"Flow", "Sketch"}, titles(list))
		assert.Zero(t, list.Restricted)

		f.exec(`UPDATE thunderdome.wiki_page SET deleted_at = NULL WHERE id = $1`, f.page)
		assert.Len(t, f.list(t, f.viewer(f.member)).Links, 3)
	})

	t.Run("a kind the instance has off is left out", func(t *testing.T) {
		list := f.list(t, thunderdome.SessionLinkViewer{
			UserID: f.outside, Kinds: []string{thunderdome.SessionLinkWikiPage},
		})
		assert.Equal(t, 1, list.Restricted)
	})

	t.Run("a kind the session's team hides is left out", func(t *testing.T) {
		f.exec(`INSERT INTO thunderdome.department_hidden_feature (department_id, feature) VALUES ($1, 'diagrams')`, f.dept)
		defer f.exec(`DELETE FROM thunderdome.department_hidden_feature WHERE department_id = $1`, f.dept)

		assert.Equal(t, []string{"Runbook", "Sketch"}, titles(f.list(t, f.viewer(f.member))))
		assert.ErrorIs(t, f.svc.Link(ctx, f.retro, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram,
			f.diagram), thunderdome.ErrSessionLinkTarget)
	})

	t.Run("only what the person can open is linked", func(t *testing.T) {
		assert.ErrorIs(t, f.svc.Link(ctx, f.retro, f.outside, f.viewer(f.outside), thunderdome.SessionLinkSketchboard,
			f.board), thunderdome.ErrSessionLinkTarget)
		assert.ErrorIs(t, f.svc.Link(ctx, f.retro, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram,
			f.board), thunderdome.ErrSessionLinkTarget)
	})

	t.Run("a link is taken off its own session only", func(t *testing.T) {
		id := f.list(t, f.viewer(f.member)).Links[2].ID
		other := thunderdome.LinkSession{Type: thunderdome.SessionTypeRetro, ID: f.insert(
			`INSERT INTO thunderdome.retro (owner_id, name) VALUES ($1, 'Other') RETURNING id`, f.member)}
		assert.ErrorIs(t, f.svc.Unlink(ctx, other, id), thunderdome.ErrSessionLinkNotFound)

		require.NoError(t, f.svc.Unlink(ctx, f.retro, id))
		assert.Equal(t, []string{"Runbook", "Flow"}, titles(f.list(t, f.viewer(f.member))))
	})

	t.Run("a deleted item drops off", func(t *testing.T) {
		f.exec(`DELETE FROM thunderdome.diagram WHERE id = $1`, f.diagram)
		list := f.list(t, f.viewer(f.member))
		assert.Equal(t, []string{"Runbook"}, titles(list))
		assert.Zero(t, list.Restricted)
	})

	t.Run("there is a limit", func(t *testing.T) {
		for i := 1; i < thunderdome.SessionLinksMax; i++ {
			f.link(t, thunderdome.SessionLinkWikiPage, f.newPage("Page"))
		}
		assert.ErrorIs(t, f.svc.Link(ctx, f.retro, f.member, f.viewer(f.member), thunderdome.SessionLinkWikiPage,
			f.newPage("One too many")), thunderdome.ErrSessionLinkLimit)
	})
}

func TestSessionLinkTargets(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	// the member is in the organization too, whose sketchboards aren't the retro's team's
	f.exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, f.member)
	f.insert(`INSERT INTO thunderdome.sketchboard (organization_id, name) VALUES ($1, 'Architecture') RETURNING id`, f.org)

	names := func(search string, viewer thunderdome.SessionLinkViewer) []string {
		targets, err := f.svc.Targets(ctx, f.retro, viewer, search)
		require.NoError(t, err)
		found := make([]string, 0)
		for _, target := range targets {
			found = append(found, target.Title)
		}

		return found
	}

	t.Run("those of the retro's team come first", func(t *testing.T) {
		assert.Equal(t, []string{"Flow", "Runbook", "Sketch", "Architecture"}, names("", f.viewer(f.member)))
	})
	t.Run("they are searched by title", func(t *testing.T) {
		assert.Equal(t, []string{"Sketch"}, names("sket", f.viewer(f.member)))
		assert.Empty(t, names("%", f.viewer(f.member)))
	})
	t.Run("only what the person can open is offered", func(t *testing.T) {
		assert.Empty(t, names("", f.viewer(f.outside)))
	})
	t.Run("what is linked isn't offered again", func(t *testing.T) {
		f.link(t, thunderdome.SessionLinkDiagram, f.diagram)
		assert.Equal(t, []string{"Runbook", "Sketch", "Architecture"}, names("", f.viewer(f.member)))
	})
}

func TestSessionLinkFollowsMovedPage(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	wikis := &wiki.Service{DB: f.d.DB, Logger: f.d.Logger}
	f.link(t, thunderdome.SessionLinkWikiPage, f.page)
	destination, err := wikis.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)

	moved, err := wikis.TransferPage(ctx, thunderdome.WikiTransfer{
		SourceWikiID: f.wiki, PageID: f.page, DestWikiID: destination,
		DestScope: thunderdome.WikiScope{ProjectID: f.teamProject}, Move: true, UserID: f.admin, Admin: true,
	})
	require.NoError(t, err)

	list := f.list(t, f.viewer(f.member))
	require.Len(t, list.Links, 1)
	assert.Equal(t, moved, list.Links[0].TargetID)
}

func TestSessionLinkReaders(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	canRead := func(userID string) bool {
		allowed, err := f.svc.CanRead(ctx, f.retro, userID)
		require.NoError(t, err)

		return allowed
	}

	assert.True(t, canRead(f.outside), "anyone with the address of one without a join code")
	f.exec(`UPDATE thunderdome.retro SET join_code = 'secret' WHERE id = $1`, f.retro.ID)
	assert.False(t, canRead(f.outside))
	assert.True(t, canRead(f.member))
	f.exec(`INSERT INTO thunderdome.retro_user (retro_id, user_id) VALUES ($1, $2)`, f.retro.ID, f.outside)
	assert.True(t, canRead(f.outside), "once joined")
}

func TestStoryboardLinks(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	storyboard := thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: f.insert(
		`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'Release') RETURNING id`, f.member)}
	// a storyboard of no team lists what belongs to its project first
	f.exec(`INSERT INTO thunderdome.project_storyboard (project_id, storyboard_id) VALUES ($1, $2)`,
		f.teamProject, storyboard.ID)
	f.insert(`INSERT INTO thunderdome.diagram (project_id, name, data) VALUES ($1, 'Release plan', '{}') RETURNING id`,
		f.teamProject)

	targets, err := f.svc.Targets(ctx, storyboard, f.viewer(f.member), "")
	require.NoError(t, err)
	require.NotEmpty(t, targets)
	assert.Equal(t, "Release plan", targets[0].Title)
	assert.True(t, targets[0].Near)
	assert.False(t, targets[1].Near)

	require.NoError(t, f.svc.Link(ctx, storyboard, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram,
		targets[0].ID))
	list, err := f.svc.List(ctx, storyboard, f.viewer(f.member))
	require.NoError(t, err)
	assert.Equal(t, []string{"Release plan"}, titles(list))
	assert.Equal(t, "/projects/"+f.teamProject+"/diagrams/"+targets[0].ID, list.Links[0].Path)
	assert.Empty(t, f.list(t, f.viewer(f.member)).Links, "nothing of it is on the retro")

	allowed, err := f.svc.CanRead(ctx, storyboard, f.outside)
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestStoryLinks(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	games := &poker.Service{DB: f.d.DB, Logger: f.d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	boards := &storyboard.Service{DB: f.d.DB, Logger: f.d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	newGame := func() string {
		id := f.insert(`INSERT INTO thunderdome.poker (name, team_id, owner_id, estimation_scale_id)
			VALUES ('Refine', $1, $2, (SELECT id FROM thunderdome.estimation_scale LIMIT 1)) RETURNING id`,
			f.team, f.member)
		f.exec(`INSERT INTO thunderdome.poker_facilitator (poker_id, user_id) VALUES ($1, $2)`, id, f.member)

		return id
	}
	of := func(gameID string, storyID string) thunderdome.LinkSession {
		return thunderdome.LinkSession{Type: thunderdome.SessionTypePoker, ID: gameID, StoryID: storyID}
	}
	newStory := func(gameID string) thunderdome.LinkSession {
		stories, err := games.CreateStory(gameID, "story", "Story", "", "", "", "", 1)
		require.NoError(t, err)

		return of(gameID, stories[len(stories)-1].ID)
	}
	list := func(story thunderdome.LinkSession, userID string) *thunderdome.SessionLinkList {
		found, err := f.svc.List(ctx, story, f.viewer(userID))
		require.NoError(t, err)

		return found
	}
	// a work item with a page, a diagram and a board of its project's on it
	item := f.insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
		VALUES ($1, 'INT-1', 'Sign in',
			(SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL LIMIT 1),
			(SELECT id FROM thunderdome.item_status LIMIT 1), 'a0') RETURNING id`, f.teamProject)
	spec := f.newPage("Spec")
	f.exec(`INSERT INTO thunderdome.wiki_page_item_link (page_id, item_id) VALUES ($1, $2)`, spec, item)
	linking := f.newPage("Notes")
	f.exec(`UPDATE thunderdome.wiki_page SET body_html = $2 WHERE id = $1`, linking,
		`<a href="/projects/`+f.teamProject+`/items/`+item+`">it</a>`)
	wires := f.insert(`INSERT INTO thunderdome.diagram (project_id, name, data) VALUES ($1, 'Wires', '{}') RETURNING id`,
		f.teamProject)
	f.exec(`INSERT INTO thunderdome.diagram_item_link (diagram_id, item_id) VALUES ($1, $2)`, wires, item)
	mockup := f.insert(`INSERT INTO thunderdome.sketchboard (project_id, name) VALUES ($1, 'Mockup') RETURNING id`,
		f.teamProject)
	f.exec(`INSERT INTO thunderdome.sketchboard_item_link (sketchboard_id, item_id) VALUES ($1, $2)`, mockup, item)

	t.Run("they are on one story", func(t *testing.T) {
		gameID := newGame()
		story, other := newStory(gameID), newStory(gameID)
		require.NoError(t, f.svc.Link(ctx, story, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram,
			f.diagram))

		assert.Equal(t, []string{"Flow"}, titles(list(story, f.member)))
		assert.Equal(t, 1, list(story, f.outside).Restricted)
		assert.Empty(t, list(other, f.member).Links)
		_, err := f.svc.List(ctx, of(newGame(), story.StoryID), f.viewer(f.member))
		assert.ErrorIs(t, err, thunderdome.ErrSessionLinkNotFound, "a story of another game")
		targets, err := f.svc.Targets(ctx, story, f.viewer(f.member), "")
		require.NoError(t, err)
		assert.NotEmpty(t, targets)
		allowed, err := f.svc.CanRead(ctx, story, f.outside)
		require.NoError(t, err)
		assert.True(t, allowed)

		copied, err := games.CopyGame(ctx, gameID, f.member, "Again", true)
		require.NoError(t, err)
		assert.Equal(t, []string{"Flow"}, titles(list(of(copied.ID, copied.Stories[0].ID), f.member)))
		assert.Empty(t, list(of(copied.ID, copied.Stories[1].ID), f.member).Links)
	})

	t.Run("a story shows what is on its work item, read only", func(t *testing.T) {
		story := newStory(newGame())
		f.exec(`INSERT INTO thunderdome.poker_story_item (story_id, item_id) VALUES ($1, $2)`, story.StoryID, item)

		found := list(story, f.member)
		assert.Equal(t, []string{"Mockup", "Notes", "Spec", "Wires"}, titles(found))
		for _, link := range found.Links {
			assert.Empty(t, link.ID, link.Title)
		}
		// the page that only links to the item is searched for those who can read it alone, so isn't counted
		assert.Equal(t, 3, list(story, f.outside).Restricted)

		// linked itself as well, it is listed once, and can be unlinked
		require.NoError(t, f.svc.Link(ctx, story, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram, wires))
		found = list(story, f.member)
		assert.Equal(t, []string{"Wires", "Mockup", "Notes", "Spec"}, titles(found))
		assert.NotEmpty(t, found.Links[0].ID)
		assert.Equal(t, 3, list(story, f.outside).Restricted)
	})

	t.Run("a story taken from a storyboard is linked to the work item of that one", func(t *testing.T) {
		board := f.insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'map') RETURNING id`, f.member)
		goal := f.insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'g', 'a0') RETURNING id`, board)
		column := f.insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'c', 'a0') RETURNING id`, board, goal)
		card := f.insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name,
			display_order) VALUES ($1, $2, $3, 'Sign in', 'a0') RETURNING id`, board, goal, column)
		f.exec(`INSERT INTO thunderdome.session_work_item (item_id, storyboard_story_id) VALUES ($1, $2)`, item, card)

		sent := newGame()
		_, err := boards.AddStoriesToGame(ctx, board, sent, []string{card}, "")
		require.NoError(t, err)
		assert.Len(t, list(of(sent, games.GetStories(sent, "")[0].ID), f.member).Links, 4)

		imported := newGame()
		stories, err := games.CreateStoryboardStory(ctx, imported, card, f.member, "Sign in", "Story", "", "", "", "", 0)
		require.NoError(t, err)
		assert.Len(t, list(of(imported, stories[0].ID), f.member).Links, 4)

		// someone who can't open the project doesn't get the link
		stories, err = games.CreateStoryboardStory(ctx, imported, card, f.outside, "Again", "Story", "", "", "", "", 0)
		require.NoError(t, err)
		require.Len(t, stories, 2)
		assert.Empty(t, list(of(imported, stories[1].ID), f.member).Links)
	})
}

func TestSessionLinkingPages(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	wikis := &wiki.Service{DB: f.d.DB, Logger: f.d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	game := f.insert(`INSERT INTO thunderdome.poker (name, team_id) VALUES ('Refine', $1) RETURNING id`, f.team)
	story := f.insert(`INSERT INTO thunderdome.poker_story (poker_id, name, position) VALUES ($1, 's', 0) RETURNING id`,
		game)
	wholeGame := thunderdome.LinkSession{Type: thunderdome.SessionTypePoker, ID: game}
	body := `<p><a href="/retro/` + f.retro.ID + `">retro</a> <a href="https://td.example/battle/` + game +
		`">game</a></p>`
	page, err := wikis.CreatePage(ctx, f.wiki, f.admin, nil,
		thunderdome.WikiPageInput{Title: "Notes", BodyHTML: body})
	require.NoError(t, err)
	list := func(session thunderdome.LinkSession, userID string) *thunderdome.SessionLinkList {
		found, err := f.svc.List(ctx, session, f.viewer(userID))
		require.NoError(t, err)

		return found
	}

	found := list(f.retro, f.member)
	assert.Equal(t, []string{"Notes"}, titles(found))
	assert.Empty(t, found.Links[0].ID, "it can't be unlinked")
	assert.Equal(t, 1, list(f.retro, f.outside).Restricted)

	t.Run("a game lists it as a whole, not on a story", func(t *testing.T) {
		assert.Equal(t, []string{"Notes"}, titles(list(wholeGame, f.member)))
		assert.Empty(t, list(thunderdome.LinkSession{Type: thunderdome.SessionTypePoker, ID: game, StoryID: story},
			f.member).Links)
	})

	t.Run("linked as well, it is listed once", func(t *testing.T) {
		f.link(t, thunderdome.SessionLinkWikiPage, page)
		found := list(f.retro, f.member)
		assert.Equal(t, []string{"Notes"}, titles(found))
		assert.NotEmpty(t, found.Links[0].ID)
		require.NoError(t, f.svc.Unlink(ctx, f.retro, found.Links[0].ID))
	})

	t.Run("until the page no longer links", func(t *testing.T) {
		require.NoError(t, wikis.UpdatePage(ctx, f.wiki, page, f.admin, 1,
			thunderdome.WikiPageInput{Title: "Notes", BodyHTML: "<p>gone</p>"}))
		assert.Empty(t, list(f.retro, f.member).Links)
		assert.Empty(t, list(wholeGame, f.member).Links)
	})
}

func TestLinkUses(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	board := f.insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'Map') RETURNING id`, f.member)
	game := f.insert(`INSERT INTO thunderdome.poker (name, team_id) VALUES ('Refine', $1) RETURNING id`, f.team)
	story := f.insert(`INSERT INTO thunderdome.poker_story (poker_id, name, position) VALUES ($1, 'Sign in', 0)
		RETURNING id`, game)
	f.link(t, thunderdome.SessionLinkDiagram, f.diagram)
	f.exec(`INSERT INTO thunderdome.session_link (storyboard_id, diagram_id) VALUES ($1, $2)`, board, f.diagram)
	f.exec(`INSERT INTO thunderdome.session_link (poker_story_id, diagram_id) VALUES ($1, $2)`, story, f.diagram)
	uses := func(userID string) []string {
		found, err := f.svc.Uses(ctx, f.viewer(userID), thunderdome.SessionLinkDiagram, f.diagram)
		require.NoError(t, err)
		named := make([]string, 0, len(found))
		for _, use := range found {
			named = append(named, strings.TrimSuffix(use.Name+" "+use.StoryName, " ")+" "+use.Path)
		}

		return named
	}

	assert.Equal(t, []string{"Map /storyboard/" + board, "Refine Sign in /battle/" + game,
		"Sprint 1 /retro/" + f.retro.ID}, uses(f.member))
	assert.Len(t, uses(""), 3, "a global admin")
	// the team's admin administers above its sessions, and the storyboard is another's without a team
	assert.Equal(t, []string{"Refine Sign in /battle/" + game, "Sprint 1 /retro/" + f.retro.ID}, uses(f.admin))

	// someone who joined the storyboard is told of it once they can open the diagram
	f.exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, board, f.admin)
	assert.Len(t, uses(f.admin), 3)

	_, err := f.svc.Uses(ctx, f.viewer(f.outside), thunderdome.SessionLinkDiagram, f.diagram)
	assert.ErrorIs(t, err, thunderdome.ErrSessionLinkNotFound, "what they can't open")
}

func TestSessionLinksHiddenByOwner(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	// a retro of no team, so only the owner of what is linked can hide it
	retro := thunderdome.LinkSession{Type: thunderdome.SessionTypeRetro, ID: f.insert(
		`INSERT INTO thunderdome.retro (owner_id, name) VALUES ($1, 'mine') RETURNING id`, f.member)}
	require.NoError(t, f.svc.Link(ctx, retro, f.member, f.viewer(f.member), thunderdome.SessionLinkDiagram, f.diagram))
	f.exec(`INSERT INTO thunderdome.team_hidden_feature (team_id, feature) VALUES ($1, $2)`,
		f.team, thunderdome.ScopeFeatureDiagrams)

	list, err := f.svc.List(ctx, retro, f.viewer(f.member))
	require.NoError(t, err)
	assert.Empty(t, list.Links)
	assert.Zero(t, list.Restricted)
	targets, err := f.svc.Targets(ctx, retro, f.viewer(f.member), "Flow")
	require.NoError(t, err)
	assert.Empty(t, targets)
	_, err = f.svc.Uses(ctx, f.viewer(f.member), thunderdome.SessionLinkDiagram, f.diagram)
	assert.ErrorIs(t, err, thunderdome.ErrSessionLinkNotFound)

	f.exec(`DELETE FROM thunderdome.team_hidden_feature WHERE team_id = $1`, f.team)
	list, err = f.svc.List(ctx, retro, f.viewer(f.member))
	require.NoError(t, err)
	assert.Equal(t, []string{"Flow"}, titles(list), "the link was kept")
}

func TestStoryboardStoryLinks(t *testing.T) {
	f := newLinkFixture(t)
	ctx := context.Background()
	policy := bluemonday.UGCPolicy()
	games := &poker.Service{DB: f.d.DB, Logger: f.d.Logger, HTMLSanitizerPolicy: policy}
	boards := &storyboard.Service{DB: f.d.DB, Logger: f.d.Logger, HTMLSanitizerPolicy: policy}

	newBoard := func() (string, string, string) {
		id := f.insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'Map') RETURNING id`, f.member)
		goal := f.insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'g', 'a0') RETURNING id`, id)
		column := f.insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'c', 'a0') RETURNING id`, id, goal)

		return id, goal, column
	}
	board, goal, column := newBoard()
	order := 0
	newStory := func(name string) thunderdome.LinkSession {
		order++
		id := f.insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, name,
			display_order, author_id) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			board, goal, column, name, fmt.Sprintf("a%d", order), f.member)

		return thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: board, StoryID: id}
	}
	link := func(session thunderdome.LinkSession, kind string, id string) {
		require.NoError(t, f.svc.Link(ctx, session, f.member, f.viewer(f.member), kind, id))
	}
	list := func(session thunderdome.LinkSession, userID string) *thunderdome.SessionLinkList {
		found, err := f.svc.List(ctx, session, f.viewer(userID))
		require.NoError(t, err)

		return found
	}
	counts := func(userID string) map[string]int {
		found, err := f.svc.StoryCounts(ctx, board, userID, f.viewer(userID))
		require.NoError(t, err)

		return found
	}

	story, other := newStory("Sign in"), newStory("Sign out")
	link(story, thunderdome.SessionLinkDiagram, f.diagram)

	t.Run("they are on one story, not the storyboard", func(t *testing.T) {
		assert.Equal(t, []string{"Flow"}, titles(list(story, f.member)))
		assert.Equal(t, 1, list(story, f.outside).Restricted)
		assert.Empty(t, list(other, f.member).Links)
		assert.Empty(t, list(thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: board}, f.member).Links)

		elsewhere, _, _ := newBoard()
		_, err := f.svc.List(ctx, thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: elsewhere,
			StoryID: story.StoryID}, f.viewer(f.member))
		assert.ErrorIs(t, err, thunderdome.ErrSessionLinkNotFound, "a story of another storyboard")

		targets, err := f.svc.Targets(ctx, story, f.viewer(f.member), "")
		require.NoError(t, err)
		require.Len(t, targets, 2, "what is linked isn't offered again")
	})

	// a work item with a page on it, which a third story is of
	item := f.insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
		VALUES ($1, 'INT-1', 'Sign in',
			(SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL LIMIT 1),
			(SELECT id FROM thunderdome.item_status LIMIT 1), 'a0') RETURNING id`, f.teamProject)
	spec := f.newPage("Spec")
	f.exec(`INSERT INTO thunderdome.wiki_page_item_link (page_id, item_id) VALUES ($1, $2)`, spec, item)
	ofItem := newStory("Register")
	f.exec(`INSERT INTO thunderdome.session_work_item (item_id, storyboard_story_id) VALUES ($1, $2)`, item,
		ofItem.StoryID)

	t.Run("a story shows what is on its work item, read only", func(t *testing.T) {
		found := list(ofItem, f.member)
		assert.Equal(t, []string{"Spec"}, titles(found))
		assert.Empty(t, found.Links[0].ID)
		assert.Equal(t, 1, list(ofItem, f.outside).Restricted)
	})

	t.Run("each story with links is counted, those the viewer can't open too", func(t *testing.T) {
		want := map[string]int{story.StoryID: 1, ofItem.StoryID: 1}
		assert.Equal(t, want, counts(f.member))
		assert.Equal(t, want, counts(f.outside))

		found, err := f.svc.StoryCounts(ctx, board, f.member, thunderdome.SessionLinkViewer{
			UserID: f.member, Kinds: []string{thunderdome.SessionLinkWikiPage},
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]int{ofItem.StoryID: 1}, found, "a kind the instance has off")
	})

	t.Run("a hidden story tells only its author of them", func(t *testing.T) {
		f.exec(`UPDATE thunderdome.storyboard_story SET hidden = TRUE WHERE id = $1`, story.StoryID)
		defer f.exec(`UPDATE thunderdome.storyboard_story SET hidden = FALSE WHERE id = $1`, story.StoryID)

		assert.Contains(t, counts(f.member), story.StoryID)
		assert.NotContains(t, counts(f.admin), story.StoryID)
		uses, err := f.svc.Uses(ctx, f.viewer(""), thunderdome.SessionLinkDiagram, f.diagram)
		require.NoError(t, err)
		assert.Empty(t, uses)
	})

	t.Run("where something is used names the story", func(t *testing.T) {
		uses, err := f.svc.Uses(ctx, f.viewer(f.member), thunderdome.SessionLinkDiagram, f.diagram)
		require.NoError(t, err)
		require.Len(t, uses, 1)
		assert.Equal(t, thunderdome.SessionLinkUse{
			Type: thunderdome.SessionTypeStoryboard, ID: board, Name: "Map", StoryID: story.StoryID,
			StoryName: "Sign in", Path: "/storyboard/" + board + "?story=" + story.StoryID,
		}, *uses[0])
	})

	of := func(boardID string, storyID string) thunderdome.LinkSession {
		return thunderdome.LinkSession{Type: thunderdome.SessionTypeStoryboard, ID: boardID, StoryID: storyID}
	}
	storyNamed := func(boardID string, name string) thunderdome.LinkSession {
		return of(boardID, f.insert(`SELECT id FROM thunderdome.storyboard_story WHERE storyboard_id = $1 AND name = $2`,
			boardID, name))
	}

	t.Run("a duplicate of the storyboard has them", func(t *testing.T) {
		copied, err := boards.DuplicateStoryboard(ctx, board, f.member, "Again", "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Flow"}, titles(list(storyNamed(copied.ID, "Sign in"), f.member)))
		assert.Empty(t, list(storyNamed(copied.ID, "Sign out"), f.member).Links)
	})

	t.Run("copied and moved stories keep them", func(t *testing.T) {
		target, targetGoal, targetColumn := newBoard()
		_, err := boards.TransferStoryboardStories(ctx, board, target, targetGoal, targetColumn,
			[]string{story.StoryID}, false, f.member)
		require.NoError(t, err)
		assert.Equal(t, []string{"Flow"}, titles(list(storyNamed(target, "Sign in"), f.member)))
		assert.Equal(t, []string{"Flow"}, titles(list(story, f.member)))

		moved, movedGoal, movedColumn := newBoard()
		_, err = boards.TransferStoryboardStories(ctx, board, moved, movedGoal, movedColumn,
			[]string{story.StoryID}, true, f.member)
		require.NoError(t, err)
		story = of(moved, story.StoryID)
		assert.Equal(t, []string{"Flow"}, titles(list(story, f.member)))
	})

	t.Run("a story sent to a game takes them", func(t *testing.T) {
		newGame := func() string {
			return f.insert(`INSERT INTO thunderdome.poker (name, team_id, owner_id, estimation_scale_id)
				VALUES ('Refine', $1, $2, (SELECT id FROM thunderdome.estimation_scale LIMIT 1)) RETURNING id`,
				f.team, f.member)
		}
		of := func(gameID string, storyID string) thunderdome.LinkSession {
			return thunderdome.LinkSession{Type: thunderdome.SessionTypePoker, ID: gameID, StoryID: storyID}
		}

		sent := newGame()
		_, err := boards.AddStoriesToGame(ctx, story.ID, sent, []string{story.StoryID}, "")
		require.NoError(t, err)
		assert.Equal(t, []string{"Flow"}, titles(list(of(sent, games.GetStories(sent, "")[0].ID), f.member)))

		imported := newGame()
		stories, err := games.CreateStoryboardStory(ctx, imported, story.StoryID, f.member, "Sign in", "Story", "", "",
			"", "", 0)
		require.NoError(t, err)
		assert.Equal(t, []string{"Flow"}, titles(list(of(imported, stories[0].ID), f.member)))

		// those who take part in the storyboard without having joined it, and global admins, get them too
		facilitator, admin, stranger := insertUser(t, f.d), insertUser(t, f.d), insertUser(t, f.d)
		f.exec(`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`, story.ID,
			facilitator)
		f.exec(`UPDATE thunderdome.users SET type = 'ADMIN' WHERE id = $1`, admin)
		for userID, want := range map[string]int{facilitator: 1, admin: 1, stranger: 0} {
			game := newGame()
			stories, err := games.CreateStoryboardStory(ctx, game, story.StoryID, userID, "Sign in", "Story", "", "",
				"", "", 0)
			require.NoError(t, err)
			assert.Len(t, list(of(game, stories[0].ID), f.member).Links, want)
		}
	})
}
