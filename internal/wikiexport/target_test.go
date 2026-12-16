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

func TestLayoutConfluence(t *testing.T) {
	pages := []*thunderdome.WikiPageSummary{
		summary(pageA, "", "Handbook"), summary(pageB, pageA, "Onboarding"), summary(pageC, "", "handbook"),
		summary(file1, "", "Export summary"),
	}
	assert.Equal(t, []string{
		"Wiki/Handbook.html", "Wiki/Onboarding.html", "Wiki/handbook (2).html", "Wiki/Export summary (2).html",
	}, paths(LayoutConfluence(pages, "", "Wiki")))
	assert.Equal(t, "Hand-book", SpaceName("Hand/book"))
	assert.Equal(t, "Wiki/Handbook", MediaDir("Wiki/Handbook.html"))
}

func TestConfluencePage(t *testing.T) {
	body := `<p>See <a href="/projects/p/wiki/` + pageB + `">more</a> <span data-mention="u1">@Ada</span></p>` +
		`<p><img src="/api/projects/p/wiki/files/` + file1 + `" alt="chart"> <img src="/api/projects/p/wiki/files/` + file1 + `">` +
		` <a href="/api/projects/p/wiki/attachments/` + file2 + `">plan</a> <a href="https://example.com">out</a></p>` +
		`<ul><li role="checkbox" aria-checked="true">done</li><li role="checkbox" aria-checked="false">todo</li></ul>` +
		`<details><summary>More</summary><p>hidden</p></details><table><tbody><tr><td>x</td></tr></tbody></table>`

	got, err := ConfluencePage(body, Properties{Owner: "Ada <b>", Labels: []string{"a"}}, "Hand book",
		map[string]string{file1: file1 + ".png"})
	require.NoError(t, err)

	assert.Contains(t, got.HTML, "<table><tbody><tr><th>Owner</th><td>Ada &lt;b&gt;</td></tr>")
	// links to pages and files are left as their text, and no tags of Confluence's own are written
	assert.Contains(t, got.HTML, "See more @Ada")
	assert.Contains(t, got.HTML, " plan ")
	assert.NotContains(t, got.HTML, "ac:")
	assert.NotContains(t, got.HTML, pageB)
	assert.Contains(t, got.HTML, `href="https://example.com"`)
	// the image is once in the page's folder however many times it is shown
	assert.Contains(t, got.HTML, `<img src="Hand%20book/`+file1+`.png" alt="chart"/>`)
	assert.Equal(t, []string{file1}, got.Images)
	assert.Equal(t, 1, got.PageLinks)
	assert.Equal(t, 1, got.Files)
	assert.Contains(t, got.HTML, "☑ done")
	assert.Contains(t, got.HTML, "☐ todo")
	assert.Contains(t, got.HTML, "<p><strong>More</strong></p>\n<p>hidden</p>")
	assert.NotContains(t, got.HTML, "<details")
	assert.Contains(t, got.HTML, "<table>")
}

func TestConfluenceEmbedsKeepTheirLink(t *testing.T) {
	got, err := ConfluencePage(`<pre data-language="embed">https://example.com/doc</pre>`, Properties{}, "x", nil)
	require.NoError(t, err)
	assert.Contains(t, got.HTML, `<a href="https://example.com/doc">https://example.com/doc</a>`)
}

func TestSummary(t *testing.T) {
	notion := Summary(TargetNotion, nil)
	assert.Contains(t, notion, "# Export for Notion")
	assert.NotContains(t, notion, "Pages with something left out")

	assert.Contains(t, Summary(TargetNotion, []Note{{Page: "Plan", What: "its embeds"}}), "- Plan: its embeds")
	page := SummaryHTML([]Note{{Page: "Plan <b>", What: "1 links to files"}})
	assert.Contains(t, page, "<li>The page tree")
	assert.Contains(t, page, "<li>Plan &lt;b&gt;: 1 links to files</li>")
}
