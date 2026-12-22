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

// findLookup returns the entry with the key, nil when the list has none
func findLookup(entries []*thunderdome.ItemLookup, key string) *thunderdome.ItemLookup {
	for _, entry := range entries {
		if entry.Key == key {
			return entry
		}
	}

	return nil
}

func newLookup(t *testing.T, name string, sortOrder int, category string) *thunderdome.ItemLookup {
	t.Helper()

	entry := &thunderdome.ItemLookup{Name: name, SortOrder: sortOrder, Category: category}
	require.NoError(t, thunderdome.NormalizeItemLookup(entry))

	return entry
}

func TestItemLookups(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)

	org := thunderdome.ItemScope{OrganizationID: f.org}
	dept := thunderdome.ItemScope{DepartmentID: f.dept}
	team := thunderdome.ItemScope{TeamID: f.team}
	solo := thunderdome.ItemScope{TeamID: f.soloTeam}

	lookups := func(scope thunderdome.ItemScope) *thunderdome.ItemLookups {
		result, err := items.GetItemLookups(ctx, scope)
		require.NoError(t, err)

		return result
	}

	t.Run("global defaults", func(t *testing.T) {
		got := lookups(solo)
		assert.Len(t, got.Types, 9)
		assert.Len(t, got.Statuses, 18)
		assert.Len(t, got.Priorities, 7)
		assert.Equal(t, "epic", got.Types[0].Key)
		assert.Equal(t, thunderdome.ItemLevelSubTask, got.Types[8].HierarchyLevel)
		assert.Equal(t, "not-started", got.Statuses[0].Key)
		assert.Equal(t, "blocker", got.Priorities[0].Key)
		assert.True(t, got.Statuses[0].IsGlobal)
		assert.True(t, got.Statuses[0].Inherited)

		categories := map[string][]string{}
		for _, status := range got.Statuses {
			categories[status.Category] = append(categories[status.Category], status.Key)
		}
		assert.Equal(t, map[string][]string{
			thunderdome.ItemCategoryToDo:       {"not-started", "draft", "backlog", "to-do", "approved"},
			thunderdome.ItemCategoryInProgress: {"in-progress", "investigating", "implemented", "mitigated", "in-review", "blocked"},
			thunderdome.ItemCategoryDone:       {"done", "completed", "verified", "resolved", "canceled", "wont-do", "duplicate"},
		}, categories)
		assert.Empty(t, got.Types[0].Category)
	})

	orgStatus := newLookup(t, "Org Check", 45, "")
	deptStatus := newLookup(t, "Dept Check", 46, "")
	teamStatus := newLookup(t, "Team Check", 47, "")
	require.NoError(t, items.CreateItemLookup(ctx, org, thunderdome.ItemLookupStatus, orgStatus))
	require.NoError(t, items.CreateItemLookup(ctx, dept, thunderdome.ItemLookupStatus, deptStatus))
	require.NoError(t, items.CreateItemLookup(ctx, team, thunderdome.ItemLookupStatus, teamStatus))

	t.Run("entries are inherited downwards only", func(t *testing.T) {
		tests := []struct {
			name  string
			scope thunderdome.ItemScope
			want  []string
		}{
			{"organization", org, []string{"org-check"}},
			{"department", dept, []string{"org-check", "dept-check"}},
			{"team", team, []string{"org-check", "dept-check", "team-check"}},
			{"unrelated team", solo, []string{}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				custom := []string{}
				for _, status := range lookups(tt.scope).Statuses {
					if !status.IsGlobal {
						custom = append(custom, status.Key)
					}
				}
				assert.Equal(t, tt.want, custom)
			})
		}
		assert.True(t, findLookup(lookups(team).Statuses, "org-check").Inherited)
		assert.False(t, findLookup(lookups(team).Statuses, "team-check").Inherited)
	})

	t.Run("names can't repeat what the scope or a parent has", func(t *testing.T) {
		for _, name := range []string{"In Progress", "org check", "Team Check"} {
			assert.ErrorIs(t, items.CreateItemLookup(ctx, team, thunderdome.ItemLookupStatus,
				newLookup(t, name, 1, "")), thunderdome.ErrItemLookupExists, name)
		}
		assert.NoError(t, items.CreateItemLookup(ctx, solo, thunderdome.ItemLookupStatus,
			newLookup(t, "Team Check", 1, "")))
	})

	t.Run("priority levels are unique within a scope", func(t *testing.T) {
		require.NoError(t, items.CreateItemLookup(ctx, org, thunderdome.ItemLookupPriority,
			newLookup(t, "Soon", 25, "")))
		assert.ErrorIs(t, items.CreateItemLookup(ctx, org, thunderdome.ItemLookupPriority,
			newLookup(t, "Later", 25, "")), thunderdome.ErrItemPriorityLevelExists)
	})

	t.Run("only the owner changes an entry", func(t *testing.T) {
		renamed := newLookup(t, "Renamed", 45, "")
		renamed.ID = orgStatus.ID
		assert.ErrorIs(t, items.UpdateItemLookup(ctx, team, thunderdome.ItemLookupStatus, renamed),
			thunderdome.ErrItemLookupNotFound)
		assert.ErrorIs(t, items.DeleteItemLookup(ctx, dept, thunderdome.ItemLookupStatus, orgStatus.ID),
			thunderdome.ErrItemLookupNotFound)
		require.NoError(t, items.UpdateItemLookup(ctx, org, thunderdome.ItemLookupStatus, renamed))
		assert.NotNil(t, findLookup(lookups(team).Statuses, "renamed"))

		global := findLookup(lookups(org).Statuses, "done")
		assert.ErrorIs(t, items.DeleteItemLookup(ctx, org, thunderdome.ItemLookupStatus, global.ID),
			thunderdome.ErrItemLookupNotFound)
	})

	t.Run("hiding applies downwards and only the hiding scope undoes it", func(t *testing.T) {
		blocked := findLookup(lookups(org).Statuses, "blocked")
		require.NoError(t, items.SetItemLookupHidden(ctx, org, thunderdome.ItemLookupStatus, blocked.ID, true))
		require.NoError(t, items.SetItemLookupHidden(ctx, org, thunderdome.ItemLookupStatus, blocked.ID, true))

		inTeam := findLookup(lookups(team).Statuses, "blocked")
		assert.True(t, inTeam.Hidden)
		assert.True(t, inTeam.HiddenByParent)
		inOrg := findLookup(lookups(org).Statuses, "blocked")
		assert.True(t, inOrg.Hidden)
		assert.False(t, inOrg.HiddenByParent)
		assert.False(t, findLookup(lookups(solo).Statuses, "blocked").Hidden)

		require.NoError(t, items.SetItemLookupHidden(ctx, team, thunderdome.ItemLookupStatus, blocked.ID, false))
		assert.True(t, findLookup(lookups(team).Statuses, "blocked").Hidden)
		require.NoError(t, items.SetItemLookupHidden(ctx, org, thunderdome.ItemLookupStatus, blocked.ID, false))
		assert.False(t, findLookup(lookups(team).Statuses, "blocked").Hidden)

		assert.ErrorIs(t, items.SetItemLookupHidden(ctx, solo, thunderdome.ItemLookupStatus, orgStatus.ID, true),
			thunderdome.ErrItemLookupNotFound)
	})

	t.Run("a scope keeps a standard type, an open status and a final status", func(t *testing.T) {
		var lastErr error
		for _, status := range lookups(solo).Statuses {
			if status.Category == thunderdome.ItemCategoryDone {
				lastErr = items.SetItemLookupHidden(ctx, solo, thunderdome.ItemLookupStatus, status.ID, true)
			}
		}
		assert.ErrorIs(t, lastErr, thunderdome.ErrItemLookupRequired)
		visible := 0
		for _, status := range lookups(solo).Statuses {
			if status.Category == thunderdome.ItemCategoryDone && !status.Hidden {
				visible++
			}
		}
		assert.Equal(t, 1, visible)

		for _, itemType := range lookups(solo).Types {
			if itemType.HierarchyLevel == thunderdome.ItemLevelStandard {
				lastErr = items.SetItemLookupHidden(ctx, solo, thunderdome.ItemLookupType, itemType.ID, true)
			}
		}
		assert.ErrorIs(t, lastErr, thunderdome.ErrItemLookupRequired)
	})

	t.Run("an entry in use can't be deleted", func(t *testing.T) {
		typeID := findLookup(lookups(team).Types, "task").ID
		itemID := insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
			VALUES ($1, 'TEAM-1', 'item', $2, $3, 'a0') RETURNING id`, f.teamProject, typeID, teamStatus.ID)

		assert.ErrorIs(t, items.DeleteItemLookup(ctx, team, thunderdome.ItemLookupStatus, teamStatus.ID),
			thunderdome.ErrItemLookupInUse)
		_, err := d.DB.Exec(`DELETE FROM thunderdome.project_item WHERE id = $1`, itemID)
		require.NoError(t, err)
		assert.NoError(t, items.DeleteItemLookup(ctx, team, thunderdome.ItemLookupStatus, teamStatus.ID))
	})

	t.Run("deleting the owners removes entries items use", func(t *testing.T) {
		typeID := findLookup(lookups(team).Types, "task").ID
		insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
			VALUES ($1, 'TEAM-2', 'item', $2, $3, 'a0') RETURNING id`, f.teamProject, typeID, deptStatus.ID)
		insert(`INSERT INTO thunderdome.project_item (project_id, item_key, title, type_id, status_id, rank)
			VALUES ($1, 'DEPT-1', 'item', $2, $3, 'a0') RETURNING id`, f.deptProject, typeID, orgStatus.ID)

		_, err := d.DB.Exec(`DELETE FROM thunderdome.organization_department WHERE id = $1`, f.dept)
		require.NoError(t, err)
		_, err = d.DB.Exec(`DELETE FROM thunderdome.organization WHERE id = $1`, f.org)
		require.NoError(t, err)

		_, err = items.GetItemLookups(ctx, dept)
		assert.ErrorIs(t, err, thunderdome.ErrItemLookupNotFound)
	})
}
