package retroapi

import (
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTeamRetroTrends gets the aggregates over the latest completed retros of a team
//
//	@Summary		Get Team Retro Trends
//	@Description	Participation, items per column, action completion, recurring tags and ROTI of the latest completed retros
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			limit	query	int		false	"How many completed retros to cover, 12 by default, 50 at most"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.RetroTrends}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/retro-trends [get]
func (s *Service) handleGetTeamRetroTrends() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		teamID := r.PathValue("teamId")
		if idErr := validate.Var(teamID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		limit := thunderdome.RetroTrendsDefaultLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > thunderdome.RetroTrendsMaxLimit {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_LIMIT"))
				return
			}
			limit = parsed
		}

		trends, err := s.RetroDataSvc.GetTeamRetroTrends(ctx, teamID, limit)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeamRetroTrends error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, trends, nil)
	}
}
