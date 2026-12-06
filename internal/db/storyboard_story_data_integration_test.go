package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storyboardStoryFixture is a storyboard with a few stories in a column
type storyboardStoryFixture struct {
	boardID  string
	storyIDs []string
}

func newStoryboardStoryFixture(t *testing.T, insert func(query string, args ...any) string, ownerID string, stories int) storyboardStoryFixture {
	t.Helper()
	f := storyboardStoryFixture{}
	f.boardID = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'integration') RETURNING id`, ownerID)
	goalID := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'goal', 'a0') RETURNING id`, f.boardID)
	columnID := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'column', 'a0') RETURNING id`, f.boardID, goalID)
	for i := 0; i < stories; i++ {
		f.storyIDs = append(f.storyIDs, insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
			VALUES ($1, $2, $3, $4) RETURNING id`, f.boardID, goalID, columnID, "a"+string(rune('0'+i))))
	}

	return f
}

func storiesByID(goals []*thunderdome.StoryboardGoal) map[string]*thunderdome.StoryboardStory {
	out := map[string]*thunderdome.StoryboardStory{}
	for _, goal := range goals {
		for _, column := range goal.Columns {
			for _, story := range column.Stories {
				out[story.ID] = story
			}
		}
	}

	return out
}

// TestStoryboardStoryData checks what stories are given beyond their name and content.
func TestStoryboardStoryData(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner, member, outsider := insertUser(t, d), insertUser(t, d), insertUser(t, d)
	exec := func(query string, args ...any) {
		_, err := d.DB.Exec(query, args...)
		require.NoError(t, err)
	}
	join := func(boardID, userID string) {
		exec(`INSERT INTO thunderdome.storyboard_user (storyboard_id, user_id) VALUES ($1, $2)`, boardID, userID)
	}

	t.Run("a story is assigned to who is on the storyboard, and kept when they leave", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		join(f.boardID, member)

		goals, err := svc.ReviseStoryAssignee(ctx, f.boardID, owner, f.storyIDs[0], member)

		require.NoError(t, err)
		assert.Equal(t, member, *storiesByID(goals)[f.storyIDs[0]].AssigneeID)

		exec(`UPDATE thunderdome.storyboard_user SET active = false, abandoned = true WHERE user_id = $1`, member)
		goals = svc.GetStoryboardGoals(f.boardID)
		assert.Equal(t, member, *storiesByID(goals)[f.storyIDs[0]].AssigneeID)

		goals, err = svc.ReviseStoryAssignee(ctx, f.boardID, owner, f.storyIDs[0], "")
		require.NoError(t, err)
		assert.Nil(t, storiesByID(goals)[f.storyIDs[0]].AssigneeID)
	})

	t.Run("a story is not assigned to someone who is not on the storyboard or its project", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)

		_, err := svc.ReviseStoryAssignee(ctx, f.boardID, owner, f.storyIDs[0], outsider)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardAssigneeInvalid)
		_, err = svc.ReviseStoryAssignee(ctx, f.boardID, owner, f.storyIDs[0], "not-an-id")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardAssigneeInvalid)
	})

	t.Run("a member of the project of the storyboard can be assigned", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		teamID := insert(`INSERT INTO thunderdome.team (name) VALUES ('story data') RETURNING id`)
		projectID := insert(`INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SD1', 'story data', $1) RETURNING id`, teamID)
		exec(`INSERT INTO thunderdome.project_user (project_id, user_id) VALUES ($1, $2)`, projectID, outsider)
		exec(`INSERT INTO thunderdome.project_storyboard (storyboard_id, project_id) VALUES ($1, $2)`, f.boardID, projectID)

		goals, err := svc.ReviseStoryAssignee(ctx, f.boardID, owner, f.storyIDs[0], outsider)

		require.NoError(t, err)
		assert.Equal(t, outsider, *storiesByID(goals)[f.storyIDs[0]].AssigneeID)
		users, err := svc.GetStoryboardProjectUsers(ctx, f.boardID)
		require.NoError(t, err)
		require.Len(t, users, 1)
		assert.Equal(t, outsider, users[0].ID)

		// a project the storyboard is not in gives nobody
		other := newStoryboardStoryFixture(t, insert, owner, 0)
		users, err = svc.GetStoryboardProjectUsers(ctx, other.boardID)
		require.NoError(t, err)
		assert.Empty(t, users)
	})

	t.Run("a due date is set and cleared, and must be a date", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)

		goals, err := svc.ReviseStoryDueDate(ctx, f.boardID, owner, f.storyIDs[0], "2027-03-01")
		require.NoError(t, err)
		assert.Equal(t, "2027-03-01", *storiesByID(goals)[f.storyIDs[0]].DueDate)

		_, err = svc.ReviseStoryDueDate(ctx, f.boardID, owner, f.storyIDs[0], "next week")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDueDateInvalid)

		goals, err = svc.ReviseStoryDueDate(ctx, f.boardID, owner, f.storyIDs[0], "")
		require.NoError(t, err)
		assert.Nil(t, storiesByID(goals)[f.storyIDs[0]].DueDate)

		_, err = svc.ReviseStoryDueDate(ctx, f.boardID, owner, "00000000-0000-4000-8000-000000000000", "2027-03-01")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)
	})

	t.Run("labels are made in the palette, given to stories and removed from both", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 2)

		labels, err := svc.CreateStoryboardLabel(ctx, f.boardID, owner, "  Backend ", "blue")
		require.NoError(t, err)
		require.Len(t, labels, 1)
		assert.Equal(t, "Backend", labels[0].Name)
		_, err = svc.CreateStoryboardLabel(ctx, f.boardID, owner, "backend", "red")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardLabelExists)
		_, err = svc.CreateStoryboardLabel(ctx, f.boardID, owner, "", "red")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardLabelInvalid)
		labels, err = svc.CreateStoryboardLabel(ctx, f.boardID, owner, "Urgent", "red")
		require.NoError(t, err)
		require.Len(t, labels, 2)

		goals, err := svc.ReviseStoryLabels(ctx, f.boardID, owner, f.storyIDs[0], []string{labels[0].ID, labels[1].ID, labels[1].ID})
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{labels[0].ID, labels[1].ID}, storiesByID(goals)[f.storyIDs[0]].LabelIDs)
		assert.Empty(t, storiesByID(goals)[f.storyIDs[1]].LabelIDs)

		labels, err = svc.ReviseStoryboardLabel(ctx, f.boardID, owner, labels[1].ID, "Blocker", "yellow")
		require.NoError(t, err)
		assert.Equal(t, "Blocker", labels[1].Name)

		labels, goals, err = svc.DeleteStoryboardLabel(ctx, f.boardID, owner, labels[1].ID)
		require.NoError(t, err)
		assert.Len(t, labels, 1)
		assert.Equal(t, []string{labels[0].ID}, storiesByID(goals)[f.storyIDs[0]].LabelIDs)

		_, _, err = svc.DeleteStoryboardLabel(ctx, f.boardID, owner, "00000000-0000-4000-8000-000000000000")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardLabelNotFound)
	})

	t.Run("a story takes only labels of its own storyboard", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		other := newStoryboardStoryFixture(t, insert, owner, 0)
		theirs, err := svc.CreateStoryboardLabel(ctx, other.boardID, owner, "Theirs", "gray")
		require.NoError(t, err)

		_, err = svc.ReviseStoryLabels(ctx, f.boardID, owner, f.storyIDs[0], []string{theirs[0].ID})

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardLabelNotFound)
	})

	t.Run("the palette and the labels of a story are limited", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		var ids []string
		for i := 0; i < thunderdome.StoryboardStoryMaxLabels+1; i++ {
			labels, err := svc.CreateStoryboardLabel(ctx, f.boardID, owner, "label "+string(rune('a'+i)), "gray")
			require.NoError(t, err)
			ids = append(ids, labels[len(labels)-1].ID)
		}

		_, err := svc.ReviseStoryLabels(ctx, f.boardID, owner, f.storyIDs[0], ids)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardLabelInvalid)
	})

	t.Run("notes are added by anyone and removed by their author or a facilitator", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		join(f.boardID, member)
		join(f.boardID, outsider)
		exec(`INSERT INTO thunderdome.storyboard_facilitator (storyboard_id, user_id) VALUES ($1, $2)`, f.boardID, owner)

		goals, err := svc.AddStoryNote(ctx, f.boardID, member, f.storyIDs[0], "risk", "  Could slip ")
		require.NoError(t, err)
		notes := storiesByID(goals)[f.storyIDs[0]].Notes
		require.Len(t, notes, 1)
		assert.Equal(t, "Could slip", notes[0].Text)
		assert.Equal(t, member, notes[0].UserID)

		_, err = svc.AddStoryNote(ctx, f.boardID, member, f.storyIDs[0], "opinion", "text")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoteInvalid)
		_, err = svc.AddStoryNote(ctx, f.boardID, member, f.storyIDs[0], "risk", "   ")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoteInvalid)

		_, err = svc.DeleteStoryNote(ctx, f.boardID, outsider, notes[0].ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoteForbidden)
		goals, err = svc.DeleteStoryNote(ctx, f.boardID, owner, notes[0].ID)
		require.NoError(t, err)
		assert.Empty(t, storiesByID(goals)[f.storyIDs[0]].Notes)
		_, err = svc.DeleteStoryNote(ctx, f.boardID, owner, notes[0].ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardNoteNotFound)
	})

	t.Run("acceptance criteria are added, ticked, rewritten and removed in order", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)

		_, err := svc.AddStoryCriterion(ctx, f.boardID, owner, f.storyIDs[0], "Sends an email")
		require.NoError(t, err)
		goals, err := svc.AddStoryCriterion(ctx, f.boardID, owner, f.storyIDs[0], " Logs the user in ")
		require.NoError(t, err)
		criteria := storiesByID(goals)[f.storyIDs[0]].Criteria
		require.Len(t, criteria, 2)
		assert.Equal(t, "Sends an email", criteria[0].Text)
		assert.Equal(t, "Logs the user in", criteria[1].Text)
		assert.False(t, criteria[0].Done)

		goals, err = svc.ReviseStoryCriterionDone(ctx, f.boardID, owner, criteria[0].ID, true)
		require.NoError(t, err)
		assert.True(t, storiesByID(goals)[f.storyIDs[0]].Criteria[0].Done)
		goals, err = svc.ReviseStoryCriterionText(ctx, f.boardID, owner, criteria[0].ID, "Sends a welcome email")
		require.NoError(t, err)
		got := storiesByID(goals)[f.storyIDs[0]].Criteria[0]
		assert.Equal(t, "Sends a welcome email", got.Text)
		assert.True(t, got.Done, "rewriting keeps it ticked")

		_, err = svc.ReviseStoryCriterionText(ctx, f.boardID, owner, criteria[0].ID, "  ")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCriterionInvalid)

		goals, err = svc.DeleteStoryCriterion(ctx, f.boardID, owner, criteria[0].ID)
		require.NoError(t, err)
		assert.Len(t, storiesByID(goals)[f.storyIDs[0]].Criteria, 1)
		_, err = svc.DeleteStoryCriterion(ctx, f.boardID, owner, criteria[0].ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCriterionNotFound)
	})

	t.Run("a criterion of another storyboard can not be changed", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		other := newStoryboardStoryFixture(t, insert, owner, 0)
		goals, err := svc.AddStoryCriterion(ctx, f.boardID, owner, f.storyIDs[0], "Mine")
		require.NoError(t, err)
		id := storiesByID(goals)[f.storyIDs[0]].Criteria[0].ID

		_, err = svc.ReviseStoryCriterionDone(ctx, other.boardID, owner, id, true)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardCriterionNotFound)
	})

	t.Run("a story waits on another, never on itself or in a circle", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 3)
		a, b, c := f.storyIDs[0], f.storyIDs[1], f.storyIDs[2]

		goals, err := svc.AddStoryDependency(ctx, f.boardID, owner, b, a)
		require.NoError(t, err)
		assert.Equal(t, []string{a}, storiesByID(goals)[b].DependsOn)
		_, err = svc.AddStoryDependency(ctx, f.boardID, owner, c, b)
		require.NoError(t, err)
		// again is fine and changes nothing
		goals, err = svc.AddStoryDependency(ctx, f.boardID, owner, b, a)
		require.NoError(t, err)
		assert.Len(t, storiesByID(goals)[b].DependsOn, 1)

		_, err = svc.AddStoryDependency(ctx, f.boardID, owner, a, a)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDependencyInvalid)
		_, err = svc.AddStoryDependency(ctx, f.boardID, owner, a, b)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDependencyInvalid)
		_, err = svc.AddStoryDependency(ctx, f.boardID, owner, a, c)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDependencyInvalid, "through the story between")

		goals, err = svc.DeleteStoryDependency(ctx, f.boardID, owner, b, a)
		require.NoError(t, err)
		assert.Empty(t, storiesByID(goals)[b].DependsOn)
		// the circle is possible now
		_, err = svc.AddStoryDependency(ctx, f.boardID, owner, a, b)
		assert.NoError(t, err)
	})

	t.Run("a story can not wait on one of another storyboard", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 1)
		other := newStoryboardStoryFixture(t, insert, owner, 1)

		_, err := svc.AddStoryDependency(ctx, f.boardID, owner, f.storyIDs[0], other.storyIDs[0])

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardDependencyInvalid)
	})

	t.Run("deleting a story takes what hangs on it", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 2)
		_, err := svc.AddStoryDependency(ctx, f.boardID, owner, f.storyIDs[1], f.storyIDs[0])
		require.NoError(t, err)
		_, err = svc.AddStoryCriterion(ctx, f.boardID, owner, f.storyIDs[0], "criterion")
		require.NoError(t, err)

		goals, err := svc.DeleteStoryboardStory(f.boardID, owner, f.storyIDs[0])

		require.NoError(t, err)
		assert.Empty(t, storiesByID(goals)[f.storyIDs[1]].DependsOn)
		var left int
		require.NoError(t, d.DB.QueryRow(`SELECT count(*) FROM thunderdome.storyboard_story_criterion WHERE story_id = $1`,
			f.storyIDs[0]).Scan(&left))
		assert.Zero(t, left)
	})

	t.Run("the storyboard gives its labels and project members", func(t *testing.T) {
		f := newStoryboardStoryFixture(t, insert, owner, 0)
		_, err := svc.CreateStoryboardLabel(ctx, f.boardID, owner, "Backend", "blue")
		require.NoError(t, err)

		board, err := svc.GetStoryboardByID(f.boardID, owner)

		require.NoError(t, err)
		require.Len(t, board.Labels, 1)
		assert.Equal(t, "Backend", board.Labels[0].Name)
		assert.NotNil(t, board.ProjectUsers)
	})
}

