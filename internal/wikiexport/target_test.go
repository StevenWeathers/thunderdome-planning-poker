package wikiexport

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestTargets(t *testing.T) {
	assert.True(t, ValidTarget(""))
	assert.True(t, ValidTarget(TargetNotion))
	assert.True(t, ValidTarget(TargetConfluence))
	assert.False(t, ValidTarget("onenote"))
	assert.Equal(t, ".html", Ext(TargetConfluence))
	assert.Equal(t, ".md", Ext(TargetNotion))
}

func TestLayoutAsKeepsTheSummaryFileFree(t *testing.T) {
	entries := LayoutAs([]*thunderdome.WikiPageSummary{summary(pageA, "", "_export-summary")}, "", ".html")
	assert.Equal(t, []string{"_export-summary (2).html"}, paths(entries))
}

func TestNotionHeading(t *testing.T) {
	assert.Equal(t, "# 📘 Hand book\n\n", NotionHeading("Hand\nbook", "📘", Properties{}))
	assert.Equal(t, "# Plan\n\n- **Owner:** Ada\n- **Labels:** a, b\n- **Review by:** 2027-01-01\n- **Verification:** verified\n\n",
		NotionHeading("Plan", "", Properties{Owner: "Ada", Labels: []string{"a", "b"}, ReviewBy: "2027-01-01", Verification: "verified"}))
	assert.Equal(t, "# Plan\n\n", NotionHeading("Plan", "", Properties{Verification: "unverified"}))
}

func TestConfluencePage(t *testing.T) {
	paths := Paths{
		Pages:  map[string]string{pageB: "Handbook/Onboarding.html"},
		Titles: map[string]string{pageB: "Onboarding"},
		Files:  map[string]string{file1: "_assets/images/" + file1 + ".png", file2: "_assets/files/" + file2 + "/Plan v2.pdf"},
	}
	body := `<p>See <a href="/projects/p/wiki/` + pageB + `">more</a> and <a href="/projects/p/wiki/` + pageC + `">gone</a>` +
		` <span data-mention="u1">@Ada</span></p>` +
		`<p><img src="/api/projects/p/wiki/files/` + file1 + `"> <a href="/api/projects/p/wiki/attachments/` + file2 + `">plan</a></p>` +
		`<ul><li role="checkbox" aria-checked="true"><p>done</p></li><li role="checkbox" aria-checked="false">todo</li></ul>` +
		`<pre data-language="go">a &lt; b ]]&gt; c</pre>` +
		`<blockquote data-callout="warning"><p>careful</p></blockquote>` +
		`<details><summary>More</summary><p>hidden</p></details>` +
		`<table><tbody><tr><td>x</td></tr></tbody></table>`

	got, err := ConfluencePage(body, Properties{Owner: "Ada <b>", Labels: []string{"a"}}, paths)
	require.NoError(t, err)

	assert.Contains(t, got, `<ac:structured-macro ac:name="details">`)
	assert.Contains(t, got, `<tr><th>Owner</th><td>Ada &lt;b&gt;</td></tr>`)
	assert.Contains(t, got, `<ac:link><ri:page ri:content-title="Onboarding"></ri:page><ac:plain-text-link-body><![CDATA[more]]></ac:plain-text-link-body></ac:link>`)
	// a page that isn't in the export is left as its text
	assert.Contains(t, got, "and gone @Ada")
	assert.NotContains(t, got, pageC)
	assert.Contains(t, got, `<ac:image><ri:attachment ri:filename="`+file1+`.png"></ri:attachment></ac:image>`)
	assert.Contains(t, got, `<ri:attachment ri:filename="Plan v2.pdf">`)
	assert.Contains(t, got, `<ac:task-list><ac:task><ac:task-status>complete</ac:task-status>`)
	assert.Contains(t, got, `<ac:task-status>incomplete</ac:task-status>`)
	assert.Contains(t, got, `<ac:structured-macro ac:name="code"><ac:parameter ac:name="language">go</ac:parameter>`+
		`<ac:plain-text-body><![CDATA[a < b ]]]]><![CDATA[> c]]></ac:plain-text-body>`)
	assert.Contains(t, got, `<ac:structured-macro ac:name="warning"><ac:rich-text-body><p>careful</p>`)
	assert.Contains(t, got, `<ac:structured-macro ac:name="expand"><ac:parameter ac:name="title">More</ac:parameter><ac:rich-text-body><p>hidden</p>`)
	assert.Contains(t, got, "<table>")
}

func TestConfluenceEmbedsKeepTheirLink(t *testing.T) {
	got, err := ConfluencePage(`<pre data-language="embed">https://example.com/doc</pre>`, Properties{}, Paths{})
	require.NoError(t, err)
	assert.Contains(t, got, `<a href="https://example.com/doc">https://example.com/doc</a>`)
}

func TestSummary(t *testing.T) {
	notion := Summary(TargetNotion, nil)
	assert.Contains(t, notion, "# Export for Notion")
	assert.NotContains(t, notion, "Pages with something left out")

	confluence := Summary(TargetConfluence, []Note{{Page: "Plan", What: "its embeds"}})
	assert.Contains(t, confluence, "# Export for Confluence")
	assert.Contains(t, confluence, "- Plan: its embeds")
}
