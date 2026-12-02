package integration_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// fileServer is a Jira that gives the files an issue has, as the person's own token asks for them
func fileServer(t *testing.T, files map[string]string) (*httptest.Server, *atomic.Int32) {
	var fetched atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fetched.Add(1)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server, &fetched
}

func TestCopyingTheFilesOfAnImport(t *testing.T) {
	ctx := context.Background()
	notes := "Steps to reproduce"
	files := map[string]string{
		"/secure/attachment/1/notes.txt": notes,
		"/secure/attachment/2/spec.pdf":  "this is not a pdf",
		"/secure/attachment/3/run.exe":   "MZ",
	}
	attach := func(id string, name string, size int64) thunderdome.ImportAttachment {
		return thunderdome.ImportAttachment{ID: id, Name: name, Size: size, URL: "/secure/attachment/" + id + "/" + name}
	}
	// the addresses are those of the server once it is known
	task := func(server *httptest.Server, attachments ...thunderdome.ImportAttachment) thunderdome.ImportFiles {
		for i := range attachments {
			attachments[i].URL = server.URL + attachments[i].URL
		}

		return thunderdome.ImportFiles{SourceKey: "ABC-1", ItemID: "item", Attachments: attachments}
	}
	run := func(t *testing.T, writer *writerStub, copying bool) (*importStore, *writerStub) {
		server, _ := fileServer(t, files)
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateRunning, UserID: owner, ConnectionID: "c1", CopyingFiles: copying,
			Mapping: &thunderdome.ImportMapping{IncludeAttachments: true},
		}
		service.Writer = writer
		service.AttachmentsEnabled = true
		service.AttachmentMaxBytes = 1024
		service.ProjectAttachmentsMaxBytes = 1 << 20
		writer.tasks = []thunderdome.ImportFiles{task(server,
			attach("1", "notes.txt", int64(len(notes))),
			attach("2", "spec.pdf", 17),
			attach("3", "run.exe", 2),
			attach("4", "huge.txt", 5000),
		)}

		_, err := service.RunNextImport(ctx)
		require.NoError(t, err)

		return imports, writer
	}

	t.Run("goes on to the files once the issues are written, when they were asked for", func(t *testing.T) {
		writer := &writerStub{left: []int{0}, include: true, tasks: []thunderdome.ImportFiles{{SourceKey: "ABC-1"}}}
		server, _ := fileServer(t, files)
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateRunning, Mapping: &thunderdome.ImportMapping{IncludeAttachments: true},
		}
		service.Writer = writer

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.True(t, writer.started)
		assert.Equal(t, thunderdome.ImportStateRunning, imports.imp.State, "it isn't done while there are files to copy")
		require.Len(t, imports.released, 1)
		assert.Zero(t, imports.released[0], "it is looked at again at once")
	})

	t.Run("finishes at once when there are no files", func(t *testing.T) {
		writer := &writerStub{left: []int{0}}
		server, _ := fileServer(t, files)
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateRunning}
		service.Writer = writer

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.ImportStateDone, imports.imp.State)
	})

	t.Run("copies what can be, leaves out what can't, and says how many of each", func(t *testing.T) {
		imports, writer := run(t, &writerStub{}, true)

		// the pdf that isn't one and the program and the file over the limit are left out
		assert.Equal(t, []string{"1"}, writer.added)
		assert.Equal(t, [3]int{1, 3, 0}, writer.finished["ABC-1"])
		assert.Equal(t, thunderdome.ImportStateDone, imports.imp.State)
	})

	t.Run("leaves out files when the project is full", func(t *testing.T) {
		_, writer := run(t, &writerStub{quota: true}, true)

		assert.Empty(t, writer.added)
		assert.Equal(t, [3]int{0, 4, 0}, writer.finished["ABC-1"])
	})

	t.Run("counts a file the tool won't give as failed", func(t *testing.T) {
		delete(files, "/secure/attachment/1/notes.txt")
		defer func() { files["/secure/attachment/1/notes.txt"] = notes }()

		_, writer := run(t, &writerStub{}, true)

		assert.Equal(t, [3]int{0, 3, 1}, writer.finished["ABC-1"])
	})

	t.Run("gives the files up, and keeps the issues, when the token is no longer accepted", func(t *testing.T) {
		// the tool turns the token down
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateRunning, UserID: owner, ConnectionID: "c1", CopyingFiles: true,
			Mapping: &thunderdome.ImportMapping{IncludeAttachments: true},
		}
		writer := &writerStub{tasks: []thunderdome.ImportFiles{task(server, attach("1", "notes.txt", 5))}}
		service.Writer = writer
		service.AttachmentMaxBytes = 1024

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.True(t, writer.gaveUp)
		assert.Equal(t, thunderdome.ImportStateDone, imports.imp.State)
	})

	t.Run("gives the files up after too many tries, rather than the whole import", func(t *testing.T) {
		server, _ := fileServer(t, files)
		service, imports := importService(server, true)
		imports.imp = thunderdome.ProjectImport{
			ID: "import", State: thunderdome.ImportStateRunning, UserID: owner, ConnectionID: "c1", CopyingFiles: true, Attempts: 6,
			Mapping: &thunderdome.ImportMapping{IncludeAttachments: true},
		}
		writer := &writerStub{tasks: []thunderdome.ImportFiles{{SourceKey: "ABC-1"}}}
		service.Writer = writer

		_, err := service.RunNextImport(ctx)

		require.NoError(t, err)
		assert.True(t, writer.gaveUp)
		assert.Equal(t, thunderdome.ImportStateDone, imports.imp.State)
		assert.Empty(t, imports.failed)
	})
}

