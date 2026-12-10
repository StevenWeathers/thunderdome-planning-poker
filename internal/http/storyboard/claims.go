package storyboard

import (
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storyClaimError gives a refused claim the storyboard's own error
func storyClaimError(err error) error {
	if errors.Is(err, wshub.ErrClaimed) {
		return thunderdome.ErrStoryboardStoryLocked
	}

	return err
}

// claimStory claims the story for the user while they drag it, or renews the claim they already hold
func (s *Service) claimStory(storyboardID string, storyID string, userID string) error {
	return storyClaimError(s.claims.Claim(storyboardID, storyID, userID))
}

// checkStoryClaim returns an error when someone other than the user is dragging the story
func (s *Service) checkStoryClaim(storyboardID string, storyID string, userID string) error {
	return storyClaimError(s.claims.Check(storyboardID, storyID, userID))
}
