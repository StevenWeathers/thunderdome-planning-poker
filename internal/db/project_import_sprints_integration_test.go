package db_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func at(year int, month time.Month, day int, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC)
}

// importGroups imports the issues into a new project of a team, having the project start as it is given
func importGroups(t *testing.T, key string, issues []thunderdome.ImportItem, prepare func(sqlDB *sql.DB, projectID string),
) (*workitem.Service, string, map[string]string, *sql.DB) {
	t.Helper()
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('groups') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ($1, 'Groups', $2) RETURNING id`, key, teamID)
	if prepare != nil {
		prepare(d.DB, projectID)
	}

	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	typeAt := func(level int) string {
		for _, entry := range lookups.Types {
			if entry.HierarchyLevel == level && !entry.Hidden {
				return entry.ID
			}
		}
		t.Fatalf("no type at level %d", level)
		return ""
	}
	statusIn := func(category string) string {
		for _, entry := range lookups.Statuses {
			if entry.Category == category && !entry.Hidden {
				return entry.ID
			}
		}
		t.Fatalf("no status in %s", category)
		return ""
	}
	mapping := thunderdome.ImportMapping{
		Types:      map[string]string{"Story": typeAt(1), "Sub-task": typeAt(2)},
		Statuses:   map[string]string{"Done": statusIn("done"), "Open": statusIn("todo"), "Doing": statusIn("in_progress")},
		Priorities: map[string]string{}, People: map[string]string{},
	}

	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, imp.ID, issues, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: len(issues)}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
	runImport(t, imports, items, imp)

	keys := map[string]string{}
	rows, err := d.DB.Query(`SELECT external_reference_id, id FROM thunderdome.project_item WHERE project_id = $1`, projectID)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var key, id string
		require.NoError(t, rows.Scan(&key, &id))
		keys[key] = id
	}

	return items, projectID, keys, d.DB
}

func TestImportingSprintsAndReleases(t *testing.T) {
	ctx := context.Background()
	closed := thunderdome.ImportSprint{ID: "1", Name: "Sprint 1", State: thunderdome.ImportSprintClosed, Goal: "Ship it",
		StartDate: at(2026, 1, 5, 9), EndDate: at(2026, 1, 19, 9), CompleteDate: at(2026, 1, 19, 10)}
	earlier := thunderdome.ImportSprint{ID: "0", Name: "Sprint 0", State: thunderdome.ImportSprintClosed,
		StartDate: at(2025, 12, 1, 9), EndDate: at(2025, 12, 15, 9), CompleteDate: at(2025, 12, 15, 10)}
	// two are running, as the boards of a project may have, and the one that began last stays running
	running := thunderdome.ImportSprint{ID: "2", Name: "Board A", State: thunderdome.ImportSprintActive, StartDate: at(2026, 1, 19, 9),
		EndDate: at(2026, 2, 2, 9)}
	later := thunderdome.ImportSprint{ID: "4", Name: "Board B", State: thunderdome.ImportSprintActive, StartDate: at(2026, 1, 20, 9),
		EndDate: at(2026, 2, 3, 9)}
	future := thunderdome.ImportSprint{ID: "3", Name: "Later", State: thunderdome.ImportSprintFuture}
	versionOne := thunderdome.ImportRelease{ID: "10", Name: "1.0", Released: true, ReleaseDate: at(2026, 2, 1, 0),
		StartDate: at(2026, 1, 1, 0), Description: "First"}
	versionTwo := thunderdome.ImportRelease{ID: "11", Name: "2.0"}

	issue := func(key string, kind string, status string, category string, points string, created time.Time) thunderdome.ImportItem {
		return thunderdome.ImportItem{
			ID: "id-" + key, Key: key, URL: "https://a.atlassian.net/browse/" + key, Title: key, Type: kind, Status: status,
			StatusCategory: category, StoryPoints: points, CreatedAt: created, UpdatedAt: created, Labels: []string{},
		}
	}
	// done in the first sprint, early in it
	a1 := issue("ABC-1", "Story", "Done", "done", "5", at(2025, 11, 1, 9))
	a1.Sprints, a1.Releases, a1.ResolvedAt = []thunderdome.ImportSprint{closed}, []thunderdome.ImportRelease{versionOne}, at(2026, 1, 10, 9)
	// done after the first sprint was completed, in which it was carried over to the running one
	a2 := issue("ABC-2", "Story", "Done", "done", "3", at(2025, 11, 2, 9))
	a2.Sprints, a2.ResolvedAt = []thunderdome.ImportSprint{closed, running, later}, at(2026, 1, 25, 9)
	// added after the sprint started and not finished, so it went back to the backlog
	a3 := issue("ABC-3", "Story", "Doing", "in_progress", "8", at(2026, 1, 10, 9))
	a3.Sprints = []thunderdome.ImportSprint{closed}
	a4 := issue("ABC-4", "Story", "Open", "todo", "", at(2026, 1, 1, 9))
	a4.Sprints = []thunderdome.ImportSprint{future}
	// two versions, of which one work item can be in one
	a5 := issue("ABC-5", "Story", "Open", "todo", "", at(2026, 1, 1, 9))
	a5.Releases = []thunderdome.ImportRelease{versionOne, versionTwo}
	// a sub-task whose points count in the sprint, so that those of its parent don't
	a6 := issue("ABC-6", "Sub-task", "Done", "done", "2", at(2025, 11, 3, 9))
	a6.ParentKey, a6.Sprints, a6.ResolvedAt = "ABC-1", []thunderdome.ImportSprint{closed}, at(2026, 1, 12, 9)
	// a sprint before that, with its work finished
	a7 := issue("ABC-7", "Story", "Done", "done", "1", at(2025, 11, 4, 9))
	a7.Sprints, a7.ResolvedAt = []thunderdome.ImportSprint{earlier}, at(2025, 12, 10, 9)

	items, projectID, keys, sqlDB := importGroups(t, "SPR",
		[]thunderdome.ImportItem{a1, a2, a3, a4, a5, a6, a7}, func(sqlDB *sql.DB, projectID string) {
			// a release the project has, which the one of that name is joined to
			_, err := sqlDB.Exec(`INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '1.0')`, projectID)
			require.NoError(t, err)
		})

	sprints, err := items.ListSprints(ctx, projectID, "")
	require.NoError(t, err)
	byName := map[string]*thunderdome.Sprint{}
	for _, sp := range sprints {
		byName[sp.Name] = sp
	}
	require.Len(t, byName, 5)
	assert.Equal(t, "completed", byName["Sprint 1"].State)
	assert.Equal(t, "completed", byName["Sprint 0"].State)
	assert.Equal(t, "Ship it", byName["Sprint 1"].Goal)
	assert.Equal(t, "2026-01-05", byName["Sprint 1"].StartDate)
	assert.True(t, byName["Sprint 1"].CompletedAt.Equal(at(2026, 1, 19, 10)))
	assert.Equal(t, "active", byName["Board B"].State, "the one that began last stays running")
	assert.Equal(t, "planned", byName["Board A"].State, "a project runs one at a time")
	assert.Equal(t, "planned", byName["Later"].State)
	assert.Empty(t, byName["Later"].StartDate)

	// what a completed sprint shows is what was recorded, as for one completed here: those added after it started are
	// not counted as in it then, and what was finished by then is done
	progress := byName["Sprint 1"].Progress
	assert.Equal(t, 2, progress.Done, "the first story and its sub-task")
	assert.Equal(t, 2, progress.ToDo+progress.InProgress, "carried on, and sent back to the backlog")
	assert.InDelta(t, 13.0, progress.Points, 0.001, "the story's own points are not counted over its sub-task's")
	assert.InDelta(t, 2.0, progress.DonePoints, 0.001)
	assert.Equal(t, 1, byName["Sprint 0"].Progress.Done)

	report, err := items.ListSprintReport(ctx, projectID, byName["Sprint 1"].ID)
	require.NoError(t, err)
	byItem := map[string]*thunderdome.SprintReportItem{}
	for _, r := range report {
		byItem[r.ItemKey] = r
	}
	require.Len(t, byItem, 4)
	read := func(key string) *thunderdome.SprintReportItem {
		var item string
		require.NoError(t, sqlDB.QueryRow(`SELECT item_key FROM thunderdome.project_item WHERE id = $1`, keys[key]).Scan(&item))
		return byItem[item]
	}
	assert.True(t, read("ABC-1").AtStart)
	assert.True(t, read("ABC-1").Done)
	assert.Nil(t, read("ABC-1").EndPoints, "counted at its sub-task")
	assert.True(t, read("ABC-6").Done)
	assert.InDelta(t, 2.0, *read("ABC-6").EndPoints, 0.001)
	assert.False(t, read("ABC-2").Done, "finished after it was completed")
	assert.True(t, read("ABC-2").AtStart)
	assert.False(t, read("ABC-3").AtStart, "added after it started")
	assert.True(t, read("ABC-3").AtEnd)
	assert.False(t, read("ABC-3").Done)

	// each work item is in the sprint it is in now, if any
	inSprint := func(key string) string {
		var name *string
		require.NoError(t, sqlDB.QueryRow(`SELECT sp.name FROM thunderdome.project_item i LEFT JOIN thunderdome.project_sprint sp ON sp.id = i.sprint_id
			WHERE i.id = $1`, keys[key]).Scan(&name))
		if name == nil {
			return ""
		}
		return *name
	}
	assert.Equal(t, "Sprint 1", inSprint("ABC-1"), "finished, so it stays in the sprint")
	assert.Equal(t, "Board B", inSprint("ABC-2"), "of those running, the one that stayed running")
	assert.Equal(t, "", inSprint("ABC-3"), "unfinished in a completed sprint, so back in the backlog")
	assert.Equal(t, "Later", inSprint("ABC-4"))
	assert.Equal(t, "", inSprint("ABC-5"))

	// releases are joined by name, and an item is in one
	var released int
	require.NoError(t, sqlDB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_release WHERE project_id = $1 AND LOWER(name) = '1.0'`, projectID).Scan(&released))
	assert.Equal(t, 1, released, "the project's own is joined")
	releaseOf := func(key string) string {
		var name *string
		require.NoError(t, sqlDB.QueryRow(`SELECT r.name FROM thunderdome.project_item i LEFT JOIN thunderdome.project_release r ON r.id = i.release_id
			WHERE i.id = $1`, keys[key]).Scan(&name))
		if name == nil {
			return ""
		}
		return *name
	}
	assert.Equal(t, "1.0", releaseOf("ABC-1"))
	assert.Equal(t, "2.0", releaseOf("ABC-5"), "the latest, and one with no date is later than those with")
	assert.Equal(t, "", releaseOf("ABC-4"))
	var upcoming bool
	require.NoError(t, sqlDB.QueryRow(`SELECT released_at IS NULL FROM thunderdome.project_release WHERE project_id = $1 AND name = '2.0'`, projectID).Scan(&upcoming))
	assert.True(t, upcoming)
}

