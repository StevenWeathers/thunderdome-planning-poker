package pokerapi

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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type copyGameStub struct {
	PokerDataSvc
	facilitators []string
	gameErr      error
	copyErr      error
	copied       bool
	name         string
	allStories   bool
}

func (s *copyGameStub) GetGameByID(string, string) (*thunderdome.Poker, error) {
	return &thunderdome.Poker{Facilitators: s.facilitators}, s.gameErr
}

func (s *copyGameStub) CopyGame(_ context.Context, _ string, _ string, name string, allStories bool) (*thunderdome.Poker, error) {
	s.copied, s.name, s.allStories = true, name, allStories

	return &thunderdome.Poker{Name: name}, s.copyErr
}

func TestHandlePokerCopy(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		games      *copyGameStub
		userType   string
		body       string
		status     int
		copied     bool
		wantName   string
		allStories bool
	}{
		{name: "a facilitator", games: &copyGameStub{facilitators: []string{ownerUserID}},
			body: `{"name":"  Next sprint  "}`, status: http.StatusOK, copied: true, wantName: "Next sprint"},
		{name: "all stories", games: &copyGameStub{facilitators: []string{ownerUserID}},
			body: `{"name":"Next","allStories":true}`, status: http.StatusOK, copied: true, wantName: "Next", allStories: true},
		{name: "a global admin", games: &copyGameStub{}, userType: thunderdome.AdminUserType,
			body: `{"name":"Next"}`, status: http.StatusOK, copied: true, wantName: "Next"},
		{name: "not a facilitator", games: &copyGameStub{facilitators: []string{childID}},
			body: `{"name":"Next"}`, status: http.StatusForbidden},
		{name: "no name", games: &copyGameStub{facilitators: []string{ownerUserID}},
			body: `{"name":"   "}`, status: http.StatusBadRequest},
		{name: "bad body", games: &copyGameStub{facilitators: []string{ownerUserID}},
			body: `nope`, status: http.StatusBadRequest},
		{name: "no such game", games: &copyGameStub{gameErr: errors.New("no")},
			body: `{"name":"Next"}`, status: http.StatusNotFound},
		{name: "copy fails", games: &copyGameStub{facilitators: []string{ownerUserID}, copyErr: errors.New("boom")},
			body: `{"name":"Next"}`, status: http.StatusInternalServerError, copied: true, wantName: "Next"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{PokerDataSvc: tt.games, Guard: sessionGuard(), Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("battleId", childID)
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
			res := httptest.NewRecorder()

			s.handlePokerCopy()(res, req.WithContext(ctx))

			assert.Equal(t, tt.status, res.Code)
			assert.Equal(t, tt.copied, tt.games.copied)
			assert.Equal(t, tt.wantName, tt.games.name)
			assert.Equal(t, tt.allStories, tt.games.allStories)
		})
	}
}
