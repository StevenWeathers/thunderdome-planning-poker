package ritualapi

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type checkinTimezoneTeamStub struct {
	TeamDataSvc
	timezone string
	err      error
}

func (s *checkinTimezoneTeamStub) TeamGetByID(context.Context, string) (*thunderdome.Team, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &thunderdome.Team{CheckinTimezone: s.timezone}, nil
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
