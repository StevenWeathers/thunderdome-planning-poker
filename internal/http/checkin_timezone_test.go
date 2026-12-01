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

type checkinTimezoneTeamStub struct {
	TeamDataSvc
	timezone string
	err      error
	saved    *string
}

func (s *checkinTimezoneTeamStub) TeamGetByID(context.Context, string) (*thunderdome.Team, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &thunderdome.Team{CheckinTimezone: s.timezone}, nil
}

func (s *checkinTimezoneTeamStub) TeamUpdateCheckinTimezone(_ context.Context, _ string, timezone string) error {
	s.saved = &timezone

	return nil
}

func TestCheckinTimezone(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		team      checkinTimezoneTeamStub
		want      string
	}{
		{
			name:      "request wins over the team",
			requested: "Europe/Paris",
			team:      checkinTimezoneTeamStub{timezone: "Asia/Tokyo"},
			want:      "Europe/Paris",
		},
		{name: "team default", team: checkinTimezoneTeamStub{timezone: "Asia/Tokyo"}, want: "Asia/Tokyo"},
		{name: "team without a default", want: "America/New_York"},
		{name: "team lookup fails", team: checkinTimezoneTeamStub{err: errors.New("boom")}, want: "America/New_York"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{TeamDataSvc: &tt.team, Logger: otelzap.New(zap.NewNop())}

			assert.Equal(t, tt.want, s.checkinTimezone(context.Background(), "team-1", tt.requested))
		})
	}
}

func TestHandleTeamCheckinTimezoneUpdate(t *testing.T) {
	validate = validator.New()

	strPtr := func(v string) *string { return &v }

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantSaved  *string
	}{
		{
			name:       "saves a time zone",
			body:       `{"timeZone":" Europe/London "}`,
			wantStatus: http.StatusOK,
			wantSaved:  strPtr("Europe/London"),
		},
		{name: "empty value removes it", body: `{"timeZone":""}`, wantStatus: http.StatusOK, wantSaved: strPtr("")},
		{name: "unknown time zone", body: `{"timeZone":"Mars/Olympus_Mons"}`, wantStatus: http.StatusBadRequest},
		{name: "server local time zone", body: `{"timeZone":"Local"}`, wantStatus: http.StatusBadRequest},
		{name: "invalid body", body: `nope`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &checkinTimezoneTeamStub{}
			s := &Service{TeamDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10")
			req = req.WithContext(context.WithValue(req.Context(), contextKeyUserID, "session-user"))
			w := httptest.NewRecorder()

			s.handleTeamCheckinTimezoneUpdate()(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantSaved, stub.saved)
		})
	}
}
