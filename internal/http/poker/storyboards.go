package poker

import (
	"context"

	"go.uber.org/zap"
)

// StoryboardEstimateSvc is what a game needs of the storyboards its stories were sent from
type StoryboardEstimateSvc interface {
	// ApplyPokerEstimate writes a story's points back to the storyboard story it was made from, returning the
	// storyboard when something changed
	ApplyPokerEstimate(ctx context.Context, pokerStoryID string, points string) (string, error)
}

// storyboardEstimates is how a game reaches the storyboards its stories came from
type storyboardEstimates struct {
	data StoryboardEstimateSvc
	// changed tells those in the storyboard its stories have changed
	changed func(storyboardID string)
}

// EnableStoryboardEstimates lets games write final points back to the storyboard stories they were sent from
func (s *Service) EnableStoryboardEstimates(data StoryboardEstimateSvc, changed func(storyboardID string)) {
	s.storyboards = storyboardEstimates{data: data, changed: changed}
}

// applyStoryboardEstimate writes a finalized story's points back to its storyboard story and says it changed
func (s *Service) applyStoryboardEstimate(ctx context.Context, storyID string, userID string, points string) {
	if storyboardID := s.writeStoryboardEstimate(ctx, storyID, userID, points); storyboardID != "" {
		s.storyboardChanged(storyboardID)
	}
}

// writeStoryboardEstimate writes a story's points back to its storyboard story, returning the storyboard when
// something changed. The story keeps its points either way, so a failure is only logged.
func (s *Service) writeStoryboardEstimate(ctx context.Context, storyID string, userID string, points string) string {
	if s.storyboards.data == nil {
		return ""
	}
	storyboardID, err := s.storyboards.data.ApplyPokerEstimate(ctx, storyID, points)
	if err != nil {
		s.logger.Ctx(ctx).Error("apply storyboard estimate error", zap.Error(err), zap.String("story_id", storyID),
			zap.String("session_user_id", userID))
		return ""
	}

	return storyboardID
}

// storyboardChanged tells those in the storyboard that its stories have changed
func (s *Service) storyboardChanged(storyboardID string) {
	if s.storyboards.changed != nil {
		s.storyboards.changed(storyboardID)
	}
}
