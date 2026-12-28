package adminapi

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleStatsOverview gets the headline statistics
//
//	@Summary		Get Stats Overview
//	@Description	get the headline counts of the application, what is being used now and the open support tickets.
//	@Description	The counts are cached for a minute, what is being used and the tickets are not.
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.AdminStatsOverview}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/stats/overview [get]
func (s *Service) handleStatsOverview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		overview, err := s.AdminDataSvc.StatsOverview(ctx)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStatsOverview error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, overview, nil)
	}
}

// handleStatsArea gets the statistics of one area
//
//	@Summary		Get Area Stats
//	@Description	get the counts of one area of the application, keyed by name. No names or content are returned.
//	@Description	Totals are cached for a minute, the sessions and users active now and the API key count are not.
//	@Tags			admin
//	@Produce		json
//	@Param			area	path	string	true	"The area"	Enums(users, organizations, poker, retros, sprint-reviews, storyboards, projects, integrations)
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.AdminStatsArea}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/stats/{area} [get]
func (s *Service) handleStatsArea() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		name := r.PathValue("area")

		area, err := s.AdminDataSvc.StatsArea(ctx, name)
		if errors.Is(err, thunderdome.ErrAdminStatsAreaNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrAdminStatsAreaNotFound.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStatsArea error", zap.Error(err), zap.String("area", name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, area, nil)
	}
}
