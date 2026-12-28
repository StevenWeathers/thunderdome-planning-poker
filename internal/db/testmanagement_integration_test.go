package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTestCases(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	t.Run("cases keep their sanitized text and project labels", func(t *testing.T) {
		created, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{
			Title:         "  Sign in  ",
			Preconditions: `<p>An account<script>alert(1)</script></p>`,
			Steps: []thunderdome.TestStep{
				{Action: "<p>Open the page</p>", Expected: `<p onclick="x()">A form</p>`},
				{Action: " ", Expected: " "},
			},
			Labels: []string{"Smoke", "smoke"},
		})
		require.NoError(t, err)
		assert.Equal(t, "Sign in", created.Title)
		assert.Equal(t, "<p>An account</p>", created.Preconditions)
		assert.Equal(t, []thunderdome.TestStep{{Action: "<p>Open the page</p>", Expected: "<p>A form</p>"}}, created.Steps)
		assert.Equal(t, thunderdome.TestCasePriorityMedium, created.Priority)
		assert.Equal(t, []string{"Smoke"}, created.Labels)
		assert.Equal(t, 1, created.Revision)

		labels, err := items.ListProjectLabels(ctx, project)
		require.NoError(t, err)
		require.Len(t, labels, 1)

		t.Run("renaming a label renames it on cases", func(t *testing.T) {
			_, err := items.UpdateProjectLabel(ctx, project, labels[0].ID, user,
				thunderdome.ProjectLabelInput{Name: "Sanity", Color: labels[0].Color})
			require.NoError(t, err)
			read, err := items.GetTestCase(ctx, project, created.ID)
			require.NoError(t, err)
			assert.Equal(t, []string{"Sanity"}, read.Labels)
		})

		t.Run("the revision goes up only when what a tester reads changes", func(t *testing.T) {
			input := thunderdome.TestCaseInput{
				Title: created.Title, Preconditions: created.Preconditions, Steps: created.Steps,
				Priority: thunderdome.TestCasePriorityHigh,
			}
			updated, err := items.UpdateTestCase(ctx, project, created.ID, input)
			require.NoError(t, err)
			assert.Equal(t, 1, updated.Revision)
			assert.Empty(t, updated.Labels)

			input.Steps = []thunderdome.TestStep{{Action: "<p>Open</p>"}}
			updated, err = items.UpdateTestCase(ctx, project, created.ID, input)
			require.NoError(t, err)
			assert.Equal(t, 2, updated.Revision)
		})

		t.Run("another project has no part in it", func(t *testing.T) {
			_, err := items.GetTestCase(ctx, f.orgProject, created.ID)
			assert.ErrorIs(t, err, thunderdome.ErrTestCaseNotFound)
			assert.ErrorIs(t, items.DeleteTestCase(ctx, f.orgProject, created.ID), thunderdome.ErrTestCaseNotFound)
		})

		t.Run("archiving takes it off the list", func(t *testing.T) {
			require.NoError(t, items.SetTestCaseArchived(ctx, project, created.ID, true))
			list, err := items.ListTestCases(ctx, project, false)
			require.NoError(t, err)
			assert.Empty(t, list)
			list, err = items.ListTestCases(ctx, project, true)
			require.NoError(t, err)
			require.Len(t, list, 1)
			assert.NotNil(t, list[0].ArchivedAt)
			require.NoError(t, items.SetTestCaseArchived(ctx, project, created.ID, false))
			require.NoError(t, items.DeleteTestCase(ctx, project, created.ID))
		})
	})

	t.Run("folders nest five deep and give up what is in them when removed", func(t *testing.T) {
		create := func(name string, parent string) (*thunderdome.TestFolder, error) {
			return items.CreateTestFolder(ctx, project, thunderdome.TestFolderInput{Name: name, ParentID: parent})
		}
		chain := []string{""}
		for i := range thunderdome.TestFolderMaxDepth {
			folder, err := create(strings.Repeat("a", i+1), chain[i])
			require.NoError(t, err)
			chain = append(chain, folder.ID)
		}
		_, err := create("too deep", chain[5])
		assert.ErrorIs(t, err, thunderdome.ErrTestFolderTooDeep)

		other, err := create("other", "")
		require.NoError(t, err)
		child, err := create("child", other.ID)
		require.NoError(t, err)

		_, err = items.UpdateTestFolder(ctx, project, chain[1], thunderdome.TestFolderInput{Name: "a", ParentID: chain[3]})
		assert.ErrorIs(t, err, thunderdome.ErrTestFolderInvalid, "a folder can't go inside itself")
		_, err = items.UpdateTestFolder(ctx, project, other.ID, thunderdome.TestFolderInput{Name: "o", ParentID: chain[4]})
		assert.ErrorIs(t, err, thunderdome.ErrTestFolderTooDeep, "what is in it moves too")
		_, err = items.UpdateTestFolder(ctx, project, other.ID, thunderdome.TestFolderInput{Name: "o", ParentID: chain[3]})
		require.NoError(t, err)

		filed, err := items.CreateTestCase(ctx, project, user,
			thunderdome.TestCaseInput{Title: "Filed", FolderID: other.ID})
		require.NoError(t, err)
		require.NoError(t, items.DeleteTestFolder(ctx, project, other.ID))

		read, err := items.GetTestCase(ctx, project, filed.ID)
		require.NoError(t, err)
		assert.Equal(t, chain[3], read.FolderID)
		folders, err := items.ListTestFolders(ctx, project)
		require.NoError(t, err)
		for _, folder := range folders {
			if folder.ID == child.ID {
				assert.Equal(t, chain[3], folder.ParentID)
			}
			if folder.ID == chain[3] {
				assert.Equal(t, 1, folder.CaseCount)
			}
		}

		_, err = items.CreateTestCase(ctx, f.orgProject, user,
			thunderdome.TestCaseInput{Title: "Elsewhere", FolderID: chain[1]})
		assert.ErrorIs(t, err, thunderdome.ErrTestFolderNotFound)
	})

	t.Run("a new project starts with tests off", func(t *testing.T) {
		off := thunderdome.NewProjectDisabledFeatures(nil, nil)
		assert.Contains(t, off, thunderdome.ProjectFeatureTests)
		on := thunderdome.NewProjectDisabledFeatures(nil, []string{thunderdome.ProjectFeatureTests})
		assert.NotContains(t, on, thunderdome.ProjectFeatureTests)
	})
}

