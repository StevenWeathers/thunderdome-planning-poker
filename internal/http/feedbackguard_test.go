package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func guardConfig() FeedbackGuardConfig {
	return FeedbackGuardConfig{Key: "instance-key", Honeypot: true, Token: true, MinSeconds: 3, TokenMaxHours: 24}
}

func TestFeedbackFormToken(t *testing.T) {
	g := guardConfig()
	now := time.Now()
	token := g.issueToken(scopeProjectID, now)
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
	d := newDuplicateGuard(10 * time.Minute)
	texts := []string{"Dark mode", "please"}

	assert.False(t, d.repeated("1.1.1.1", "p", texts, now))
	assert.True(t, d.repeated("1.1.1.1", "p", []string{"  dark MODE ", "please"}, now.Add(time.Minute)),
		"case and spacing don't make it another post")
	assert.False(t, d.repeated("2.2.2.2", "p", texts, now), "another client")
	assert.False(t, d.repeated("1.1.1.1", "q", texts, now), "another portal")
	assert.False(t, d.repeated("1.1.1.1", "p", texts, now.Add(11*time.Minute)), "after the window")
	assert.False(t, newDuplicateGuard(0).repeated("1.1.1.1", "p", texts, now))
	assert.False(t, newDuplicateGuard(0).repeated("1.1.1.1", "p", texts, now), "off by default")
}

