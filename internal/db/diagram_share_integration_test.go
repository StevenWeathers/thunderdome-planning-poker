package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramPublicLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	user := insertUser(t, d)
	drawing := func(text string) thunderdome.DiagramData {
		return thunderdome.DiagramData{
			Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "rectangle", W: 10, H: 10, Text: text, Color: "default",
				Link: &thunderdome.DiagramLink{Type: "workItem", ID: "secret", Label: "Secret item"}}},
			Edges: []thunderdome.DiagramEdge{},
		}
	}
	created, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, user, "Flow", drawing("first"))
	require.NoError(t, err)
	id := created.ID

	_, err = diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, 0)
	assert.ErrorIs(t, err, thunderdome.ErrDiagramUnpublished)
	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, user, "a private note", 1)
	require.NoError(t, err)
	_, err = diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, 7)
	assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)
	_, err = diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, 0)
	assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound, "only through its own project")

	latest, err := diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, 0)
	require.NoError(t, err)
	assert.Len(t, latest, thunderdome.DiagramShareTokenLength)
	shared := func(token string) string {
		got, err := diagrams.GetSharedDiagram(ctx, token)
		require.NoError(t, err)
		require.Len(t, got.Data.Nodes, 1)
		assert.Nil(t, got.Data.Nodes[0].Link, "no links, or their labels")
		return got.Data.Nodes[0].Text
	}
	gone := func(token string) {
		t.Helper()
		_, err := diagrams.GetSharedDiagram(ctx, token)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
	}

	// what is being worked on is not shown until it is published
	saved, err := diagrams.UpdateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, user, "Renamed", drawing("second"), 1)
	require.NoError(t, err)
	assert.Equal(t, "first", shared(latest))
	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, user, "", saved.Revision)
	require.NoError(t, err)
	assert.Equal(t, "second", shared(latest))

	fixed, err := diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, 1)
	require.NoError(t, err)
	gone(latest)
	assert.Equal(t, "first", shared(fixed))
	share, err := diagrams.GetDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id)
	require.NoError(t, err)
	assert.Equal(t, &thunderdome.DiagramShare{Token: fixed, Version: 1}, share)

	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	exec(`UPDATE thunderdome.diagram SET share_locked_at = NOW(), share_lock_reason = 'abuse' WHERE id = $1`, id)
	gone(fixed)
	_, err = diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, 0)
	assert.ErrorIs(t, err, thunderdome.ErrPublicLinkLocked)
	exec(`UPDATE thunderdome.diagram SET share_locked_at = NULL WHERE id = $1`, id)
	assert.Equal(t, "first", shared(fixed))

	exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.teamProject)
	gone(fixed)
	exec(`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`, f.teamProject)
	exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
		f.teamProject, thunderdome.ProjectFeatureDiagrams)
	gone(fixed)
	exec(`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, f.teamProject)

	clone, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, user, thunderdome.DiagramScope{ProjectID: f.teamProject}, "Copy", 0, nil)
	require.NoError(t, err)
	cloneShare, err := diagrams.GetDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, clone.ID)
	require.NoError(t, err)
	assert.Empty(t, cloneShare.Token, "a copy has no link")

	require.NoError(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, id, thunderdome.DiagramScope{ProjectID: f.soloProject}, nil))
	gone(fixed)

	moved, err := diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, 0)
	require.NoError(t, err)
	require.NoError(t, diagrams.DeleteDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id))
	gone(moved)
	again, err := diagrams.CreateDiagramShare(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id, 0)
	require.NoError(t, err)
	require.NoError(t, diagrams.DeleteDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.soloProject}, id))
	gone(again)
	gone("short")
}
