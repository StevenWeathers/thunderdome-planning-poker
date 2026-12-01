package jira

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPortableHTML(t *testing.T) {
	const site = "https://jira.example.com/jira"

	for name, tt := range map[string]struct{ rendered, want string }{
		"empty": {},
		"relative links become absolute": {
			rendered: `<p>See <a href="/jira/browse/A-1">A-1</a></p>`,
			want:     `<p>See <a href="https://jira.example.com/jira/browse/A-1">A-1</a></p>`,
		},
		"other links are kept": {
			rendered: `<a href="https://example.org/x">x</a><a href="mailto:a@example.com">mail</a>`,
			want:     `<a href="https://example.org/x">x</a><a href="mailto:a@example.com">mail</a>`,
		},
		"script links lose their address": {
			rendered: `<a href="javascript:alert(1)">x</a>`,
			want:     `<a href="">x</a>`,
		},
		"an image becomes a link to it": {
			rendered: `<span><img src="/jira/secure/attachment/1/shot.png" alt="shot.png" /></span>`,
			want:     `<span><a href="https://jira.example.com/jira/secure/attachment/1/shot.png">shot.png</a></span>`,
		},
		"an image in a link becomes text": {
			rendered: `<a href="/jira/a"><img src="/jira/t.png"/></a>`,
			want:     `<a href="https://jira.example.com/jira/a">image</a>`,
		},
		"emoticons are dropped": {
			rendered: `<p>ok <img class="emoticon" src="/jira/images/check.png"/></p>`,
			want:     `<p>ok </p>`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, portableHTML(tt.rendered, site))
		})
	}
}
