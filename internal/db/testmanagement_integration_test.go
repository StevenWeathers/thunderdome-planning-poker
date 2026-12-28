package db_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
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

func TestTestRuns(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	files, err := storage.NewFilesystem(storage.FilesystemConfig{Path: t.TempDir()})
	require.NoError(t, err)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(),
		Storage: storage.NewWithBackends(storage.Filesystem, files)}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	newCase := func(title string) *thunderdome.TestCase {
		c, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: title})
		require.NoError(t, err)
		return c
	}
	first, second, later := newCase("Alpha"), newCase("Beta"), newCase("Gamma")
	file, err := thunderdome.NewItemAttachmentFile("notes.txt", []byte("hello"), 1<<20)
	require.NoError(t, err)
	attachment, err := items.CreateTestCaseAttachment(ctx, project, first.ID, user, file, 1<<20)
	require.NoError(t, err)

	_, err = items.CreateTestPlan(ctx, f.orgProject, thunderdome.TestPlanInput{Name: "Other", CaseIDs: []string{first.ID}})
	assert.ErrorIs(t, err, thunderdome.ErrTestCaseNotFound, "no cases of another project")

	plan, err := items.CreateTestPlan(ctx, project, thunderdome.TestPlanInput{Name: "Smoke", CaseIDs: []string{first.ID, second.ID}})
	require.NoError(t, err)
	run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{Build: "1.2", Environment: "staging"})
	require.NoError(t, err)
	assert.Equal(t, 2, run.Counts.NotRun)

	_, err = items.UpdateTestPlan(ctx, project, plan.ID, thunderdome.TestPlanInput{Name: "Smoke", CaseIDs: []string{later.ID}})
	require.NoError(t, err)
	run, err = items.GetTestRun(ctx, project, run.ID)
	require.NoError(t, err)
	assert.Len(t, run.Cases, 2, "a run keeps the cases it started with")

	record := func(caseID, status string, revision int) (*thunderdome.TestResult, error) {
		return items.RecordTestResult(ctx, project, run.ID, caseID, user,
			thunderdome.TestResultInput{Status: status, Note: "<p>seen</p>", Revision: revision})
	}
	_, err = record(first.ID, "failed", first.Revision)
	assert.ErrorIs(t, err, thunderdome.ErrTestCaseChanged, "the attached file revised the case")
	read, err := items.GetTestCase(ctx, project, first.ID)
	require.NoError(t, err)
	failed, err := record(first.ID, "failed", read.Revision)
	require.NoError(t, err)
	require.Len(t, failed.CaseFiles, 1)
	_, err = record(first.ID, "passed", read.Revision)
	require.NoError(t, err)

	_, err = items.UpdateTestCase(ctx, project, first.ID, thunderdome.TestCaseInput{Title: "Alpha renamed"})
	require.NoError(t, err)
	detail, err := items.GetTestRunCase(ctx, project, run.ID, first.ID)
	require.NoError(t, err)
	require.Len(t, detail.Results, 2, "earlier results are kept")
	assert.Equal(t, "passed", detail.Results[0].Status)
	assert.Equal(t, "Alpha", detail.Results[0].Title)
	assert.Equal(t, "Alpha renamed", detail.Case.Title)
	run, err = items.GetTestRun(ctx, project, run.ID)
	require.NoError(t, err)
	assert.Equal(t, thunderdome.TestCounts{Passed: 1, NotRun: 1}, run.Counts)

	require.NoError(t, items.DeleteTestCaseAttachment(ctx, project, first.ID, attachment.ID, user, false))
	list, used, err := items.ListTestCaseAttachments(ctx, project, first.ID)
	require.NoError(t, err)
	assert.Empty(t, list)
	assert.Equal(t, int64(5), used, "kept for the result, so still counted")
	_, data, err := items.GetTestCaseAttachment(ctx, project, first.ID, attachment.ID)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))

	own, err := items.CreateTestResultAttachment(ctx, project, run.ID, failed.ID, user, file, 1<<20)
	require.NoError(t, err)

	assert.ErrorIs(t, items.DeleteTestCase(ctx, project, first.ID), thunderdome.ErrTestHasResults)
	assert.ErrorIs(t, items.DeleteTestPlan(ctx, project, plan.ID), thunderdome.ErrTestHasResults)
	assert.ErrorIs(t, items.DeleteTestRun(ctx, project, run.ID), thunderdome.ErrTestHasResults)
	assert.ErrorIs(t, items.RemoveTestRunCase(ctx, project, run.ID, first.ID), thunderdome.ErrTestHasResults)
	require.NoError(t, items.RemoveTestRunCase(ctx, project, run.ID, second.ID))
	require.NoError(t, items.AddTestRunCases(ctx, project, run.ID, []string{later.ID}))

	require.NoError(t, items.SetTestRunClosed(ctx, project, run.ID, user, true))
	_, err = record(later.ID, "passed", later.Revision)
	assert.ErrorIs(t, err, thunderdome.ErrTestRunClosed)
	assert.ErrorIs(t, items.DeleteTestCaseAttachment(ctx, project, first.ID, own.ID, user, true), thunderdome.ErrTestRunClosed)
	require.NoError(t, items.SetTestRunClosed(ctx, project, run.ID, user, false))
	_, err = record(later.ID, "skipped", later.Revision)
	assert.NoError(t, err)

	_, err = d.DB.ExecContext(ctx, `DELETE FROM thunderdome.project WHERE id = $1`, project)
	assert.NoError(t, err, "a project with results can still be removed")
}

