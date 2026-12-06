package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestReviseStoryStatus checks that status and closed stay in sync, and that story notes load with their story.
func TestReviseStoryStatus(t *testing.T) {
	d := testDB(t)
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	userID := insertUser(t, d)

	boardID := insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
		VALUES ($1, 'integration') RETURNING id`, userID)
	goalID := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
	columnID := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
	storyID := insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
		VALUES ($1, $2, $3, 'a0') RETURNING id`, boardID, goalID, columnID)
	insertID(t, d, `INSERT INTO thunderdome.storyboard_story_note (storyboard_id, story_id, kind, text, user_id)
		VALUES ($1, $2, 'risk', 'might slip', $3) RETURNING id`, boardID, storyID, userID)

	story := func(goals []*thunderdome.StoryboardGoal) *thunderdome.StoryboardStory {
		t.Helper()
		require.Len(t, goals, 1)
		require.Len(t, goals[0].Columns, 1)
		require.Len(t, goals[0].Columns[0].Stories, 1)
		return goals[0].Columns[0].Stories[0]
	}

	tests := []struct {
		name       string
		revise     func() ([]*thunderdome.StoryboardGoal, error)
		wantStatus string
		wantClosed bool
		wantErr    error
	}{
		{
			name:       "new stories are to do",
			revise:     func() ([]*thunderdome.StoryboardGoal, error) { return svc.GetStoryboardGoals(boardID), nil },
			wantStatus: thunderdome.StoryboardStoryStatusToDo,
		},
		{
			name: "in progress is open",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				return svc.ReviseStoryStatus(boardID, userID, storyID, thunderdome.StoryboardStoryStatusInProgress)
			},
			wantStatus: thunderdome.StoryboardStoryStatusInProgress,
		},
		{
			name: "done closes",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				return svc.ReviseStoryStatus(boardID, userID, storyID, thunderdome.StoryboardStoryStatusDone)
			},
			wantStatus: thunderdome.StoryboardStoryStatusDone,
			wantClosed: true,
		},
		{
			name: "closing an open story marks it done",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				_, _ = svc.ReviseStoryStatus(boardID, userID, storyID, thunderdome.StoryboardStoryStatusInProgress)
				return svc.ReviseStoryClosed(boardID, userID, storyID, true)
			},
			wantStatus: thunderdome.StoryboardStoryStatusDone,
			wantClosed: true,
		},
		{
			name: "reopening a done story marks it to do",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				return svc.ReviseStoryClosed(boardID, userID, storyID, false)
			},
			wantStatus: thunderdome.StoryboardStoryStatusToDo,
		},
		{
			name: "reopening keeps an in progress story",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				_, _ = svc.ReviseStoryStatus(boardID, userID, storyID, thunderdome.StoryboardStoryStatusInProgress)
				return svc.ReviseStoryClosed(boardID, userID, storyID, false)
			},
			wantStatus: thunderdome.StoryboardStoryStatusInProgress,
		},
		{
			name: "unknown status is refused",
			revise: func() ([]*thunderdome.StoryboardGoal, error) {
				return svc.ReviseStoryStatus(boardID, userID, storyID, "backlog")
			},
			wantErr: thunderdome.ErrStoryboardStoryStatusInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goals, err := tt.revise()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			got := story(goals)
			assert.Equal(t, tt.wantStatus, got.Status)
			assert.Equal(t, tt.wantClosed, got.Closed)
			require.Len(t, got.Notes, 1)
			assert.Equal(t, "risk", got.Notes[0].Kind)
			assert.Equal(t, "might slip", got.Notes[0].Text)
			assert.Equal(t, userID, got.Notes[0].UserID)
		})
	}
}

