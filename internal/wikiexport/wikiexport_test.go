package wikiexport

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	pageA = "11111111-1111-4111-8111-111111111111"
	pageB = "22222222-2222-4222-8222-222222222222"
	pageC = "33333333-3333-4333-8333-333333333333"
	file1 = "44444444-4444-4444-8444-444444444444"
	file2 = "55555555-5555-4555-8555-555555555555"
)

func summary(id string, parent string, title string) *thunderdome.WikiPageSummary {
	page := &thunderdome.WikiPageSummary{ID: id, Title: title}
	if parent != "" {
		page.ParentID = &parent
	}

	return page
}

func paths(entries []Entry) []string {
	found := make([]string, 0, len(entries))
	for _, entry := range entries {
		found = append(found, entry.Path)
	}

	return found
}

func TestLayout(t *testing.T) {
	pages := []*thunderdome.WikiPageSummary{
		summary(pageA, "", "Handbook"),
		summary(pageB, pageA, "Onboarding"),
		summary(pageC, "", "handbook"),
		summary("66666666-6666-4666-8666-666666666666", "", "a/b: c?"),
		summary("77777777-7777-4777-8777-777777777777", "", "..."),
		summary("88888888-8888-4888-8888-888888888888", "", "_assets"),
	}

	t.Run("follows the tree, numbering what shares a name and cleaning what a name can't hold", func(t *testing.T) {
		assert.Equal(t, []string{
			"Handbook.md", "Handbook/Onboarding.md", "handbook (2).md", "a-b- c-.md", "Untitled.md", "_assets (2).md",
		}, paths(Layout(pages, "")))
	})

	t.Run("starts from the page asked for, which is at the top", func(t *testing.T) {
		assert.Equal(t, []string{"Handbook.md", "Handbook/Onboarding.md"}, paths(Layout(pages, pageA)))
		assert.Equal(t, []string{"Onboarding.md"}, paths(Layout(pages, pageB)))
	})

	t.Run("finds nothing for a page that isn't there", func(t *testing.T) {
		assert.Empty(t, Layout(pages, "99999999-9999-4999-8999-999999999999"))
	})
}

func TestRewrite(t *testing.T) {
	known := Paths{
		Pages: map[string]string{pageA: "Handbook.md", pageB: "Handbook/On boarding.md"},
		Files: map[string]string{file1: "_assets/images/" + file1 + ".png", file2: "_assets/files/" + file2 + "/Plan v2.pdf"},
	}

	tests := []struct {
		name string
		from string
		in   string
		want string
	}{
		{
			name: "points at images and files from the top",
			from: "Handbook.md",
			in:   "![](/api/projects/p/wiki/files/" + file1 + ") [Plan](https://x.test/api/teams/t/wiki/attachments/" + file2 + ")",
			want: "![](_assets/images/" + file1 + ".png) [Plan](_assets/files/" + file2 + "/Plan%20v2.pdf)",
		},
		{
			name: "climbs out of the folders it is in",
			from: "Handbook/On boarding.md",
			in:   "![](/api/projects/p/wiki/files/" + file1 + ")",
			want: "![](../_assets/images/" + file1 + ".png)",
		},
		{
			name: "links to pages that are in the zip, from either side",
			from: "Handbook.md",
			in:   "[On](/projects/p/wiki/" + pageB + "#top)",
			want: "[On](Handbook/On%20boarding.md)",
		},
		{
			name: "links back out of a folder",
			from: "Handbook/On boarding.md",
			in:   "[Back](/organization/o/team/t/wiki/" + pageA + ")",
			want: "[Back](../Handbook.md)",
		},
		{
			name: "leaves the text of links to pages that aren't, and files that are gone",
			from: "Handbook.md",
			in:   "[Gone](/projects/p/wiki/" + pageC + ") /api/projects/p/wiki/files/99999999-9999-4999-8999-999999999999",
			want: "Gone /api/projects/p/wiki/files/99999999-9999-4999-8999-999999999999",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Rewrite(tt.in, tt.from, known))
		})
	}
}

func TestFilePath(t *testing.T) {
	assert.Equal(t, "_assets/images/x.jpg", FilePath(&thunderdome.WikiExportFile{ID: "x", Image: true, ContentType: "image/jpeg"}))
	assert.Equal(t, "_assets/images/x.img", FilePath(&thunderdome.WikiExportFile{ID: "x", Image: true, ContentType: "image/odd"}))
	assert.Equal(t, "_assets/files/x/a-b.pdf", FilePath(&thunderdome.WikiExportFile{ID: "x", Name: "a/b.pdf"}))
	assert.Equal(t, "_assets/files/x/Untitled", FilePath(&thunderdome.WikiExportFile{ID: "x"}))
}

func TestFileRefs(t *testing.T) {
	assert.Equal(t, []string{file1, file2}, FileRefs("![](/api/p/wiki/files/"+file1+") [f](/api/p/wiki/attachments/"+file2+")"))
	assert.Empty(t, FileRefs("nothing"))
}

func TestFrontMatter(t *testing.T) {
	assert.Equal(t, "---\ntitle: \"Plans & \\\"more\\\"\"\nicon: \"📘\"\n---\n\n", FrontMatter(`Plans & "more"`, "📘"))
	assert.Equal(t, "---\ntitle: \"Plain\"\n---\n\n", FrontMatter("Plain", ""))
}
