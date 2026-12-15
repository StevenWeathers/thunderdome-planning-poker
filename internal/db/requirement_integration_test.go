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

func TestRequirementTraceability(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	viewer := thunderdome.ItemViewer{UserID: insertUser(t, d)}
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		f.team, viewer.UserID)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	requirementType := findLookup(lookups.Types, "requirement")
	require.NotNil(t, requirementType)
	assert.True(t, requirementType.IsRequirement)
	for _, key := range []string{"draft", "approved", "implemented", "verified"} {
		assert.NotNil(t, findLookup(lookups.Statuses, key), key)
	}

	create := func(typeKey string, title string, statusKey string) *thunderdome.Item {
		in := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, typeKey).ID}
		if statusKey != "" {
			in.StatusID = findLookup(lookups.Statuses, statusKey).ID
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, f.teamProject, viewer.UserID, in)
		require.NoError(t, err)

		return item
	}
	link := func(item *thunderdome.Item, relation string, other *thunderdome.Item) error {
		return items.AddItemRelation(ctx, item.ProjectID, item.ID, viewer, relation, other.ID)
	}
	trace := func(release string) *thunderdome.Traceability {
		report, err := items.GetTraceability(ctx, f.teamProject, release, viewer)
		require.NoError(t, err)

		return report
	}
	byKey := func(report *thunderdome.Traceability, key string) *thunderdome.TraceRequirement {
		for _, r := range report.Requirements {
			if r.ItemKey == key {
				return r
			}
		}
		require.Failf(t, "requirement missing", key)

		return nil
	}

	parent := create("requirement", "Sign in", "")
	child := create("requirement", "Sign in with a passkey", "approved")
	lonely := create("requirement", "Export data", "")
	built := create("story", "Passkey form", "done")
	building := create("story", "Password form", "in-progress")
	untraced := create("task", "Tidy the login page", "")

	t.Run("requirements are numbered with their own prefix and start as drafts", func(t *testing.T) {
		assert.Regexp(t, `^REQ-\d+$`, parent.ItemKey)
		assert.NotRegexp(t, `^REQ-`, built.ItemKey)
		assert.Equal(t, findLookup(lookups.Statuses, "draft").ID, parent.StatusID)
	})

	t.Run("only work satisfies or verifies a requirement", func(t *testing.T) {
		assert.ErrorIs(t, link(parent, thunderdome.ItemRelationSatisfies, child), thunderdome.ErrItemRelationInvalid,
			"a requirement is satisfied by work")
		assert.ErrorIs(t, link(built, thunderdome.ItemRelationSatisfies, building), thunderdome.ErrItemRelationInvalid,
			"work is not a requirement")
		assert.ErrorIs(t, link(built, thunderdome.ItemRelationDerivedFrom, parent), thunderdome.ErrItemRelationInvalid,
			"only requirements derive")

		require.NoError(t, link(child, thunderdome.ItemRelationDerivedFrom, parent))
		require.NoError(t, link(built, thunderdome.ItemRelationSatisfies, child))
		require.NoError(t, link(parent, thunderdome.ItemRelationSatisfiedBy, building))

		relations, err := items.ListItemRelations(ctx, f.teamProject, parent.ID, viewer)
		require.NoError(t, err)
		found := map[string]string{}
		for _, relation := range relations {
			found[relation.Item.ItemKey] = relation.Relation
		}
		assert.Equal(t, map[string]string{
			child.ItemKey: thunderdome.ItemRelationParentOf, building.ItemKey: thunderdome.ItemRelationSatisfiedBy,
		}, found)
	})

	t.Run("finds the gaps and rolls progress up to the parent", func(t *testing.T) {
		report := trace("")

		assert.Equal(t, thunderdome.TraceGapNoWork, byKey(report, lonely.ItemKey).Gap)
		childRow := byKey(report, child.ItemKey)
		assert.Equal(t, 1, childRow.WorkTotal)
		assert.Equal(t, 1, childRow.WorkDone)
		assert.Equal(t, 100, childRow.Progress)
		assert.Empty(t, childRow.Gap)

		parentRow := byKey(report, parent.ItemKey)
		assert.Equal(t, 2, parentRow.WorkTotal, "its own work and its child's")
		assert.Equal(t, 1, parentRow.WorkDone)
		assert.Equal(t, 50, parentRow.Progress)
		assert.Equal(t, 1, parentRow.Children)
		assert.Equal(t, thunderdome.TraceGapWorkNotDone, parentRow.Gap)

		without := make([]string, 0)
		for _, item := range report.WithoutRequirement {
			without = append(without, item.ItemKey)
		}
		assert.Equal(t, []string{untraced.ItemKey}, without)

		assert.Equal(t, thunderdome.TraceCoverage{Requirements: 3, WithWork: 2, WorkDone: 1, Percent: 33}, report.Coverage)
	})

	t.Run("verifying work marks a requirement verified", func(t *testing.T) {
		prover := create("task", "Export test", "done")
		require.NoError(t, link(prover, thunderdome.ItemRelationVerifies, lonely))
		report := trace("")

		assert.True(t, byKey(report, lonely.ItemKey).Verified)
		assert.Equal(t, thunderdome.TraceGapNoWork, byKey(report, lonely.ItemKey).Gap, "verifying is not building")
		assert.Equal(t, 1, report.Coverage.Verified)
		require.Len(t, report.WithoutRequirement, 1, "work that only verifies a requirement has one")
		assert.Equal(t, untraced.ItemKey, report.WithoutRequirement[0].ItemKey)
	})

	t.Run("covers each release", func(t *testing.T) {
		release, err := items.CreateRelease(ctx, f.teamProject, viewer.UserID, thunderdome.ReleaseInput{Name: "1.0"})
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET release_id = $1 WHERE id = $2`, release.ID, child.ID)
		require.NoError(t, err)

		report := trace("")
		require.Len(t, report.Releases, 2)
		assert.Equal(t, "1.0", report.Releases[0].ReleaseName)
		assert.Equal(t, 100, report.Releases[0].Percent)
		assert.Empty(t, report.Releases[1].ReleaseID, "requirements in no release come last")

		inRelease := trace(release.ID)
		require.Len(t, inRelease.Requirements, 1)
		assert.Equal(t, child.ItemKey, inRelease.Requirements[0].ItemKey)
		assert.Len(t, trace(thunderdome.TraceabilityNoRelease).Requirements, 2)
	})

	t.Run("a project that isn't there has no report", func(t *testing.T) {
		_, err := items.GetTraceability(ctx, "00000000-0000-4000-8000-000000000000", "", viewer)
		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
	})

}
