package poker

import (
	"context"

	"go.uber.org/zap"
)

// EstimateQueue sends estimates back to the tools stories came from
type EstimateQueue interface {
	// QueueEstimate returns without calling the tool
	QueueEstimate(ctx context.Context, pokerID string, userID string, storyID string) error
}

// EnableEstimatePush has finalized estimates sent back to the tools stories came from
func (s *Service) EnableEstimatePush(queue EstimateQueue) {
	s.estimates = queue
}

// pushEstimate asks for a finalized story's points to be sent to the issue it came from. The story keeps its points
// either way, so a failure is only logged.
func (s *Service) pushEstimate(ctx context.Context, pokerID string, userID string, storyID string) {
	if s.estimates == nil {
		return
	}
	if err := s.estimates.QueueEstimate(ctx, pokerID, userID, storyID); err != nil {
		s.logger.Ctx(ctx).Error("queue estimate error", zap.Error(err), zap.String("poker_id", pokerID),
			zap.String("story_id", storyID), zap.String("session_user_id", userID))
	}
}
