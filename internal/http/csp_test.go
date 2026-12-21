package http

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
)

func directive(policy, name string) string {
	for _, d := range strings.Split(policy, ";") {
		if d = strings.TrimSpace(d); strings.HasPrefix(d, name+" ") {
			return d
		}
	}

	return ""
}

func TestContentSecurityPolicyFrames(t *testing.T) {
	t.Run("only the allowed services are framed, and nothing broader", func(t *testing.T) {
		embeds, err := embed.New([]string{"youtube", "figma"})
		require.NoError(t, err)
		got := directive(contentSecurityPolicy("example.com", []string{"'self'"}, embeds), "frame-src")

		assert.Equal(t, "frame-src 'self' *.example.com https://www.youtube-nocookie.com https://www.figma.com", got)
		assert.NotContains(t, got, "https://*")
		assert.NotContains(t, got, " * ")
		assert.NotContains(t, got, "vimeo")
	})
	t.Run("with embeds off or unset only the app is framed", func(t *testing.T) {
		for _, embeds := range []*embed.Policy{nil, {}} {
			got := directive(contentSecurityPolicy("example.com", []string{"'self'"}, embeds), "frame-src")
			assert.Equal(t, "frame-src 'self' *.example.com", got)
		}
	})
}

func TestContentSecurityPolicyFonts(t *testing.T) {
	t.Run("fonts and styles load only from the app, so browsers make no request to a font service", func(t *testing.T) {
		got := contentSecurityPolicy("example.com", []string{"'self'"}, nil)

		assert.Equal(t, "font-src 'self'", directive(got, "font-src"))
		assert.Equal(t, "style-src 'self' 'unsafe-inline'", directive(got, "style-src"))
	})
}
