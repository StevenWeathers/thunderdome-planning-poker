package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStoryboardWorkshopLimits(t *testing.T) {
	assert.False(t, ValidStoryboardTimerSeconds(StoryboardTimerMinSeconds-1))
	assert.True(t, ValidStoryboardTimerSeconds(StoryboardTimerMinSeconds))
	assert.True(t, ValidStoryboardTimerSeconds(StoryboardTimerMaxSeconds))
	assert.False(t, ValidStoryboardTimerSeconds(StoryboardTimerMaxSeconds+1))

	assert.False(t, ValidStoryboardDots(0))
	assert.True(t, ValidStoryboardDots(StoryboardDotsDefault))
	assert.True(t, ValidStoryboardDots(StoryboardDotsMax))
	assert.False(t, ValidStoryboardDots(StoryboardDotsMax+1))

	assert.True(t, IsStoryboardDotState("voting"))
	assert.False(t, IsStoryboardDotState("open"))
}

func hiddenStory(author string) *StoryboardStory {
	return &StoryboardStory{
		ID: "s1", Name: "Secret", Content: "<p>idea</p>", Color: "red", Points: "3", Link: "https://x", Hidden: true,
		AuthorID: &author, AssigneeID: &author, LabelIDs: []string{"l1"}, DependsOn: []string{"s2"}, AttachmentCount: 2,
		Comments: []*StoryComment{{ID: "c1"}}, Notes: []*StoryboardStoryNote{{ID: "n1"}},
		Criteria: []*StoryboardCriterion{{ID: "k1"}},
	}
}

func TestMaskFor(t *testing.T) {
	t.Run("blanks a hidden story for someone else but keeps the card", func(t *testing.T) {
		story := hiddenStory("author")

		story.MaskFor("other")

		assert.True(t, story.Masked)
		assert.Equal(t, "s1", story.ID)
		assert.Equal(t, "red", story.Color)
		assert.Empty(t, story.Name)
		assert.Empty(t, story.Content)
		assert.Empty(t, story.Link)
		assert.Empty(t, story.Points)
		assert.Nil(t, story.AuthorID)
		assert.Nil(t, story.AssigneeID)
		assert.Empty(t, story.Comments)
		assert.Empty(t, story.Notes)
		assert.Empty(t, story.LabelIDs)
		assert.Empty(t, story.Criteria)
		assert.Empty(t, story.DependsOn)
		assert.Zero(t, story.AttachmentCount)
	})

	t.Run("leaves a hidden story to its author", func(t *testing.T) {
		story := hiddenStory("author")

		story.MaskFor("author")

		assert.False(t, story.Masked)
		assert.Equal(t, "Secret", story.Name)
	})

	t.Run("leaves a story that is not hidden", func(t *testing.T) {
		story := hiddenStory("author")
		story.Hidden = false

		story.MaskFor("other")

		assert.Equal(t, "Secret", story.Name)
	})

	t.Run("hides a story with no author from everyone", func(t *testing.T) {
		story := hiddenStory("author")
		story.AuthorID = nil

		story.MaskFor("author")

		assert.True(t, story.Masked)
	})

	t.Run("masks the stories of a whole storyboard", func(t *testing.T) {
		board := &Storyboard{Goals: []*StoryboardGoal{{Columns: []*StoryboardColumn{
			{Stories: []*StoryboardStory{hiddenStory("a"), hiddenStory("b")}},
		}}}}

		board.MaskHiddenStories("a")

		stories := board.Goals[0].Columns[0].Stories
		assert.False(t, stories[0].Masked)
		assert.True(t, stories[1].Masked)
	})
}
