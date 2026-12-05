package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidWebhookURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"https", "https://example.com/hook", true},
		{"http with a port and query", "http://localhost:8080/hook?a=b", true},
		{"empty", "", false},
		{"no scheme", "example.com/hook", false},
		{"another scheme", "ftp://example.com/hook", false},
		{"no host", "https:///hook", false},
		{"credentials", "https://user:pass@example.com/", false},
		{"fragment", "https://example.com/#x", false},
		{"too long", "https://example.com/" + strings.Repeat("a", MaxWebhookURLLength), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ValidWebhookURL(tt.url))
		})
	}
}

func TestNormalizeWebhookEvents(t *testing.T) {
	tests := []struct {
		name   string
		events []string
		want   []string
		ok     bool
	}{
		{"one", []string{"item.created"}, []string{"item.created"}, true},
		{"once each, in the listed order", []string{" release.released", "item.created", "item.created"},
			[]string{"item.created", "release.released"}, true},
		{"none", nil, nil, false},
		{"unknown", []string{"item.created", "item.exploded"}, nil, false},
		{"ping can't be chosen", []string{WebhookEventPing}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NormalizeWebhookEvents(tt.events)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}
