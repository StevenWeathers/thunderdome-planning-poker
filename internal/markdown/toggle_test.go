package markdown

import (
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToggles(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
	}{
		{"with Markdown inside", "<details>\n<summary>Setup</summary>\n\nRun **this**:\n\n- one\n- two\n\n</details>\n\nafter"},
		{"one in another", "<details>\n<summary>Outer</summary>\n\n<details>\n<summary>Inner</summary>\n\ntext\n\n</details>\n\n</details>"},
		{"a mention in the title",
			"<details>\n<summary><span data-mention=\"0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f70\">@Sam</span></summary>\n\ntext\n\n</details>"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rendered, lost, err := ToHTML(test.markdown)
			require.NoError(t, err)
			assert.Empty(t, lost)

			sanitized := sanitize.RichTextPolicy().Sanitize(rendered)
			assert.Contains(t, sanitized, "<details>")

			written, lost, err := FromHTML(sanitized)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, test.markdown, written)
		})
	}

	t.Run("other raw HTML is still noted", func(t *testing.T) {
		for _, source := range []string{"<details>\n<div>x</div>\n</details>", "<details onclick=\"x\">\n\ntext"} {
			_, lost, err := ToHTML(source)
			require.NoError(t, err)
			assert.Equal(t, []string{RawHTML}, lost, source)
		}
	})

	t.Run("the editor's markup", func(t *testing.T) {
		written, _, err := FromHTML(`<details><summary><span style="white-space: pre-wrap;">More</span></summary><p><span style="white-space: pre-wrap;">hidden</span></p></details><p><br></p>`)
		require.NoError(t, err)
		assert.Equal(t, "<details>\n<summary>More</summary>\n\nhidden\n\n</details>", written)
	})
}
