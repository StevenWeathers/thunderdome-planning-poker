package migrations

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRetroCommentHTML(t *testing.T) {
	tests := map[string]string{
		"plain":                  "<p>plain</p>",
		"two\nlines":             "<p>two</p><p>lines</p>",
		"windows\r\nlines":       "<p>windows</p><p>lines</p>",
		"  padded  ":             "<p>padded</p>",
		"<script>x</script> & y": "<p>&lt;script&gt;x&lt;/script&gt; &amp; y</p>",
	}

	for input, want := range tests {
		assert.Equal(t, want, retroCommentHTML(input), input)
	}
}
