package markdown

import (
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCallouts(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		html     string
	}{
		{"a note", "> [!NOTE]\n> Read **this**", "<blockquote data-callout=\"note\">\nRead <strong>this</strong></blockquote>"},
		{"a warning with formatting", "> [!WARNING]\n> Do *not* rush",
			"<blockquote data-callout=\"warning\">\nDo <em>not</em> rush</blockquote>"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rendered, lost, err := ToHTML(test.markdown)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, test.html, rendered)

			sanitized := sanitize.RichTextPolicy().Sanitize(rendered)
			assert.Equal(t, test.html, sanitized)

			written, lost, err := FromHTML(sanitized)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, test.markdown, written)
		})
	}

	t.Run("is only the five kinds, alone on the first line", func(t *testing.T) {
		for _, source := range []string{"> [!DANGER]\n> text", "> [!NOTE] text", "> \\[!NOTE]\n> text", "[!NOTE]"} {
			rendered, _, err := ToHTML(source)
			require.NoError(t, err)
			assert.NotContains(t, rendered, "data-callout", source)
		}
	})

	t.Run("the editor's markup", func(t *testing.T) {
		written, _, err := FromHTML(`<blockquote data-callout="tip"><span style="white-space: pre-wrap;">Ship it</span></blockquote><p>after</p>`)
		require.NoError(t, err)
		assert.Equal(t, "> [!TIP]\n> Ship it\n\nafter", written)
	})
}
