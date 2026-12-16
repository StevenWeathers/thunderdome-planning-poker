package embed

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	policy, err := New(nil)
	require.NoError(t, err)
	id := "dQw4w9WgXcQ"
	loom := strings.Repeat("a1", 16)
	doc := strings.Repeat("A", 44)
	tests := []struct {
		name string
		link string
		want string
	}{
		{"youtube watch", "https://www.youtube.com/watch?v=" + id + "&t=4", "https://www.youtube-nocookie.com/embed/" + id},
		{"youtube short link", "https://youtu.be/" + id, "https://www.youtube-nocookie.com/embed/" + id},
		{"youtube shorts", "https://youtube.com/shorts/" + id, "https://www.youtube-nocookie.com/embed/" + id},
		{"youtube bad id", "https://www.youtube.com/watch?v=short", ""},
		{"youtube channel", "https://www.youtube.com/@someone", ""},
		{"vimeo", "https://vimeo.com/123456", "https://player.vimeo.com/video/123456?dnt=1"},
		{"vimeo private", "https://vimeo.com/123456/abcdef123456", "https://player.vimeo.com/video/123456?dnt=1&h=abcdef123456"},
		{"vimeo bad hash", "https://vimeo.com/123456/not-a-hash", ""},
		{"loom", "https://www.loom.com/share/" + loom, "https://www.loom.com/embed/" + loom},
		{"loom bad id", "https://www.loom.com/share/x", ""},
		{"miro", "https://miro.com/app/board/uXjVK1234567=/", "https://miro.com/app/live-embed/uXjVK1234567=/"},
		{"google doc", "https://docs.google.com/document/d/" + doc + "/edit", "https://docs.google.com/document/d/" + doc + "/preview"},
		{"google slides", "https://docs.google.com/presentation/d/" + doc + "/edit", "https://docs.google.com/presentation/d/" + doc + "/embed"},
		{"google forms", "https://docs.google.com/forms/d/" + doc + "/edit", ""},
		{"lucid", "https://lucid.app/lucidchart/0f8fad5b-d9cb-469f-a165-70867728950e/edit", "https://lucid.app/documents/embedded/0f8fad5b-d9cb-469f-a165-70867728950e"},
		{"codepen", "https://codepen.io/someone/pen/abcDEf", "https://codepen.io/someone/embed/abcDEf?default-tab=result"},
		{"spotify", "https://open.spotify.com/intl-de/track/4cOdK2wGLETKBW3PvgPWqT", "https://open.spotify.com/embed/track/4cOdK2wGLETKBW3PvgPWqT"},
		{"not allowed host", "https://evil.example/watch?v=" + id, ""},
		{"host that only ends alike", "https://notyoutube.com/watch?v=" + id, ""},
		{"host with the name as a prefix", "https://youtube.com.evil.example/watch?v=" + id, ""},
		{"plain http", "http://www.youtube.com/watch?v=" + id, ""},
		{"javascript", "javascript:alert(1)", ""},
		{"sign-in details", "https://user:pass@www.youtube.com/watch?v=" + id, ""},
		{"a port", "https://www.youtube.com:8443/watch?v=" + id, ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := policy.Resolve(tt.link)
			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.EmbedURL)
		})
	}
}

func TestResolveFigmaKeepsTheLinkInsideTheEmbedAddress(t *testing.T) {
	policy, err := New([]string{"figma"})
	require.NoError(t, err)
	got, ok := policy.Resolve("https://www.figma.com/design/abc123/My-File?node-id=1-2")
	require.True(t, ok)
	embedURL, err := url.Parse(got.EmbedURL)
	require.NoError(t, err)
	assert.Equal(t, "www.figma.com", embedURL.Host)
	assert.Equal(t, "/embed", embedURL.Path)
	assert.Equal(t, "https://www.figma.com/design/abc123/My-File?node-id=1-2", embedURL.Query().Get("url"))
}

