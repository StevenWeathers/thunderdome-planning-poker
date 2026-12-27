package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCloneAndMoveAcrossProjects(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, author)
	other := insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('OTH', 'other', $1) RETURNING id`, f.team)

	linked := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "card", W: 10, H: 10,
		Color: "default", Text: "a", Link: &thunderdome.DiagramLink{Type: "workItem",
			ID: "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55", Label: "TEAM-1"}}}}
	source, err := diagrams.CreateDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, author, "Flow", linked)
	require.NoError(t, err)
	label, err := diagrams.CreateDiagramLabel(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, "Proposed", "blue")
	require.NoError(t, err)
	require.NoError(t, diagrams.SetDiagramDetails(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, "About", []string{label.ID}))
	_, err = diagrams.PublishDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, author, "", source.Revision)
	require.NoError(t, err)

	t.Run("a clone in the project keeps links and labels, one in another drops them", func(t *testing.T) {
		same, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, author, thunderdome.DiagramScope{ProjectID: f.teamProject}, "Copy", 0, nil)
		require.NoError(t, err)
		assert.NotNil(t, same.Data.Nodes[0].Link)
		assert.Len(t, same.Labels, 1)
		assert.Equal(t, "About", same.Description)
		assert.Zero(t, same.Version)

		away, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, author, thunderdome.DiagramScope{ProjectID: other}, "Copy", 1, nil)
		require.NoError(t, err)
		assert.Equal(t, other, away.ProjectID)
		assert.Nil(t, away.Data.Nodes[0].Link)
		assert.Empty(t, away.Labels)

		_, err = diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, author, thunderdome.DiagramScope{ProjectID: other}, "Copy", 9, nil)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)
		_, err = diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: other}, source.ID, author, thunderdome.DiagramScope{ProjectID: other}, "Copy", 0, nil)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
	})

	t.Run("a target that is archived or has diagrams off is refused", func(t *testing.T) {
		exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, other)
		_, err := diagrams.CloneDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, author, thunderdome.DiagramScope{ProjectID: other}, "Copy", 0, nil)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramTargetInvalid)
		exec(`UPDATE thunderdome.project SET archived_at = NULL WHERE id = $1`, other)
		exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
			other, thunderdome.ProjectFeatureDiagrams)
		assert.ErrorIs(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, thunderdome.DiagramScope{ProjectID: other}, nil), thunderdome.ErrDiagramTargetInvalid)
		open, err := projects.ListOpenProjects(ctx, author, f.teamProject, thunderdome.ProjectFeatureDiagrams)
		require.NoError(t, err)
		assert.NotContains(t, open, &thunderdome.ProjectChoice{ID: other, Name: "other", ProjectKey: "OTH"})
		exec(`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, other)
		open, err = projects.ListOpenProjects(ctx, author, f.teamProject, thunderdome.ProjectFeatureDiagrams)
		require.NoError(t, err)
		assert.Contains(t, open, &thunderdome.ProjectChoice{ID: other, Name: "other", ProjectKey: "OTH"})
	})

	t.Run("a move takes versions and history, without links anywhere, and labels by name", func(t *testing.T) {
		require.NoError(t, diagrams.MoveDiagram(ctx, thunderdome.DiagramScope{ProjectID: f.teamProject}, source.ID, thunderdome.DiagramScope{ProjectID: other}, nil))

		moved, err := diagrams.GetDiagram(ctx, thunderdome.DiagramScope{ProjectID: other}, source.ID)
		require.NoError(t, err)
		assert.Nil(t, moved.Data.Nodes[0].Link)
		require.Len(t, moved.Labels, 1)
		assert.Equal(t, "Proposed", moved.Labels[0].Name)
		assert.NotEqual(t, label.ID, moved.Labels[0].ID)
		version, err := diagrams.GetDiagramVersion(ctx, thunderdome.DiagramScope{ProjectID: other}, source.ID, 1)
		require.NoError(t, err)
		assert.Nil(t, version.Data.Nodes[0].Link)
		history, err := diagrams.ListDiagramHistory(ctx, thunderdome.DiagramScope{ProjectID: other}, source.ID)
		require.NoError(t, err)
		require.NotEmpty(t, history)
		for _, e := range history {
			entry, err := diagrams.GetDiagramHistoryEntry(ctx, thunderdome.DiagramScope{ProjectID: other}, source.ID, e.ID)
			require.NoError(t, err)
			assert.Nil(t, entry.Data.Nodes[0].Link)
		}
		projectID, err := diagrams.FindDiagram(ctx, author, source.ID)
		require.NoError(t, err)
		assert.Equal(t, other, projectID.ProjectID)
		_, err = diagrams.FindDiagram(ctx, insert(`INSERT INTO thunderdome.users (name, email, type)
			VALUES ('outsider', 'outsider@example.com', 'REGISTERED') RETURNING id`), source.ID)
		assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)
	})

	t.Run("a work item is cloned into another project without its parent or outsiders", func(t *testing.T) {
		lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
		require.NoError(t, err)
		task := findLookup(lookups.Types, "task").ID
		epic, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "Epic", TypeID: findLookup(lookups.Types, "epic").ID})
		require.NoError(t, err)
		original, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{
			Title: "Roll out", TypeID: task, ParentID: epic.ID, Labels: []string{"Ops"}, AssigneeIDs: []string{author}})
		require.NoError(t, err)
		exec(`INSERT INTO thunderdome.project_item_checklist_entry (project_id, item_id, text, position)
			VALUES ($1, $2, 'step', 1)`, f.teamProject, original.ID)

		preview, err := items.PreviewItemClone(ctx, f.teamProject, original.ID, f.soloProject)
		require.NoError(t, err)
		assert.Empty(t, preview.Statuses)
		assert.Len(t, preview.DroppedAssignees, 1)

		clone, err := items.CloneItemToProject(ctx, f.teamProject, original.ID, author, "Roll out again",
			f.soloProject, thunderdome.ItemMoveMapping{}, false)
		require.NoError(t, err)
		assert.Equal(t, f.soloProject, clone.ProjectID)
		assert.Nil(t, clone.ParentID)
		assert.Empty(t, clone.Assignees)
		assert.Equal(t, []string{"Ops"}, clone.Labels)
		assert.Equal(t, 1, clone.ChecklistTotal)
		kept, err := items.GetItem(ctx, f.teamProject, original.ID)
		require.NoError(t, err)
		assert.Len(t, kept.Assignees, 1)
	})
}
