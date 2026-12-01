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

func TestMakingTheEntriesAnImportAsksForInTheProjectsOwner(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('lookups') RETURNING id`)
	otherTeam := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('elsewhere') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('LKP', 'Lookups', $1) RETURNING id`, teamID)
	otherProject := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('OTH', 'Other', $1) RETURNING id`, otherTeam)

	before, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	var highestStatus, highestPriority int
	for _, status := range before.Statuses {
		highestStatus = max(highestStatus, status.SortOrder)
	}
	for _, priority := range before.Priorities {
		highestPriority = max(highestPriority, priority.SortOrder)
	}

	makeEntry := func(kind thunderdome.ItemLookupKind, name string, category string, order int) (*thunderdome.ItemLookup, error) {
		entry := &thunderdome.ItemLookup{Name: name, Description: "Made by an import from Jira", Category: category, SortOrder: order}
		require.NoError(t, thunderdome.NormalizeItemLookup(entry))

		return entry, items.CreateImportLookup(ctx, projectID, kind, entry)
	}
	spike, err := makeEntry(thunderdome.ItemLookupType, "Incident", "", 0)
	require.NoError(t, err)
	review, err := makeEntry(thunderdome.ItemLookupStatus, "In Review Jira", thunderdome.ItemCategoryInProgress, highestStatus+10)
	require.NoError(t, err)
	urgent, err := makeEntry(thunderdome.ItemLookupPriority, "Showstopper", "", highestPriority+10)
	require.NoError(t, err)

	after, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	find := func(entries []*thunderdome.ItemLookup, id string) *thunderdome.ItemLookup {
		for _, entry := range entries {
			if entry.ID == id {
				return entry
			}
		}
		return nil
	}
	if made := find(after.Types, spike.ID); assert.NotNil(t, made) {
		assert.Equal(t, thunderdome.ItemLevelStandard, made.HierarchyLevel, "a type made is a standard one")
		assert.False(t, made.IsGlobal)
	}
	if made := find(after.Statuses, review.ID); assert.NotNil(t, made) {
		assert.Equal(t, thunderdome.ItemCategoryInProgress, made.Category)
		assert.Equal(t, highestStatus+10, made.SortOrder)
	}
	if made := find(after.Priorities, urgent.ID); assert.NotNil(t, made) {
		assert.Equal(t, highestPriority+10, made.SortOrder)
	}

	// they belong to the project's owner, so another owner's projects don't see them
	elsewhere, err := items.GetProjectItemLookups(ctx, otherProject)
	require.NoError(t, err)
	assert.Nil(t, find(elsewhere.Types, spike.ID))
	assert.Nil(t, find(elsewhere.Statuses, review.ID))

	// one that exists, or whose level another has, is refused
	_, err = makeEntry(thunderdome.ItemLookupType, "incident", "", 0)
	assert.ErrorIs(t, err, thunderdome.ErrItemLookupExists)
	_, err = makeEntry(thunderdome.ItemLookupPriority, "Another", "", highestPriority+10)
	assert.ErrorIs(t, err, thunderdome.ErrItemPriorityLevelExists)
	assert.ErrorIs(t, items.CreateImportLookup(ctx, "00000000-0000-0000-0000-000000000001", thunderdome.ItemLookupType,
		&thunderdome.ItemLookup{Name: "Nowhere", Key: "nowhere"}), thunderdome.ErrProjectNotFound)
}
