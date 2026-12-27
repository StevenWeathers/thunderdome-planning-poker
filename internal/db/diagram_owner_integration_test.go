package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestDiagramOwners(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	diagrams := &diagram.Service{DB: d.DB, Logger: d.Logger}
	wikis := &wiki.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	f := newProjectFixture(insert)
	newUser := func(name string) string {
		return insert(`INSERT INTO thunderdome.users (name, email, type, verified)
			VALUES ($1::text, $1::text || '@example.com', 'REGISTERED', true) RETURNING id`, name)
	}
	member, outsider := newUser("member"), newUser("outsider")
	exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.org, member)
	exec(`INSERT INTO thunderdome.department_user (department_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.dept, member)
	exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, member)

	approver := newUser("approver")
	exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role) VALUES ($1, $2, 'ADMIN')`,
		f.org, approver)
	team := thunderdome.DiagramScope{TeamID: f.team}
	dept := thunderdome.DiagramScope{DepartmentID: f.dept}
	org := thunderdome.DiagramScope{OrganizationID: f.org}
	project := thunderdome.DiagramScope{ProjectID: f.teamProject}
	image := thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{
		{ID: "a", Type: "rect", W: 10, H: 10, Color: "default", Text: "one",
			Link: &thunderdome.DiagramLink{Type: "workItem", ID: f.org}},
	}}

	for name, scope := range map[string]thunderdome.DiagramScope{"team": team, "department": dept, "organization": org} {
		t.Run(name+" keeps its own diagrams", func(t *testing.T) {
			made, err := diagrams.CreateDiagram(ctx, scope, member, name, thunderdome.DiagramData{})
			require.NoError(t, err)
			assert.Equal(t, member, made.CreatedBy)
			assert.Equal(t, scope, thunderdome.DiagramScope{ProjectID: made.ProjectID, TeamID: made.TeamID,
				DepartmentID: made.DepartmentID, OrganizationID: made.OrganizationID})

			updated, err := diagrams.UpdateDiagram(ctx, scope, made.ID, member, name, thunderdome.DiagramData{}, made.Revision)
			require.NoError(t, err)
			_, err = diagrams.PublishDiagram(ctx, scope, made.ID, member, "first", updated.Revision)
			require.NoError(t, err)

			listed, err := diagrams.ListDiagrams(ctx, scope, member)
			require.NoError(t, err)
			require.Len(t, listed, 1)

			// another owner's routes don't open it
			_, err = diagrams.GetDiagram(ctx, project, made.ID)
			assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)

			location, err := diagrams.FindDiagram(ctx, member, made.ID)
			require.NoError(t, err)
			assert.Equal(t, f.org, location.OrganizationID)
			_, err = diagrams.FindDiagram(ctx, outsider, made.ID)
			assert.ErrorIs(t, err, thunderdome.ErrDiagramNotFound)

			version, err := diagrams.GetViewableDiagramVersion(ctx, member, made.ID, 1)
			require.NoError(t, err)
			assert.Equal(t, location.OrganizationID, version.OrganizationID)
			_, err = diagrams.GetViewableDiagramVersion(ctx, outsider, made.ID, 1)
			assert.ErrorIs(t, err, thunderdome.ErrDiagramVersionNotFound)

			token, err := diagrams.CreateDiagramShare(ctx, scope, made.ID, 0)
			require.NoError(t, err)
			shared, err := diagrams.GetSharedDiagram(ctx, token)
			require.NoError(t, err)
			assert.Equal(t, scope, shared.Scope)

			require.NoError(t, diagrams.RequestDiagramApproval(ctx, scope, made.ID, member, 1, []string{approver}))
			require.NoError(t, diagrams.DecideDiagramApproval(ctx, scope, made.ID, approver, 1,
				"approved", ""))
			assert.ErrorIs(t, diagrams.RequestDiagramApproval(ctx, scope, made.ID, member, 1, []string{outsider}),
				thunderdome.ErrDiagramApprovalInvalid)

			require.NoError(t, diagrams.AddDiagramComment(ctx, scope, made.ID, member, "<p>looks right</p>", "", ""))
			comments, err := diagrams.ListDiagramComments(ctx, scope, made.ID)
			require.NoError(t, err)
			assert.Len(t, comments, 1)

			label, err := diagrams.CreateDiagramLabel(ctx, scope, "Proposed", "blue")
			require.NoError(t, err)
			require.NoError(t, diagrams.SetDiagramDetails(ctx, scope, made.ID, "what it is", []string{label.ID}))
			_, err = diagrams.CreateDiagramLabel(ctx, scope, "proposed", "red")
			assert.ErrorIs(t, err, thunderdome.ErrDiagramLabelExists)

			require.NoError(t, diagrams.CreateDiagramTemplate(ctx, scope, made.ID, member, "Start"))
			templates, err := diagrams.ListDiagramTemplates(ctx, scope)
			require.NoError(t, err)
			assert.Len(t, templates, 1)

			require.NoError(t, diagrams.DeleteDiagram(ctx, scope, made.ID))
		})
	}

	t.Run("a move to another owner unlinks shapes and keeps labels by name", func(t *testing.T) {
		made, err := diagrams.CreateDiagram(ctx, project, member, "Moving", image)
		require.NoError(t, err)
		label, err := diagrams.CreateDiagramLabel(ctx, project, "Target", "blue")
		require.NoError(t, err)
		require.NoError(t, diagrams.SetDiagramDetails(ctx, project, made.ID, "", []string{label.ID}))

		require.NoError(t, diagrams.MoveDiagram(ctx, project, made.ID, org, nil))
		moved, err := diagrams.GetDiagram(ctx, org, made.ID)
		require.NoError(t, err)
		assert.Empty(t, moved.ProjectID)
		assert.Nil(t, moved.Data.Nodes[0].Link)
		require.Len(t, moved.Labels, 1)
		assert.Equal(t, "Target", moved.Labels[0].Name)

		require.NoError(t, diagrams.MoveDiagram(ctx, org, made.ID, team, nil))
		_, err = diagrams.GetDiagram(ctx, team, made.ID)
		require.NoError(t, err)
		assert.ErrorIs(t, diagrams.MoveDiagram(ctx, team, made.ID, team, nil), thunderdome.ErrDiagramTargetInvalid)

		cloned, err := diagrams.CloneDiagram(ctx, team, made.ID, member, dept, "Copy", 0, nil)
		require.NoError(t, err)
		assert.Equal(t, f.dept, cloned.DepartmentID)
	})

	t.Run("a wiki page shows its owner's diagrams and those under it that the reader can open", func(t *testing.T) {
		for _, scope := range []thunderdome.DiagramScope{team, dept, org, project} {
			_, err := diagrams.CreateDiagram(ctx, scope, member, "Shown", thunderdome.DiagramData{})
			require.NoError(t, err)
		}
		owners := func(scope thunderdome.WikiScope, viewer string) map[string]bool {
			id, err := wikis.EnsureWiki(ctx, scope)
			require.NoError(t, err)
			found, err := wikis.Diagrams(ctx, id, viewer)
			require.NoError(t, err)
			names := map[string]bool{}
			for _, diagram := range found {
				if diagram.Name == "Shown" {
					names[diagram.OwnerName] = true
				}
			}
			return names
		}

		assert.Len(t, owners(thunderdome.WikiScope{OrganizationID: f.org}, member), 2,
			"named integration, three owners, and the project")
		assert.Len(t, owners(thunderdome.WikiScope{TeamID: f.team}, member), 2)
		assert.Empty(t, owners(thunderdome.WikiScope{OrganizationID: f.org}, outsider))
	})

	t.Run("turned off projects are told apart", func(t *testing.T) {
		exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'diagrams')`,
			f.soloProject)

		without, err := diagrams.DiagramlessProjects(ctx, []string{f.teamProject, f.soloProject})

		require.NoError(t, err)
		assert.Equal(t, []string{f.soloProject}, without)
	})

	t.Run("notices about them name the owner", func(t *testing.T) {
		made, err := diagrams.CreateDiagram(ctx, team, member, "Watched", thunderdome.DiagramData{})
		require.NoError(t, err)
		watcher := newUser("watcher")
		exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, watcher)
		require.NoError(t, diagrams.SetDiagramWatch(ctx, team, made.ID, watcher, true))
		_, err = diagrams.PublishDiagram(ctx, team, made.ID, member, "", made.Revision)
		require.NoError(t, err)

		notices := &notification.Service{DB: d.DB, Logger: d.Logger}
		found, err := notices.GetUserNotifications(ctx, watcher, false, true)
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, f.team, found[0].Data["teamId"])
	})
}
