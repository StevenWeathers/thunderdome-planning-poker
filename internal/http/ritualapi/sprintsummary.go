package ritualapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSprintSummary gets the team's active sprints for its check-in page
//
//	@Summary		Get Team Sprint Summary
//	@Description	Gets the team's active sprints in the projects the user can open, with the items that are flagged,
//	@Description	blocked or haven't moved for a while. Empty where Projects are off.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.TeamSprintSummary}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sprint-summary [get]
func (s *Service) handleSprintSummary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		if !s.Config.FeatureProject {
			web.Success(w, http.StatusOK, make([]*thunderdome.TeamSprintSummary, 0), nil)
			return
		}

		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		summaries, err := s.WorkItemDataSvc.TeamSprintSummaries(ctx, thunderdome.ItemViewer{
			UserID: web.SessionUserID(r), IsAdmin: userType == thunderdome.AdminUserType,
		}, ids[0])
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSprintSummary error", zap.Error(err), zap.String("team_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, summaries, nil)
	}
}
