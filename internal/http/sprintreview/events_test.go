package sprintreview

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type stubData struct {
	DataSvc
	feedback    []string
	facilitator string
}

func (s *stubData) Get(context.Context, string, string) (*thunderdome.SprintReview, error) {
	return &thunderdome.SprintReview{ID: "review"}, nil
}

func (s *stubData) AddFeedback(_ context.Context, _ string, itemID string, userID string, content string, _ string) error {
	s.feedback = append(s.feedback, itemID+"|"+userID+"|"+content)

	return nil
}

func (s *stubData) SetCurrentItem(context.Context, string, string) error { return nil }

func (s *stubData) ConfirmFacilitator(_ context.Context, _ string, userID string) error {
	if userID != s.facilitator {
		return errors.New("not a facilitator")
	}

	return nil
}

func newService(data DataSvc, participant error, disabled bool) *Service {
	return New(Config{
		ConfirmParticipant: func(context.Context, string, string) error { return participant },
		IsDisabled:         func(context.Context, string, string) (bool, error) { return disabled, nil },
	}, otelzap.New(zap.NewNop()), nil, nil, nil, nil, data, nil)
}

func TestSprintReviewEvents(t *testing.T) {
	ctx := context.Background()

	t.Run("feedback is kept as the sender's and the room is told the review", func(t *testing.T) {
		data := &stubData{}
		s := newService(data, nil, false)

		_, err := s.APIEvent(ctx, "review", "ana", "feedback_add", `{"itemId":"item","content":"nice"}`)

		require.NoError(t, err)
		assert.Equal(t, []string{"item|ana|nice"}, data.feedback)

		_, msg, err, _ := s.feedbackAdd(ctx, "review", "ana", `{"content":"x"}`)
		require.NoError(t, err)
		var event wshub.SocketEvent
		require.NoError(t, json.Unmarshal(msg, &event))
		assert.Equal(t, "review_updated", event.Type)
	})

	t.Run("a team viewer can give feedback and nothing else", func(t *testing.T) {
		data := &stubData{facilitator: "vi"}
		s := newService(data, thunderdome.ErrViewerReadOnly, false)

		_, err := s.APIEvent(ctx, "review", "vi", "feedback_add", `{"content":"nice"}`)
		assert.NoError(t, err)

		_, err = s.APIEvent(ctx, "review", "vi", "current_item", `{"itemId":"item"}`)
		assert.ErrorIs(t, err, thunderdome.ErrViewerReadOnly)
	})

	t.Run("someone disabled can't give feedback", func(t *testing.T) {
		data := &stubData{}
		s := newService(data, thunderdome.ErrViewerReadOnly, true)

		_, err := s.APIEvent(ctx, "review", "vi", "feedback_add", `{"content":"nice"}`)

		assert.ErrorIs(t, err, thunderdome.ErrViewerReadOnly)
		assert.Empty(t, data.feedback)
	})

	t.Run("only a facilitator moves the review on", func(t *testing.T) {
		s := newService(&stubData{facilitator: "lee"}, nil, false)

		_, err := s.APIEvent(ctx, "review", "ana", "current_item", `{"itemId":"item"}`)
		assert.Error(t, err)

		_, err = s.APIEvent(ctx, "review", "lee", "current_item", `{"itemId":"item"}`)
		assert.NoError(t, err)
	})
}
