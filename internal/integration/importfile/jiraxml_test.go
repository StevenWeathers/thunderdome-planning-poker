package importfile_test

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestParseJiraXML(t *testing.T) {
	data, err := os.ReadFile("testdata/jira.xml")
	require.NoError(t, err)

	items, err := importfile.ParseJiraXML(data)
	require.NoError(t, err)
	require.Len(t, items, 3)

	t.Run("reads what Jira shows of an issue", func(t *testing.T) {
		item := items[0]

		assert.Equal(t, "10112", item.ID)
		assert.Equal(t, "PRJ-12", item.Key)
		assert.Equal(t, "https://jira.example.com/browse/PRJ-12", item.URL)
		assert.Equal(t, "Sign in with a magic link", item.Title)
		assert.Equal(t, "Story", item.Type)
		assert.False(t, item.IsSubTask)
		assert.Equal(t, "In Progress", item.Status)
		assert.Equal(t, thunderdome.ItemCategoryInProgress, item.StatusCategory)
		assert.Equal(t, "High", item.Priority)
		assert.Equal(t, 2, item.PriorityRank)
		assert.Equal(t, []string{"auth", "email"}, item.Labels)
		assert.Equal(t, "5", item.StoryPoints)
		assert.Equal(t, "PRJ-1", item.ParentKey, "the epic is the parent when there is no other")
		assert.Equal(t, &thunderdome.ImportPerson{ID: "ada", Name: "Ada Lovelace"}, item.Assignee)
		assert.Equal(t, &thunderdome.ImportPerson{ID: "grace", Name: "Grace Hopper"}, item.Reporter)
		assert.Equal(t, time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC), item.CreatedAt)
		assert.Equal(t, time.Date(2024, 1, 16, 11, 0, 0, 0, time.UTC), item.UpdatedAt)
		require.Len(t, item.Releases, 1)
		assert.Equal(t, "2.0", item.Releases[0].Name)
	})

	t.Run("keeps the description as HTML, with the acceptance criteria, but not Jira's pictures", func(t *testing.T) {
		description := items[0].DescriptionHTML

		assert.Contains(t, description, "<p>Let people <b>sign in</b> by email.</p>")
		assert.Contains(t, description, "<h3>Acceptance criteria</h3><p>Link expires in 10 minutes</p>")
		assert.NotContains(t, description, "<img")
		assert.Zero(t, items[0].Pictures)
	})

	t.Run("reads sprints, those before the last being closed", func(t *testing.T) {
		require.Len(t, items[0].Sprints, 2)
		assert.Equal(t, "Sprint 1", items[0].Sprints[0].Name)
		assert.Equal(t, thunderdome.ImportSprintClosed, items[0].Sprints[0].State)
		assert.Equal(t, thunderdome.ImportSprintFuture, items[0].Sprints[1].State)
	})

	t.Run("reads links in both directions", func(t *testing.T) {
		assert.Equal(t, []thunderdome.ImportLink{
			{Kind: "Blocks", Key: "PRJ-13", Outward: true},
			{Kind: "Cloners", Key: "PRJ-1", Outward: false},
		}, items[0].Links)
	})

	t.Run("leaves out the comments only some can see, and says so", func(t *testing.T) {
		item := items[0]

		require.Len(t, item.Comments, 2)
		assert.Equal(t, 2, item.CommentCount)
		assert.Equal(t, 1, item.CommentsRestricted)
		assert.Equal(t, "20001", item.Comments[0].ID)
		assert.Equal(t, "grace", item.Comments[0].Author.ID)
		assert.Equal(t, "<p>Looks good</p>", item.Comments[0].BodyHTML)
		assert.Equal(t, time.Date(2024, 1, 16, 9, 0, 0, 0, time.UTC), item.Comments[0].CreatedAt)
		assert.Len(t, item.CommentAuthors, 2)
	})

	t.Run("reads a sub-task, its parent, and nobody as assigned", func(t *testing.T) {
		item := items[1]

		assert.True(t, item.IsSubTask)
		assert.Equal(t, "PRJ-12", item.ParentKey)
		assert.Equal(t, thunderdome.ItemCategoryDone, item.StatusCategory)
		assert.Nil(t, item.Assignee)
		assert.Equal(t, time.Date(2024, 1, 17, 12, 0, 0, 0, time.UTC), item.ResolvedAt)
		assert.Empty(t, item.DescriptionHTML)
	})

	t.Run("copes with an issue that has little", func(t *testing.T) {
		item := items[2]

		assert.Equal(t, "PRJ-14", item.Key)
		assert.Equal(t, "No details", item.Title)
		// the category is guessed from the name when Jira gives none
		assert.Equal(t, thunderdome.ItemCategoryToDo, item.StatusCategory)
		assert.Equal(t, 0, item.PriorityRank)
		assert.Empty(t, item.Labels)
		assert.NotNil(t, item.Comments)
		assert.NotNil(t, item.Links)
	})

	t.Run("makes issues that summarize and stage without a connection", func(t *testing.T) {
		for _, item := range items {
			assert.NotEmpty(t, item.ID)
			assert.False(t, item.UpdatedAt.IsZero() && !item.CreatedAt.IsZero())
		}
	})
}