func TestTestCaseFiles(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	files, err := storage.NewFilesystem(storage.FilesystemConfig{Path: t.TempDir()})
	require.NoError(t, err)
	blobs := storage.NewWithBackends(storage.Filesystem, files)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: blobs}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user, other := insertUser(t, d), insertUser(t, d)
	project := f.teamProject
	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: "With files"})
	require.NoError(t, err)
	file, err := thunderdome.NewItemAttachmentFile("notes.txt", []byte("hello"), 1<<20)
	require.NoError(t, err)

	attachment, err := items.CreateTestCaseAttachment(ctx, project, testCase.ID, user, file, 8)
	require.NoError(t, err)
	_, err = items.CreateTestCaseAttachment(ctx, project, testCase.ID, user, file, 8)
	assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)

	read, err := items.GetTestCase(ctx, project, testCase.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, read.Revision, "a file is part of what a tester reads")

	list, used, err := items.ListTestCaseAttachments(ctx, project, testCase.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, int64(5), used)
	_, data, err := items.GetTestCaseAttachment(ctx, project, testCase.ID, attachment.ID)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	_, _, err = items.GetTestCaseAttachment(ctx, f.orgProject, testCase.ID, attachment.ID)
	assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)

	err = items.DeleteTestCaseAttachment(ctx, project, testCase.ID, attachment.ID, other, false)
	assert.ErrorIs(t, err, thunderdome.ErrAttachmentForbidden)
	require.NoError(t, items.DeleteTestCaseAttachment(ctx, project, testCase.ID, attachment.ID, other, true))

	t.Run("an image a case shows is kept when unused ones are removed", func(t *testing.T) {
		image := func() string {
			return insertID(t, d, `INSERT INTO thunderdome.project_image (project_id, content_type, size, data, created_at)
				VALUES ($1, 'image/png', 1, '\x00', NOW() - INTERVAL '2 days') RETURNING id`, project)
		}
		used, unused := image(), image()
		_, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{
			Title: "Pictured",
			Steps: []thunderdome.TestStep{{Action: `<p><img src="/api/projects/` + project + `/images/` + used + `"></p>`}},
		})
		require.NoError(t, err)
		// uploading removes what nothing uses
		_, err = items.CreateImage(ctx, project, user, thunderdome.ProjectImage{ContentType: "image/png", Data: []byte{0}},
			thunderdome.ProjectImagesMaxTotalBytes)
		require.NoError(t, err)

		_, err = items.GetImage(ctx, project, used)
		assert.NoError(t, err)
		_, err = items.GetImage(ctx, project, unused)
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
	})
}

func TestTestCaseItems(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	input := thunderdome.ItemInput{Title: "Checkout", TypeID: findLookup(lookups.Types, "task").ID}
	require.NoError(t, input.Normalize())
	item, err := items.CreateItem(ctx, project, user, input)
	require.NoError(t, err)
	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: "Pay"})
	require.NoError(t, err)

	require.NoError(t, items.LinkTestCaseItem(ctx, project, testCase.ID, item.ID))
	require.NoError(t, items.LinkTestCaseItem(ctx, project, testCase.ID, item.ID), "linking twice is fine")

	linked, err := items.ListTestCaseItems(ctx, project, testCase.ID)
	require.NoError(t, err)
	require.Len(t, linked, 1)
	assert.Equal(t, item.ItemKey, linked[0].Key)
	cases, err := items.ListItemTestCases(ctx, project, item.ID)
	require.NoError(t, err)
	require.Len(t, cases, 1)
	assert.Equal(t, testCase.ID, cases[0].ID)

	other, err := items.CreateTestCase(ctx, f.orgProject, user, thunderdome.TestCaseInput{Title: "Elsewhere"})
	require.NoError(t, err)
	assert.ErrorIs(t, items.LinkTestCaseItem(ctx, f.orgProject, other.ID, item.ID), thunderdome.ErrItemNotFound,
		"no links across projects")

	require.NoError(t, items.UnlinkTestCaseItem(ctx, project, testCase.ID, item.ID))
	linked, err = items.ListTestCaseItems(ctx, project, testCase.ID)
	require.NoError(t, err)
	assert.Empty(t, linked)
}
