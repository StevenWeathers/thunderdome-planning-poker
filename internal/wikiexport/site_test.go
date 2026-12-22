package wikiexport

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type blockStub struct {
	items     []*thunderdome.WikiEmbeddedItem
	itemsErr  error
	asked     []thunderdome.WikiEmbedQuery
	report    []*thunderdome.WikiReportRow
	decisions []*thunderdome.WikiDecisionRow
	pages     map[string]*thunderdome.WikiPage
}

func (b *blockStub) Items(query thunderdome.WikiEmbedQuery) ([]*thunderdome.WikiEmbeddedItem, error) {
	b.asked = append(b.asked, query)
	return b.items, b.itemsErr
}

func (b *blockStub) Report(thunderdome.WikiReportQuery) ([]*thunderdome.WikiReportRow, error) {
	return b.report, nil
}

func (b *blockStub) Decisions(thunderdome.WikiDecisionQuery) ([]*thunderdome.WikiDecisionRow, error) {
	return b.decisions, nil
}

func (b *blockStub) Include(id string) (*thunderdome.WikiPage, error) {
	if page, ok := b.pages[id]; ok {
		return page, nil
	}
	return nil, thunderdome.ErrWikiPageNotFound
}

func sitePages() []*thunderdome.WikiPageSummary {
	return []*thunderdome.WikiPageSummary{
		summary(pageA, "", "Handbook"),
		summary(pageB, pageA, "On boarding"),
		summary(pageC, "", "index"),
	}
}

func render(t *testing.T, pageID string, body string, data *blockStub, change ...func(*Site, *thunderdome.WikiPage)) string {
	t.Helper()
	site := NewSite("Wiki", sitePages(), "")
	for _, entry := range site.Entries {
		if entry.Page.ID != pageID {
			continue
		}
		page := &thunderdome.WikiPage{WikiPageSummary: *entry.Page, BodyHTML: body}
		for _, apply := range change {
			apply(site, page)
		}
		out, err := site.Document(entry, page, data)
		require.NoError(t, err)
		return out
	}
	t.Fatalf("no page %s", pageID)
	return ""
}

func TestSiteLayout(t *testing.T) {
	t.Run("keeps the index's name from pages", func(t *testing.T) {
		assert.Equal(t, []string{"Handbook.html", "Handbook/On boarding.html", "index (2).html"},
			paths(NewSite("Wiki", sitePages(), "").Entries))
		// the Markdown export is as it was
		assert.Contains(t, paths(Layout(sitePages(), "")), "index.md")
	})

	t.Run("orders siblings as the tree does", func(t *testing.T) {
		parent := summary(pageA, "", "Top")
		parent.ChildrenSort = "title"
		changed := summary("99999999-9999-4999-8999-999999999999", "", "Log")
		changed.ChildrenSort = "changed"
		older, newer := summary(pageC, changed.ID, "Older"), summary(file1, changed.ID, "Newer")
		older.UpdatedAt, newer.UpdatedAt = time.Unix(1, 0), time.Unix(2, 0)

		assert.Equal(t, []string{
			"Top.html", "Top/item 2.html", "Top/Item 10.html", "Log.html", "Log/Newer.html", "Log/Older.html",
		}, paths(NewSite("Wiki", []*thunderdome.WikiPageSummary{
			parent, summary(pageB, pageA, "Item 10"), summary(file2, pageA, "item 2"), changed, older, newer,
		}, "").Entries))
	})

	t.Run("has a tree and breadcrumbs that reach the other pages", func(t *testing.T) {
		out := render(t, pageB, "<p>hi</p>", &blockStub{})
		assert.Contains(t, out, `<a aria-current="page" href="../Handbook/On%20boarding.html">On boarding</a>`)
		assert.Contains(t, out, `<a href="../Handbook.html">Handbook</a>`)
		assert.Contains(t, out, `<a href="../index%20%282%29.html">index</a>`)
		assert.Contains(t, out, `<li><a href="../index.html">Wiki</a></li><li><a href="../Handbook.html">Handbook</a></li><li aria-current="page">On boarding</li>`)
		assert.Contains(t, out, `href="../_assets/style.css"`)

		index := NewSite("Wiki", sitePages(), "").Index()
		assert.Contains(t, index, `<a href="Handbook/On%20boarding.html">On boarding</a>`)
		assert.Contains(t, index, `href="_assets/style.css"`)
	})

	t.Run("shows only the branch of the page in a large wiki", func(t *testing.T) {
		pages := []*thunderdome.WikiPageSummary{summary(pageA, "", "Top"), summary(pageB, pageA, "Under")}
		for i := range fullNavPages {
			pages = append(pages, summary(itoa(i+1), "", "Other "+itoa(i+1)))
		}
		site := NewSite("Wiki", pages, "")
		assert.NotContains(t, site.Nav(site.Entries[len(site.Entries)-1]), "Under")
		assert.Contains(t, site.Nav(site.Entries[0]), "Under")
		assert.Contains(t, site.Index(), "Under")
	})
}

