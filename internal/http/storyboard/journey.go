package storyboard

import (
	"context"
	"encoding/json"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// journeyUpdated is the message that gives everyone the journey rows and what is written in them
func (s *Service) journeyUpdated(ctx context.Context, storyboardID string) (any, []byte, error, bool) {
	j, err := s.StoryboardService.GetStoryboardJourney(ctx, storyboardID)
	if err != nil {
		return nil, nil, err, false
	}
	value, _ := json.Marshal(j)

	return nil, wshub.CreateSocketEvent("journey_updated", string(value), ""), nil, false
}

// SetJourneyEnabled handles showing or hiding the journey rows for everyone
func (s *Service) SetJourneyEnabled(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.SetStoryboardJourneyEnabled(ctx, storyboardID, input.Enabled); err != nil {
		return nil, nil, err, false
	}

	return s.journeyUpdated(ctx, storyboardID)
}

// UpdateJourneyCell handles writing what a journey row says of a column
func (s *Service) UpdateJourneyCell(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var cell thunderdome.StoryboardJourneyCell
	if err := json.Unmarshal([]byte(eventValue), &cell); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.ReviseStoryboardJourneyCell(ctx, storyboardID, cell); err != nil {
		return nil, nil, err, false
	}

	return s.journeyUpdated(ctx, storyboardID)
}

// SetStoryTemplate handles making new stories start from the "As a, I want, so that" template, or not
func (s *Service) SetStoryTemplate(ctx context.Context, storyboardID string, userID string, eventValue string) (any, []byte, error, bool) {
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal([]byte(eventValue), &input); err != nil {
		return nil, nil, err, false
	}
	if err := s.StoryboardService.SetStoryboardStoryTemplate(ctx, storyboardID, input.Enabled); err != nil {
		return nil, nil, err, false
	}
	value, _ := json.Marshal(map[string]bool{"enabled": input.Enabled})

	return nil, wshub.CreateSocketEvent("story_template_updated", string(value), ""), nil, false
}
