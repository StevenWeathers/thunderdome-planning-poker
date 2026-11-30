package retro

import (
	"context"
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type extendPhaseStub struct {
	RetroDataSvc
	minutes   int
	timeStart time.Time
	err       error
}

func (s *extendPhaseStub) RetroExtendPhaseTime(_ context.Context, _ string, minutes int) (time.Time, error) {
	s.minutes = minutes
	return s.timeStart, s.err
}

func TestPhaseTimeExtend(t *testing.T) {
	timeStart := time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		value   string
		svcErr  error
		minutes int
		wantErr error
	}{
		{name: "adds time", value: `{"minutes":5}`, minutes: 5},
		{name: "no minutes", value: `{}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{name: "negative minutes", value: `{"minutes":-1}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{name: "too many minutes", value: `{"minutes":60}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{
			name: "untimed phase", value: `{"minutes":1}`, minutes: 1,
			svcErr: thunderdome.ErrRetroPhaseNotTimed, wantErr: thunderdome.ErrRetroPhaseNotTimed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &extendPhaseStub{timeStart: timeStart, err: tt.svcErr}
			s := &Service{RetroService: stub}

			_, msg, err, _ := s.PhaseTimeExtend(context.Background(), "retro", "user", tt.value)

			assert.Equal(t, tt.minutes, stub.minutes)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.JSONEq(t, `{"type":"phase_time_updated","value":"\"2026-05-09T12:00:00Z\"","userId":""}`, string(msg))
		})
	}
}

type editRetroStub struct {
	RetroDataSvc
	facilitatorCode string
}

func (s *editRetroStub) EditRetro(_ string, _ string, _ string, facilitatorCode string, _ int, _ string, _ bool, _ bool, _ int) error {
	s.facilitatorCode = facilitatorCode
	return nil
}

func TestEditRetroDoesNotBroadcastFacilitatorCode(t *testing.T) {
	stub := &editRetroStub{}
	s := &Service{RetroService: stub}

	_, msg, err, _ := s.EditRetro(context.Background(), "retro", "user",
		`{"retroName":"Retro","joinCode":"join","facilitatorCode":"top-secret"}`)

	require.NoError(t, err)
	assert.Equal(t, "top-secret", stub.facilitatorCode, "the code is still saved")
	assert.NotContains(t, string(msg), "top-secret")
	assert.Contains(t, string(msg), "join", "participants still receive the join code")
}
