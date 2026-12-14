package markdown

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
)

const userID = "0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"

func TestToHTML(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     string
		lost     []string
	}{
		{"headings and emphasis", "# One\n\n**bold** *italic* ~~struck~~", "<h1>One</h1>\n<p><strong>bold</strong> <em>italic</em> <s>struck</s></p>", nil},
		{"tasks as the editor's checklist", "- [x] done\n- [ ] todo", "<ul>\n" +
			`<li role="checkbox" tabindex="-1" aria-checked="true">done</li>` + "\n" +
			`<li role="checkbox" tabindex="-1" aria-checked="false">todo</li>` + "\n</ul>", nil},
		{"the language on the pre", "```go\na := \"<b>\"\n```", `<pre data-language="go">a := &quot;&lt;b&gt;&quot;</pre>`, nil},
		{"code keeps an opening line break", "```\n\nx\n```", "<pre>\n\nx</pre>", nil},
		{"mentions", "[@Sam](mention:" + userID + ")", `<p><span data-mention="` + userID + `">@Sam</span></p>`, nil},
		{"a quote of one paragraph holds its text", "> said", "<blockquote>\nsaid</blockquote>", nil},
		{"a list under an item", "- a\n  - b", "<ul>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n</li>\n</ul>", nil},
		{"the HTML the editor holds", "<u>a</u> <span style=\"color: red;\">b</span> <!-- note -->",
			`<p><u>a</u> <span style="color: red;">b</span> <!-- note --></p>`, nil},
		{"other HTML is lost in rich text", "<details>\n<summary>more</summary>\n</details>",
			"<details>\n<summary>more</summary>\n</details>", []string{RawHTML}},
		{"and so is HTML in a line", "a <kbd>b</kbd>", "<p>a <kbd>b</kbd></p>", []string{RawHTML}},
		{"and aligned columns", "|a|\n|:-:|\n|1|", "", []string{Alignment}},
		{"and footnotes", "a[^1]\n\n[^1]: note", "", []string{Footnotes}},
		{"and items beside tasks", "- [ ] a\n- b", "", []string{MixedLists}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, lost, err := ToHTML(tt.markdown)
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.lost, lost)
			if tt.want != "" {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestToHTMLIsMadeSafeBySanitizing(t *testing.T) {
	policy := sanitize.RichTextPolicy()
	source := "<script>alert(1)</script>\n\n[x](javascript:alert(1)) <img src=x onerror=alert(1)> " +
		"<a href=\"javascript:alert(1)\">y</a>\n\n```\"><script>\n```\n\n[@a](mention:\"><script>)"
	got, _, err := ToHTML(source)
	require.NoError(t, err)

	safe := policy.Sanitize(got)

	for _, bad := range []string{"<script", "javascript:", "onerror"} {
		assert.NotContains(t, safe, bad)
	}

	// and what the editor writes survives it
	got, _, err = ToHTML("- [x] a\n\n[@Sam](mention:" + userID + ")\n\n```go\nx\n```\n\n|a|\n|-:|\n|1|")
	require.NoError(t, err)
	safe = policy.Sanitize(got)
	for _, kept := range []string{`role="checkbox"`, `aria-checked="true"`, `data-mention="` + userID + `"`,
		`data-language="go"`, `align="right"`} {
		assert.Contains(t, safe, kept)
	}
}

func TestFromHTML(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
		lost []string
	}{
		{"bold and italic as the editor writes them",
			`<p><b><strong style="white-space: pre-wrap;">b</strong></b> <i><em>i</em></i> <i><b><strong>bi</strong></b></i></p>`,
			"**b** *i* ***bi***", nil},
		{"what Markdown can't say stays as HTML",
			`<p><u><span class="underline">u</span></u> <sub style="white-space: pre-wrap;"><span>s</span></sub> <span style="color: red; white-space: pre-wrap;">c</span></p>`,
			`<u>u</u> <sub>s</sub> <span style="color: red;">c</span>`, nil},
		{"a colored link", `<p><a href="/x" style="color: red;">c</a></p>`, `<span style="color: red;">[c](/x)</span>`, nil},
		{"checklists", `<ul><li role="checkbox" aria-checked="true">a</li><li role="checkbox" aria-checked="false">b</li></ul>`,
			"- [x] a\n- [ ] b", nil},
		{"a list under an item", `<ul><li><span>a</span><ul><li>b</li></ul></li></ul>`, "- a\n  - b", nil},
		{"code is left alone", "<pre data-language=\"go\">- a\n\n  - b</pre>", "```go\n- a\n\n  - b\n```", nil},
		{"mentions", `<p><span data-mention="` + userID + `">@Sam</span></p>`, "[@Sam](mention:" + userID + ")", nil},
		{"a sized image stays HTML", `<p><img src="/a.png" alt="a" width="10"/></p>`, `<img src="/a.png" alt="a" width="10"/>`, nil},
		{"alignment and indent are lost", `<p style="text-align: center;">a</p><p style="padding-inline-start: 40px;">b</p>`,
			"a\n\nb", []string{Alignment, Indent}},
		{"the editor's empty lines", `<p>a</p><p><br></p><p>b</p>`, "a\n\nb", nil},
		{"nothing", "", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, lost, err := FromHTML(tt.html)
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.lost, lost)
			assert.Equal(t, tt.want, got)
		})
	}
}

// what the editor saved comes back the same after going to Markdown and back again
func TestRoundTrip(t *testing.T) {
	source, err := os.ReadFile("testdata/editor.html")
	require.NoError(t, err)

	first, lost, err := FromHTML(string(source))
	require.NoError(t, err)
	assert.Equal(t, []string{Alignment}, lost)
	for _, line := range []string{"# One", "~~strike~~", "- [x] done", "```go", "| H1 | H2 |", "![pic](/api/teams/t/wiki/files/1)",
		"[@Sam](mention:" + userID + ")"} {
		assert.Contains(t, first, line)
	}

	rendered, lost, err := ToHTML(first)
	require.NoError(t, err)
	assert.Empty(t, lost)
	second, lost, err := FromHTML(sanitize.RichTextPolicy().Sanitize(rendered))
	require.NoError(t, err)
	assert.Empty(t, lost)
	assert.Equal(t, strings.TrimSpace(first), second)
}
