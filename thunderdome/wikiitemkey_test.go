package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMentionedItemKeys(t *testing.T) {
	cases := []struct {
		name string
		html string
		max  int
		want []string
	}{
		{"none", "<p>nothing here</p>", 10, []string{}},
		{"each once", "<p>TD-1, then (AB2-30) and TD-1</p>", 10, []string{"TD-1", "AB2-30"}},
		{"at the edges of elements", "<p><strong>TD-1</strong></p><p>TD-2</p>", 10, []string{"TD-1", "TD-2"}},
		{"not lower case or within a word", "<p>utf-8 xTD-1 TD-1x</p>", 10, []string{}},
		{"not in an attribute", `<p><a href="https://example.com/TD-9">link</a></p>`, 10, []string{}},
		{"no more than the most", "<p>TD-1 TD-2 TD-3</p>", 2, []string{"TD-1", "TD-2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, MentionedItemKeys(tc.html, tc.max))
		})
	}
}
