package db_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// readExport opens an export, by the name of each file
func readExport(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)

	files := map[string][]byte{}
	for _, f := range archive.File {
		r, err := f.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(r)
		require.NoError(t, err)
		require.NoError(t, r.Close())
		files[f.Name] = content
	}

	return files
}

func jsonLines(t *testing.T, data []byte) []map[string]any {
	t.Helper()
	rows := make([]map[string]any, 0)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var row map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &row))
		rows = append(rows, row)
	}

	return rows
}

func TestProjectExport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	_, err := d.DB.Exec(`UPDATE thunderdome.users SET email = 'author@example.com' WHERE id = $1`, author)
	require.NoError(t, err)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "story").ID
	first, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: "first", TypeID: task})
	require.NoError(t, err)
	second, err := items.CreateItem(ctx, f.teamProject, author, thunderdome.ItemInput{Title: "second", TypeID: task})
	require.NoError(t, err)
	require.NoError(t, items.AddItemRelation(ctx, f.teamProject, first.ID, thunderdome.ItemViewer{UserID: author, IsAdmin: true},
		thunderdome.ItemRelationBlocks, second.ID))
	kept, err := items.CreateItemComment(ctx, f.teamProject, first.ID, author, "", "<p>a comment</p>")
	require.NoError(t, err)
	require.NoError(t, items.ReactToItemComment(ctx, f.teamProject, first.ID, kept.ID, author, "👍"))
	gone, err := items.CreateItemComment(ctx, f.teamProject, first.ID, author, "", "<p>secret words</p>")
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item_comment SET deleted_at = now() WHERE id = $1`, gone.ID)
	require.NoError(t, err)
	attached, err := items.CreateItemAttachment(ctx, f.teamProject, first.ID, author,
		thunderdome.ItemAttachmentFile{Name: "../notes.txt", ContentType: "text/plain", Data: []byte("some notes")}, 1<<20)
	require.NoError(t, err)
	missing, err := items.CreateItemAttachment(ctx, f.teamProject, first.ID, author,
		thunderdome.ItemAttachmentFile{Name: "lost.txt", ContentType: "text/plain", Data: []byte("lost")}, 1<<20)
	require.NoError(t, err)
	var lostKey string
	require.NoError(t, d.DB.QueryRow(`SELECT storage_key FROM thunderdome.project_item_attachment WHERE id = $1`,
		missing.ID).Scan(&lostKey))
	pixel := []byte("\x89PNG\r\n\x1a\nnot really a picture")
	imageID, err := items.CreateImage(ctx, f.teamProject, author,
		thunderdome.ProjectImage{ContentType: "image/png", Data: pixel}, 1<<20)
	require.NoError(t, err)
	_, err = projects.CreateProjectUpdate(ctx, f.teamProject, author,
		thunderdome.ProjectUpdateInput{Health: thunderdome.RoadmapHealthOnHold, Body: "paused"})
	require.NoError(t, err)
	_, err = d.DB.Exec(`INSERT INTO thunderdome.project_webhook (project_id, url, secret, secret_version, events, created_by)
		VALUES ($1, 'https://example.com/hook', 'hook-secret', 1, '{}', $2)`, f.teamProject, author)
	require.NoError(t, err)
	// a wiki page of the project with a picture and a file, and one of the team's, which isn't the project's
	pages := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	scope := thunderdome.WikiScope{ProjectID: f.teamProject}
	wikiID, err := pages.EnsureWiki(ctx, scope)
	require.NoError(t, err)
	pictureID, err := pages.CreateImage(ctx, scope, wikiID, author,
		thunderdome.ProjectImage{ContentType: "image/png", Data: pixel}, 1<<20)
	require.NoError(t, err)
	planID, err := pages.CreateAttachment(ctx, scope, wikiID, author,
		thunderdome.ItemAttachmentFile{Name: "plan.txt", ContentType: "text/plain", Data: []byte("the plan")}, 1<<20)
	require.NoError(t, err)
	pageID, err := pages.CreatePage(ctx, wikiID, author, nil,
		thunderdome.WikiPageInput{Title: "Handbook", BodyHTML: "<p>read me</p>"})
	require.NoError(t, err)
	require.NoError(t, pages.DeletePage(ctx, wikiID, pageID, author, true))
	var teamID string
	require.NoError(t, d.DB.QueryRow(`SELECT team_id FROM thunderdome.project WHERE id = $1`, f.teamProject).
		Scan(&teamID))
	teamWiki, err := pages.EnsureWiki(ctx, thunderdome.WikiScope{TeamID: teamID})
	require.NoError(t, err)
	_, err = pages.CreatePage(ctx, teamWiki, author, nil,
		thunderdome.WikiPageInput{Title: "Team secrets", BodyHTML: "<p>not this</p>"})
	require.NoError(t, err)
	// time that isn't on a work item, by someone who did nothing else in the project, and a ceremony with all that hangs
	// off it
	timer, attendee := insertUser(t, d), insertUser(t, d)
	canceller, responder, dismisser := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	category := insert(`INSERT INTO thunderdome.project_time_category (project_id, name)
		VALUES ($1, 'Workshop') RETURNING id`, f.teamProject)
	entry := insert(`INSERT INTO thunderdome.project_time_entry (project_id, user_id, category_id, minutes, started_at)
		VALUES ($1, $2, $3, 30, now()) RETURNING id`, f.teamProject, timer, category)
	ceremony := insert(`INSERT INTO thunderdome.project_ceremony
		(project_id, category_id, title, duration_minutes, start_time, time_zone, weekdays, start_date, all_members)
		VALUES ($1, $2, 'Standup', 15, '09:00', 'UTC', 62, '2026-01-05', false) RETURNING id`, f.teamProject, category)
	insert(`INSERT INTO thunderdome.project_ceremony_attendee (ceremony_id, user_id) VALUES ($1, $2)
		RETURNING user_id`, ceremony, attendee)
	insert(`INSERT INTO thunderdome.project_ceremony_cancellation (ceremony_id, occurrence_date, cancelled_by)
		VALUES ($1, '2026-01-06', $2) RETURNING ceremony_id`, ceremony, canceller)
	insert(`INSERT INTO thunderdome.project_ceremony_response (ceremony_id, user_id, occurrence_date, status)
		VALUES ($1, $2, '2026-01-07', 'SKIPPED') RETURNING ceremony_id`, ceremony, responder)
	insert(`INSERT INTO thunderdome.project_ceremony_setting (project_id, subtract_from_capacity)
		VALUES ($1, true) RETURNING project_id`, f.teamProject)
	insert(`INSERT INTO thunderdome.project_time_suggestion_answer (project_id, user_id, source_type, source_id, status)
		VALUES ($1, $2, 'RETRO', gen_random_uuid(), 'DISMISSED') RETURNING project_id`, f.teamProject, dismisser)
	// another project's time stays out
	otherEntry := insert(`INSERT INTO thunderdome.project_time_entry (project_id, user_id, category_id, minutes, started_at)
		VALUES ($1, $2, $3, 10, now())
		RETURNING id`, f.soloProject, author, insert(`INSERT INTO thunderdome.project_time_category (project_id, name)
		VALUES ($1, 'Theirs') RETURNING id`, f.soloProject))
	// something of another project, which must not be in the export
	soloLookups, err := items.GetProjectItemLookups(ctx, f.soloProject)
	require.NoError(t, err)
	other, err := items.CreateItem(ctx, f.soloProject, author,
		thunderdome.ItemInput{Title: "another project", TypeID: findLookup(soloLookups.Types, "task").ID})
	require.NoError(t, err)

	t.Run("holds the records and files of the project, and what is behind a link", func(t *testing.T) {
		// the bytes of one attachment are gone, which is told in the manifest and doesn't stop the export
		backend, err := store.Backend("filesystem")
		require.NoError(t, err)
		require.NoError(t, backend.Delete(ctx, lostKey))

		var out bytes.Buffer
		require.NoError(t, items.ExportProject(ctx, f.teamProject, &out))
		files := readExport(t, out.Bytes())

		assert.Contains(t, files, "README.md")
		titles := []string{}
		for _, row := range jsonLines(t, files["data/items.jsonl"]) {
			titles = append(titles, row["title"].(string))
			assert.NotContains(t, row, "search_text")
		}
		assert.ElementsMatch(t, []string{"first", "second"}, titles)
		assert.NotContains(t, string(files["data/items.jsonl"]), other.ID)

		assert.Len(t, jsonLines(t, files["data/links.jsonl"]), 1)
		comments := jsonLines(t, files["data/comments.jsonl"])
		require.Len(t, comments, 2)
		assert.NotContains(t, string(files["data/comments.jsonl"]), "secret words")
		reactions := jsonLines(t, files["data/comment_reactions.jsonl"])
		require.Len(t, reactions, 1)
		assert.Equal(t, "👍", reactions[0]["reaction"])
		assert.NotEmpty(t, jsonLines(t, files["data/history.jsonl"]))
		assert.Equal(t, "paused", jsonLines(t, files["data/status_updates.jsonl"])[0]["body"])
		assert.NotEmpty(t, jsonLines(t, files["data/item_statuses.jsonl"]))

		// a name that tried to leave its folder is a plain name
		assert.Equal(t, []byte("some notes"), files["attachments/"+attached.ID+"/_notes.txt"])
		assert.Equal(t, pixel, files["images/"+imageID+".png"])

		// the wiki, its trash too, with its history and files, and no other owner's
		wikiPages := jsonLines(t, files["data/wiki_pages.jsonl"])
		require.Len(t, wikiPages, 1)
		assert.Equal(t, "Handbook", wikiPages[0]["title"])
		assert.NotEmpty(t, wikiPages[0]["deleted_at"])
		assert.NotContains(t, wikiPages[0], "search_text")
		assert.Len(t, jsonLines(t, files["data/wiki_page_versions.jsonl"]), 1)
		assert.Len(t, jsonLines(t, files["data/wiki_files.jsonl"]), 2)
		assert.NotContains(t, string(files["data/wiki_files.jsonl"]), "storage_key")
		assert.Equal(t, pixel, files["wiki/files/"+pictureID+".png"])
		assert.Equal(t, []byte("the plan"), files["wiki/attachments/"+planID+"/plan.txt"])
		attachmentRows := string(files["data/attachments.jsonl"])
		assert.NotContains(t, attachmentRows, "storage_key")
		assert.NotContains(t, string(files["data/images.jsonl"]), "\"data\"")

		var manifest thunderdome.ProjectExportManifest
		require.NoError(t, json.Unmarshal(files["manifest.json"], &manifest))
		assert.Equal(t, thunderdome.ProjectExportFormat, manifest.Format)
		assert.Equal(t, thunderdome.ProjectExportVersion, manifest.Version)
		assert.Equal(t, "TEAM", manifest.Project.ProjectKey)
		assert.Equal(t, 2, manifest.Records["items"])
		assert.Equal(t, 2, manifest.Attachments.Exported)
		assert.Equal(t, []string{missing.ID}, manifest.Attachments.Missing)
		assert.Equal(t, 2, manifest.Images.Exported)
	})

	t.Run("holds the time that isn't on a work item and the ceremonies", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, items.ExportProject(ctx, f.teamProject, &out))
		files := readExport(t, out.Bytes())

		entries := jsonLines(t, files["data/time_entries.jsonl"])
		require.Len(t, entries, 1)
		assert.Equal(t, entry, entries[0]["id"])
		assert.NotContains(t, string(files["data/time_entries.jsonl"]), otherEntry)
		assert.Contains(t, string(files["data/time_categories.jsonl"]), category)
		for _, name := range []string{
			"ceremonies", "ceremony_attendees", "ceremony_cancellations", "ceremony_responses", "ceremony_settings",
			"time_suggestion_answers",
		} {
			assert.Len(t, jsonLines(t, files["data/"+name+".jsonl"]), 1, name)
		}

		people := []any{}
		for _, row := range jsonLines(t, files["data/people.jsonl"]) {
			people = append(people, row["id"])
		}
		assert.ElementsMatch(t, []any{author, timer, attendee, canceller, responder, dismisser}, people)
	})

	t.Run("leaves out secrets and email addresses", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, items.ExportProject(ctx, f.teamProject, &out))
		files := readExport(t, out.Bytes())

		hooks := jsonLines(t, files["data/webhooks.jsonl"])
		require.Len(t, hooks, 1)
		assert.Equal(t, "https://example.com/hook", hooks[0]["url"])
		for name, content := range files {
			assert.NotContains(t, string(content), "hook-secret", name)
			assert.NotContains(t, string(content), "author@example.com", name)
		}
		people := jsonLines(t, files["data/people.jsonl"])
		require.NotEmpty(t, people)
		for _, person := range people {
			assert.NotContains(t, person, "email")
		}
	})

	t.Run("an unknown project is not found, and nothing is written", func(t *testing.T) {
		var out bytes.Buffer
		err := items.ExportProject(ctx, "00000000-0000-4000-8000-000000000000", &out)

		assert.ErrorIs(t, err, thunderdome.ErrProjectNotFound)
		assert.Zero(t, out.Len())
	})

	t.Run("an archived project can be exported", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project SET archived_at = now() WHERE id = $1`, f.soloProject)
		require.NoError(t, err)

		var out bytes.Buffer
		require.NoError(t, items.ExportProject(ctx, f.soloProject, &out))
		assert.Len(t, jsonLines(t, readExport(t, out.Bytes())["data/items.jsonl"]), 1)
	})

	t.Run("one export of a project runs at a time", func(t *testing.T) {
		release := make(chan struct{})
		started := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			done <- items.ExportProject(ctx, f.teamProject, &blockingWriter{started: started, release: release})
		}()
		<-started

		err := items.ExportProject(ctx, f.teamProject, io.Discard)
		assert.ErrorIs(t, err, thunderdome.ErrProjectExportBusy)
		assert.NoError(t, items.ExportProject(ctx, f.soloProject, io.Discard), "another project is not held up")

		close(release)
		require.NoError(t, <-done)
		assert.NoError(t, items.ExportProject(ctx, f.teamProject, io.Discard), "and it can be done again after")
	})
}

// blockingWriter holds an export on its first write until it is released
type blockingWriter struct {
	started chan struct{}
	release chan struct{}
	once    bool
}

func (b *blockingWriter) Write(p []byte) (int, error) {
	if !b.once {
		b.once = true
		close(b.started)
		<-b.release
	}

	return len(p), nil
}
