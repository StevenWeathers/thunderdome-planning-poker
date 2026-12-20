package retroapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const nextRetroID = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"

type retroNextStub struct {
	RetroDataSvc
	source  *thunderdome.Retro
	created []any
	flow    thunderdome.RetroFlowSettings
}

func (s *retroNextStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	if s.source == nil {
		return nil, errors.New("not found")
	}

	return s.source, nil
}

func (s *retroNextStub) CreateRetro(_ context.Context, ownerID, teamID string, name, joinCode, facilitatorCode string,
	maxVotes int, visibility string, autoAdvance bool, cumulative bool, hideVotes bool, skipPrime bool, templateID string,
	flow thunderdome.RetroFlowSettings) (*thunderdome.Retro, error) {
	s.created = []any{ownerID, teamID, name, joinCode, facilitatorCode, maxVotes, visibility, autoAdvance, cumulative,
		hideVotes, skipPrime, templateID}
	s.flow = flow

	return &thunderdome.Retro{ID: "new-retro", Name: name}, nil
}

type retroNextTeamStub struct {
	TeamDataSvc
	err error
}

func (s retroNextTeamStub) TeamUserRoleByUserID(context.Context, string, string) (string, error) {
	return "MEMBER", s.err
}

func TestHandleRetroNext(t *testing.T) {

	source := func(mutate func(*thunderdome.Retro)) *thunderdome.Retro {
		r := &thunderdome.Retro{
			ID: nextRetroID, TeamID: "team-1", Phase: "completed", Facilitators: []string{"session-user"},
			JoinCode: "join", FacilitatorCode: "fac", MaxVotes: 5, BrainstormVisibility: "hidden",
			PhaseAutoAdvance: true, AllowCumulativeVoting: true, HideVotesDuringVoting: true, TemplateID: "tmpl",
			AnonymousItems: false, DiscussionPhase: false,
			PhaseTimeLimits: thunderdome.RetroPhaseLimits{Brainstorm: 7, Vote: 3},
		}
		if mutate != nil {
			mutate(r)
		}

		return r
	}

	tests := []struct {
		name       string
		body       string
		source     *thunderdome.Retro
		userType   string
		teamErr    error
		wantStatus int
		wantCreate bool
	}{
		{name: "starts the next retro", body: `{"retroName":" Next "}`, source: source(nil), wantStatus: http.StatusOK, wantCreate: true},
		{name: "a name is needed", body: `{"retroName":"  "}`, source: source(nil), wantStatus: http.StatusBadRequest},
		{name: "invalid body", body: `nope`, source: source(nil), wantStatus: http.StatusBadRequest},
		{name: "retro not found", body: `{"retroName":"x"}`, wantStatus: http.StatusNotFound},
		{
			name: "only a facilitator", body: `{"retroName":"x"}`, wantStatus: http.StatusForbidden,
			source: source(func(r *thunderdome.Retro) { r.Facilitators = []string{"someone-else"} }),
		},
		{
			name: "an admin can", body: `{"retroName":"x"}`, userType: thunderdome.AdminUserType, wantStatus: http.StatusOK,
			wantCreate: true, source: source(func(r *thunderdome.Retro) { r.Facilitators = []string{"someone-else"} }),
		},
		{
			name: "not until completed", body: `{"retroName":"x"}`, wantStatus: http.StatusBadRequest,
			source: source(func(r *thunderdome.Retro) { r.Phase = "vote" }),
		},
		{
			name: "someone who left the team", body: `{"retroName":"x"}`, source: source(nil),
			teamErr: errors.New("not a member"), wantStatus: http.StatusForbidden,
		},
		{
			name: "a retro without a team needs no team", body: `{"retroName":"x"}`, wantStatus: http.StatusOK, wantCreate: true,
			source: source(func(r *thunderdome.Retro) { r.TeamID = "" }), teamErr: errors.New("not a member"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &retroNextStub{source: tt.source}
			s := &Service{RetroDataSvc: stub, TeamDataSvc: retroNextTeamStub{err: tt.teamErr}, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("retroId", nextRetroID)
			userType := tt.userType
			if userType == "" {
				userType = thunderdome.RegisteredUserType
			}
			ctx := context.WithValue(req.Context(), web.ContextKeyUserID, "session-user")
			req = req.WithContext(context.WithValue(ctx, web.ContextKeyUserType, userType))
			w := httptest.NewRecorder()

			s.handleRetroNext()(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantCreate, stub.created != nil)
		})
	}

	t.Run("copies the settings, and nothing of the feedback", func(t *testing.T) {
		stub := &retroNextStub{source: source(nil)}
		s := &Service{RetroDataSvc: stub, TeamDataSvc: retroNextTeamStub{}, Logger: otelzap.New(zap.NewNop())}
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"retroName":" Sprint 12 "}`))
		req.SetPathValue("retroId", nextRetroID)
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, "session-user")
		req = req.WithContext(context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType))

		s.handleRetroNext()(httptest.NewRecorder(), req)

		require.NotNil(t, stub.created)
		assert.Equal(t, []any{"session-user", "team-1", "Sprint 12", "join", "fac", 5, "hidden", true, true, true, false, "tmpl"},
			stub.created)
		assert.Equal(t, thunderdome.RetroPhaseLimits{Brainstorm: 7, Vote: 3}, stub.flow.PhaseLimits)
		require.NotNil(t, stub.flow.AnonymousItems)
		assert.False(t, *stub.flow.AnonymousItems)
		require.NotNil(t, stub.flow.DiscussionPhase)
		assert.False(t, *stub.flow.DiscussionPhase)
	})
}