func TestTestAssignment(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	notices := &notification.Service{DB: d.DB, Logger: d.Logger}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	admin, member, outsider := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	project := f.teamProject
	_, err := d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'REGISTERED' WHERE id = $1`, member)
	require.NoError(t, err)
	for user, role := range map[string]string{admin: "ADMIN", member: "MEMBER"} {
		_, err := d.DB.ExecContext(ctx,
			`INSERT INTO thunderdome.project_user (project_id, user_id, role) VALUES ($1, $2, $3)`, project, user, role)
		require.NoError(t, err)
	}
	testCase, err := items.CreateTestCase(ctx, project, admin, thunderdome.TestCaseInput{Title: "Pay"})
	require.NoError(t, err)
	plan, err := items.CreateTestPlan(ctx, project, thunderdome.TestPlanInput{Name: "Smoke", CaseIDs: []string{testCase.ID}})
	require.NoError(t, err)
	run, err := items.CreateTestRun(ctx, project, plan.ID, admin, thunderdome.TestRunInput{})
	require.NoError(t, err)

	err = items.AssignTestRunCase(ctx, project, run.ID, testCase.ID, outsider, admin)
	assert.ErrorIs(t, err, thunderdome.ErrItemAssigneeInvalid)
	require.NoError(t, items.AssignTestRunCase(ctx, project, run.ID, testCase.ID, member, admin))

	run, err = items.GetTestRun(ctx, project, run.ID)
	require.NoError(t, err)
	assert.Equal(t, member, run.Cases[0].AssigneeID)

	listed, err := notices.GetUserNotifications(ctx, member, true, true)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, thunderdome.NotificationTypeTestCaseAssigned, listed[0].Type)
	assert.Equal(t, "Pay", listed[0].Data["name"])

	require.NoError(t, items.AssignTestRunCase(ctx, project, run.ID, testCase.ID, "", admin))
	listed, err = notices.GetUserNotifications(ctx, member, true, true)
	require.NoError(t, err)
	assert.Empty(t, listed, "a notice of what is no longer theirs goes")
}

func TestTestBugs(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject
	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	newItem := func(title string) *thunderdome.Item {
		input := thunderdome.ItemInput{Title: title, TypeID: findLookup(lookups.Types, "task").ID}
		require.NoError(t, input.Normalize())
		item, err := items.CreateItem(ctx, project, user, input)
		require.NoError(t, err)
		return item
	}
	requirement, bug := newItem("Checkout"), newItem("Blank page")
	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: "Pay"})
	require.NoError(t, err)
	require.NoError(t, items.LinkTestCaseItem(ctx, project, testCase.ID, requirement.ID))
	plan, err := items.CreateTestPlan(ctx, project, thunderdome.TestPlanInput{Name: "Smoke", CaseIDs: []string{testCase.ID}})
	require.NoError(t, err)
	run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{})
	require.NoError(t, err)
	record := func(status string) *thunderdome.TestResult {
		result, err := items.RecordTestResult(ctx, project, run.ID, testCase.ID, user,
			thunderdome.TestResultInput{Status: status, Revision: testCase.Revision})
		require.NoError(t, err)
		return result
	}
	passed, failed := record("passed"), record("failed")

	err = items.LinkTestResultBug(ctx, project, run.ID, passed.ID, bug.ID, user)
	assert.ErrorIs(t, err, thunderdome.ErrTestResultInvalid, "only failures have bugs")
	require.NoError(t, items.LinkTestResultBug(ctx, project, run.ID, failed.ID, bug.ID, user))
	require.NoError(t, items.LinkTestResultBug(ctx, project, run.ID, failed.ID, bug.ID, user), "linking twice is fine")

	detail, err := items.GetTestRunCase(ctx, project, run.ID, testCase.ID)
	require.NoError(t, err)
	require.Len(t, detail.Results[0].Bugs, 1)
	assert.Equal(t, bug.ItemKey, detail.Results[0].Bugs[0].Key)
	bugs, err := items.ListTestCaseBugs(ctx, project, testCase.ID)
	require.NoError(t, err)
	require.Len(t, bugs, 1)
	var links int
	require.NoError(t, d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.project_item_link WHERE source_item_id = $1 AND target_item_id = $2`,
		bug.ID, requirement.ID).Scan(&links))
	assert.Equal(t, 1, links, "the bug relates to what the case checks")

	require.NoError(t, items.UnlinkTestResultBug(ctx, project, run.ID, failed.ID, bug.ID))
	bugs, err = items.ListTestCaseBugs(ctx, project, testCase.ID)
	require.NoError(t, err)
	assert.Empty(t, bugs)
}

