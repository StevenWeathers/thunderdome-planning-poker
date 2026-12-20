package retroapi

import (
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTeamRetroFollowThrough reports what became of the actions of a team's retros
//
//	@Summary		Get Team Retro Follow Through
//	@Description	The actions created, completed, carried over and overdue per completed retro, and the actions still open across the team's retros with their age and assignees
//	@Tags			team
//	@Produce		json
//	@Param			teamId			path	string	true	"the team ID"
//	@Param			limit			query	int		false	"How many completed retros to cover, 12 by default, 50 at most"
//	@Param			assigneeId		query	string	false	"Only the open actions given to this user"
//	@Param			retroId			query	string	false	"Only the open actions of this retro"
//	@Param			excludeRetroId	query	string	false	"Leave out the actions of this retro, such as the one being run"
//	@Param			workItems		query	boolean	false	"Count an action as done when the work item made from it has a done status"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.RetroFollowThrough}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/retro-follow-through [get]
func (s *Service) handleGetTeamRetroFollowThrough() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		teamID := r.PathValue("teamId")
		if idErr := validate.Var(teamID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		params := r.URL.Query()
		query := thunderdome.RetroFollowThroughQuery{Limit: thunderdome.RetroFollowThroughDefaultLimit}
		if raw := params.Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > thunderdome.RetroFollowThroughMaxLimit {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_LIMIT"))
				return
			}
			query.Limit = parsed
		}
		for name, target := range map[string]*string{
			"assigneeId": &query.AssigneeID, "retroId": &query.RetroID, "excludeRetroId": &query.ExcludeRetroID,
		} {
			if value := params.Get(name); value != "" {
				if idErr := validate.Var(value, "uuid"); idErr != nil {
					web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_"+name))
					return
				}
				*target = value
			}
		}
		query.CountWorkItems, _ = strconv.ParseBool(params.Get("workItems"))

		report, err := s.RetroDataSvc.GetTeamRetroFollowThrough(ctx, teamID, query)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeamRetroFollowThrough error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
	}
}
