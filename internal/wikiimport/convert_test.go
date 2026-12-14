package wikiimport

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvert(t *testing.T) {
	links := Links{
		Image: func(src string) (string, bool) { return "/img/1", src == "attachments/1/2.png" },
		Link:  func(href string) (string, bool) { return "/page/2", href == "Other_2.html" },
	}

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"keeps text and drops classes", `<h2 id="a" class="x">Title</h2><p style="color:red">One <b>two</b></p>`,
			`<h2>Title</h2><p>One <b>two</b></p>`},
		{"unwraps boxes, with paragraphs for their words", `<div class="columnLayout"><div>Loose <span>words</span></div></div>`,
			`<p>Loose words</p>`},
		{"writes panels as callouts",
			`<div class="confluence-information-macro confluence-information-macro-warning"><p class="title">Careful</p>` +
				`<span class="aui-icon confluence-information-macro-icon"></span>` +
				`<div class="confluence-information-macro-body"><p>Hot</p></div></div>`,
			`<blockquote data-callout="caution"><p><strong>Careful</strong></p><p>Hot</p></blockquote>`},
		{"a panel of one paragraph holds its words",
			`<div class="confluence-information-macro confluence-information-macro-tip">` +
				`<div class="confluence-information-macro-body"><p>Try it</p></div></div>`,
			`<blockquote data-callout="tip">Try it</blockquote>`},
		{"keeps code with its language",
			`<div class="code panel pdl"><div class="codeContent panelContent pdl">` +
				`<pre class="syntaxhighlighter-pre" data-syntaxhighlighter-params="brush: java; gutter: false">a &lt; b;` +
				`</pre></div></div>`,
			`<pre data-language="java">a &lt; b;</pre>`},
		{"ticks done tasks",
			`<ul class="inline-task-list"><li class="checked">Done</li><li>Not yet</li></ul>`,
			`<ul><li role="checkbox" tabindex="-1" aria-checked="true">Done</li>` +
				`<li role="checkbox" tabindex="-1" aria-checked="false">Not yet</li></ul>`},
		{"folds what expands",
			`<div class="expand-container"><div class="expand-control"><span class="expand-control-text">More</span></div>` +
				`<div class="expand-content"><p>Inside</p></div></div>`,
			`<details><summary>More</summary><p>Inside</p></details>`},
		{"points images and links at where they went",
			`<p><img class="confluence-embedded-image" src="attachments/1/2.png" alt="d" width="300"/>` +
				`<a href="Other_2.html">other</a> <a href="/wiki/display/X">away</a><img src="images/icons/bullet.gif"/></p>`,
			`<p><img src="/img/1" alt="d" width="300"/><a href="/page/2">other</a> away</p>`},
		{"leaves out Confluence's own furniture", `<div class="toc-macro"><ul><li>a</li></ul></div><script>x()</script><p>a</p>`,
			`<p>a</p>`},
		{"keeps emoticons as characters",
			`<p><img class="emoticon" data-emoji-fallback="🙂" src="images/icons/emoticons/smile.png" alt="(smile)"/></p>`,
			`<p>🙂</p>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.in, links)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
