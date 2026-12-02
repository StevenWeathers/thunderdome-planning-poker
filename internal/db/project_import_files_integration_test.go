package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCopyingTheFilesOfAnImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	importer := insertUser(t, d)
	ada := insertID(t, d,
		`INSERT INTO thunderdome.users (name, email, type, verified) VALUES ('Ada', 'ada-files@example.com', 'REGISTERED', true) RETURNING id`)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('files import') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FLS', 'Files', $1) RETURNING id`, teamID)
	for _, id := range []string{importer, ada} {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, id)
		require.NoError(t, err)
	}
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	var story string
	for _, entry := range lookups.Types {
		if entry.HierarchyLevel == thunderdome.ItemLevelStandard && !entry.Hidden {
			story = entry.ID
			break
		}
	}
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{"Story": story}, Statuses: map[string]string{"Open": lookups.Statuses[0].ID},
		Priorities: map[string]string{}, People: map[string]string{"ada": ada}, IncludeAttachments: true,
	}

	moment := time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)
	issue := func(key string, files ...thunderdome.ImportAttachment) thunderdome.ImportItem {
		return thunderdome.ImportItem{
			ID: "id-" + key, Key: key, Title: key, Type: "Story", Status: "Open", Labels: []string{},
			Attachments: files, CreatedAt: moment, UpdatedAt: moment,
		}
	}
	withFiles := issue("FLS-1",
		thunderdome.ImportAttachment{ID: "10", Name: "notes.txt", Author: &thunderdome.ImportPerson{ID: "ada", Name: "Ada"}, CreatedAt: moment},
		thunderdome.ImportAttachment{ID: "11", Name: "log.txt", Author: &thunderdome.ImportPerson{ID: "bob", Name: "Bob Outsider"}, CreatedAt: moment},
		thunderdome.ImportAttachment{ID: "12", Name: "anon.txt"},
	)
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "FLS",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, imp.ID, []thunderdome.ImportItem{withFiles, issue("FLS-2")}, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: 2}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
	require.NoError(t, imports.StartImportRun(ctx, projectID, imp.ID))
	running, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	for {
		remaining, err := items.WriteImportChunk(ctx, running, 10)
		require.NoError(t, err)
		if remaining == 0 {
			break
		}
	}

	t.Run("the files wait until the issues are written, and only issues with files are asked for", func(t *testing.T) {
		before, err := items.NextImportFiles(ctx, running, 10)
		require.NoError(t, err)
		require.Len(t, before, 1)
		assert.Equal(t, "FLS-1", before[0].SourceKey)
		assert.Len(t, before[0].Attachments, 3)

		copying, err := items.StartImportFiles(ctx, running)
		require.NoError(t, err)
		assert.True(t, copying)
		again, err := imports.GetImport(ctx, projectID, imp.ID)
		require.NoError(t, err)
		assert.True(t, again.CopyingFiles)
		running = again
	})

	task := func() thunderdome.ImportFiles {
		tasks, err := items.NextImportFiles(ctx, running, 10)
		require.NoError(t, err)
		require.Len(t, tasks, 1)

		return tasks[0]
	}
	file := func(name string, text string) thunderdome.ItemAttachmentFile {
		return thunderdome.ItemAttachmentFile{Name: name, ContentType: "text/plain", Data: []byte(text)}
	}
	first := task()

	t.Run("a file is attached as who attached it there, or by name when they have no account", func(t *testing.T) {
		for _, a := range first.Attachments {
			added, err := items.AddImportedAttachment(ctx, running, first.ItemID, a, file(a.Name, "from jira "+a.ID), 1<<20)
			require.NoError(t, err)
			assert.True(t, added)
		}

		list, used, err := items.ListItemAttachments(ctx, projectID, first.ItemID)
		require.NoError(t, err)
		require.Len(t, list, 3)
		assert.Equal(t, int64(len("from jira 10")*3), used)
		byName := map[string]*thunderdome.ItemAttachment{}
		for _, a := range list {
			byName[a.Name] = a
		}
		require.NotNil(t, byName["notes.txt"].CreatedBy)
		assert.Equal(t, ada, byName["notes.txt"].CreatedBy.ID)
		assert.Nil(t, byName["log.txt"].CreatedBy)
		assert.Equal(t, "Bob Outsider", byName["log.txt"].ImportedAuthor)
		assert.Nil(t, byName["anon.txt"].CreatedBy)
		assert.True(t, byName["notes.txt"].CreatedAt.Equal(moment), "it keeps the day it was attached there")

		// the files are kept where they are kept, and the item's history doesn't fill with them
		assert.Equal(t, 3, filesIn(t, dir))
		var history int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.project_item_history WHERE item_id = $1 AND field = 'attachments'`,
			first.ItemID).Scan(&history))
		assert.Zero(t, history)
	})

	t.Run("a file copied again after a restart is not added twice", func(t *testing.T) {
		before := filesIn(t, dir)
		added, err := items.AddImportedAttachment(ctx, running, first.ItemID, first.Attachments[0],
			file("notes.txt", "from jira 10"), 1<<20)

		require.NoError(t, err)
		assert.False(t, added)
		assert.Equal(t, before, filesIn(t, dir), "the file that was kept for it is taken away")
	})

	t.Run("a project that is full takes none", func(t *testing.T) {
		_, err := items.AddImportedAttachment(ctx, running, first.ItemID,
			thunderdome.ImportAttachment{ID: "99", Name: "more.txt"}, file("more.txt", "more"), 5)

		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
	})

	t.Run("finishing an issue counts what became of its files, and it isn't asked for again", func(t *testing.T) {
		require.NoError(t, items.FinishImportFiles(ctx, running, first.SourceKey, 3, 2, 1))

		tasks, err := items.NextImportFiles(ctx, running, 10)
		require.NoError(t, err)
		assert.Empty(t, tasks)
		done, err := imports.GetImport(ctx, projectID, imp.ID)
		require.NoError(t, err)
		require.NotNil(t, done.Progress)
		assert.Equal(t, 3, done.Progress.FilesCopied)
		assert.Equal(t, 2, done.Progress.FilesSkipped)
		assert.Equal(t, 1, done.Progress.FilesFailed)
		assert.True(t, done.Progress.CopyingFiles)

		require.NoError(t, imports.FinishImport(ctx, imp.ID))
		ended, err := imports.GetImport(ctx, projectID, imp.ID)
		require.NoError(t, err)
		assert.False(t, ended.CopyingFiles)
		assert.False(t, ended.Progress.CopyingFiles)
	})

	t.Run("giving up counts the files left as failed", func(t *testing.T) {
		other, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
			ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
			ContainerKey: "FLS",
		})
		require.NoError(t, err)
		mine := issue("FLS-3", thunderdome.ImportAttachment{ID: "20", Name: "a.txt"}, thunderdome.ImportAttachment{ID: "21", Name: "b.txt"})
		_, err = imports.AddScanned(ctx, other.ID, []thunderdome.ImportItem{mine}, "")
		require.NoError(t, err)
		require.NoError(t, imports.FinishScan(ctx, other.ID, thunderdome.ImportSummary{Total: 1}))
		require.NoError(t, imports.SaveImportMapping(ctx, projectID, other.ID, mapping))
		require.NoError(t, imports.StartImportRun(ctx, projectID, other.ID))
		current, err := imports.GetImport(ctx, projectID, other.ID)
		require.NoError(t, err)
		_, err = items.WriteImportChunk(ctx, current, 10)
		require.NoError(t, err)
		_, err = items.WriteImportChunk(ctx, current, 10)
		require.NoError(t, err)
		_, err = items.StartImportFiles(ctx, current)
		require.NoError(t, err)

		require.NoError(t, items.GiveUpImportFiles(ctx, current))

		gave, err := imports.GetImport(ctx, projectID, other.ID)
		require.NoError(t, err)
		assert.Equal(t, 2, gave.Progress.FilesFailed)
		tasks, err := items.NextImportFiles(ctx, current, 10)
		require.NoError(t, err)
		assert.Empty(t, tasks)
	})

	t.Run("nothing is copied unless the mapping asked for it", func(t *testing.T) {
		plain := running
		plain.Mapping = &thunderdome.ImportMapping{}

		copying, err := items.StartImportFiles(ctx, plain)

		require.NoError(t, err)
		assert.False(t, copying)
	})
}

func TestCopyingThePicturesOfAnImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	imports := &integration.Service{DB: d.DB, Logger: d.Logger, AESHashKey: connectionKey}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	importer := insertUser(t, d)
	teamID := insertID(t, d, `INSERT INTO thunderdome.team (name) VALUES ('pictures import') RETURNING id`)
	projectID := insertID(t, d,
		`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PIC', 'Pictures', $1) RETURNING id`, teamID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, teamID, importer)
	require.NoError(t, err)
	lookups, err := items.GetProjectItemLookups(ctx, projectID)
	require.NoError(t, err)
	var story string
	for _, entry := range lookups.Types {
		if entry.HierarchyLevel == thunderdome.ItemLevelStandard && !entry.Hidden {
			story = entry.ID
			break
		}
	}
	mapping := thunderdome.ImportMapping{
		Types: map[string]string{"Story": story}, Statuses: map[string]string{"Open": lookups.Statuses[0].ID},
		Priorities: map[string]string{}, People: map[string]string{}, IncludeAttachments: true,
	}

	issue := thunderdome.ImportItem{
		ID: "id-1", Key: "PIC-1", Title: "Pictures", Type: "Story", Status: "Open", Labels: []string{},
		DescriptionHTML:       `<p>See <a href="https://a.atlassian.net/x">image</a></p>`,
		DescriptionImagesHTML: `<p>See <img src="https://a.atlassian.net/x" alt="x"/></p>`,
		Comments: []thunderdome.ImportComment{
			{ID: "c1", BodyHTML: `<p>Shown <a href="https://a.atlassian.net/y">image</a></p>`,
				ImagesHTML: `<p>Shown <img src="https://a.atlassian.net/y" alt="y"/></p>`},
			{ID: "c2", BodyHTML: "<p>Words only</p>"},
		},
		CommentCount: 2, Pictures: 2,
	}
	imp, err := imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: importer, Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net",
		ContainerKey: "PIC",
	})
	require.NoError(t, err)
	_, err = imports.AddScanned(ctx, imp.ID, []thunderdome.ImportItem{issue}, "")
	require.NoError(t, err)
	require.NoError(t, imports.FinishScan(ctx, imp.ID, thunderdome.ImportSummary{Total: 1}))
	require.NoError(t, imports.SaveImportMapping(ctx, projectID, imp.ID, mapping))
	require.NoError(t, imports.StartImportRun(ctx, projectID, imp.ID))
	running, err := imports.GetImport(ctx, projectID, imp.ID)
	require.NoError(t, err)
	for {
		remaining, err := items.WriteImportChunk(ctx, running, 10)
		require.NoError(t, err)
		if remaining == 0 {
			break
		}
	}

	copying, err := items.StartImportFiles(ctx, running)
	require.NoError(t, err)
	require.True(t, copying, "an issue with only pictures has files to copy")
	tasks, err := items.NextImportFiles(ctx, running, 10)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	task := tasks[0]
	assert.Empty(t, task.Attachments)
	assert.Equal(t, issue.DescriptionHTML, task.Description.HTML)
	assert.Equal(t, issue.DescriptionImagesHTML, task.Description.ImagesHTML)
	require.Len(t, task.Comments, 1, "only a comment with a picture is asked for")
	assert.Equal(t, "c1", task.Comments[0].ID)

	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	id, err := items.AddImportedPicture(ctx, running, picture)
	require.NoError(t, err)
	assert.Equal(t, 1, filesIn(t, dir), "it is kept where files are kept")
	shown := `/api/projects/` + projectID + `/images/` + id

	t.Run("the texts show the copies", func(t *testing.T) {
		applied, err := items.ReplaceImportedDescription(ctx, running, task.ItemID, task.Description.HTML,
			`<p>See <img src="`+shown+`" alt="x"/></p>`)
		require.NoError(t, err)
		assert.True(t, applied)
		applied, err = items.ReplaceImportedComment(ctx, running, task.ItemID, "c1", task.Comments[0].HTML,
			`<p>Shown <img src="`+shown+`" alt="y"/></p>`)
		require.NoError(t, err)
		assert.True(t, applied)

		var description, comment string
		var edited bool
		require.NoError(t, d.DB.QueryRow(`SELECT description FROM thunderdome.project_item WHERE id = $1`, task.ItemID).Scan(&description))
		require.NoError(t, d.DB.QueryRow(
			`SELECT content, updated_at > created_at FROM thunderdome.project_item_comment WHERE item_id = $1 AND external_id = 'c1'`,
			task.ItemID).Scan(&comment, &edited))
		assert.Contains(t, description, shown)
		assert.Contains(t, comment, shown)
		assert.False(t, edited, "a comment isn't marked as edited for it")

		// a picture shown by a text is not one that is pruned
		got, err := items.GetImage(ctx, projectID, id)
		require.NoError(t, err)
		assert.Equal(t, picture.Data, got.Data)
	})

	t.Run("a text people changed meanwhile is left as it is", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project_item SET description = '<p>Rewritten</p>' WHERE id = $1`, task.ItemID)
		require.NoError(t, err)

		applied, err := items.ReplaceImportedDescription(ctx, running, task.ItemID, task.Description.HTML, "<p>Again</p>")

		require.NoError(t, err)
		assert.False(t, applied)
	})
}
