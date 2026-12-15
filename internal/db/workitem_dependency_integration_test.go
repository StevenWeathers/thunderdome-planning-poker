package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWorkItemDependencyGraph(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })

	// one user works in both projects, the other only in the team's
	both := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	one := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	for _, join := range [][2]string{{both.UserID, f.team}, {both.UserID, f.soloTeam}, {one.UserID, f.team}} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
			join[1], join[0])
		require.NoError(t, err)
	}

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	doneStatus := findLookup(lookups.Statuses, "done").ID
	create := func(projectID string, title string, hours float64) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: findLookup(lookups.Types, "story").ID, OriginalEstimateHours: hours,
			Labels: []string{"api"},
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, both.UserID, in)
		require.NoError(t, err)

		return item
	}
	blocks := func(blocker, blocked *thunderdome.Item) {
		require.NoError(t, items.AddItemRelation(ctx, blocker.ProjectID, blocker.ID, both,
			thunderdome.ItemRelationBlocks, blocked.ID))
	}
	graph := func(projectID string, kind string, id string, viewer thunderdome.ItemViewer) *thunderdome.DependencyGraph {
		found, err := items.GetDependencyGraph(ctx, projectID, thunderdome.DependencyScope{Kind: kind, ID: id}, viewer)
		require.NoError(t, err)

		return found
	}
	keys := func(g *thunderdome.DependencyGraph, ids []string) []string {
		byID := map[string]string{}
		for _, node := range g.Nodes {
			byID[node.ID] = node.ItemKey
		}
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			out = append(out, byID[id])
		}

		return out
	}
	node := func(g *thunderdome.DependencyGraph, item *thunderdome.Item) *thunderdome.DependencyNode {
		for _, found := range g.Nodes {
			if found.ID == item.ID {
				return found
			}
		}

		return nil
	}

	// design -> build -> ship, with far (another project) blocking build, and a loner nobody links
	design := create(f.teamProject, "design", 4)
	build := create(f.teamProject, "build", 8)
	ship := create(f.teamProject, "ship", 0)
	far := create(f.soloProject, "far", 2)
	loner := create(f.teamProject, "loner", 1)
	blocks(design, build)
	blocks(build, ship)
	blocks(far, build)

	t.Run("draws the chains of a project across projects", func(t *testing.T) {
		g := graph(f.teamProject, thunderdome.DependencyScopeProject, "", both)
		assert.Len(t, g.Nodes, 4)
		assert.Len(t, g.Edges, 3)
		assert.Nil(t, node(g, loner), "an item without links is left out")
		assert.Equal(t, []string{design.ItemKey, build.ItemKey, ship.ItemKey}, keys(g, g.CriticalPath))
		assert.InDelta(t, 12.0, g.CriticalPathHours, 0.001)
		assert.Equal(t, 1, g.CriticalPathUnestimated)
		assert.Equal(t, 2, node(g, design).BlocksCount)
		assert.ElementsMatch(t, []string{design.ID, far.ID}, node(g, build).BlockedBy)
		assert.Equal(t, "story", node(g, build).Type)
		assert.Equal(t, []string{"api"}, node(g, build).Labels)
		assert.False(t, node(g, build).Restricted)
		assert.Empty(t, g.Cycles)
	})

	t.Run("shows what the viewer can't open as a placeholder", func(t *testing.T) {
		g := graph(f.teamProject, thunderdome.DependencyScopeProject, "", one)
		hidden := node(g, far)
		require.NotNil(t, hidden)
		assert.True(t, hidden.Restricted)
		assert.Equal(t, far.ItemKey, hidden.ItemKey)
		assert.Empty(t, hidden.Title)
		assert.Zero(t, hidden.EstimateHours)
		assert.Len(t, g.Edges, 3, "the chain still runs through it")
	})

	t.Run("a single item brings its whole chain", func(t *testing.T) {
		g := graph(f.soloProject, thunderdome.DependencyScopeItem, far.ID, both)
		assert.Len(t, g.Nodes, 4)
		alone := graph(f.teamProject, thunderdome.DependencyScopeItem, loner.ID, both)
		assert.Len(t, alone.Nodes, 1)
		assert.Empty(t, alone.CriticalPath)
	})

	t.Run("a release and a sprint start from their items", func(t *testing.T) {
		release := insertID(t, d, `INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, 'r1') RETURNING id`,
			f.teamProject)
		sprint := insertID(t, d, `INSERT INTO thunderdome.project_sprint (project_id, name) VALUES ($1, 's1') RETURNING id`,
			f.teamProject)
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET release_id = $2, sprint_id = $3 WHERE id = $1`,
			ship.ID, release, sprint)
		require.NoError(t, err)

		for kind, id := range map[string]string{
			thunderdome.DependencyScopeRelease: release, thunderdome.DependencyScopeSprint: sprint,
		} {
			g := graph(f.teamProject, kind, id, both)
			assert.Len(t, g.Nodes, 4, kind)
		}

		_, err = items.GetDependencyGraph(ctx, f.soloProject,
			thunderdome.DependencyScope{Kind: thunderdome.DependencyScopeRelease, ID: release}, both)
		assert.ErrorIs(t, err, thunderdome.ErrDependencyScopeInvalid, "another project's release")
		_, err = items.GetDependencyGraph(ctx, f.teamProject,
			thunderdome.DependencyScope{Kind: "team"}, both)
		assert.ErrorIs(t, err, thunderdome.ErrDependencyScopeInvalid)
	})

	t.Run("names what blocks a blocked item", func(t *testing.T) {
		blockers, err := items.ListItemBlockers(ctx, f.teamProject, both)
		require.NoError(t, err)
		require.Len(t, blockers[build.ID], 2)
		assert.Len(t, blockers[ship.ID], 1)
		assert.Equal(t, build.ItemKey, blockers[ship.ID][0].ItemKey)
		assert.Equal(t, "build", blockers[ship.ID][0].Title)
		assert.Empty(t, blockers[design.ID])

		hidden, err := items.ListItemBlockers(ctx, f.teamProject, one)
		require.NoError(t, err)
		var restricted int
		for _, blocker := range hidden[build.ID] {
			if blocker.Restricted {
				restricted++
				assert.Equal(t, far.ItemKey, blocker.ItemKey)
				assert.Empty(t, blocker.Title)
			}
		}
		assert.Equal(t, 1, restricted)
	})

	t.Run("finished work no longer blocks", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET status_id = $2 WHERE id = $1`, design.ID, doneStatus)
		require.NoError(t, err)
		g := graph(f.teamProject, thunderdome.DependencyScopeProject, "", both)
		assert.True(t, node(g, design).Done)
		assert.Equal(t, []string{far.ID}, node(g, build).BlockedBy)
		assert.Equal(t, []string{far.ItemKey, build.ItemKey, ship.ItemKey}, keys(g, g.CriticalPath))
	})

	t.Run("reports cycles", func(t *testing.T) {
		a := create(f.teamProject, "cycle a", 0)
		b := create(f.teamProject, "cycle b", 0)
		c := create(f.teamProject, "cycle c", 0)
		// two items have one link, so a cycle takes three
		blocks(a, b)
		blocks(b, c)
		blocks(c, a)
		g := graph(f.teamProject, thunderdome.DependencyScopeItem, a.ID, both)
		require.Len(t, g.Cycles, 1)
		assert.Len(t, g.Cycles[0], 3)
		assert.True(t, node(g, a).InCycle)
		assert.Empty(t, g.CriticalPath)
	})
}
