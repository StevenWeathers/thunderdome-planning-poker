package http

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
)

func frameSrc(policy string) string {
	for _, directive := range strings.Split(policy, ";") {
		if directive = strings.TrimSpace(directive); strings.HasPrefix(directive, "frame-src ") {
			return directive
		}
	}

	return ""
}

func TestContentSecurityPolicyFrames(t *testing.T) {
	t.Run("only the allowed services are framed, and nothing broader", func(t *testing.T) {
		embeds, err := embed.New([]string{"youtube", "figma"})
		require.NoError(t, err)
		got := frameSrc(contentSecurityPolicy("example.com", []string{"'self'"}, embeds))

		assert.Equal(t, "frame-src 'self' *.example.com https://www.youtube-nocookie.com https://www.figma.com", got)
		assert.NotContains(t, got, "https://*")
		assert.NotContains(t, got, " * ")
		assert.NotContains(t, got, "vimeo")
	})
	t.Run("with embeds off or unset only the app is framed", func(t *testing.T) {
		for _, embeds := range []*embed.Policy{nil, {}} {
			got := frameSrc(contentSecurityPolicy("example.com", []string{"'self'"}, embeds))
			assert.Equal(t, "frame-src 'self' *.example.com", got)
		}
	})
}

func TestContentSecurityPolicyFonts(t *testing.T) {
	t.Run("fonts and styles load only from the app, so browsers make no request to a font service", func(t *testing.T) {
		directives := strings.Split(contentSecurityPolicy("example.com", []string{"'self'"}, nil), ";")
		for i := range directives {
			directives[i] = strings.TrimSpace(directives[i])
		}

		assert.Contains(t, directives, "font-src 'self'")
		assert.Contains(t, directives, "style-src 'self' 'unsafe-inline'")
	})
}