func TestTestTraceability(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject
	viewer := thunderdome.ItemViewer{IsAdmin: true}
	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	var requirementType string
	for _, lookup := range lookups.Types {
		if lookup.IsRequirement {
			requirementType = lookup.ID
			break
		}
	}
	require.NotEmpty(t, requirementType)
	input := thunderdome.ItemInput{Title: "Customers can pay", TypeID: requirementType}
	require.NoError(t, input.Normalize())
	requirement, err := items.CreateItem(ctx, project, user, input)
	require.NoError(t, err)
	release := insertID(t, d, `INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '1.0') RETURNING id`, project)
	other := insertID(t, d, `INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '2.0') RETURNING id`, project)
	_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.project_item SET release_id = $1 WHERE id = $2`, release, requirement.ID)
	require.NoError(t, err)

	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: "Pay"})
	require.NoError(t, err)
	require.NoError(t, items.LinkTestCaseItem(ctx, project, testCase.ID, requirement.ID))

	trace := func(releaseID string) *thunderdome.TraceRequirement {
		report, err := items.GetTraceability(ctx, project, releaseID, viewer)
		require.NoError(t, err)
		require.Len(t, report.Requirements, 1)
		return report.Requirements[0]
	}
	record := func(releaseID, status string) {
		plan, err := items.CreateTestPlan(ctx, project,
			thunderdome.TestPlanInput{Name: status, ReleaseID: releaseID, CaseIDs: []string{testCase.ID}})
		require.NoError(t, err)
		run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{})
		require.NoError(t, err)
		read, err := items.GetTestCase(ctx, project, testCase.ID)
		require.NoError(t, err)
		_, err = items.RecordTestResult(ctx, project, run.ID, testCase.ID, user,
			thunderdome.TestResultInput{Status: status, Revision: read.Revision})
		require.NoError(t, err)
	}

	assert.Equal(t, thunderdome.TestVerdictNotRun, trace("").Verdict)
	record(release, "passed")
	record(other, "failed")
	assert.Equal(t, "failed", trace("").Verdict, "the latest of all results")
	passed := trace(release)
	assert.Equal(t, "passed", passed.Verdict, "another release's plans don't count")
	assert.True(t, passed.Verified)

	_, err = items.UpdateTestCase(ctx, project, testCase.ID, thunderdome.TestCaseInput{Title: "Pay by card"})
	require.NoError(t, err)
	assert.True(t, trace(release).Tests[0].ChangedSinceRun)
	read, err := items.GetTestCase(ctx, project, testCase.ID)
	require.NoError(t, err)
	assert.False(t, read.ChangedSinceRun, "its latest result failed")

	_, err = d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'tests') ON CONFLICT DO NOTHING`, project)
	require.NoError(t, err)
	off := trace("")
	assert.Empty(t, off.Verdict)
	assert.Empty(t, off.Tests)
}

