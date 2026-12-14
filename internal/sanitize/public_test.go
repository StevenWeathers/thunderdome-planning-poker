package sanitize

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPublicPage(t *testing.T) {
	const id = "0f8fad5b-d9cb-469f-a165-70867728950e"
	fileURL := func(fileID string) string { return "/public/" + fileID }
	tests := []struct{ name, body, want string }{
		{"keeps the writing", "<h2>Plan</h2>\n<pre>a &lt; b\n  c</pre>", "<h2>Plan</h2>\n<pre>a &lt; b\n  c</pre>"},
		{"keeps links that leave the app", `<a href="https://go.dev">Go</a> <a href="#top">top</a>`,
			`<a href="https://go.dev">Go</a> <a href="#top">top</a>`},
		{"unlinks pages and attachments",
			`<a href="/projects/p/wiki/q">Secret <strong>plan</strong></a> <a href="/api/projects/p/wiki/attachments/` + id +
				`">spec.pdf</a> <a href="//evil.test">x</a>`, `Secret <strong>plan</strong> spec.pdf x`},
		{"serves the wiki's images by the link", `<img src="/api/teams/t/wiki/files/` + id + `" alt="a">`,
			`<img src="/public/` + id + `" alt="a">`},
		{"leaves out other images of the app", `<img src="/api/projects/p/images/` + id + `">`, ``},
		{"forgets who is mentioned", `<span data-mention="` + id + `">@Sam</span>`, `<span>@Sam</span>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, PublicPage(tt.body, fileURL))
		})
	}
}
