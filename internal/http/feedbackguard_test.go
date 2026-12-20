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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func guardConfig() FeedbackGuardConfig {
	return FeedbackGuardConfig{Key: "instance-key", Honeypot: true, Token: true, MinSeconds: 3, TokenMaxHours: 24}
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
	token := cfg.IssueToken(scopeProjectID, time.Now().Add(-time.Minute))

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
		fresh := c.IssueToken(scopeProjectID, time.Now())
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
		c.ContentAction = feedbackapi.FeedbackContentHold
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