func TestTestSummary(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject
	release := insertID(t, d, `INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '1.0') RETURNING id`, project)
	var caseIDs []string
	for _, title := range []string{"Pay", "Refund"} {
		c, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: title})
		require.NoError(t, err)
		caseIDs = append(caseIDs, c.ID)
	}
	plan, err := items.CreateTestPlan(ctx, project,
		thunderdome.TestPlanInput{Name: "Smoke", ReleaseID: release, CaseIDs: slices.Clone(caseIDs)})
	require.NoError(t, err)

	summary, err := items.GetTestSummary(ctx, project, release, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.TestCounts{NotRun: 2}, summary.Counts, "planned but never run")
	assert.Empty(t, summary.Runs)

	// a later run's result stands over an earlier one's
	for _, status := range []string{"failed", "passed"} {
		run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{})
		require.NoError(t, err)
		_, err = items.RecordTestResult(ctx, project, run.ID, caseIDs[0], user,
			thunderdome.TestResultInput{Status: status, Revision: 1})
		require.NoError(t, err)
	}
	summary, err = items.GetTestSummary(ctx, project, release, "")
	require.NoError(t, err)
	assert.Equal(t, thunderdome.TestCounts{Passed: 1, NotRun: 1}, summary.Counts)
	assert.Len(t, summary.Runs, 2)
}