func TestPublicFeedbackGuard(t *testing.T) {
	const base = "/api/shared/feedback/acme"
	cfg := guardConfig()
	cfg.MinSeconds = 0

	send := func(handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "203.0.113.9:4000"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec
	}
	token := cfg.issueToken(scopeProjectID, time.Now().Add(-time.Minute))

	t.Run("the portal gives a token that a post is accepted with", func(t *testing.T) {
		stub := &feedbackStub{}
		c := cfg
		c.MinSeconds = 3
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: c})

		rec := send(handler, http.MethodGet, base, "")
		require.Equal(t, http.StatusOK, rec.Code)
		var res struct {
			Data struct {
				FormToken string `json:"formToken"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
		require.NotEmpty(t, res.Data.FormToken)

		rec = send(handler, http.MethodPost, base+"/posts", `{"title":"a","token":"`+res.Data.FormToken+`"}`)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "a person doesn't write a post in no time")
		assert.Equal(t, []string{thunderdome.FeedbackBlockTooFast}, stub.blocked)
		assert.Zero(t, stub.created)
	})

	t.Run("a post without a good token is turned away and counted", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: cfg})

		assert.Equal(t, http.StatusBadRequest, send(handler, http.MethodPost, base+"/posts", `{"title":"a"}`).Code)
		assert.Equal(t, http.StatusBadRequest,
			send(handler, http.MethodPost, base+"/posts", `{"title":"a","token":"1.AAAA"}`).Code)
		assert.Equal(t, http.StatusOK,
			send(handler, http.MethodPost, base+"/posts", `{"title":"a","token":"`+token+`"}`).Code)
		assert.Equal(t, []string{thunderdome.FeedbackBlockToken, thunderdome.FeedbackBlockToken}, stub.blocked)
		assert.Equal(t, 1, stub.created, "only the one with a token reached the portal")
	})

	t.Run("a program that fills the hidden field is told it worked", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: cfg})

		rec := send(handler, http.MethodPost, base+"/posts", `{"title":"","website":"x"}`)
		assert.Equal(t, http.StatusOK, rec.Code, "even for a post that would be invalid")
		assert.Zero(t, stub.created)
		assert.Equal(t, []string{thunderdome.FeedbackBlockHoneypot}, stub.blocked)

		rec = send(handler, http.MethodPut, base+"/posts/"+scopeItemID+"/vote", `{"voterId":"browser-id-0001","website":"x"}`)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Zero(t, stub.voteAdd)
	})

	t.Run("the honeypot and token can be turned off", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{})

		assert.Equal(t, http.StatusOK, send(handler, http.MethodPost, base+"/posts", `{"title":"a","website":"x"}`).Code)
		assert.Equal(t, 1, stub.created)
		assert.Empty(t, stub.blocked)
	})

	t.Run("a vote needs a token but not a wait", func(t *testing.T) {
		stub := &feedbackStub{}
		c := cfg
		c.MinSeconds = 60
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: c})
		path := base + "/posts/" + scopeItemID + "/vote"

		assert.Equal(t, http.StatusBadRequest, send(handler, http.MethodPut, path, `{"voterId":"browser-id-0001"}`).Code)
		fresh := c.issueToken(scopeProjectID, time.Now())
		assert.Equal(t, http.StatusOK,
			send(handler, http.MethodPut, path, `{"voterId":"browser-id-0001","token":"`+fresh+`"}`).Code)
		assert.Equal(t, 1, stub.voteAdd)
	})

	t.Run("a voter is held to the vote limit whatever address they come from", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackVoteLimit: 2})
		path := base + "/posts/" + scopeItemID + "/vote"
		var codes []int
		for i := range 3 {
			req := httptest.NewRequest(http.MethodPut, path, strings.NewReader(`{"voterId":"browser-id-0001"}`))
			req.RemoteAddr = "203.0.113." + string(rune('1'+i)) + ":4000"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			codes = append(codes, rec.Code)
		}
		assert.Equal(t, []int{http.StatusOK, http.StatusOK, http.StatusTooManyRequests}, codes)
		assert.Equal(t, []string{thunderdome.FeedbackBlockVoter}, stub.blocked)
	})

	t.Run("a post with too many links is rejected without taking a place in the queue", func(t *testing.T) {
		stub := &feedbackStub{}
		c := cfg
		c.MaxLinks = 1
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: c})

		rec := send(handler, http.MethodPost, base+"/posts",
			`{"title":"a","body":"https://a.example https://b.example","token":"`+token+`"}`)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), thunderdome.ErrFeedbackContentRejected.Error())
		assert.Zero(t, stub.created)
		assert.Equal(t, []string{thunderdome.FeedbackBlockLinks}, stub.blocked)
	})

	t.Run("a post that fails a content check can be held for a moderator instead", func(t *testing.T) {
		stub := &feedbackStub{}
		c := cfg
		c.BlockedTerms = []string{"pills"}
		c.ContentAction = FeedbackContentHold
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: c})

		rec := send(handler, http.MethodPost, base+"/posts", `{"title":"Cheap Pills","token":"`+token+`"}`)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 1, stub.created)
		assert.True(t, stub.input.Hold)
		assert.Equal(t, []string{thunderdome.FeedbackBlockTerms}, stub.blocked)

		rec = send(handler, http.MethodPost, base+"/posts", `{"title":"Dark mode","token":"`+token+`"}`)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.False(t, stub.input.Hold, "a post that passes isn't held")
	})

	t.Run("the sender can't ask for a post to be held or not", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: cfg})

		send(handler, http.MethodPost, base+"/posts", `{"title":"a","hold":true,"token":"`+token+`"}`)
		assert.False(t, stub.input.Hold)
	})

	t.Run("a visitor who must sign in is told so rather than about the token", func(t *testing.T) {
		stub := &feedbackStub{}
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: cfg, FeedbackRequireLogin: true})

		assert.Equal(t, http.StatusUnauthorized,
			send(handler, http.MethodPost, base+"/posts", `{"title":"a","voterId":"browser-id-0001"}`).Code)
		assert.Equal(t, http.StatusUnauthorized,
			send(handler, http.MethodPut, base+"/posts/"+scopeItemID+"/vote", `{"voterId":"browser-id-0001"}`).Code)
		assert.Empty(t, stub.blocked, "nothing was turned away by the checks against bots")
	})

	t.Run("the same text again from one client is turned away", func(t *testing.T) {
		stub := &feedbackStub{}
		c := cfg
		c.DuplicateWindowMinutes = 10
		handler := feedbackHandler("anonymous", stub, true, Config{FeedbackGuard: c})
		body := `{"title":"Dark mode","token":"` + token + `"}`

		assert.Equal(t, http.StatusOK, send(handler, http.MethodPost, base+"/posts", body).Code)
		rec := send(handler, http.MethodPost, base+"/posts", body)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), thunderdome.ErrFeedbackDuplicate.Error())
		assert.Equal(t, 1, stub.created)
		assert.Equal(t, []string{thunderdome.FeedbackBlockDuplicate}, stub.blocked)
	})
}
