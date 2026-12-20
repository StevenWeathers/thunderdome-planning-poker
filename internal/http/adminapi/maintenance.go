package adminapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"go.uber.org/zap"
)

// handleCleanPokerGames handles cleaning up old battles (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Planning Poker Games
//	@Description	Deletes Planning Poker games older than {config.cleanup_battles_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-battles [delete]
func (s *Service) handleCleanPokerGames() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupBattlesDaysOld

		err := s.PokerDataSvc.PurgeOldGames(ctx, daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handle clean poker games error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCleanRetros handles cleaning up old retros (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Retros
//	@Description	Deletes retros older than {config.cleanup_retros_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-retros [delete]
func (s *Service) handleCleanRetros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupRetrosDaysOld

		err := s.RetroDataSvc.CleanRetros(r.Context(), daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanRetros error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCleanStoryboards handles cleaning up old storyboards (ADMIN Manually Triggered)
//
//	@Summary		Clean Old Storyboards
//	@Description	Deletes storyboards older than {config.cleanup_storyboards_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-storyboards [delete]
func (s *Service) handleCleanStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupStoryboardsDaysOld

		err := s.StoryboardDataSvc.CleanStoryboards(r.Context(), daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanStoryboards error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCleanGuests handles cleaning up old guests (ADMIN Manaually Triggered)
//
//	@Summary		Clean Old Guests
//	@Description	Deletes guest users older than {config.cleanup_guests_days_old} based on last activity date
//	@Tags			maintenance
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/maintenance/clean-guests [delete]
func (s *Service) handleCleanGuests() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		daysOld := s.Config.CleanupGuestsDaysOld

		err := s.UserDataSvc.CleanGuests(r.Context(), daysOld)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCleanGuests error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
