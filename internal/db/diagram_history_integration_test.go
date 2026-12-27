package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramHistoryAndLabels(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	newProject := func(key string) string {
		return insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
			VALUES ($1, $1, $2) RETURNING id`, key, f.team)
	}
	projectID, otherID := newProject("HIS"), newProject("OTH")
	userID, anotherID := insertUser(t, d), insert(`INSERT INTO thunderdome.users (name, email, type)
		VALUES ('second', 'second@example.com', 'REGISTERED') RETURNING id`)

	node := func(id string) thunderdome.DiagramNode {
		return thunderdome.DiagramNode{ID: id, Type: "card", W: 10, H: 10, Color: "default", Text: id}
	}
	add := func(t *testing.T, diagramID string, by string, id string) {
		n := node(id)
		_, err := diagrams.ApplyDiagramOps(ctx, thunderdome.DiagramScope{ProjectID: projectID}, diagramID, by,
			[]thunderdome.DiagramOp{{Op: thunderdome.DiagramOpAdd, Node: &n}})
		require.NoError(t, err)
	}
	history := func(t *testing.T, diagramID string) []*thunderdome.DiagramHistoryEntry {
		entries, err := diagrams.ListDiagramHistory(ctx, thunderdome.DiagramScope{ProjectID: projectID}, diagramID)
		require.NoError(t, err)

		return entries
	}

	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, userID, "Flow", thunderdome.DiagramData{})
	require.NoError(t, err)

	t.Run("one person's changes close together are one entry, another's their own", func(t *testing.T) {
		add(t, created.ID, userID, "a")
		add(t, created.ID, userID, "b")
		add(t, created.ID, anotherID, "c")

		entries := history(t, created.ID)
		require.Len(t, entries, 3)
		assert.Equal(t, thunderdome.DiagramChanges{Added: 1}, entries[0].Changes)
		assert.Equal(t, "second", entries[0].CreatedBy)
		assert.Equal(t, thunderdome.DiagramChanges{Added: 2}, entries[1].Changes)
		assert.Equal(t, thunderdome.DiagramHistoryCreated, entries[2].Kind)
	})

	t.Run("a removal keeps what was there before it", func(t *testing.T) {
		add(t, created.ID, userID, "d")
		_, err := diagrams.ApplyDiagramOps(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID,
			[]thunderdome.DiagramOp{{Op: thunderdome.DiagramOpRemove, ID: "a"}})
		require.NoError(t, err)

		entries := history(t, created.ID)
		require.Len(t, entries, 5)
		assert.Equal(t, thunderdome.DiagramChanges{Removed: 1}, entries[0].Changes)
		before, err := diagrams.GetDiagramHistoryEntry(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, entries[1].ID)
		require.NoError(t, err)
		assert.Len(t, before.Data.Nodes, 4)
	})

	t.Run("restoring is a change of its own, which later changes don't fold into", func(t *testing.T) {
		entries := history(t, created.ID)
		require.NoError(t, diagrams.RestoreDiagramHistory(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, entries[1].ID))
		now, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		assert.Len(t, now.Data.Nodes, 4)
		add(t, created.ID, userID, "e")

		after := history(t, created.ID)
		require.Len(t, after, len(entries)+2)
		assert.Equal(t, thunderdome.DiagramHistoryRestored, after[1].Kind)
		assert.ErrorIs(t, diagrams.RestoreDiagramHistory(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, uuid.NewString()),
			thunderdome.ErrDiagramHistoryNotFound)
		assert.ErrorIs(t, diagrams.RestoreDiagramHistory(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, userID, after[1].ID),
			thunderdome.ErrDiagramNotFound)
		_, err = diagrams.GetDiagramHistoryEntry(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, after[1].ID)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramHistoryNotFound)
	})

	t.Run("a diagram without history starts with how it was", func(t *testing.T) {
		old, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, userID, "Old",
			thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{node("a")}})
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.diagram_history WHERE diagram_id = $1`, old.ID)
		require.NoError(t, err)
		add(t, old.ID, userID, "b")

		entries := history(t, old.ID)
		require.Len(t, entries, 2)
		assert.Equal(t, thunderdome.DiagramHistoryBaseline, entries[1].Kind)
		assert.Equal(t, thunderdome.DiagramChanges{Added: 1}, entries[0].Changes)
	})

	t.Run("a version is read by the diagram alone, only by those who can open its project", func(t *testing.T) {
		now, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		number, err := diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, "", now.Revision)
		require.NoError(t, err)

		version, err := diagrams.GetViewableDiagramVersion(ctx, "", created.ID, number)
		require.NoError(t, err)
		assert.Equal(t, projectID, version.ProjectID)
		_, err = diagrams.GetViewableDiagramVersion(ctx, anotherID, created.ID, number)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)
		require.NoError(t, diagrams.RestoreDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, number))
		assert.ErrorIs(t, diagrams.RestoreDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, userID, 99),
			thunderdome.ErrDiagramVersionNotFound)
	})

	t.Run("labels are a project's own and named once in it", func(t *testing.T) {
		label, err := diagrams.CreateDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: projectID}, "Proposed", "blue")
		require.NoError(t, err)
		_, err = diagrams.CreateDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: projectID}, "proposed", "red")
		assert.ErrorIs(t, err, thunderdome.ErrDiagramLabelExists)
		elsewhere, err := diagrams.CreateDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: otherID}, "Proposed", "red")
		require.NoError(t, err)

		require.NoError(t, diagrams.SetDiagramDetails(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, "How it flows", []string{label.ID}))
		assert.ErrorIs(t, diagrams.SetDiagramDetails(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID, "", []string{elsewhere.ID}),
			thunderdome.ErrDiagramLabelNotFound)
		assert.ErrorIs(t, diagrams.SetDiagramDetails(ctx, thunderdome.DiagramScope{ProjectID: otherID}, created.ID, "", []string{}),
			thunderdome.ErrDiagramNotFound)
		got, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "How it flows", got.Description)
		assert.Equal(t, []thunderdome.DiagramLabel{*label}, got.Labels)

		assert.ErrorIs(t, diagrams.DeleteDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: otherID}, label.ID), thunderdome.ErrDiagramLabelNotFound)
		require.NoError(t, diagrams.DeleteDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: projectID}, label.ID))
		got, err = diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: projectID}, created.ID)
		require.NoError(t, err)
		assert.Empty(t, got.Labels)
	})
}
