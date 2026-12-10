package retro

import (
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a retro claims both cards, while they are dragged, and groups, while they are renamed
const (
	claimItem  = "item"
	claimGroup = "group"
)

func claimKey(kind string, id string) string {
	return kind + ":" + id
}

// claimError gives a refused claim the retro's own error for what was claimed
func claimError(kind string, err error) error {
	if !errors.Is(err, wshub.ErrClaimed) {
		return err
	}
	if kind == claimGroup {
		return thunderdome.ErrRetroGroupLocked
	}

	return thunderdome.ErrRetroItemLocked
}

// claim claims the target for the user, or renews the claim they already hold
func (s *Service) claim(retroID string, kind string, id string, userID string) error {
	return claimError(kind, s.claims.Claim(retroID, claimKey(kind, id), userID))
}

// checkClaim returns an error when someone other than the user holds the target
func (s *Service) checkClaim(retroID string, kind string, id string, userID string) error {
	return claimError(kind, s.claims.Check(retroID, claimKey(kind, id), userID))
}

// releaseClaim frees the target if the user holds it, and reports whether it did
func (s *Service) releaseClaim(retroID string, kind string, id string, userID string) bool {
	return s.claims.Release(retroID, claimKey(kind, id), userID)
}
