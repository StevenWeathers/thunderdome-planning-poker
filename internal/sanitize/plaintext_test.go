package sanitize

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlainText(t *testing.T) {
	assert.Equal(t, "We'll ship Q&A\nnext <week>",
		PlainText(`<p>We&#39;ll <strong>ship</strong> Q&amp;A</p><p>next &lt;week&gt;</p>`))
}