func TestSiteLinks(t *testing.T) {
	body := `<p><a href="/thunderdome/projects/p/wiki/` + pageB + `#x">kept</a> ` +
		`<a href="/projects/p/wiki/` + file2 + `">gone</a> <a href="/projects/p/items/` + pageC + `">TD-1</a> ` +
		`<a href="https://example.com/a">out</a> <a href="#here">here</a> ` +
		`<a href="/api/projects/p/wiki/attachments/` + file2 + `">plan</a></p>` +
		`<p><img src="/api/projects/p/wiki/files/` + file1 + `" alt="shot"><img src="https://example.com/pic.png" alt="remote">` +
		`<img src="/img/logo.png" alt="logo"><img src="data:image/png;base64,AA=="></p>`
	out := render(t, pageA, body, &blockStub{}, func(site *Site, _ *thunderdome.WikiPage) {
		site.Paths.Files[file1] = "_assets/images/" + file1 + ".png"
		site.Paths.Files[file2] = "_assets/files/" + file2 + "/Plan v2.pdf"
	})

	assert.Contains(t, out, `<a href="Handbook/On%20boarding.html">kept</a> gone TD-1 <a href="https://example.com/a">out</a> <a href="#here">here</a>`)
	assert.Contains(t, out, `<a href="_assets/files/`+file2+`/Plan%20v2.pdf">plan</a>`)
	assert.Contains(t, out, `<img src="_assets/images/`+file1+`.png" alt="shot"/>`)
	// nothing is asked of another server, or of the app
	assert.Contains(t, out, `<a href="https://example.com/pic.png">remote</a>logo<img src="data:image/png;base64,AA=="/>`)
	assert.NotContains(t, out, `src="https:`)
	assert.Contains(t, out, `default-src 'none'`)
}