func TestPreviewCountsTheFilesThatCanBeCopied(t *testing.T) {
	lookups := projectLookups()
	summary := importedSummary()
	mapping := integration.SuggestMapping(summary, lookups, nil)
	items := []thunderdome.ImportItem{
		{Key: "A-1", Type: "Epic", Attachments: []thunderdome.ImportAttachment{
			{ID: "1", Name: "notes.txt", Size: 100},
			{ID: "2", Name: "Spec.PDF", Size: 900},
			{ID: "3", Name: "run.exe", Size: 10},
			{ID: "4", Name: "huge.pdf", Size: 5000},
			{ID: "5", Name: "empty.txt", Size: 0},
		}, AttachmentsOver: 2},
		{Key: "A-2", Type: "Task"},
	}

	t.Run("none unless they were asked for", func(t *testing.T) {
		preview := integration.PreviewMapping(items, summary, mapping, lookups, 1024)

		assert.Zero(t, preview.Attachments)
		assert.Zero(t, preview.AttachmentsLeftOut)
	})

	t.Run("those of a type that is accepted, that fit, and the count of those that don't", func(t *testing.T) {
		mapping.IncludeAttachments = true

		preview := integration.PreviewMapping(items, summary, mapping, lookups, 1024)

		assert.Equal(t, 2, preview.Attachments)
		assert.Equal(t, int64(1000), preview.AttachmentBytes)
		assert.Equal(t, 5, preview.AttachmentsLeftOut, "the program, the large one, the empty one and the two over")
	})
}

func TestTheSummaryCountsFiles(t *testing.T) {
	summary := integration.Summarize([]thunderdome.ImportItem{
		{Key: "A-1", Attachments: []thunderdome.ImportAttachment{{ID: "1", Size: 100}, {ID: "2", Size: 50}}},
		{Key: "A-2"},
	}, false)

	assert.Equal(t, 2, summary.Attachments)
	assert.Equal(t, int64(150), summary.AttachmentBytes)
}

func TestFilesCanOnlyBeCopiedWhereTheyCanBeKept(t *testing.T) {
	ctx := context.Background()
	server, _ := jiraProject(t, http.StatusOK)
	service, imports := importService(server, true)
	summary := importedSummary()
	imports.imp = thunderdome.ProjectImport{ID: "import", State: thunderdome.ImportStateReady, Summary: &summary}
	service.ImportProjects = &projectsStub{lookups: projectLookups(), users: []*thunderdome.ItemAssignee{{ID: "user-ada"}}}
	mapping := integration.SuggestMapping(summary, projectLookups(), nil)
	mapping.IncludeAttachments = true

	_, err := service.SaveImportMapping(ctx, "project", "import", false, mapping)
	assert.ErrorIs(t, err, thunderdome.ErrImportMappingInvalid)
	assert.Nil(t, imports.saved, "nothing is saved that can't be done")

	service.AttachmentsEnabled = true
	_, err = service.SaveImportMapping(ctx, "project", "import", false, mapping)
	require.NoError(t, err)
	require.NotNil(t, imports.saved)
	assert.True(t, imports.saved.IncludeAttachments)
}
