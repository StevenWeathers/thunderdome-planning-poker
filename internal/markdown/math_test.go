package markdown

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMathSpan(t *testing.T) {
	tests := []struct {
		name string
		text string
		want int
	}{
		{"an equation", "$x^2$ and more", 5},
		{"with an escaped dollar", `$a \$ b$ c`, 8},
		{"a price is not one", "$5 and $6", 0},
		{"space inside the opening", "$ x$", 0},
		{"space inside the closing", "$x $", 0},
		{"a digit after the closing", "$x$5", 0},
		{"over a line", "$x\ny$", 0},
		{"empty", "$$", 0},
		{"unclosed", "$x + y", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, mathSpan(tt.text))
		})
	}
}

func TestEquationsPassThroughMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		html     string
	}{
		{"emphasis marks are not read in it", `$a_b + c_d$ and $e_f$`, `<p>$a_b + c_d$ and $e_f$</p>`},
		{"nor stars", `$a*b*c$`, `<p>$a*b*c$</p>`},
		{"backslashes stay", `$\{x\} \ \frac{1}{2}$`, `<p>$\{x\} \ \frac{1}{2}$</p>`},
		{"the text is escaped", `$a<b$`, `<p>$a&lt;b$</p>`},
		{"prices are words", `it costs $5 and $6 *only*`, `<p>it costs $5 and $6 <em>only</em></p>`},
		{"code is left alone", "`$a_b$`", "<p><code>$a_b$</code></p>"},
		{"a block of math is code", "```math\nx_1 + y_2\n```", `<pre data-language="math">x_1 + y_2</pre>`},
		{"a diagram is code", "```mermaid\nA --> B\n```", `<pre data-language="mermaid">A --&gt; B</pre>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, lost, err := ToHTML(tt.markdown)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, tt.html, got)
		})
	}
}

func TestEquationsSurviveTheRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{"as written", `<p>so $a_b + \frac{1}{2}$ and $c*d$</p>`, `so $a_b + \frac{1}{2}$ and $c*d$`},
		{"beside other marks", `<p><strong>bold</strong> $x_1$ and an_underscore</p>`, `**bold** $x_1$ and an\_underscore`},
		{"in a list", `<ul><li>$\{a\}$</li></ul>`, `- $\{a\}$`},
		{"not in code", `<p><code>$a_b$</code></p>`, "`$a_b$`"},
		{"a price is text", `<p>costs $5 and $6</p>`, `costs $5 and $6`},
		{"a diagram and a block of math", `<pre data-language="mermaid">A --&gt; B</pre><pre data-language="math">x_1</pre>`,
			"```mermaid\nA --> B\n```\n\n```math\nx_1\n```"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, lost, err := FromHTML(tt.html)
			require.NoError(t, err)
			assert.Empty(t, lost)
			assert.Equal(t, tt.want, got)

			// and back again as it was
			back, _, err := ToHTML(got)
			require.NoError(t, err)
			again, _, err := FromHTML(back)
			require.NoError(t, err)
			assert.Equal(t, got, again)
		})
	}
}