func TestSiteContent(t *testing.T) {
	t.Run("writes what only the app acts on as what can be read", func(t *testing.T) {
		out := render(t, pageA, `<ul><li role="checkbox" tabindex="-1" aria-checked="true">done</li>`+
			`<li role="checkbox" aria-checked="false">todo</li></ul>`+
			`<p><span data-mention="`+file1+`">@Sam</span></p><details><summary>More</summary><p>in</p></details>`+
			`<pre data-language="embed">https://youtu.be/abc</pre><pre data-language="go">a := "{{date:2026-12-15}}"</pre>`,
			&blockStub{})

		assert.Contains(t, out, `<li class="task done">☑ done</li><li class="task">☐ todo</li>`)
		assert.Contains(t, out, "<p>@Sam</p>")
		assert.Contains(t, out, `<details open="">`)
		assert.Contains(t, out, `<a href="https://youtu.be/abc">https://youtu.be/abc</a>`)
		assert.Contains(t, out, `<pre data-language="go">a := &#34;{{date:2026-12-15}}&#34;</pre>`)
	})

	t.Run("shows the page's properties and escapes what people wrote", func(t *testing.T) {
		out := render(t, pageA, "", &blockStub{}, func(_ *Site, page *thunderdome.WikiPage) {
			page.Title, page.OwnerName = `<script>x</script>`, "Sam & Co"
			page.Labels = []*thunderdome.WikiLabel{{Name: "ops"}}
			page.Decision = &thunderdome.WikiDecision{Number: 3, Status: "accepted"}
		})

		assert.NotContains(t, out, "<script>")
		assert.Contains(t, out, "<tr><th>Owner</th><td>Sam &amp; Co</td></tr><tr><th>Labels</th><td>ops</td></tr>")
		assert.Contains(t, out, "<tr><th>Decision</th><td>ADR-3</td></tr>")
	})

	t.Run("lays out the blocks of a page", func(t *testing.T) {
		data := &blockStub{}
		out := render(t, pageA, `<p>{{toc}}</p><h2>Start</h2><p>{{children}}</p>`+
			`<p>{{columns}}</p><p>left</p><p>{{column}}</p><p>right</p><p>{{/columns}}</p>`+
			`<p>Due {{date:2026-12-15}} {{status:green:Done}} {{status:pink:No}}</p>`, data)

		assert.Contains(t, out, `<a href="#section-1">Start</a>`)
		assert.Contains(t, out, `<h2 id="section-1">Start</h2>`)
		assert.Contains(t, out, `<ul class="subpages"><li><a href="Handbook/On%20boarding.html">On boarding</a></li></ul>`)
		assert.Contains(t, out, `<div class="columns"><div class="column"><p>left</p></div><div class="column"><p>right</p></div></div>`)
		assert.Contains(t, out, `<time datetime="2026-12-15" class="chip">Dec 15, 2026</time>`)
		assert.Contains(t, out, `<span class="chip status-green">Done</span> {{status:pink:No}}`)
	})

	t.Run("takes a snapshot of work items", func(t *testing.T) {
		data := &blockStub{items: []*thunderdome.WikiEmbeddedItem{
			{Key: "TD-1", Title: "Fix <it>", Status: "Open", Assignees: []string{"Sam", "Kim"}},
		}}
		out := render(t, pageA, "<pre data-language=\"work-items\">project: TD\nstatus: open\nlimit: 5\n"+
			"columns: key, title, assignee</pre><p>TD-2</p><p>about TD-2</p>", data, func(_ *Site, page *thunderdome.WikiPage) {
			page.Items = []*thunderdome.WikiLinkedItem{{Key: "TD-2", Title: "Ship", Status: "Done"}}
		})

		assert.Equal(t, []thunderdome.WikiEmbedQuery{{Project: "TD", Status: "open", Limit: 5}}, data.asked)
		assert.Contains(t, out, "<th>Key</th><th>Title</th><th>Assignees</th>")
		assert.Contains(t, out, "<td>TD-1</td><td>Fix &lt;it&gt;</td><td>Sam, Kim</td>")
		assert.Contains(t, out, `<p class="item-card"><strong>TD-2</strong> Ship · Done</p>`)
		assert.Contains(t, out, "<p>about TD-2</p>")

		data.itemsErr = errors.New("no")
		out = render(t, pageA, `<pre data-language="work-items">project: TD</pre>`, data)
		assert.Contains(t, out, "These work items aren&#39;t available")
	})

	t.Run("heads the sprint column as the project calls its sprints", func(t *testing.T) {
		source := "<pre data-language=\"work-items\">project: TD\ncolumns: key, sprint</pre>"
		for cycles, heading := range map[bool]string{false: "<th>Sprint</th>", true: "<th>Cycle</th>"} {
			data := &blockStub{items: []*thunderdome.WikiEmbeddedItem{{Key: "TD-1", Sprint: "One", Cycles: cycles}}}
			assert.Contains(t, render(t, pageA, source, data), heading)
		}
	})

	t.Run("takes a snapshot of reports, decisions and included pages", func(t *testing.T) {
		data := &blockStub{
			report: []*thunderdome.WikiReportRow{
				{ID: pageB, Title: "On boarding", ReviewBy: "2026-01-02", ReviewOverdue: true},
				{ID: file1, Title: "Elsewhere"},
			},
			decisions: []*thunderdome.WikiDecisionRow{{PageID: pageB, Number: 1, Title: "Use Go", Status: "accepted"}},
			pages: map[string]*thunderdome.WikiPage{
				file2: {
					WikiPageSummary: thunderdome.WikiPageSummary{ID: file2, Title: "Shared"},
					BodyHTML:        `<p>inner <a href="/w/wiki/` + pageB + `">link</a></p><p>{{include:` + pageA + `}}</p>`,
				},
			},
		}
		out := render(t, pageA, `<p>{{report:label=ops}}</p><p>{{decisions}}</p><p>{{include:`+file2+`}}</p>`+
			`<p>{{include:`+file1+`}}</p><p>{{include:`+pageA+`}}</p>`, data)

		assert.Contains(t, out, `<a href="Handbook/On%20boarding.html">On boarding</a></td>`)
		assert.Contains(t, out, "Jan 2, 2026 (overdue)")
		assert.Contains(t, out, "<td>Elsewhere</td>")
		assert.Contains(t, out, "<td>ADR-1</td>")
		assert.Contains(t, out, "<td>Accepted</td>")
		assert.Contains(t, out, `<p>inner <a href="Handbook/On%20boarding.html">link</a></p>`)
		// an included page includes nothing in turn, and one that can't be read is said to be unavailable
		assert.NotContains(t, out, "{{include:")
		assert.Equal(t, 2, strings.Count(out, "This content isn&#39;t available"))
	})
}