func TestEveryEmbedAddressIsOnAnOriginOfItsService(t *testing.T) {
	policy, err := New(nil)
	require.NoError(t, err)
	links := []string{
		"https://youtu.be/dQw4w9WgXcQ", "https://vimeo.com/1", "https://www.loom.com/share/" + strings.Repeat("a1", 16),
		"https://www.figma.com/file/abc/x", "https://miro.com/app/board/uXjVK1234567=/",
		"https://docs.google.com/spreadsheets/d/" + strings.Repeat("A", 44),
		"https://lucid.app/lucidchart/0f8fad5b-d9cb-469f-a165-70867728950e/edit", "https://codepen.io/a/pen/abcd",
		"https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT",
	}
	for _, link := range links {
		got, ok := policy.Resolve(link)
		require.True(t, ok, link)
		onOrigin := false
		for _, service := range policy.Services() {
			if service.Key != got.Service {
				continue
			}
			for _, origin := range service.Origins {
				onOrigin = onOrigin || strings.HasPrefix(got.EmbedURL, origin+"/")
			}
		}
		assert.True(t, onOrigin, got.EmbedURL)
	}
}

func TestNew(t *testing.T) {
	t.Run("none named allows every service", func(t *testing.T) {
		policy, err := New(nil)
		require.NoError(t, err)
		assert.Len(t, policy.Services(), len(Keys()))
	})
	t.Run("only the named are allowed, and their origins are all the policy lists", func(t *testing.T) {
		policy, err := New([]string{" YouTube ", "loom", "loom"})
		require.NoError(t, err)
		assert.Equal(t, []string{"https://www.youtube-nocookie.com", "https://www.loom.com"}, policy.FrameOrigins())
		_, ok := policy.Resolve("https://vimeo.com/123")
		assert.False(t, ok)
	})
	t.Run("an unknown service is an error", func(t *testing.T) {
		_, err := New([]string{"youtube", "myspace"})
		assert.ErrorContains(t, err, "myspace")
	})
	t.Run("a nil policy allows nothing", func(t *testing.T) {
		var policy *Policy
		assert.False(t, policy.Enabled())
		assert.Empty(t, policy.FrameOrigins())
		_, ok := policy.Resolve("https://youtu.be/dQw4w9WgXcQ")
		assert.False(t, ok)
	})
}

func TestForBody(t *testing.T) {
	policy, err := New([]string{"youtube"})
	require.NoError(t, err)
	body := `<p>x</p><pre data-language="embed">https://youtu.be/dQw4w9WgXcQ</pre>` +
		`<pre data-language="embed"><span>https://youtu.be/dQw4w9WgXcQ</span></pre>` +
		`<pre data-language="embed">https://vimeo.com/123</pre>` +
		`<pre data-language="go">https://youtu.be/aaaaaaaaaaa</pre><p>https://youtu.be/bbbbbbbbbbb</p>`
	assert.Equal(t, []string{"https://youtu.be/dQw4w9WgXcQ", "https://vimeo.com/123"}, Links(body))
	got := policy.ForBody(body)
	require.Len(t, got, 1)
	assert.Equal(t, "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ", got[0].EmbedURL)
	assert.Empty(t, (*Policy)(nil).ForBody(body))
}

func TestLinksInMarkdown(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"a block becomes a link", "a\n\n```embed\nhttps://youtu.be/x\n```\n\nb\n", "a\n\n[https://youtu.be/x](https://youtu.be/x)\n\nb\n"},
		{"tildes", "~~~embed\nhttps://youtu.be/x\n~~~", "[https://youtu.be/x](https://youtu.be/x)"},
		{"other code is left", "```go\nhttps://youtu.be/x\n```\n", "```go\nhttps://youtu.be/x\n```\n"},
		{"a block without a link is left", "```embed\njavascript:alert(1)\n```\n", "```embed\njavascript:alert(1)\n```\n"},
		{"an unclosed block is left", "```embed\nhttps://youtu.be/x\n", "```embed\nhttps://youtu.be/x\n"},
		{"no embeds", "plain", "plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, LinksInMarkdown(tt.in))
		})
	}
}
