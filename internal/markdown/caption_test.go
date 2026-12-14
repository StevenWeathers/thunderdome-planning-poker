package markdown

import (
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// an image's title is its caption, and a width is a share of the line
func TestImageCaptions(t *testing.T) {
	for _, source := range []string{
		`![a chart](/chart.png "Sales by month")`,
		`<img src="/chart.png" alt="a chart" width="50%" title="Sales by month"/>`,
	} {
		rendered, lost, err := ToHTML(source)
		require.NoError(t, err)
		assert.Empty(t, lost)

		sanitized := sanitize.RichTextPolicy().Sanitize(rendered)
		assert.Contains(t, sanitized, `title="Sales by month"`)

		written, _, err := FromHTML(sanitized)
		require.NoError(t, err)
		assert.Equal(t, source, written)
	}
}