func TestSitePageExtras(t *testing.T) {
	t.Run("has the cover, captions and the list of child pages", func(t *testing.T) {
		out := render(t, pageA, `<p><img src="data:image/png;base64,AA==" title="The office"></p>`, &blockStub{},
			func(_ *Site, page *thunderdome.WikiPage) { page.Cover, page.ShowChildren = "color:blue", true })

		assert.Contains(t, out, `<div class="cover cover-blue"></div>`)
		assert.Contains(t, out, `<span class="image-caption">The office</span>`)
		assert.Contains(t, out, `<ul class="subpages">`)

		out = render(t, pageA, "", &blockStub{}, func(site *Site, page *thunderdome.WikiPage) {
			site.Paths.Files[file1] = "_assets/images/" + file1 + ".png"
			page.Cover = "/api/projects/p/wiki/files/" + file1
		})
		assert.Contains(t, out, `<img class="cover" alt="" src="_assets/images/`+file1+`.png">`)
	})

	t.Run("keeps a link to another wiki, and the words of titles a block brings", func(t *testing.T) {
		data := &blockStub{items: []*thunderdome.WikiEmbeddedItem{{Title: "{{status:red:x}}"}}}
		out := render(t, pageA, `<p><a href="https://other.test/w/wiki/`+file2+`">there</a></p>`+
			`<pre data-language="work-items">project: TD</pre><p>{{report}}</p>`, data)

		assert.Contains(t, out, `<a href="https://other.test/w/wiki/`+file2+`">there</a>`)
		assert.Contains(t, out, "<td>{{status:red:x}}</td>")
		assert.Contains(t, out, "<p>{{report}}</p>")
	})

	t.Run("reads only so many blocks of a page", func(t *testing.T) {
		data := &blockStub{}
		out := render(t, pageA, strings.Repeat(`<pre data-language="work-items">project: TD</pre>`, maxReadingBlocks)+
			`<p>{{include:`+file2+`}}</p>`, data)

		assert.Len(t, data.asked, maxReadingBlocks)
		assert.Contains(t, out, "too many live blocks")
	})

	t.Run("keeps the extension of a long file name", func(t *testing.T) {
		got := FilePath(&thunderdome.WikiExportFile{ID: file1, Name: strings.Repeat("a", 120) + ".pdf"})

		assert.Equal(t, AssetsDir+"/files/"+file1+"/"+strings.Repeat("a", maxNameRunes-4)+".pdf", got)
	})
}
