package importfile_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestParseCSV(t *testing.T) {
	t.Run("reads Thunderdome's own columns", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("Type,Title,ReferenceId,Link,Description,AcceptanceCriteria\n" +
			"story,Sign in,AB-7,https://example.com/AB-7,\"Line one\n\nLine <two>\",Must work\n"))

		require.NoError(t, err)
		require.Len(t, items, 1)
		item := items[0]
		assert.Equal(t, "AB-7", item.Key)
		assert.Equal(t, "AB-7", item.ID)
		assert.Equal(t, "Sign in", item.Title)
		assert.Equal(t, "story", item.Type)
		assert.Equal(t, "https://example.com/AB-7", item.URL)
		assert.Equal(t, "<p>Line one</p><p>Line &lt;two&gt;</p>", item.DescriptionHTML)
		assert.Equal(t, []thunderdome.ImportAcceptanceCriterion{{Text: "Must work"}}, item.AcceptanceCriteria)
	})

	t.Run("reads the lines of the acceptance criteria column as criteria", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("Title,Acceptance Criteria\n" +
			"One,\"[x] Signed in\n[ ] Signed out\n- Plain bullet\n\n\"\n"))

		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.Equal(t, []thunderdome.ImportAcceptanceCriterion{
			{Text: "Signed in", Met: true}, {Text: "Signed out"}, {Text: "Plain bullet"},
		}, items[0].AcceptanceCriteria)
	})

	t.Run("reads the tech debt columns", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("Title,Tech Debt,Debt Impact,Debt Effort\n" +
			"Parser,yes,High,huge\nPlain,no,high,low\nBlank,,,\n"))

		require.NoError(t, err)
		require.Len(t, items, 3)
		assert.True(t, items[0].TechDebt)
		assert.Equal(t, "high", items[0].DebtImpact)
		assert.Empty(t, items[0].DebtEffort, "a rating that isn't one is left out")
		assert.False(t, items[1].TechDebt)
		assert.Empty(t, items[1].DebtImpact, "ratings only count for debt")
		assert.False(t, items[2].TechDebt)
	})

	t.Run("reads the columns of Jira's CSV export", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("\xef\xbb\xbfSummary,Issue key,Issue Type,Status,Priority,Assignee,Reporter,Labels,Labels," +
			"Sprint,Sprint,Fix versions,Custom field (Story point estimate),Parent,Created,Resolved\n" +
			"Fix it,PRJ-2,Sub-task,In Progress,High,ada@example.com,Grace,a,b;c,Sprint 1,Sprint 2,1.0,3.0,PRJ-1,02/Jan/24 3:04 PM,2024-01-05\n" +
			"Done thing,PRJ-3,Bug,Done,Lowest,,,,,,,,,,,\n"))

		require.NoError(t, err)
		require.Len(t, items, 2)
		first := items[0]
		assert.Equal(t, "PRJ-2", first.Key)
		assert.True(t, first.IsSubTask)
		assert.Equal(t, thunderdome.ItemCategoryInProgress, first.StatusCategory)
		assert.Equal(t, 2, first.PriorityRank)
		assert.Equal(t, "ada@example.com", first.Assignee.Email)
		assert.Equal(t, "Grace", first.Reporter.Name)
		assert.Empty(t, first.Reporter.Email)
		assert.Equal(t, []string{"a", "b", "c"}, first.Labels)
		assert.Equal(t, "3", first.StoryPoints)
		assert.Equal(t, "PRJ-1", first.ParentKey)
		require.Len(t, first.Sprints, 2)
		assert.Equal(t, thunderdome.ImportSprintClosed, first.Sprints[0].State)
		assert.Equal(t, thunderdome.ImportSprintFuture, first.Sprints[1].State)
		require.Len(t, first.Releases, 1)
		assert.Equal(t, "1.0", first.Releases[0].Name)
		assert.Equal(t, time.Date(2024, 1, 2, 15, 4, 0, 0, time.UTC), first.CreatedAt)
		assert.Equal(t, time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC), first.ResolvedAt)
		assert.Equal(t, thunderdome.ItemCategoryDone, items[1].StatusCategory)
		assert.Equal(t, 5, items[1].PriorityRank)
	})

	t.Run("reads semicolons and tabs as the separator", func(t *testing.T) {
		for _, sep := range []string{";", "\t"} {
			items, err := importfile.ParseCSV([]byte("title" + sep + "type\nOne" + sep + "Task\n"))
			require.NoError(t, err)
			assert.Equal(t, "Task", items[0].Type)
		}
	})

	t.Run("gives rows without a key keys of their own, so that none is taken for another", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("title\nOne\n\nTwo\n"))

		require.NoError(t, err)
		require.Len(t, items, 2)
		assert.Equal(t, "row_2", items[0].Key)
		assert.Equal(t, "row_4", items[1].Key)
		assert.NotEqual(t, items[0].ID, items[1].ID)
		assert.NotEqual(t, items[0].Key, items[0].ID)
	})

	t.Run("uses the key as the title of a row without one", func(t *testing.T) {
		items, err := importfile.ParseCSV([]byte("key,title\nAB-1,\n"))

		require.NoError(t, err)
		assert.Equal(t, "AB-1", items[0].Title)
	})

	tests := []struct {
		name string
		data string
		want error
	}{
		{"nothing", "", thunderdome.ErrImportFileEmpty},
		{"only a header", "title,type\n", thunderdome.ErrImportFileEmpty},
		{"no column of titles", "type,status\nTask,Done\n", thunderdome.ErrImportFileInvalid},
		{"a key twice", "key,title\nA-1,One\nA-1,Two\n", thunderdome.ErrImportFileDuplicateKey},
	}
	for _, tt := range tests {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			_, err := importfile.ParseCSV([]byte(tt.data))

			assert.ErrorIs(t, err, tt.want)
		})
	}

	t.Run("refuses more issues than an import reads", func(t *testing.T) {
		data := []byte("title\n")
		for range thunderdome.ImportMaxItems + 1 {
			data = append(data, "x\n"...)
		}

		_, err := importfile.ParseCSV(data)

		assert.ErrorIs(t, err, thunderdome.ErrImportFileTooMany)
	})
}

func TestParseCSVKeepsTheOtherColumnsAsFields(t *testing.T) {
	items, err := importfile.ParseCSV([]byte("Title,Customer, Risk ,Empty\nSign in,Acme,High,\nLog out,,Low,\n"))

	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, []thunderdome.ImportField{{Name: "Customer", Value: "Acme"}, {Name: "Risk", Value: "High"}}, items[0].Fields)
	assert.Equal(t, []thunderdome.ImportField{{Name: "Risk", Value: "Low"}}, items[1].Fields, "an empty cell has no value")
}

func TestParseCSVKeepsAtMostSoManyFields(t *testing.T) {
	header, row := "Title", "Sign in"
	for i := 0; i < thunderdome.ImportFieldsMax+5; i++ {
		header += ",Column" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		row += ",x"
	}

	items, err := importfile.ParseCSV([]byte(header + "\n" + row + "\n"))

	require.NoError(t, err)
	assert.Len(t, items[0].Fields, thunderdome.ImportFieldsMax)
}
