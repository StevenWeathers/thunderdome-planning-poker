package sanitize

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormattingPolicy(t *testing.T) {
	p := FormattingPolicy()

	kept := `<h2>Impact</h2><p><strong>bold</strong> <em>it</em> <u>under</u></p><ul><li>one</li></ul><blockquote>q</blockquote>`
	assert.Equal(t, kept, p.Sanitize(kept))

	for _, dropped := range []string{
		`<img src="https://example.com/a.png">`,
		`<img src="data:image/png;base64,AAAA">`,
		`<script>alert(1)</script>`,
		`<iframe src="https://example.com"></iframe>`,
		`<video src="x"></video>`,
		`<input type="file">`,
	} {
		assert.Empty(t, p.Sanitize(dropped), dropped)
	}
	assert.Equal(t, "x", p.Sanitize(`<span style="color:red" onclick="x()">x</span>`))
	assert.Equal(t, "x", p.Sanitize(`<a href="javascript:alert(1)">x</a>`))
}
