package storyboard

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type journeyStub struct {
	StoryboardDataSvc
	journey  *thunderdome.StoryboardJourney
	cell     thunderdome.StoryboardJourneyCell
	template bool
	err      error
}

func (s *journeyStub) GetStoryboardJourney(context.Context, string) (*thunderdome.StoryboardJourney, error) {
	return s.journey, nil
}

func (s *journeyStub) SetStoryboardJourneyEnabled(_ context.Context, _ string, enabled bool) error {
	s.journey.Enabled = enabled

	return s.err
}

func (s *journeyStub) SetStoryboardStoryTemplate(_ context.Context, _ string, enabled bool) error {
	s.template = enabled

	return s.err
}

func (s *journeyStub) ReviseStoryboardJourneyCell(_ context.Context, _ string, cell thunderdome.StoryboardJourneyCell) error {
	s.cell = cell

	return s.err
}

func TestJourneyEvents(t *testing.T) {
	ctx := context.Background()
	newService := func() (*Service, *journeyStub) {
		stub := &journeyStub{journey: thunderdome.NewStoryboardJourney()}

		return &Service{StoryboardService: stub, states: newRoomStates(), claims: wshub.NewClaimer(wshub.NewClaims(), thunderdome.ErrStoryboardStoryLocked, nil)}, stub
	}

	t.Run("showing the journey tells everyone", func(t *testing.T) {
		s, stub := newService()

		_, msg, err, _ := s.SetJourneyEnabled(ctx, workshopBoard, "user", `{"enabled":true}`)

		require.NoError(t, err)
		assert.True(t, stub.journey.Enabled)
		assert.Equal(t, "journey_updated", decode(t, msg).Type)
	})

	t.Run("a cell is revised and everyone is given the journey", func(t *testing.T) {
		s, stub := newService()

		_, msg, err, _ := s.UpdateJourneyCell(ctx, workshopBoard, "user",
			`{"columnId":"c","row":"emotion","text":"Happy","emotion":4,"personaId":"p"}`)

		require.NoError(t, err)
		assert.Equal(t, thunderdome.StoryboardJourneyCell{ColumnID: "c", Row: "emotion", Text: "Happy", Emotion: 4, PersonaID: "p"}, stub.cell)
		assert.Equal(t, "journey_updated", decode(t, msg).Type)
	})

	t.Run("a cell the data service refuses is not announced", func(t *testing.T) {
		s, stub := newService()
		stub.err = thunderdome.ErrStoryboardJourneyCellInvalid

		_, msg, err, _ := s.UpdateJourneyCell(ctx, workshopBoard, "user", `{"columnId":"c","row":"nope"}`)

		assert.ErrorIs(t, err, thunderdome.ErrStoryboardJourneyCellInvalid)
		assert.Nil(t, msg)
	})

	t.Run("the story template is turned on and everyone is told", func(t *testing.T) {
		s, stub := newService()

		_, msg, err, _ := s.SetStoryTemplate(ctx, workshopBoard, "user", `{"enabled":true}`)

		require.NoError(t, err)
		assert.True(t, stub.template)
		assert.Equal(t, "story_template_updated", decode(t, msg).Type)
	})

	t.Run("input that isn't JSON is refused", func(t *testing.T) {
		s, _ := newService()

		_, _, err, _ := s.SetJourneyEnabled(ctx, workshopBoard, "user", `nope`)
		assert.Error(t, err)
		_, _, err, _ = s.UpdateJourneyCell(ctx, workshopBoard, "user", `nope`)
		assert.Error(t, err)
		_, _, err, _ = s.SetStoryTemplate(ctx, workshopBoard, "user", `nope`)
		assert.Error(t, err)
	})
}
