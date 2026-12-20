package checkin

import (
	"context"
	"encoding/json"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// standupUpdated tells the room to read the stand-up again
func standupUpdated() []byte {
	return wshub.CreateSocketEvent("standup_updated", "", "")
}

// StandupStart begins the team's stand-up
func (s *Service) StandupStart(ctx context.Context, teamID string, _ string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		Date         string   `json:"date"`
		UserIDs      []string `json:"userIds"`
		TimerSeconds int      `json:"timerSeconds"`
	}
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}
	if err := s.CheckinService.StandupStart(ctx, teamID, c.Date, c.UserIDs, c.TimerSeconds); err != nil {
		return nil, nil, err, false
	}

	return nil, standupUpdated(), nil, false
}

// StandupStep moves the team's stand-up to another turn
func (s *Service) StandupStep(ctx context.Context, teamID string, _ string, eventValue string) (any, []byte, error, bool) {
	var c struct {
		Position int `json:"position"`
	}
	if err := json.Unmarshal([]byte(eventValue), &c); err != nil {
		return nil, nil, err, false
	}
	if err := s.CheckinService.StandupStep(ctx, teamID, c.Position); err != nil {
		return nil, nil, err, false
	}

	return nil, standupUpdated(), nil, false
}

// StandupEnd ends the team's stand-up
func (s *Service) StandupEnd(ctx context.Context, teamID string, _ string, _ string) (any, []byte, error, bool) {
	if err := s.CheckinService.StandupEnd(ctx, teamID); err != nil {
		return nil, nil, err, false
	}

	return nil, standupUpdated(), nil, false
}
