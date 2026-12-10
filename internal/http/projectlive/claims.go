package projectlive

import (
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// itemClaimError gives a refused claim the work item's own error
func itemClaimError(err error) error {
	if errors.Is(err, wshub.ErrClaimed) {
		return thunderdome.ErrItemLocked
	}

	return err
}
