package feedbackapi

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func guardConfig() FeedbackGuardConfig {
	return FeedbackGuardConfig{Key: "instance-key", Honeypot: true, Token: true, MinSeconds: 3, TokenMaxHours: 24}
}

func TestFeedbackFormToken(t *testing.T) {
	g := guardConfig()
	now := time.Now()
	token := g.IssueToken(scopeProjectID, now)
	other := guardConfig()
	other.Key = "another-key"

	tests := []struct {
		name   string
		token  string
		at     time.Time
		isPost bool
		cfg    FeedbackGuardConfig
		want   error
	}{
		{name: "a post after the wait", token: token, at: now.Add(4 * time.Second), isPost: true, cfg: g},
		{name: "a post too fast", token: token, at: now.Add(time.Second), isPost: true, cfg: g,
			want: thunderdome.ErrFeedbackTooFast},
		{name: "a vote needs no wait", token: token, at: now, cfg: g},
		{name: "no token", token: "", at: now, cfg: g, want: thunderdome.ErrFeedbackTokenInvalid},
		{name: "a token that is garbage", token: "abc", at: now, cfg: g, want: thunderdome.ErrFeedbackTokenInvalid},
		{name: "a token that is too old", token: token, at: now.Add(25 * time.Hour), cfg: g,
			want: thunderdome.ErrFeedbackTokenInvalid},
		{name: "a token from the future", token: token, at: now.Add(-time.Hour), cfg: g,
			want: thunderdome.ErrFeedbackTokenInvalid},
		{name: "a token signed by another instance", token: token, at: now.Add(5 * time.Second), isPost: true,
			cfg: other, want: thunderdome.ErrFeedbackTokenInvalid},
		{name: "a token with its time changed", token: "1." + strings.SplitN(token, ".", 2)[1], at: now,
			cfg: g, want: thunderdome.ErrFeedbackTokenInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.cfg.checkToken(tt.token, scopeProjectID, tt.at, tt.isPost))
		})
	}

	t.Run("a token is for one project", func(t *testing.T) {
		assert.Equal(t, thunderdome.ErrFeedbackTokenInvalid,
			g.checkToken(token, "another-project", now.Add(5*time.Second), true))
	})
}

func TestFeedbackCheckContent(t *testing.T) {
	g := FeedbackGuardConfig{MaxLinks: 1, BlockedTerms: []string{"Cheap Pills", " "}}
	tests := []struct {
		name  string
		texts []string
		want  string
	}{
		{name: "plain text", texts: []string{"Dark mode", "please"}},
		{name: "one link is allowed", texts: []string{"see", "https://example.com/a"}},
		{name: "two links are too many", texts: []string{"see", "https://a.example and WWW.b.example"},
			want: thunderdome.FeedbackBlockLinks},
		{name: "a blocked term in any case", texts: []string{"buy CHEAP pills now"}, want: thunderdome.FeedbackBlockTerms},
		{name: "a blank term blocks nothing", texts: []string{"anything"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, g.checkContent(tt.texts...))
		})
	}
	assert.Empty(t, FeedbackGuardConfig{}.checkContent("https://a.example https://b.example https://c.example"),
		"no limit is set")
}

func TestDuplicateGuard(t *testing.T) {
	now := time.Now()
	d := NewDuplicateGuard(10 * time.Minute)
	texts := []string{"Dark mode", "please"}

	assert.False(t, d.repeated("1.1.1.1", "p", texts, now))
	assert.True(t, d.repeated("1.1.1.1", "p", []string{"  dark MODE ", "please"}, now.Add(time.Minute)),
		"case and spacing don't make it another post")
	assert.False(t, d.repeated("2.2.2.2", "p", texts, now), "another client")
	assert.False(t, d.repeated("1.1.1.1", "q", texts, now), "another portal")
	assert.False(t, d.repeated("1.1.1.1", "p", texts, now.Add(11*time.Minute)), "after the window")
	assert.False(t, NewDuplicateGuard(0).repeated("1.1.1.1", "p", texts, now))
	assert.False(t, NewDuplicateGuard(0).repeated("1.1.1.1", "p", texts, now), "off by default")
}