// TestReviseStoryProjectStatus checks that a story takes a status of the one project its storyboard belongs to.
func TestReviseStoryProjectStatus(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	svc := &storyboard.Service{
		DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy(), ProjectLookups: items,
	}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	userID := insertUser(t, d)

	lookups, err := items.GetProjectItemLookups(ctx, f.teamProject)
	require.NoError(t, err)
	statusOf := func(category string) *thunderdome.ItemLookup {
		t.Helper()
		for _, entry := range lookups.Statuses {
			if entry.Category == category && !entry.Hidden {
				return entry
			}
		}
		t.Fatalf("no %s status", category)
		return nil
	}
	inProgress, done := statusOf(thunderdome.ItemCategoryInProgress), statusOf(thunderdome.ItemCategoryDone)

	newBoard := func(projectIDs ...string) (boardID string, storyID string) {
		boardID = insertID(t, d, `INSERT INTO thunderdome.storyboard (owner_id, name)
			VALUES ($1, 'integration') RETURNING id`, userID)
		goalID := insertID(t, d, `INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
		columnID := insertID(t, d, `INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
		storyID = insertID(t, d, `INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
			VALUES ($1, $2, $3, 'a0') RETURNING id`, boardID, goalID, columnID)
		for _, projectID := range projectIDs {
			_, err := d.DB.Exec(`INSERT INTO thunderdome.project_storyboard (storyboard_id, project_id) VALUES ($1, $2)`,
				boardID, projectID)
			require.NoError(t, err)
		}
		return boardID, storyID
	}
	story := func(goals []*thunderdome.StoryboardGoal) *thunderdome.StoryboardStory {
		t.Helper()
		require.Len(t, goals, 1)
		return goals[0].Columns[0].Stories[0]
	}

	t.Run("takes the project status and its category", func(t *testing.T) {
		boardID, storyID := newBoard(f.teamProject)
		goals, err := svc.ReviseStoryProjectStatus(ctx, boardID, userID, storyID, inProgress.ID)
		require.NoError(t, err)
		got := story(goals)
		assert.Equal(t, thunderdome.StoryboardStoryStatusInProgress, got.Status)
		require.NotNil(t, got.StatusID)
		assert.Equal(t, inProgress.ID, *got.StatusID)
		assert.False(t, got.Closed)

		goals, err = svc.ReviseStoryProjectStatus(ctx, boardID, userID, storyID, done.ID)
		require.NoError(t, err)
		assert.True(t, story(goals).Closed)
	})

	t.Run("a default status or reopening drops the project status", func(t *testing.T) {
		boardID, storyID := newBoard(f.teamProject)
		_, err := svc.ReviseStoryProjectStatus(ctx, boardID, userID, storyID, done.ID)
		require.NoError(t, err)

		goals, err := svc.ReviseStoryClosed(boardID, userID, storyID, false)
		require.NoError(t, err)
		assert.Nil(t, story(goals).StatusID)

		_, err = svc.ReviseStoryProjectStatus(ctx, boardID, userID, storyID, inProgress.ID)
		require.NoError(t, err)
		goals, err = svc.ReviseStoryStatus(boardID, userID, storyID, thunderdome.StoryboardStoryStatusToDo)
		require.NoError(t, err)
		assert.Nil(t, story(goals).StatusID)
		assert.Equal(t, thunderdome.StoryboardStoryStatusToDo, story(goals).Status)
	})

	t.Run("refuses statuses it can't offer", func(t *testing.T) {
		unlinked, unlinkedStory := newBoard()
		shared, sharedStory := newBoard(f.teamProject, f.soloProject)
		linked, linkedStory := newBoard(f.teamProject)

		_, err := svc.ReviseStoryProjectStatus(ctx, unlinked, userID, unlinkedStory, inProgress.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryStatusInvalid)
		_, err = svc.ReviseStoryProjectStatus(ctx, shared, userID, sharedStory, inProgress.ID)
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryStatusInvalid)
		_, err = svc.ReviseStoryProjectStatus(ctx, linked, userID, linkedStory, "00000000-0000-0000-0000-000000000000")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardStoryStatusInvalid)
	})

	t.Run("a storyboard knows its project only when it has exactly one", func(t *testing.T) {
		one, _ := newBoard(f.teamProject)
		two, _ := newBoard(f.teamProject, f.soloProject)
		none, _ := newBoard()

		for id, want := range map[string]string{one: f.teamProject, two: "", none: ""} {
			b, err := svc.GetStoryboardByID(id, userID)
			require.NoError(t, err)
			assert.Equal(t, want, b.ProjectID)
		}
	})
}