// TestStoryboardStoryAttachments checks the files attached to stories.
func TestStoryboardStoryAttachments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, Storage: store, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	inDatabase := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	author, other := insertUser(t, d), insertUser(t, d)
	f := newStoryboardStoryFixture(t, insert, author, 2)
	file := thunderdome.ItemAttachmentFile{Name: "notes.txt", ContentType: "text/plain", Data: []byte("some notes")}
	const room = int64(1 << 20)

	t.Run("a file is kept outside the database and read back", func(t *testing.T) {
		created, err := svc.CreateStoryAttachment(ctx, f.boardID, f.storyIDs[0], author, file, room)
		require.NoError(t, err)
		assert.Equal(t, "notes.txt", created.Name)
		assert.Equal(t, author, created.CreatedBy.ID)

		var place, key string
		require.NoError(t, d.DB.QueryRow(
			`SELECT storage, storage_key FROM thunderdome.storyboard_story_attachment WHERE id = $1`, created.ID,
		).Scan(&place, &key))
		assert.Equal(t, "filesystem", place)
		assert.Regexp(t, `^storyboard-attachments/[0-9a-f]{2}/[0-9a-f]{32}$`, key)
		onDisk, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key)))
		require.NoError(t, err)
		assert.Equal(t, file.Data, onDisk)

		_, data, err := svc.GetStoryAttachment(ctx, f.boardID, f.storyIDs[0], created.ID)
		require.NoError(t, err)
		assert.Equal(t, file.Data, data)

		list, used, err := svc.ListStoryAttachments(ctx, f.boardID, f.storyIDs[0])
		require.NoError(t, err)
		assert.Len(t, list, 1)
		assert.Equal(t, int64(len(file.Data)), used)
		assert.Equal(t, 1, storiesByID(svc.GetStoryboardGoals(f.boardID))[f.storyIDs[0]].AttachmentCount)
	})

	t.Run("a file is not read through another story or storyboard", func(t *testing.T) {
		created, err := svc.CreateStoryAttachment(ctx, f.boardID, f.storyIDs[0], author, file, room)
		require.NoError(t, err)
		elsewhere := newStoryboardStoryFixture(t, insert, author, 1)

		_, _, err = svc.GetStoryAttachment(ctx, f.boardID, f.storyIDs[1], created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		_, _, err = svc.GetStoryAttachment(ctx, elsewhere.boardID, f.storyIDs[0], created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		_, err = svc.CreateStoryAttachment(ctx, f.boardID, elsewhere.storyIDs[0], author, file, room)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryNotFound)
	})

	t.Run("the storyboard's files may not take up more than the limit", func(t *testing.T) {
		board := newStoryboardStoryFixture(t, insert, author, 1)
		_, err := svc.CreateStoryAttachment(ctx, board.boardID, board.storyIDs[0], author, file, int64(len(file.Data)))
		require.NoError(t, err)
		kept := countFiles(t, dir, "storyboard-attachments")

		_, err = svc.CreateStoryAttachment(ctx, board.boardID, board.storyIDs[0], author, file, int64(len(file.Data)))

		assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
		list, _, err := svc.ListStoryAttachments(ctx, board.boardID, board.storyIDs[0])
		require.NoError(t, err)
		assert.Len(t, list, 1)
		assert.Equal(t, kept, countFiles(t, dir, "storyboard-attachments"), "the refused file is not kept")
	})

	t.Run("only who attached it and facilitators remove a file", func(t *testing.T) {
		board := newStoryboardStoryFixture(t, insert, author, 1)
		created, err := svc.CreateStoryAttachment(ctx, board.boardID, board.storyIDs[0], author, file, room)
		require.NoError(t, err)

		err = svc.DeleteStoryAttachment(ctx, board.boardID, board.storyIDs[0], created.ID, other, false)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentForbidden)
		require.NoError(t, svc.DeleteStoryAttachment(ctx, board.boardID, board.storyIDs[0], created.ID, other, true))
		_, _, err = svc.GetStoryAttachment(ctx, board.boardID, board.storyIDs[0], created.ID)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
		err = svc.DeleteStoryAttachment(ctx, board.boardID, board.storyIDs[0], created.ID, author, false)
		assert.ErrorIs(t, err, thunderdome.ErrAttachmentNotFound)
	})

	t.Run("no file is attached where files are kept in the database", func(t *testing.T) {
		assert.False(t, inDatabase.AttachmentsAvailable())
		assert.True(t, svc.AttachmentsAvailable())

		_, err := inDatabase.CreateStoryAttachment(ctx, f.boardID, f.storyIDs[0], author, file, room)

		assert.ErrorIs(t, err, thunderdome.ErrAttachmentsUnavailable)
	})

	t.Run("who owns a storyboard is told with its team", func(t *testing.T) {
		ownerID, teamID, err := svc.GetStoryboardOwnership(ctx, f.boardID)

		require.NoError(t, err)
		assert.Equal(t, author, ownerID)
		assert.Empty(t, teamID)
	})
}

// countFiles counts the files below a directory of the file store
func countFiles(t *testing.T, root string, kind string) int {
	t.Helper()
	count := 0
	require.NoError(t, filepath.Walk(filepath.Join(root, kind), func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			count++
		}
		return nil
	}))

	return count
}
