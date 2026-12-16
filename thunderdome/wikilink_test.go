package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPageLinkRefs(t *testing.T) {
	const page = "11111111-1111-1111-1111-111111111111"
	const item = "22222222-2222-2222-2222-222222222222"
	const other = "33333333-3333-3333-3333-333333333333"

	tests := []struct {
		name string
		body string
		want []WikiLinkRef
	}{
		{"none", `<p>text <a href="https://example.com/wiki">x</a></p>`, []WikiLinkRef{}},
		{"page in a team wiki", `<a href="/team/t/wiki/` + page + `">Home</a>`,
			[]WikiLinkRef{{Kind: WikiLinkPage, ID: page, Text: "Home"}}},
		{"page with a prefix, an anchor and markup", `<a class="x" href="/thunderdome/projects/p/wiki/` + page + `#part"><b>Home</b> &amp; more</a>`,
			[]WikiLinkRef{{Kind: WikiLinkPage, ID: page, Text: "Home & more"}}},
		{"work item", `<a href="/projects/` + page + `/items/` + item + `">TD-1</a>`,
			[]WikiLinkRef{{Kind: WikiLinkItem, ID: item, ProjectID: page, Text: "TD-1"}}},
		{"retro, storyboard and both game paths",
			`<a href="/retro/` + page + `">r</a><a href="/storyboard/` + item + `">s</a><a href="/game/` + other + `">g</a><a href="/battle/` + page + `">b</a>`,
			[]WikiLinkRef{{Kind: WikiLinkRetro, ID: page, Text: "r"}, {Kind: WikiLinkStoryboard, ID: item, Text: "s"},
				{Kind: WikiLinkGame, ID: other, Text: "g"}, {Kind: WikiLinkGame, ID: page, Text: "b"}}},
		{"each target once", `<a href="/retro/` + page + `">a</a><a href="/retro/` + page + `?x=1">b</a>`,
			[]WikiLinkRef{{Kind: WikiLinkRetro, ID: page, Text: "a"}}},
		{"longer ID is not a link", `<a href="/retro/` + page + `0">a</a>`, []WikiLinkRef{}},
		{"not an ID", `<a href="/retro/not-an-id">a</a>`, []WikiLinkRef{}},
		{"written out is not a link", `<p>/retro/` + page + `</p>`, []WikiLinkRef{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PageLinkRefs(tt.body))
		})
	}
}