func TestParseJiraXMLRefuses(t *testing.T) {
	rss := func(items string) string { return `<rss version="0.92"><channel>` + items + `</channel></rss>` }
	item := func(key string) string {
		return `<item><key id="1">` + key + `</key><summary>S</summary></item>`
	}

	tests := []struct {
		name string
		data string
		want error
	}{
		{"not XML", "title,type\nOne,Task\n", thunderdome.ErrImportFileInvalid},
		{"XML that is not an export", `<html><body/></html>`, thunderdome.ErrImportFileInvalid},
		{"a cut off file", rss(item("A-1")[:20]), thunderdome.ErrImportFileInvalid},
		{"an export without issues", rss(""), thunderdome.ErrImportFileEmpty},
		{"an issue without a key", rss(`<item><summary>S</summary></item>`), thunderdome.ErrImportFileInvalid},
		{"a key twice", rss(item("A-1") + item("A-1")), thunderdome.ErrImportFileDuplicateKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := importfile.ParseJiraXML([]byte(tt.data))

			assert.ErrorIs(t, err, tt.want)
		})
	}

	t.Run("an export with more issues than an import reads", func(t *testing.T) {
		var b strings.Builder
		for i := range thunderdome.ImportMaxItems + 1 {
			b.WriteString(item("A-" + strconv.Itoa(i)))
		}

		_, err := importfile.ParseJiraXML([]byte(rss(b.String())))

		assert.ErrorIs(t, err, thunderdome.ErrImportFileTooMany)
	})

	t.Run("does not fetch what the file names", func(t *testing.T) {
		// an external entity is refused rather than read, whatever it points at
		_, err := importfile.ParseJiraXML([]byte(`<?xml version="1.0"?><!DOCTYPE rss [<!ENTITY x SYSTEM "file:///etc/passwd">]>` +
			`<rss><channel><item><key id="1">A-1</key><summary>&x;</summary></item></channel></rss>`))

		assert.ErrorIs(t, err, thunderdome.ErrImportFileInvalid)
	})
}

func TestParseJiraXMLReadsOtherEncodings(t *testing.T) {
	data := []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><rss><channel><item><key id=\"1\">A-1</key>" +
		"<summary>Caf\xe9</summary></item></channel></rss>")

	items, err := importfile.ParseJiraXML(data)

	require.NoError(t, err)
	assert.Equal(t, "Café", items[0].Title)
}

func TestParseJiraXMLKeepsTheOtherCustomFieldsAsFields(t *testing.T) {
	data, err := os.ReadFile("testdata/jira.xml")
	require.NoError(t, err)

	items, err := importfile.ParseJiraXML(data)

	require.NoError(t, err)
	var fields []thunderdome.ImportField
	for _, item := range items {
		fields = append(fields, item.Fields...)
	}
	// the fields that are read into an issue's own are not repeated
	assert.Equal(t, []thunderdome.ImportField{{Name: "Customer", Value: "Acme"}}, fields)
}
