package pokerapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"go.uber.org/zap"
)

// confirmSettingsScale rejects default settings naming a scale their scope can't use. It writes the failure response.
func (s *Service) confirmSettingsScale(w http.ResponseWriter, r *http.Request, scaleID *string) bool {
	if scaleID == nil || *scaleID == "" {
		return true
	}

	ctx := r.Context()
	scale, err := s.PokerDataSvc.GetEstimationScale(ctx, *scaleID)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("confirmSettingsScale error", zap.Error(err), zap.String("scale_id", *scaleID))
	}
	if err != nil || !access.OwnedByRequestScope(r, scale.IsPublic, scale.OrganizationID, scale.TeamID) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "ESTIMATION_SCALE_NOT_FOUND"))
		return false
	}

	return true
}
