package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiPageLookNormalize(t *testing.T) {
	image := "/api/projects/0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f70/wiki/files/0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f71"
	tests := []struct {
		name string
		look WikiPageLook
		ok   bool
	}{
		{"none", WikiPageLook{}, true},
		{"an emoji of several characters and a color", WikiPageLook{Icon: "👨‍👩‍👧‍👦", Cover: "color:blue"}, true},
		{"an uploaded image", WikiPageLook{Cover: image}, true},
		{"one under a path prefix", WikiPageLook{Cover: "/thunderdome" + image}, true},
		{"a long icon", WikiPageLook{Icon: "abcdefghijk"}, false},
		{"words", WikiPageLook{Icon: "a b"}, false},
		{"a color there isn't", WikiPageLook{Cover: "color:pink"}, false},
		{"an image from elsewhere", WikiPageLook{Cover: "https://example.com" + image}, false},
		{"one with no scheme", WikiPageLook{Cover: "//example.com" + image}, false},
		{"another path", WikiPageLook{Cover: "/api/auth/logout"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.look.Normalize()
			if test.ok {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrWikiLookInvalid)
			}
		})
	}
}
