package adminapi

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// cleanupPreviews is what each cleanup would delete, those of features turned off left out
type cleanupPreviews struct {
	Guests      *thunderdome.CleanupPreview `json:"guests"`
	Games       *thunderdome.CleanupPreview `json:"games,omitempty"`
	Retros      *thunderdome.CleanupPreview `json:"retros,omitempty"`
	Storyboards *thunderdome.CleanupPreview `json:"storyboards,omitempty"`
} //	@name	CleanupPreviews

// cleanupResult is how many records a cleanup deleted
type cleanupResult struct {
	Deleted int64 `json:"deleted"`
} //	@name	CleanupResult

// handleCleanupPreview counts what each cleanup would delete
//
//	@Summary		Preview Cleanups
//	@Description	Counts the guests, Planning Poker games, retros and storyboards each cleanup would delete now,
//	@Description	with the configured age and cutoff. Those of features turned off are left out.
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=CleanupPreviews}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/preview [get]
func (s *Service) handleCleanupPreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var previews cleanupPreviews

		cleanups := []struct {
			enabled bool
			daysOld int
			count   func(context.Context, int) (*thunderdome.CleanupPreview, error)
			preview **thunderdome.CleanupPreview
		}{
			{true, s.Config.CleanupGuestsDaysOld, s.UserDataSvc.PreviewCleanGuests, &previews.Guests},
			{s.Config.FeaturePoker, s.Config.CleanupBattlesDaysOld, s.PokerDataSvc.PreviewPurgeOldGames, &previews.Games},
			{s.Config.FeatureRetro, s.Config.CleanupRetrosDaysOld, s.RetroDataSvc.PreviewCleanRetros, &previews.Retros},
			{s.Config.FeatureStoryboard, s.Config.CleanupStoryboardsDaysOld,
				s.StoryboardDataSvc.PreviewCleanStoryboards, &previews.Storyboards},
		}
		for _, cleanup := range cleanups {
			if !cleanup.enabled {
				continue
			}
			preview, err := cleanup.count(ctx, cleanup.daysOld)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleCleanupPreview error", zap.Error(err))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
			*cleanup.preview = preview
		}

		web.Success(w, http.StatusOK, previews, nil)
	}
}

// handleCleanPokerGames handles cleaning up old battles (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Planning Poker Games
//	@Description	Deletes Planning Poker games older than {config.cleanup_battles_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=CleanupResult}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-battles [delete]
func (s *Service) handleCleanPokerGames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupBattlesDaysOld

		deleted, err := s.PokerDataSvc.PurgeOldGames(ctx, daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handle clean poker games error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, cleanupResult{Deleted: deleted}, nil)
	}
}

// handleCleanRetros handles cleaning up old retros (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Retros
//	@Description	Deletes retros older than {config.cleanup_retros_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=CleanupResult}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-retros [delete]
func (s *Service) handleCleanRetros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupRetrosDaysOld

		deleted, err := s.RetroDataSvc.CleanRetros(ctx, daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanRetros error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, cleanupResult{Deleted: deleted}, nil)
	}
}

// handleCleanStoryboards handles cleaning up old storyboards (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Storyboards
//	@Description	Deletes storyboards older than {config.cleanup_storyboards_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=CleanupResult}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-storyboards [delete]
func (s *Service) handleCleanStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupStoryboardsDaysOld

		deleted, err := s.StoryboardDataSvc.CleanStoryboards(ctx, daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanStoryboards error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, cleanupResult{Deleted: deleted}, nil)
	}
}

// handleCleanGuests handles cleaning up old guests (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Guests
//	@Description	Deletes guest users older than {config.cleanup_guests_days_old} based on last activity date, and what they own
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=CleanupResult}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-guests [delete]
func (s *Service) handleCleanGuests() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupGuestsDaysOld

		deleted, err := s.UserDataSvc.CleanGuests(ctx, daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanGuests error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, cleanupResult{Deleted: deleted}, nil)
	}
}