func TestImportedRunningSprintIsPlannedWhenTheProjectHasOne(t *testing.T) {
	ctx := context.Background()
	running := thunderdome.ImportSprint{ID: "2", Name: "Imported run", State: thunderdome.ImportSprintActive,
		StartDate: at(2026, 1, 19, 9), EndDate: at(2026, 2, 2, 9)}
	one := thunderdome.ImportItem{
		ID: "id-ABC-1", Key: "ABC-1", Title: "One", Type: "Story", Status: "Open", StatusCategory: "todo", Labels: []string{},
		Sprints: []thunderdome.ImportSprint{running}, CreatedAt: at(2026, 1, 1, 9),
	}

	items, projectID, keys, sqlDB := importGroups(t, "RUN", []thunderdome.ImportItem{one}, func(sqlDB *sql.DB, projectID string) {
		_, err := sqlDB.Exec(`INSERT INTO thunderdome.project_sprint (project_id, name, started_at, start_date, end_date)
			VALUES ($1, 'Ours', NOW(), CURRENT_DATE, CURRENT_DATE + 7)`, projectID)
		require.NoError(t, err)
	})

	sprints, err := items.ListSprints(ctx, projectID, "")
	require.NoError(t, err)
	states := map[string]string{}
	for _, sp := range sprints {
		states[sp.Name] = sp.State
	}
	assert.Equal(t, map[string]string{"Ours": "active", "Imported run": "planned"}, states)
	// the item is in it all the same
	var name string
	require.NoError(t, sqlDB.QueryRow(`SELECT sp.name FROM thunderdome.project_item i JOIN thunderdome.project_sprint sp
		ON sp.id = i.sprint_id WHERE i.id = $1`, keys["ABC-1"]).Scan(&name))
	assert.Equal(t, "Imported run", name)
}

func TestImportedSprintsOfTheSameNameAreKeptApart(t *testing.T) {
	ctx := context.Background()
	a := thunderdome.ImportSprint{ID: "5", Name: "Sprint 1", State: thunderdome.ImportSprintFuture}
	b := thunderdome.ImportSprint{ID: "6", Name: "sprint 1", State: thunderdome.ImportSprintFuture}
	issue := func(key string, sp thunderdome.ImportSprint) thunderdome.ImportItem {
		return thunderdome.ImportItem{
			ID: "id-" + key, Key: key, Title: key, Type: "Story", Status: "Open", StatusCategory: "todo", Labels: []string{},
			Sprints: []thunderdome.ImportSprint{sp},
		}
	}

	items, projectID, _, _ := importGroups(t, "SAM", []thunderdome.ImportItem{issue("ABC-1", a), issue("ABC-2", b)}, nil)

	sprints, err := items.ListSprints(ctx, projectID, "")
	require.NoError(t, err)
	names := []string{}
	for _, sp := range sprints {
		names = append(names, sp.Name)
	}
	assert.ElementsMatch(t, []string{"Sprint 1", "sprint 1 (6)"}, names)
}
