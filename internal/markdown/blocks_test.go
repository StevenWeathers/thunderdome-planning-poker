package markdown

import (
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the blocks of a wiki page are plain text, so they must come through Markdown and the sanitizer as they were written
func TestPageBlocks(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
	}{
		{"a table of contents", "{{toc}}\n\n## One"},
		{"child pages", "{{children}}"},
		{"columns", "{{columns}}\n\nLeft\n\n{{column}}\n\nRight\n\n{{/columns}}"},
		{"a date and a status among words", "Due {{date:2026-12-15}} and {{status:green:Done}} now"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rendered, lost, err := ToHTML(test.markdown)
			require.NoError(t, err)
			assert.Empty(t, lost)

			sanitized := sanitize.RichTextPolicy().Sanitize(rendered)
			assert.Contains(t, sanitized, "{{")

			written, lost, err := FromHTML(sanitized)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, test.markdown, written)
		})
	}
}
