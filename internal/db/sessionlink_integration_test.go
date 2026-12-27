package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sessionlink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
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
