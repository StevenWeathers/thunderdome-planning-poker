package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToHTMLRefusesWhatIsSlowToRender(t *testing.T) {
	table := func(columns, rows int) string {
		return strings.Repeat("|a", columns) + "|\n" + strings.Repeat("|-", columns) + "|\n" + strings.Repeat("|\n", rows)
	}
	// each within the size a page may be
	refused := map[string]string{
		"links on a long line":  strings.Repeat("[a](", 100_000),
		"addresses in brackets": strings.Repeat("[a](< ", 100_000),
		"emphasis":              strings.Repeat("**a*_ ", 100_000),
		"reference definitions": strings.Repeat("[a]: b\n", 100_000),
		"wide table":            table(2000, 2000),
		"wide table in a quote": "> " + strings.ReplaceAll(table(2000, 2000), "\n", "\n> "),
		"quotes":                strings.Repeat(">", 100_000) + " x",
		"lists":                 strings.Repeat("- ", 100_000) + "x",
		"footnotes":             strings.Repeat("[^1]", 100_000) + "\n\n[^1]: x",
	}
	for name, source := range refused {
		t.Run(name, func(t *testing.T) {
			_, _, err := ToHTML(source)

			assert.ErrorIs(t, err, ErrTooComplex)
		})
	}

	rendered := map[string]string{
		"a long page":   strings.Repeat("Some *emphasis*, a [link](https://example.com) and `code`.\n\n", 5000),
		"a long list":   strings.Repeat("- [ ] **item** [link](/a)\n", 2000),
		"a large table": table(20, 2000),
		"long code":     "```\n" + strings.Repeat("some_name = other_name * 2\n", 3000) + "```\n",
		"rules":         strings.Repeat("-", 1000) + "\n\n" + strings.Repeat("* * *\n", 50),
	}
	for name, source := range rendered {
		t.Run(name, func(t *testing.T) {
			_, _, err := ToHTML(source)

			assert.NoError(t, err)
		})
	}
}
