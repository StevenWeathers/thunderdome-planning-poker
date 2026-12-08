package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type actionCommentReactionStub struct {
	RetroDataSvc
	err      error
	added    string
	deleted  string
	userSeen string
}

func (s *actionCommentReactionStub) RetroActionCommentReactionAdd(_, _, _, userID, reaction string) ([]*thunderdome.RetroAction, error) {
	s.added, s.userSeen = reaction, userID

	return nil, s.err
}

func (s *actionCommentReactionStub) RetroActionCommentReactionDelete(_, _, _, reactionID, userID string) ([]*thunderdome.RetroAction, error) {
	s.deleted, s.userSeen = reactionID, userID

	return nil, s.err
}

const (
	reactionTestID = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"
)

func newReactionRequest(method string, body string) *http.Request {
	req := httptest.NewRequest(method, "/", strings.NewReader(body))
	for _, name := range []string{"retroId", "actionId", "commentId", "reactionId"} {
		req.SetPathValue(name, reactionTestID)
	}

	return req.WithContext(context.WithValue(req.Context(), contextKeyUserID, "session-user"))
}

func TestHandleRetroActionCommentReactionAdd(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantAdded  string
	}{
		{name: "adds the reaction", body: `{"reaction":" 👍 "}`, wantStatus: http.StatusOK, wantAdded: "👍"},
		{name: "missing reaction", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "blank reaction", body: `{"reaction":"  "}`, wantStatus: http.StatusBadRequest},
		{name: "reaction too long", body: `{"reaction":"` + strings.Repeat("a", 33) + `"}`, wantStatus: http.StatusBadRequest},
		{name: "invalid body", body: `nope`, wantStatus: http.StatusBadRequest},
		{
			name:       "comment is not in the retro",
			body:       `{"reaction":"👍"}`,
			err:        errors.New("RETRO_ACTION_COMMENT_NOT_FOUND"),
			wantStatus: http.StatusNotFound,
			wantAdded:  "👍",
		},
		{name: "database error", body: `{"reaction":"👍"}`, err: errors.New("boom"), wantStatus: http.StatusInternalServerError, wantAdded: "👍"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &actionCommentReactionStub{err: tt.err}
			s := &Service{RetroDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			s.handleRetroActionCommentReactionAdd(nil)(w, newReactionRequest(http.MethodPost, tt.body))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantAdded, stub.added)
			if tt.wantAdded != "" {
				assert.Equal(t, "session-user", stub.userSeen)
			}
		})
	}
}

func TestHandleRetroActionCommentReactionDelete(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "removes the reaction", wantStatus: http.StatusOK},
		{name: "someone else's reaction", err: errors.New("REACTION_CHANGE_NOT_ALLOWED"), wantStatus: http.StatusForbidden},
		{name: "database error", err: errors.New("boom"), wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &actionCommentReactionStub{err: tt.err}
			s := &Service{RetroDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			s.handleRetroActionCommentReactionDelete(nil)(w, newReactionRequest(http.MethodDelete, ""))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, reactionTestID, stub.deleted)
			assert.Equal(t, "session-user", stub.userSeen)
		})
	}
}
