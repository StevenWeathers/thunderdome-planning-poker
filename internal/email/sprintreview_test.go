package email

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestSprintReviewMarkdown(t *testing.T) {
	got := sprintReviewMarkdown(&thunderdome.SprintReview{
		Notes: "<p>Ship it</p>",
		Items: []*thunderdome.SprintReviewItem{
			{ID: "1", ItemKey: "A-1", Title: "Login", PresenterName: "Ana", Status: thunderdome.SprintReviewItemShown},
			{ID: "2", Title: "Search", Status: thunderdome.SprintReviewItemSkipped},
		},
		Feedback: []*thunderdome.SprintReviewFeedback{
			{ItemID: "1", UserName: "Bo", Content: "<script>x</script>\n## nice"},
			{UserName: "Cy", Content: "good [link](http://x)"},
		},
		Actions: []*thunderdome.RetroAction{{
			Content: "Speed up", DueDate: "2027-01-15", Assignees: []*thunderdome.User{{Name: "Bo"}},
		}},
		Users: []*thunderdome.SprintReviewUser{{Name: "Ana"}, {Name: "Bo"}},
	})

	assert.Contains(t, got, "## Shown\n\n### A-1 Login\n\nPresented by Ana")
	assert.Contains(t, got, "- Bo: &lt;script&gt;x&lt;/script&gt; \\#\\# nice")
	assert.Contains(t, got, "## Skipped\n\n### Search")
	assert.Contains(t, got, `- Cy: good \[link\](http://x)`)
	assert.Contains(t, got, "## Notes\n\nShip it")
	assert.Contains(t, got, "## Action items\n\n- Speed up (Bo), due 2027-01-15")
	assert.Contains(t, got, "Ana, Bo")
}
