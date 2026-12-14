package importfile

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestParseTrelloJSON(t *testing.T) {
	data, err := os.ReadFile("testdata/trello.json")
	require.NoError(t, err)

	name, items, err := ParseTrelloJSON(data)
	require.NoError(t, err)
	assert.Equal(t, "Product board", name)

	// in the order of the lists, then of the cards within them
	keys := make([]string, 0, len(items))
	for _, item := range items {
		keys = append(keys, item.Key)
	}
	assert.Equal(t, []string{"#12", "#7", "#3", "dddddddd"}, keys)

	card := items[0]
	assert.Equal(t, "65a000000000000000000001", card.ID)
	assert.Equal(t, "https://trello.com/c/aaaaaaaa/12-sign-in", card.URL)
	assert.Equal(t, "Card", card.Type)
	assert.Equal(t, "Ideas", card.Status)
	assert.Equal(t, thunderdome.ItemCategoryToDo, card.StatusCategory)
	assert.Equal(t, []string{"Auth", "sky dark"}, card.Labels)
	assert.Equal(t, "Ada Lovelace", card.Assignee.Name)
	require.Len(t, card.CoAssignees, 1)
	assert.Equal(t, "member-grace", card.CoAssignees[0].ID)
	assert.Equal(t, "2026-01-05", card.StartDate.Format(time.DateOnly))
	assert.Equal(t, "2026-01-09", card.DueDate.Format(time.DateOnly))
	assert.Equal(t, time.Unix(0x65a00000, 0).UTC(), card.CreatedAt)
	assert.False(t, card.Archived)

	assert.Contains(t, card.DescriptionHTML, "<strong>people</strong>")
	assert.Contains(t, card.DescriptionHTML, `<a href="https://trello.com/1/cards/x/screen.png">screen</a>`)
	assert.NotContains(t, card.DescriptionHTML, "<img")
	assert.NotContains(t, card.DescriptionHTML, "<script")

	assert.Equal(t, []thunderdome.ImportChecklistEntry{
		{Text: "Build: Write it", Checked: true}, {Text: "Build: Test it"}, {Text: "Release: Announce"},
	}, card.Checklist)

	require.Len(t, card.Comments, 2)
	assert.Equal(t, "action-1", card.Comments[0].ID)
	assert.Contains(t, card.Comments[0].BodyHTML, "<em>comment</em>")
	assert.Equal(t, "Ada Lovelace", card.Comments[0].Author.Name)
	assert.True(t, card.Comments[0].UpdatedAt.After(card.Comments[0].CreatedAt))
	assert.Equal(t, 2, card.CommentCount)
	assert.Len(t, card.CommentAuthors, 2)
	// the card says it has three, the export gave two
	assert.True(t, card.CommentsMissing)

	assert.Equal(t, []thunderdome.ImportWebLink{
		{URL: "https://example.com/design", Title: "Design"},
		{URL: "https://trello.com/1/cards/x/attachments/y/download/screen.png", Title: "screen.png"},
	}, card.WebLinks)
	assert.Equal(t, 1, card.WebLinksOver)
	assert.Equal(t, 1, card.FilesLinked)
	assert.Equal(t, []thunderdome.ImportField{
		{Name: "Risk", Value: "High"}, {Name: "Cost", Value: "1250.5"}, {Name: "Customer", Value: "Acme"},
		{Name: "Signed off", Value: "true"}, {Name: "Review", Value: "2026-01-07"},
	}, card.Fields, "in the board's order, without what a card holds nothing for")

	// a closed card, and an open card of a closed list
	assert.True(t, items[2].Archived)
	assert.Equal(t, thunderdome.ItemCategoryDone, items[2].StatusCategory)
	assert.Equal(t, "https://trello.com/c/cccccccc", items[2].URL)
	assert.True(t, items[3].Archived)
}

func TestParseTrelloJSONChecklistLimits(t *testing.T) {
	entries := make([]map[string]any, 0, thunderdome.ItemChecklistMaxPerItem+2)
	entries = append(entries, map[string]any{"name": strings.Repeat("é", thunderdome.ItemChecklistMaxTextLength+1)})
	for range thunderdome.ItemChecklistMaxPerItem + 1 {
		entries = append(entries, map[string]any{"name": "step"})
	}
	data, err := json.Marshal(map[string]any{
		"lists":      []any{},
		"cards":      []any{map[string]any{"id": "c", "name": "Big"}},
		"checklists": []any{map[string]any{"idCard": "c", "checkItems": entries}},
	})
	require.NoError(t, err)

	_, items, err := ParseTrelloJSON(data)
	require.NoError(t, err)
	assert.Len(t, items[0].Checklist, thunderdome.ItemChecklistMaxPerItem)
	assert.Equal(t, 1, items[0].ChecklistCut)
	assert.Equal(t, 2, items[0].ChecklistOver)
	assert.Equal(t, "No list", items[0].Status)
}

func TestParseTrelloJSONRefuses(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
	}{
		{"not JSON", "title,type", thunderdome.ErrImportFileInvalid},
		{"JSON of something else", `{"name":"x"}`, thunderdome.ErrImportFileInvalid},
		{"a board with no cards", `{"lists":[],"cards":[]}`, thunderdome.ErrImportFileEmpty},
		{"a card with no ID", `{"lists":[],"cards":[{"name":"a"}]}`, thunderdome.ErrImportFileInvalid},
		{"a card twice", `{"lists":[],"cards":[{"id":"a"},{"id":"a"}]}`, thunderdome.ErrImportFileDuplicateKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := ParseTrelloJSON([]byte(tt.data))
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestTrelloMarkdownLineBreaks(t *testing.T) {
	// a new line within a paragraph shows, the end of a list item adds nothing
	assert.Contains(t, trelloMarkdown("one\ntwo"), "one<br />")
	assert.NotContains(t, trelloMarkdown("- one\n- two\n    - three\n\nafter"), "<br />")
}
