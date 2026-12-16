package db_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// run writes every staged issue of an import, as the worker does
func runImport(t *testing.T, imports *integration.Service, items *workitem.Service, imp thunderdome.ProjectImport) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, imports.StartImportRun(ctx, imp.ProjectID, imp.ID))
	running, err := imports.GetImport(ctx, imp.ProjectID, imp.ID)
	require.NoError(t, err)

	for {
		remaining, err := items.WriteImportChunk(ctx, running, 2)
		require.NoError(t, err)
		if remaining == 0 {
			break
		}
	}
	require.NoError(t, items.WriteImportSprintRecords(ctx, running))
	require.NoError(t, items.WriteImportLinks(ctx, running))
	require.NoError(t, imports.FinishImport(ctx, imp.ID))
}

func TestWritingAnImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('writing') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id, last_item_number) VALUES ('WRT', 'Writing', $1, 1) RETURNING id`,
		teamID)
	ada := insertID(t, d,
		`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ('Ada', 'ada@example.com', 'REGISTERED', true) RETURNING id`)
	for _, id := range []string{importer, ada} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		require.NoError(t, err)
	}

	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	atLevel := func(level int) string {
		for _, entry := range lookups.Types {
			if entry.HierarchyLevel == level && !entry.Hidden {
				return entry.ID
			}
		}
		t.Fatalf("no type at level %d", level)
		return ""
	}
	mapping := thunderdome.ImportMapping{
		Types:      map[string]string{"Epic": atLevel(0), "Story": atLevel(1), "Sub-task": atLevel(2)},
		Statuses:   map[string]string{"Open": lookups.Statuses[0].ID},
		Priorities: map[string]string{"High": lookups.Priorities[0].ID},
		People:     map[string]string{"a": ada},
	}

	moment := time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)
	issue := func(key string, kind string, parent string) thunderdome.ImportItem {
		return thunderdome.ImportItem{
			ID: "id-" + key, Key: key, URL: "https://a.atlassian.net/browse/" + key, Title: "Title " + key, Type: kind,
			IsSubTask: kind == "Sub-task", Status: "Open", ParentKey: parent, Labels: []string{},
			CreatedAt: moment, UpdatedAt: moment.Add(time.Hour),
		}
	}
	epic := issue("ABC-1", "Epic", "")
	rich := issue("ABC-5", "Story", "ABC-1")
	rich.DescriptionHTML = `<p>Hi <b>there</b></p><script>alert(1)</script>`
	rich.Priority, rich.StoryPoints = "High", "5"
	rich.Assignee = &thunderdome.ImportPerson{ID: "a", Name: "Ada", Email: "ada@example.com"}
	rich.Reporter = &thunderdome.ImportPerson{ID: "b", Name: "Bob Outsider"}
	rich.Labels = []string{"web", "WEB", "", "l1", "l2", "l3", "l4", "l5", "l6", "l7", "l8", "l9", "l10"}
	rich.AcceptanceCriteria = []thunderdome.ImportAcceptanceCriterion{{Text: "Works", Met: true}, {Text: "Documented"}}
	rich.Links = []thunderdome.ImportLink{{Kind: "Blocks", Key: "ABC-6", Outward: true}}
	rich.Comments = []thunderdome.ImportComment{
		{ID: "c1", Author: rich.Assignee, BodyHTML: "<p>First <b>words</b></p><script>alert(1)</script>",
			CreatedAt: moment.Add(2 * time.Hour), UpdatedAt: moment.Add(3 * time.Hour)},
		{ID: "c2", Author: &thunderdome.ImportPerson{ID: "rae", Name: "Rae Reporter"}, BodyHTML: "<p>From outside</p>",
			CreatedAt: moment.Add(4 * time.Hour), UpdatedAt: moment.Add(4 * time.Hour)},
		// nothing to say is not a comment
		{ID: "c3", Author: rich.Assignee, BodyHTML: "<p> </p>", CreatedAt: moment},
		{ID: "c4", BodyHTML: "<p>Nobody wrote this</p>", CreatedAt: moment.Add(5 * time.Hour)},
	}
	rich.CommentCount = 4
	second := issue("ABC-6", "Story", "ABC-1")
	second.Links = []thunderdome.ImportLink{{Kind: "Blocks", Key: "ABC-5"}}
	// a sub-task straight under an epic doesn't fit, so it is related to it
	misfit := issue("ABC-7", "Sub-task", "ABC-1")
	fits := issue("ABC-8", "Sub-task", "ABC-5")
	// a number the project has already issued is not kept
	low := issue("ABC-1000000000000", "Story", "")
	low.Title = strings.Repeat("é", 300)
	small := issue("ABC-2", "Story", "")
	// an issue whose parent is in another project
	orphan := issue("ABC-9", "Story", "OTHER-1")

	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	staged := []thunderdome.ImportItem{second, fits, misfit, rich, low, orphan, small, epic}
	_, err = imports.AddScanned(ctx, imp.ID, staged, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: len(staged)}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))

	// nothing is written until the import is started
	_, err = items.WriteImportChunk(ctx, imp, 10)
	assert.ErrorIs(t, err, thunderdome.ErrImportState)

	runImport(t, imports, items, imp)

	done, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateDone, done.State)
	require.NotNil(t, done.Progress)
	assert.Equal(t, thunderdome.ImportProgress{Created: 8}, *done.Progress)

	type row struct {
		id, key, title, parent, reporterText, assigneeText, externalID, externalLink string
		created, updated                                                             time.Time
	}
	read := func(source string) row {
		var r row
		var itemID string
		require.NoError(t, d.DB.QueryRow(
			`SELECT item_id FROM thunderdome.project_import_item WHERE import_id = $1 AND source_key = $2`, imp.ID, source,
		).Scan(&itemID))
		require.NoError(t, d.DB.QueryRow(
			`SELECT id, item_key, title, COALESCE(parent_id::text, ''), imported_reporter, imported_assignee,
				external_reference_id, external_reference_link, created_at, updated_at
			FROM thunderdome.project_item WHERE id = $1`, itemID,
		).Scan(&r.id, &r.key, &r.title, &r.parent, &r.reporterText, &r.assigneeText, &r.externalID, &r.externalLink,
			&r.created, &r.updated))
		return r
	}

	// numbers above what the project had issued are kept, the others take the next free
	assert.Equal(t, "WRT-5", read("ABC-5").key)
	assert.Equal(t, "WRT-6", read("ABC-6").key)
	assert.Equal(t, "WRT-7", read("ABC-7").key)
	assert.Equal(t, "WRT-8", read("ABC-8").key)
	assert.Equal(t, "WRT-2", read("ABC-2").key)
	var lastIssued int
	require.NoError(t, d.DB.QueryRow(`SELECT last_item_number FROM thunderdome.project WHERE id = $1`, projectID).Scan(&lastIssued))
	assert.Equal(t, 11, lastIssued, "the three issued fresh follow the highest kept, which was 9")
	var keys int
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(DISTINCT item_key) FROM thunderdome.project_item WHERE project_id = $1`, projectID).Scan(&keys))
	assert.Equal(t, 8, keys)

	story := read("ABC-5")
	epicRow := read("ABC-1")
	assert.Equal(t, epicRow.id, story.parent, "a story under an epic stays under it")
	assert.Equal(t, story.id, read("ABC-8").parent)
	assert.Empty(t, read("ABC-7").parent, "a sub-task under an epic doesn't fit")
	assert.Empty(t, read("ABC-9").parent, "a parent that isn't imported")
	assert.Equal(t, "ABC-5", story.externalID)
	assert.Equal(t, "https://a.atlassian.net/browse/ABC-5", story.externalLink)
	assert.Equal(t, "Bob Outsider", story.reporterText)
	assert.Empty(t, story.assigneeText, "Ada has an account")
	assert.True(t, story.created.Equal(moment), "the issue's own time is kept")
	assert.True(t, story.updated.Equal(moment.Add(time.Hour)))
	assert.Equal(t, 255, len([]rune(read("ABC-1000000000000").title)))

	var description, labels, reporter string
	var points string
	require.NoError(t, d.DB.QueryRow(
		`SELECT description, array_to_string(labels, ','), COALESCE(reporter_id::text, ''), story_points
		FROM thunderdome.project_item WHERE id = $1`, story.id).Scan(&description, &labels, &reporter, &points))
	assert.NotContains(t, description, "script")
	assert.Contains(t, description, "there")
	assert.Equal(t, "web,l1,l2,l3,l4,l5,l6,l7,l8,l9", labels, "ten labels, none repeated")
	assert.Empty(t, reporter)
	assert.Equal(t, "5", points)
	var assigned string
	require.NoError(t, d.DB.QueryRow(
		`SELECT user_id FROM thunderdome.project_item_assignee WHERE item_id = $1`, story.id).Scan(&assigned))
	assert.Equal(t, ada, assigned)

	// the names of people without an account come back with the item
	fetched, err := items.GetItem(ctx, projectID, story.id)
	require.NoError(t, err)
	assert.Equal(t, 2, fetched.AcceptanceTotal)
	assert.Equal(t, 1, fetched.AcceptanceMet)
	criteria, err := items.ListItemAcceptanceCriteria(ctx, projectID, story.id)
	require.NoError(t, err)
	require.Len(t, criteria, 2)
	assert.Equal(t, "Works", criteria[0].Text)
	assert.True(t, criteria[0].Met)
	assert.False(t, criteria[1].Met)
	assert.Equal(t, "Bob Outsider", fetched.ImportedReporter)
	assert.Empty(t, fetched.ImportedAssignee)
	assert.Nil(t, fetched.Reporter)

	// the comments come with the item, as they were written, by those who are matched or with the name written
	comments, err := items.ListItemComments(ctx, projectID, story.id)
	require.NoError(t, err)
	require.Len(t, comments, 3, "the empty one is left out")
	assert.Equal(t, ada, comments[0].Author.ID)
	assert.Empty(t, comments[0].ImportedAuthor)
	assert.NotContains(t, comments[0].Content, "script")
	assert.Contains(t, comments[0].Content, "words")
	assert.True(t, comments[0].CreatedAt.Equal(moment.Add(2*time.Hour)), "written when it was")
	assert.True(t, comments[0].IsEdited)
	assert.Nil(t, comments[1].Author)
	assert.Equal(t, "Rae Reporter", comments[1].ImportedAuthor)
	assert.False(t, comments[1].IsEdited)
	assert.Nil(t, comments[2].Author)
	assert.Empty(t, comments[2].ImportedAuthor)

	// the link back, one history entry, and nobody told or watching
	var links, imported, watchers, notifications int
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.external_link WHERE project_item_id = $1 AND external_id = 'id-ABC-5'
			AND origin = 'imported' AND external_key = 'ABC-5'`, story.id).Scan(&links))
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1`, story.id).Scan(&imported))
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.project_item_watcher w JOIN thunderdome.project_item i ON i.id = w.item_id
		WHERE i.project_id = $1`, projectID).Scan(&watchers))
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.notification`).Scan(&notifications))
	assert.Equal(t, 1, links)
	assert.Equal(t, 1, imported)
	assert.Zero(t, watchers)
	assert.Zero(t, notifications)
	var field, name string
	require.NoError(t, d.DB.QueryRow(
		`SELECT field, new_value->0->>'name' FROM thunderdome.project_item_history WHERE item_id = $1`, story.id).Scan(&field, &name))
	assert.Equal(t, thunderdome.ItemHistoryImported, field)
	assert.Equal(t, "ABC-5", name)

	// the links, said by both ends and made once, and the parent that couldn't be kept as related
	linkType := func(source string, target string) string {
		var linkType string
		err := d.DB.QueryRow(
			`SELECT link_type FROM thunderdome.project_item_link WHERE source_item_id = $1 AND target_item_id = $2`,
			read(source).id, read(target).id).Scan(&linkType)
		if err != nil {
			return fmt.Sprint("none: ", err)
		}
		return linkType
	}
	assert.Equal(t, "blocks", linkType("ABC-5", "ABC-6"))
	assert.Equal(t, "relates", linkType("ABC-7", "ABC-1"))
	var linkCount int
	require.NoError(t, d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.project_item_link l JOIN thunderdome.project_item i ON i.id = l.source_item_id
		WHERE i.project_id = $1`, projectID).Scan(&linkCount))
	assert.Equal(t, 2, linkCount)

	// importing the same project again adds nothing, whatever was done to the items since
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET title = 'Edited' WHERE id = $1`, story.id)
	require.NoError(t, err)
	again, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, again.ID, append(staged, issue("ABC-10", "Sub-task", "ABC-5")), "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, again.ID, thunderdome.ImportSummary{Total: 9}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, again.ID, mapping))
	runImport(t, imports, items, again)

	second2, err := imports.GetImport(ctx, projectID, again.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportProgress{Created: 1, Skipped: 8}, *second2.Progress)
	var total, edited int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`, projectID).Scan(&total))
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE title = 'Edited'`).Scan(&edited))
	assert.Equal(t, 9, total)
	assert.Equal(t, 1, edited)
	// the one that is new went under the parent an earlier import made
	var parent string
	require.NoError(t, d.DB.QueryRow(
		`SELECT COALESCE(parent_id::text, '') FROM thunderdome.project_item WHERE project_id = $1 AND external_reference_id = 'ABC-10'`,
		projectID).Scan(&parent))
	assert.Equal(t, story.id, parent)
}

