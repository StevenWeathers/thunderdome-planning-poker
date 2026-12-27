package db_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagrams(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	newProject := func(key string) string {
		return insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
			VALUES ($1, $1, $2) RETURNING id`, key, f.team)
	}
	projectID, otherID := newProject("ONE"), newProject("TWO")
	userID := insertUser(t, d)
	drawing := thunderdome.DiagramData{
		Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "queue", W: 10, H: 10, Text: "jobs", Color: "blue"}},
		Edges: []thunderdome.DiagramEdge{},
	}

	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, userID, "Flow", drawing)
	require.NoError(t, err)
	assert.Equal(t, drawing, created.Data)
	assert.Equal(t, 1, created.Revision)

	t.Run("is only reached through its own project", func(t *testing.T) {
		_, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
		_, err = diagrams.UpdateDiagram(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, userID, "Taken", drawing, 1)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
		_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, userID, "", 1)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
		assert.ErrorIs(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID), thunderdome.ErrDiagramNotFound)
		list, err := diagrams.ListDiagrams(ctx, thunderdome.DiagramScope{ProjectID: otherID}, "00000000-0000-0000-0000-000000000000")
		require.NoError(t, err)
		assert.Empty(t, list)
	})

	t.Run("a published version does not change", func(t *testing.T) {
		version, err := diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "first", 1)
		require.NoError(t, err)
		assert.Equal(t, 1, version)

		saved, err := diagrams.UpdateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "Renamed",
			thunderdome.DiagramData{}, 1)
		require.NoError(t, err)
		assert.Equal(t, 2, saved.Revision)
		assert.Equal(t, 1, saved.Version)

		kept, err := diagrams.GetDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, 1)
		require.NoError(t, err)
		assert.Equal(t, "Flow", kept.Name)
		assert.Equal(t, &drawing, kept.Data)

		version, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "", 2)
		require.NoError(t, err)
		assert.Equal(t, 2, version)
		versions, err := diagrams.ListDiagramVersions(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		require.Len(t, versions, 2)
		assert.Equal(t, 2, versions[0].Version)

		_, err = diagrams.GetDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, 3)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)
	})

	t.Run("a save or publish from an old revision is refused", func(t *testing.T) {
		_, err := diagrams.UpdateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "Late", drawing, 1)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramChanged)
		_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "", 1)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramChanged)
	})

	t.Run("changes made at once each build on the last", func(t *testing.T) {
		before, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		var wg sync.WaitGroup
		for _, id := range []string{"x", "y", "z"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := diagrams.ApplyDiagramOps(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, []thunderdome.DiagramOp{{
					Op:   thunderdome.DiagramOpAdd,
					Node: &thunderdome.DiagramNode{ID: id, Type: "card", W: 10, H: 10, Color: "default", Step: 1},
				}})
				assert.NoError(t, err)
			}()
		}
		wg.Wait()

		after, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		assert.Equal(t, before.Revision+3, after.Revision)
		assert.Len(t, after.Data.Nodes, len(before.Data.Nodes)+3)
		_, err = diagrams.ApplyDiagramOps(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, userID,
			[]thunderdome.DiagramOp{{Op: thunderdome.DiagramOpRemove, ID: "x"}})
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
	})

	t.Run("is found on a work item when attached or a shape is linked", func(t *testing.T) {
		newItem := func(project string, key string) string {
			return insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
				VALUES ($1, $2::varchar, 'item',
					(SELECT id FROM thunderdome.item_type WHERE organization_id IS NULL LIMIT 1),
					(SELECT id FROM thunderdome.item_status LIMIT 1),
					$2::text) RETURNING id`, project, key)
		}
		item, elsewhere := newItem(projectID, "ONE-1"), newItem(otherID, "TWO-1")
		linked, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, userID, "Linked", thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "card", W: 10, H: 10, Color: "default",
				Link: &thunderdome.DiagramLink{Type: "workItem", ID: item, Label: "ONE-1"}}},
			Edges: []thunderdome.DiagramEdge{},
		})
		require.NoError(t, err)

		require.NoError(t, diagrams.AttachDiagram(ctx, projectID, item, created.ID, userID))
		require.NoError(t, diagrams.AttachDiagram(ctx, projectID, item, created.ID, userID), "again")
		found, err := diagrams.ListItemDiagrams(ctx, projectID, item)
		require.NoError(t, err)
		require.Len(t, found, 2)
		assert.Equal(t, linked.ID, found[0].ID)
		assert.Equal(t, []bool{false, true}, []bool{found[0].Attached, found[0].OnShape})
		assert.True(t, found[1].Attached)

		// neither the item nor the diagram of another project can be put together with one of this
		assert.ErrorIs(t, diagrams.AttachDiagram(ctx, projectID, elsewhere, created.ID, userID),
			thunderdome.ErrDiagramNotFound)
		assert.ErrorIs(t, diagrams.AttachDiagram(ctx, otherID, elsewhere, created.ID, userID),
			thunderdome.ErrDiagramNotFound)
		assert.ErrorIs(t, diagrams.DetachDiagram(ctx, otherID, item, created.ID), thunderdome.ErrDiagramNotFound)
		none, err := diagrams.ListItemDiagrams(ctx, otherID, item)
		require.NoError(t, err)
		assert.Empty(t, none)

		require.NoError(t, diagrams.DetachDiagram(ctx, projectID, item, created.ID))
		found, err = diagrams.ListItemDiagrams(ctx, projectID, item)
		require.NoError(t, err)
		require.Len(t, found, 1)

		wikis := &wiki.Service{DB: d.DB, Logger: d.Logger}
		wikiID, err := wikis.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: projectID})
		require.NoError(t, err)
		offered, err := wikis.Diagrams(ctx, wikiID, "")
		require.NoError(t, err)
		require.Len(t, offered, 2, "only the wiki's own project")
		assert.Equal(t, []int{2, 0}, []int{offered[0].Version + offered[1].Version, 0})
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
			VALUES ($1, 'diagrams')`, projectID)
		require.NoError(t, err)
		offered, err = wikis.Diagrams(ctx, wikiID, "")
		require.NoError(t, err)
		assert.Empty(t, offered)
	})

	t.Run("goes with its versions when deleted", func(t *testing.T) {
		require.NoError(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID))
		_, err := diagrams.GetDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, 1)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)
		assert.ErrorIs(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, uuid.NewString()), thunderdome.ErrDiagramNotFound)
	})
}
