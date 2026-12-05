package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMentionedItemNumbers(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		texts []string
		want  []int
	}{
		{"one key", "TD", []string{"Fix the vote TD-12"}, []int{12}},
		{"lower case branch", "TD", []string{"feature/td-12-fix-vote"}, []int{12}},
		{"several, once each", "TD", []string{"TD-1, TD-2 and TD-1 again", "closes td-3"}, []int{1, 2, 3}},
		{"other project", "TD", []string{"ABC-12"}, []int{}},
		{"part of a longer word", "TD", []string{"XTD-12 and my_TD-13"}, []int{}},
		{"part of a longer number", "TD", []string{"TD-12345678901"}, []int{}},
		{"zero is no item", "TD", []string{"TD-0"}, []int{}},
		{"punctuation around", "TD", []string{"(TD-7)", "[TD-8]:"}, []int{7, 8}},
		{"no key", "", []string{"TD-1"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, MentionedItemNumbers(tt.key, tt.texts...))
		})
	}
}

func TestCodeEventNormalize(t *testing.T) {
	valid := CodeEvent{Kind: CodeLinkPullRequest, Repository: " org/repo ", Reference: "42",
		URL: "https://git.example.com/org/repo/pull/42", Title: " Fix it "}

	t.Run("pull request defaults to open and is trimmed", func(t *testing.T) {
		got, err := valid.Normalize()
		assert.NoError(t, err)
		assert.Equal(t, CodeLinkOpen, got.Status)
		assert.Equal(t, "org/repo", got.Repository)
		assert.Equal(t, "Fix it", got.Title)
	})

	t.Run("commit has no status and a title falls back to the reference", func(t *testing.T) {
		e := valid
		e.Kind, e.Status, e.Title, e.Reference = CodeLinkCommit, "merged", "", "abc123"
		got, err := e.Normalize()
		assert.NoError(t, err)
		assert.Equal(t, "", got.Status)
		assert.Equal(t, "abc123", got.Title)
	})

	t.Run("long titles are cut", func(t *testing.T) {
		e := valid
		e.Title = strings.Repeat("é", CodeLinkMaxTitleLength+50)
		got, err := e.Normalize()
		assert.NoError(t, err)
		assert.Len(t, []rune(got.Title), CodeLinkMaxTitleLength)
	})

	invalid := map[string]func(e *CodeEvent){
		"unknown kind":      func(e *CodeEvent) { e.Kind = "tag" },
		"unknown status":    func(e *CodeEvent) { e.Status = "draft" },
		"no reference":      func(e *CodeEvent) { e.Reference = " " },
		"no address":        func(e *CodeEvent) { e.URL = "" },
		"script address":    func(e *CodeEvent) { e.URL = "javascript:alert(1)" },
		"address with auth": func(e *CodeEvent) { e.URL = "https://user:pw@example.com/x" },
	}
	for name, mutate := range invalid {
		t.Run(name, func(t *testing.T) {
			e := valid
			mutate(&e)
			_, err := e.Normalize()
			assert.ErrorIs(t, err, ErrCodeEventInvalid)
		})
	}
}

func TestClosingItemNumbers(t *testing.T) {
	tests := []struct {
		name  string
		texts []string
		want  []int
	}{
		{"fixes", []string{"Fixes TD-12"}, []int{12}},
		{"every spelling", []string{"fix TD-1, fixed TD-2, closes TD-3, closed TD-4, resolve TD-5, resolves TD-6, resolved TD-7"},
			[]int{1, 2, 3, 4, 5, 6, 7}},
		{"any case, with a colon", []string{"CLOSES: td-9"}, []int{9}},
		{"a list after the keyword", []string{"Resolves TD-1, TD-2 and TD-3 & TD-4"}, []int{1, 2, 3, 4}},
		{"in any of the texts", []string{"Add votes", "this closes TD-5"}, []int{5}},
		{"a mention alone finishes nothing", []string{"See TD-12", "feature/td-12"}, []int{}},
		{"only the keyword's list", []string{"Fixes TD-1 but TD-2 is related"}, []int{1}},
		{"another project's key", []string{"Fixes ABC-1"}, []int{}},
		{"the keyword is a word of its own", []string{"prefix TD-1, disclose TD-2"}, []int{}},
		{"the key is a whole key", []string{"Fixes TD-123456789012"}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ClosingItemNumbers("TD", tt.texts...))
		})
	}
	assert.Nil(t, ClosingItemNumbers("", "Fixes TD-1"))
}

func TestCodeStatusRulesNormalize(t *testing.T) {
	const status = "6f1c7e0a-0000-4000-8000-000000000001"

	rules := CodeStatusRules{"merged": status, "opened": "", "closed": status}
	assert.NoError(t, rules.Normalize())
	assert.Equal(t, CodeStatusRules{"merged": status, "closed": status}, rules)

	assert.ErrorIs(t, CodeStatusRules{"reviewed": status}.Normalize(), ErrCodeStatusRuleInvalid)
	assert.ErrorIs(t, CodeStatusRules{"merged": "done"}.Normalize(), ErrCodeStatusRuleInvalid)
	assert.NoError(t, CodeStatusRules{}.Normalize())
}