func TestWritingAnImportSurvivesOneBadIssueAndCancelling(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('bad') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BAD', 'Bad', $1) RETURNING id`, teamID)
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	var storyType string
	for _, entry := range lookups.Types {
		if entry.HierarchyLevel == 1 {
			storyType = entry.ID
			break
		}
	}
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{"Story": storyType},
		// a status of nowhere, which the database refuses
		Statuses:   map[string]string{"Good": lookups.Statuses[0].ID, "Broken": "00000000-0000-0000-0000-000000000001"},
		Priorities: map[string]string{}, People: map[string]string{},
	}
	issue := func(key string, status string) thunderdome.ImportItem {
		return thunderdome.ImportItem{ID: "id-" + key, Key: key, Title: key, Type: "Story", Status: status, Labels: []string{}}
	}
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, imp.ID, []thunderdome.ImportItem{
		issue("ABC-1", "Good"), issue("ABC-2", "Broken"), issue("ABC-3", "Good"),
	}, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: 3}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))

	require.NoError(t, imports.StartImportRun(ctx, projectID, imp.ID))
	running, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	remaining, err := items.WriteImportChunk(ctx, running, 1)
	require.NoError(t, err)
	assert.Equal(t, 2, remaining)

	// cancelled part way: what was written stays, nothing more is
	require.NoError(t, imports.CancelImport(ctx, projectID, imp.ID))
	_, err = items.WriteImportChunk(ctx, running, 10)
	assert.ErrorIs(t, err, thunderdome.ErrImportState)
	var written int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`, projectID).Scan(&written))
	assert.Equal(t, 1, written)

	// the project is free for another, which meets the issue that fails and writes the rest
	again, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "ABC",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, again.ID, []thunderdome.ImportItem{
		issue("ABC-1", "Good"), issue("ABC-2", "Broken"), issue("ABC-3", "Good"),
	}, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, again.ID, thunderdome.ImportSummary{Total: 3}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, again.ID, mapping))
	runImport(t, imports, items, again)

	result, err := imports.GetImport(ctx, projectID, again.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.ImportStateDone, result.State)
	assert.Equal(t, thunderdome.ImportProgress{Created: 1, Skipped: 1, Failed: 1}, *result.Progress)
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project_item WHERE project_id = $1`, projectID).Scan(&written))
	assert.Equal(t, 2, written, "ABC-1 was written by the first import, ABC-3 by the second")

	// an import can't be started twice, nor before its mapping is chosen
	assert.ErrorIs(t, imports.StartImportRun(ctx, projectID, again.ID), thunderdome.ErrImportState)
	assert.ErrorIs(t, imports.StartImportRun(ctx, projectID, "00000000-0000-0000-0000-000000000009"), thunderdome.ErrImportNotFound)
}
