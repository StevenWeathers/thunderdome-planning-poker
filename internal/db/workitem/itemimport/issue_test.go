package itemimport

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func date(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 12, 0, 0, 0, time.UTC)
}

func TestIssueValues(t *testing.T) {
	now := date(6, 1)

	t.Run("keeps what a work item can hold", func(t *testing.T) {
		values := IssueValues(thunderdome.ImportItem{
			Key: "ABC-1", URL: "https://example.com/ABC-1", Title: " Sign in ", StoryPoints: "3",
			Labels: []string{"ui", " UI ", "", "api"}, CreatedAt: date(1, 1), UpdatedAt: date(2, 1),
			StartDate: date(3, 1), DueDate: date(4, 1),
			Checklist:          []thunderdome.ImportChecklistEntry{{Checked: true}, {}},
			AcceptanceCriteria: []thunderdome.ImportAcceptanceCriterion{{Met: true}, {Met: true}, {}},
		}, now)

		assert.Equal(t, Values{
			Title: "Sign in", StoryPoints: "3", ExternalKey: "ABC-1", URL: "https://example.com/ABC-1",
			Labels: []string{"ui", "api"}, CreatedAt: date(1, 1), UpdatedAt: date(2, 1),
			StartDate: "2026-03-01", EndDate: "2026-04-01", ChecklistDone: 1, AcceptanceMet: 2,
		}, values)
	})

	t.Run("falls back where the issue says too little or too much", func(t *testing.T) {
		values := IssueValues(thunderdome.ImportItem{
			Key: "ABC-2", URL: "ftp://example.com/ABC-2",
			StoryPoints: strings.Repeat("1", thunderdome.ItemStoryPointsMaxLength+1),
			UpdatedAt:   date(1, 1), StartDate: date(5, 1), DueDate: date(4, 1),
		}, now)

		assert.Equal(t, "ABC-2", values.Title)
		assert.Empty(t, values.StoryPoints)
		assert.Empty(t, values.URL)
		assert.Equal(t, now, values.CreatedAt)
		assert.Equal(t, now, values.UpdatedAt)
		assert.Empty(t, values.StartDate, "a start after the due date is dropped")
		assert.Equal(t, "2026-04-01", values.EndDate)
	})

	t.Run("cuts a long title by characters", func(t *testing.T) {
		values := IssueValues(thunderdome.ImportItem{Title: strings.Repeat("é", thunderdome.ItemTitleMaxLength+1)}, now)

		assert.Equal(t, thunderdome.ItemTitleMaxLength, len([]rune(values.Title)))
	})
}

func TestPeople(t *testing.T) {
	mapping := thunderdome.ImportMapping{People: map[string]string{"ann": "user-ann", "bo": "user-bo"}}
	open := func(id string) (bool, error) { return id == "user-ann", nil }
	ann := thunderdome.ImportPerson{ID: "ann", Name: "Ann"}
	bo := thunderdome.ImportPerson{ID: "bo", Name: "Bo"}
	cy := thunderdome.ImportPerson{Name: "Cy"}

	t.Run("assignees without access, or unmatched, are kept by name", func(t *testing.T) {
		ids, names, err := Assignees(mapping, thunderdome.ImportItem{
			Assignee: &ann, CoAssignees: []thunderdome.ImportPerson{bo, cy, ann},
		}, open)

		require.NoError(t, err)
		assert.Equal(t, []string{"user-ann"}, ids)
		assert.Equal(t, "Bo, Cy", names)
	})

	for name, tt := range map[string]struct {
		who      *thunderdome.ImportPerson
		id, name string
	}{
		"nobody":         {nil, "", ""},
		"with access":    {&ann, "user-ann", ""},
		"without access": {&bo, "", "Bo"},
		"unmatched":      {&cy, "", "Cy"},
	} {
		t.Run("reporter "+name, func(t *testing.T) {
			id, written, err := Reporter(mapping, thunderdome.ImportItem{Reporter: tt.who}, open)

			require.NoError(t, err)
			assert.Equal(t, tt.id, id)
			assert.Equal(t, tt.name, written)
		})
	}

	t.Run("reports a failed access check", func(t *testing.T) {
		failure := errors.New("down")
		fail := func(string) (bool, error) { return false, failure }

		_, _, err := Reporter(mapping, thunderdome.ImportItem{Reporter: &ann}, fail)
		assert.ErrorIs(t, err, failure)
		_, _, err = Assignees(mapping, thunderdome.ImportItem{Assignee: &ann}, fail)
		assert.ErrorIs(t, err, failure)
	})
}

func TestKeptNumber(t *testing.T) {
	tests := []struct {
		key  string
		want int
		kept bool
	}{
		{"ABC-12", 12, true},
		{"acme/widgets#9", 9, true},
		{"ABC-5", 0, false}, // the project had issued it when the import started
		{"my-org/my-repo#123456789", 0, false},
		{"acme/widgets#1234567890", 0, false},
		{"my-org/my-repo", 0, false},
		{"acme/widgets#", 0, false},
		{"", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			n, kept := KeptNumber(tt.key, 5)

			assert.Equal(t, tt.kept, kept)
			assert.Equal(t, tt.want, n)
		})
	}
}

func TestLinkEnds(t *testing.T) {
	tests := []struct {
		name                 string
		other                string
		link                 thunderdome.ImportLink
		source, target, kind string
		ok                   bool
	}{
		{"blocks", "b", thunderdome.ImportLink{Kind: "Blocks", Outward: true}, "a", "b", "blocks", true},
		{"blocked by", "b", thunderdome.ImportLink{Kind: "Blocker"}, "b", "a", "blocks", true},
		{"duplicated by", "b", thunderdome.ImportLink{Kind: " Duplicate "}, "b", "a", "duplicates", true},
		{"unknown kind reads the same both ways", "b", thunderdome.ImportLink{Kind: "Causes"}, "a", "b", "relates", true},
		{"other end wasn't imported", "", thunderdome.ImportLink{Outward: true}, "", "", "", false},
		{"itself", "a", thunderdome.ImportLink{Outward: true}, "", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source, target, kind, ok := LinkEnds("a", tt.other, tt.link)

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, []string{tt.source, tt.target, tt.kind}, []string{source, target, kind})
		})
	}
}
