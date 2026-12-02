package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewItemWebLinkInput(t *testing.T) {
	tests := []struct {
		name    string
		address string
		title   string
		want    ItemWebLinkInput
		invalid bool
	}{
		{"https with a title", "https://example.com/design/1", " Design ", ItemWebLinkInput{URL: "https://example.com/design/1", Title: "Design"}, false},
		{"http is allowed", "http://example.com", "Docs", ItemWebLinkInput{URL: "http://example.com", Title: "Docs"}, false},
		{"the host is the title when there is none", "https://github.com/org/repo/pull/3", "", ItemWebLinkInput{URL: "https://github.com/org/repo/pull/3", Title: "github.com"}, false},
		{"surrounding space is trimmed", "  https://example.com/a?b=c#d  ", "x", ItemWebLinkInput{URL: "https://example.com/a?b=c#d", Title: "x"}, false},
		{"an address is needed", "  ", "x", ItemWebLinkInput{}, true},
		{"javascript can't run", "javascript:alert(1)", "x", ItemWebLinkInput{}, true},
		{"data pages are refused", "data:text/html,<script>1</script>", "x", ItemWebLinkInput{}, true},
		{"files are refused", "file:///etc/passwd", "x", ItemWebLinkInput{}, true},
		{"a host is needed", "https:///path", "x", ItemWebLinkInput{}, true},
		{"no scheme", "example.com/page", "x", ItemWebLinkInput{}, true},
		{"a password in the address", "https://user:pass@example.com", "x", ItemWebLinkInput{}, true},
		{"a name in the address", "https://trusted.com@evil.example", "x", ItemWebLinkInput{}, true},
		{"a space inside", "https://example.com/a b", "x", ItemWebLinkInput{}, true},
		{"a line break inside", "https://example.com/a\nb", "x", ItemWebLinkInput{}, true},
		{"an address that is too long", "https://example.com/" + strings.Repeat("a", ItemWebLinkMaxURLLength), "x", ItemWebLinkInput{}, true},
		{"a title that is too long", "https://example.com", strings.Repeat("é", ItemWebLinkMaxTitleLength+1), ItemWebLinkInput{}, true},
		{"a title at the limit", "https://example.com", strings.Repeat("é", ItemWebLinkMaxTitleLength), ItemWebLinkInput{URL: "https://example.com", Title: strings.Repeat("é", ItemWebLinkMaxTitleLength)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewItemWebLinkInput(tt.address, tt.title)
			if tt.invalid {
				assert.ErrorIs(t, err, ErrWebLinkInvalid)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
