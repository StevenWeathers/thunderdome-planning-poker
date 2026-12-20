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

type retroFollowThroughStub struct {
	RetroDataSvc
	query thunderdome.RetroFollowThroughQuery
	err   error
}

func (s *retroFollowThroughStub) GetTeamRetroFollowThrough(_ context.Context, _ string,
	query thunderdome.RetroFollowThroughQuery,
) (thunderdome.RetroFollowThrough, error) {
	s.query = query
	return thunderdome.RetroFollowThrough{}, s.err
}

func TestHandleGetTeamRetroFollowThrough(t *testing.T) {
	const teamID = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"
	const otherID = "0a3c5d7e-1b2c-4d3e-8f90-1a2b3c4d5e6f"

	tests := []struct {
		name       string
		teamID     string
		query      string
		err        error
		wantStatus int
		want       thunderdome.RetroFollowThroughQuery
	}{
		{"defaults to twelve retros", teamID, "", nil, http.StatusOK,
			thunderdome.RetroFollowThroughQuery{Limit: thunderdome.RetroFollowThroughDefaultLimit}},
		{"takes the filters", teamID, "?limit=5&assigneeId=" + otherID + "&retroId=" + otherID +
			"&excludeRetroId=" + otherID + "&workItems=true", nil, http.StatusOK,
			thunderdome.RetroFollowThroughQuery{Limit: 5, AssigneeID: otherID, RetroID: otherID,
				ExcludeRetroID: otherID, CountWorkItems: true}},
		{"refuses a limit past the maximum", teamID, "?limit=51", nil, http.StatusBadRequest, thunderdome.RetroFollowThroughQuery{}},
		{"refuses an assignee that is not a UUID", teamID, "?assigneeId=x", nil, http.StatusBadRequest, thunderdome.RetroFollowThroughQuery{}},
		{"refuses a retro that is not a UUID", teamID, "?retroId=x", nil, http.StatusBadRequest, thunderdome.RetroFollowThroughQuery{}},
		{"refuses a team ID that is not a UUID", "nope", "", nil, http.StatusBadRequest, thunderdome.RetroFollowThroughQuery{}},
		{"reports a data failure", teamID, "", errors.New("boom"), http.StatusInternalServerError,
			thunderdome.RetroFollowThroughQuery{Limit: thunderdome.RetroFollowThroughDefaultLimit}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &retroFollowThroughStub{err: tt.err}
			s := &Service{RetroDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodGet, "/"+tt.query, nil)
			req.SetPathValue("teamId", tt.teamID)
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "session-user"))
			rec := httptest.NewRecorder()

			s.handleGetTeamRetroFollowThrough()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.want, stub.query)
		})
	}
}
