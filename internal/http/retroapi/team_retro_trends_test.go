package retroapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroTrendsStub struct {
	RetroDataSvc
	limit int
	err   error
}

func (s *retroTrendsStub) GetTeamRetroTrends(_ context.Context, _ string, limit int) (thunderdome.RetroTrends, error) {
	s.limit = limit
	return thunderdome.RetroTrends{Retros: []*thunderdome.RetroTrendPoint{}, Tags: []*thunderdome.RetroTrendTag{}}, s.err
}

func TestHandleGetTeamRetroTrends(t *testing.T) {
	const teamID = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"

	tests := []struct {
		name       string
		teamID     string
		query      string
		err        error
		wantStatus int
		wantLimit  int
	}{
		{"defaults to twelve retros", teamID, "", nil, http.StatusOK, thunderdome.RetroTrendsDefaultLimit},
		{"takes a limit", teamID, "?limit=5", nil, http.StatusOK, 5},
		{"refuses a limit past the maximum", teamID, "?limit=51", nil, http.StatusBadRequest, 0},
		{"refuses a limit that is not a number", teamID, "?limit=x", nil, http.StatusBadRequest, 0},
		{"refuses a team ID that is not a UUID", "nope", "", nil, http.StatusBadRequest, 0},
		{"reports a data failure", teamID, "", errors.New("boom"), http.StatusInternalServerError, thunderdome.RetroTrendsDefaultLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &retroTrendsStub{err: tt.err}
			s := &Service{RetroDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodGet, "/"+tt.query, nil)
			req.SetPathValue("teamId", tt.teamID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "session-user"))
			rec := httptest.NewRecorder()

			s.handleGetTeamRetroTrends()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantLimit, stub.limit)
		})
	}
}
