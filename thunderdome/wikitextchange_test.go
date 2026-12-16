package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiTextChange(t *testing.T) {
	tests := []struct {
		name   string
		before string
		after  string
		want   int
	}{
		{"the same text", "release on friday", "release on friday", 0},
		{"a word added", "release on friday", "release on next friday", 5},
		{"a word removed", "release on next friday", "release on friday", 5},
		{"other text of the same length", "pay 100 to alice", "pay 900 to mallo", 12},
		{"all of it replaced", "abc", "xyz", 3},
		{"from nothing", "", "abc", 3},
		{"to nothing", "abc", "", 3},
		{"changes in two places count what is between", "a-----b", "x-----y", 7},
		{"characters of several bytes count once", "café au lait", "cafè au lait", 1},
		{"a repeated letter added", "aaa", "aaaa", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, WikiTextChange(tt.before, tt.after))
		})
	}
}

func TestWikiPageTextChange(t *testing.T) {
	assert.Equal(t, 0, WikiPageTextChange("<p>a</p>", "a", "<p>a</p>", "a"))
	assert.Equal(t, 2, WikiPageTextChange("<p>a</p>", "a", "<p>b</p>", "b"))
}
