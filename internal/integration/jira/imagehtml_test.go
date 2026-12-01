package jira

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestImageHTML(t *testing.T) {
	const site = "https://jira.example.com"

	for name, tt := range map[string]struct{ rendered, want string }{
		"no images": {rendered: `<p>Nothing to see</p>`},
		"an image of Jira's own is kept, with its address": {
			rendered: `<p><img src="/secure/attachment/1/shot.png" alt="shot.png"/></p>`,
			want:     `<p><img src="https://jira.example.com/secure/attachment/1/shot.png" alt="shot.png"/></p>`,
		},
		"a thumbnail in a link says where the larger one is": {
			rendered: `<a href="/rest/api/3/attachment/content/10000"><img src="/rest/api/3/attachment/thumbnail/10000"/></a>`,
			want: `<a href="https://jira.example.com/rest/api/3/attachment/content/10000">` +
				`<img src="https://jira.example.com/rest/api/3/attachment/thumbnail/10000" alt="" ` +
				`data-full="https://jira.example.com/rest/api/3/attachment/content/10000"/></a>`,
		},
		"a link to somewhere else isn't a larger picture": {
			rendered: `<a href="https://example.org/page"><img src="/t.png" alt="t"/></a>`,
			want:     `<a href="https://example.org/page"><img src="https://jira.example.com/t.png" alt="t"/></a>`,
		},
		"an image of another site is not copied":            {rendered: `<img src="https://example.org/pixel.png" alt="p"/>`},
		"an address that isn't a web address is not copied": {rendered: `<img src="data:image/png;base64,AAAA"/>`},
		"emoticons are dropped":                             {rendered: `<p>ok <img class="emoticon" src="/i/check.png"/></p>`},
		"other attributes are not carried over": {
			rendered: `<img src="/a.png" alt="a" onerror="x()" style="width:9999px" srcset="/b.png 2x"/>`,
			want:     `<img src="https://jira.example.com/a.png" alt="a"/>`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, imageHTML(tt.rendered, site))
		})
	}
}

// the version with links is what stories are made with, whatever is done with the images afterwards
func TestPortableHTMLIsTheSameWithOrWithoutImagesKept(t *testing.T) {
	const rendered = `<p>a</p><a href="/full.png"><img src="/thumb.png" alt="shot"/></a><img src="/b.png" alt="b"/>`

	assert.Equal(t,
		`<p>a</p><a href="https://jira.example.com/full.png">shot</a>`+
			`<a href="https://jira.example.com/b.png">b</a>`,
		portableHTML(rendered, "https://jira.example.com"))
}
