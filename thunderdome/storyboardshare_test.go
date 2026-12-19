package thunderdome

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// everythingBoard is a storyboard with all a shared view must leave out, each value marked "secret"
func everythingBoard() *Storyboard {
	secretID := "secret-person"
	releaseID, game, statusID, due := "release-1", "secret-game", "status-1", "2030-01-02"
	color := "red"

	return &Storyboard{
		ID: "secret-board", OwnerID: secretID, Name: "Map", JoinCode: "secret-join", FacilitatorCode: "secret-code",
		TeamID: "secret-team", TeamName: "secret team name", ProjectID: "secret-project",
		Users:           []*StoryboardUser{{ID: secretID, Name: "secret user"}},
		ProjectUsers:    []*StoryboardUser{{ID: secretID, Name: "secret member"}},
		Facilitators:    []string{secretID},
		ColorLegend:     []*Color{{Color: "red", Legend: "Risky"}},
		Personas:        []*StoryboardPersona{{ID: "persona-1", Name: "Buyer", Role: "Shopper", Description: "Buys"}},
		Releases:        []*StoryboardRelease{{ID: releaseID, Name: "MVP", SortOrder: "a0"}},
		Labels:          []*StoryboardLabel{{ID: "label-1", Name: "UX", Color: "blue"}},
		Workshop:        &StoryboardWorkshop{},
		EstimationScale: &EstimationScale{Name: "secret scale"},
		Journey: &StoryboardJourney{Enabled: true, Cells: []*StoryboardJourneyCell{
			{ColumnID: "column-1", Row: "step", Text: "Browse", PersonaID: "persona-1"},
		}},
		Goals: []*StoryboardGoal{{
			ID: "goal-1", Name: "Checkout", Description: "Pay", SortOrder: "a0", DefaultStoryColor: &color,
			Personas: []*StoryboardPersona{{ID: "persona-1", Name: "Buyer"}},
			Columns: []*StoryboardColumn{{
				ID: "column-1", Name: "Cart", SortOrder: "a0",
				Stories: []*StoryboardStory{
					{
						ID: "story-1", Name: "Add item", Content: `<p>Hi <span data-mention="secret-person">@Sam</span></p>`,
						Color: "red", Points: "3", Status: "in_progress", StatusID: &statusID, ReleaseID: &releaseID,
						SortOrder: "a0", DueDate: &due, LabelIDs: []string{"label-1"},
						Criteria:   []*StoryboardCriterion{{ID: "criterion-1", Text: "Works", Done: true}},
						DependsOn:  []string{"story-2", "story-hidden", "story-archived"},
						Comments:   []*StoryComment{{Comment: "secret comment"}},
						Notes:      []*StoryboardStoryNote{{Text: "secret note"}},
						AssigneeID: &secretID, AuthorID: &secretID, PokerGameID: &game,
						Link: "https://secret.example.com", AttachmentCount: 7,
					},
					{ID: "story-2", Name: "Remove item"},
					{ID: "story-hidden", Name: "secret idea", Content: "secret", Hidden: true},
				},
			}},
		}},
	}
}

func TestNewSharedStoryboard(t *testing.T) {
	shared := NewSharedStoryboard(everythingBoard(), []*ItemLookup{{ID: "status-1", Name: "In review", Key: "secret-key"}})
	raw, err := json.Marshal(shared)
	require.NoError(t, err)

	t.Run("leaves out everything not shown", func(t *testing.T) {
		assert.NotContains(t, string(raw), "secret")
		assert.NotContains(t, string(raw), "story-hidden")
		assert.NotContains(t, string(raw), "story-archived")
		for _, key := range []string{
			"owner_id", "users", "facilitators", "joinCode", "facilitatorCode", "teamId", "projectId", "comments",
			"notes", "assignee_id", "author_id", "link", "attachment_count", "workshop", "poker_game_id", "status_id",
		} {
			assert.NotContains(t, string(raw), `"`+key+`"`, key)
		}
	})

	t.Run("keeps the map", func(t *testing.T) {
		assert.Equal(t, "Map", shared.Name)
		require.Len(t, shared.Goals, 1)
		goal := shared.Goals[0]
		assert.Equal(t, "Pay", goal.Description)
		assert.Equal(t, "Buyer", goal.Personas[0].Name)
		stories := goal.Columns[0].Stories
		require.Len(t, stories, 2)
		assert.Equal(t, "3", stories[0].Points)
		assert.Equal(t, "In review", stories[0].StatusName)
		assert.Equal(t, []string{"story-2"}, stories[0].DependsOn)
		assert.Equal(t, `<p>Hi <span>@Sam</span></p>`, stories[0].Content)
		assert.Equal(t, "Works", stories[0].Criteria[0].Text)
		assert.Equal(t, "MVP", shared.Releases[0].Name)
		assert.Equal(t, "UX", shared.Labels[0].Name)
		assert.Equal(t, "Risky", shared.ColorLegend[0].Legend)
		require.NotNil(t, shared.Journey)
		assert.Equal(t, "Browse", shared.Journey.Cells[0].Text)
	})

	t.Run("lists are never null", func(t *testing.T) {
		empty, err := json.Marshal(NewSharedStoryboard(&Storyboard{Goals: []*StoryboardGoal{{
			Columns: []*StoryboardColumn{{Stories: []*StoryboardStory{{}}}},
		}}}, nil))
		require.NoError(t, err)
		for _, key := range []string{"personas", "releases", "labels", "color_legend", "label_ids", "criteria", "depends_on"} {
			assert.Contains(t, string(empty), `"`+key+`":[]`, key)
		}
	})

	t.Run("a journey that is off is left out", func(t *testing.T) {
		board := everythingBoard()
		board.Journey.Enabled = false
		assert.Nil(t, NewSharedStoryboard(board, nil).Journey)
	})
}