func TestTestCopies(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	files, err := storage.NewFilesystem(storage.FilesystemConfig{Path: t.TempDir()})
	require.NoError(t, err)
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(),
		Storage: storage.NewWithBackends(storage.Filesystem, files)}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject

	parent, err := items.CreateTestFolder(ctx, project, thunderdome.TestFolderInput{Name: "Zebra"})
	require.NoError(t, err)
	child, err := items.CreateTestFolder(ctx, project, thunderdome.TestFolderInput{Name: "Apple", ParentID: parent.ID})
	require.NoError(t, err)
	image := `<img src="/api/projects/` + project + `/images/00000000-0000-0000-0000-000000000001">`
	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{
		Title: "Pay", FolderID: child.ID, Labels: []string{"smoke"},
		Steps: []thunderdome.TestStep{{Action: "<p>Pay</p>" + image}},
	})
	require.NoError(t, err)
	attached, err := items.CreateTestCaseAttachment(ctx, project, testCase.ID, user,
		thunderdome.ItemAttachmentFile{Name: "card.txt", ContentType: "text/plain", Data: []byte("4242")}, 1000)
	require.NoError(t, err)

	t.Run("a template keeps folders and case text, without images and files", func(t *testing.T) {
		template, err := items.CreateProjectTemplate(ctx, project, user, thunderdome.ProjectTemplateInput{Name: "Tested"})
		require.NoError(t, err)
		made := &thunderdome.Project{ProjectKey: "CPY", Name: "copy", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, made, template.ID, user, true))

		folders, err := items.ListTestFolders(ctx, made.ID)
		require.NoError(t, err)
		require.Len(t, folders, 2)
		byName := map[string]*thunderdome.TestFolder{folders[0].Name: folders[0], folders[1].Name: folders[1]}
		assert.Equal(t, byName["Zebra"].ID, byName["Apple"].ParentID)

		var id, steps string
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT id, steps::text FROM thunderdome.test_case WHERE project_id = $1`, made.ID).Scan(&id, &steps))
		assert.NotContains(t, steps, "<img")
		copied, err := items.GetTestCase(ctx, made.ID, id)
		require.NoError(t, err)
		assert.Equal(t, byName["Apple"].ID, copied.FolderID)
		assert.Equal(t, []string{"smoke"}, copied.Labels)
		left, _, err := items.ListTestCaseAttachments(ctx, made.ID, id)
		require.NoError(t, err)
		assert.Empty(t, left)
	})

	t.Run("an export holds the tests and their files", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, items.ExportProject(ctx, project, &out))
		exported := readExport(t, out.Bytes())

		assert.Len(t, jsonLines(t, exported["data/test_folders.jsonl"]), 2)
		assert.Len(t, jsonLines(t, exported["data/test_cases.jsonl"]), 1)
		assert.NotContains(t, string(exported["data/test_attachments.jsonl"]), "storage")
		assert.Equal(t, []byte("4242"), exported["test-attachments/"+attached.ID+"/card.txt"])
		assert.Contains(t, exported, "data/test_results.jsonl")
	})
}

func TestTestWebhooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject
	insertID(t, d, `INSERT INTO thunderdome.project_webhook (project_id, url, secret, secret_version, events)
		VALUES ($1, 'https://example.com/hook', 'secret', 1, $2) RETURNING id`, project,
		[]string{thunderdome.WebhookEventTestRunCreated, thunderdome.WebhookEventTestRunClosed,
			thunderdome.WebhookEventTestResultRecorded})

	testCase, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: "Pay"})
	require.NoError(t, err)
	plan, err := items.CreateTestPlan(ctx, project, thunderdome.TestPlanInput{Name: "Smoke", CaseIDs: []string{testCase.ID}})
	require.NoError(t, err)
	run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{Build: "2.4"})
	require.NoError(t, err)
	_, err = items.RecordTestResult(ctx, project, run.ID, testCase.ID, user,
		thunderdome.TestResultInput{Status: "failed", Revision: testCase.Revision})
	require.NoError(t, err)
	require.NoError(t, items.SetTestRunClosed(ctx, project, run.ID, user, true))
	require.NoError(t, items.SetTestRunClosed(ctx, project, run.ID, user, true), "closing twice tells once")

	rows, err := d.DB.QueryContext(ctx,
		`SELECT event, payload::text FROM thunderdome.project_webhook_delivery ORDER BY created_at, id`)
	require.NoError(t, err)
	defer rows.Close()
	payloads := map[string][]string{}
	for rows.Next() {
		var event, payload string
		require.NoError(t, rows.Scan(&event, &payload))
		payloads[event] = append(payloads[event], payload)
	}
	require.NoError(t, rows.Err())
	require.Len(t, payloads[thunderdome.WebhookEventTestRunCreated], 1)
	require.Len(t, payloads[thunderdome.WebhookEventTestResultRecorded], 1)
	assert.Contains(t, payloads[thunderdome.WebhookEventTestResultRecorded][0], `"status": "failed"`)
	require.Len(t, payloads[thunderdome.WebhookEventTestRunClosed], 1)
	assert.Contains(t, payloads[thunderdome.WebhookEventTestRunClosed][0], `"failed": 1`)
}

func TestTestLockedRunsAndSummaryCases(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	project := f.teamProject
	release := insertID(t, d,
		`INSERT INTO thunderdome.project_release (project_id, name) VALUES ($1, '2.4') RETURNING id`, project)
	newCase := func(title string) *thunderdome.TestCase {
		c, err := items.CreateTestCase(ctx, project, user, thunderdome.TestCaseInput{Title: title})
		require.NoError(t, err)
		return c
	}
	planned, added := newCase("Planned"), newCase("Added to the run")

	plan, err := items.CreateTestPlan(ctx, project,
		thunderdome.TestPlanInput{Name: "Smoke", ReleaseID: release, CaseIDs: []string{planned.ID}})
	require.NoError(t, err)
	run, err := items.CreateTestRun(ctx, project, plan.ID, user, thunderdome.TestRunInput{})
	require.NoError(t, err)
	require.NoError(t, items.AddTestRunCases(ctx, project, run.ID, []string{added.ID}))
	counts := func() thunderdome.TestCounts {
		summary, err := items.GetTestSummary(ctx, project, release, "")
		require.NoError(t, err)
		return summary.Counts
	}
	assert.Equal(t, thunderdome.TestCounts{NotRun: 2}, counts(), "a case added to an open run counts")

	_, err = items.RecordTestResult(ctx, project, run.ID, added.ID, user,
		thunderdome.TestResultInput{Status: "failed", Revision: added.Revision})
	require.NoError(t, err)
	require.NoError(t, items.SetTestRunClosed(ctx, project, run.ID, user, true))
	assert.Equal(t, thunderdome.TestCounts{Failed: 1, NotRun: 1}, counts(), "and its result stays counted")

	assert.ErrorIs(t, items.DeleteTestCase(ctx, project, planned.ID), thunderdome.ErrTestCaseInClosedRun)

	_, err = items.UpdateTestPlan(ctx, project, plan.ID,
		thunderdome.TestPlanInput{Name: "Smoke", ReleaseID: release})
	assert.NoError(t, err, "no case list means none")
}
