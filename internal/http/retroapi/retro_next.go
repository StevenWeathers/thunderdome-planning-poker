package retroapi

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroNextRequestBody struct {
	RetroName string `json:"retroName" example:"sprint 11 retro" validate:"required,max=256"`
	// SprintID is the sprint the new retro is of, which links it to the sprint's project
	SprintID string `json:"sprintId,omitempty" validate:"omitempty,uuid"`
} //	@name	http.retroNextRequestBody

// handleRetroNext starts the next retro of a completed one
//
//	@Summary		Start Next Retro
//	@Description	for facilitators, starts a new retro from a completed one with the same team, template and settings, made
//	@Description	by the user. Its feedback, votes and action items are not copied, the open action items of the team are
//	@Description	carried over to the new retro's introduction as they are for any retro of the team. Projects are not copied,
//	@Description	only a sprint that is given links the new retro to that sprint's project.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string					true	"the completed retro ID"
//	@Param			retro	body	retroNextRequestBody	true	"the name of the new retro"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.Retro}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/next [post]
func (s *Service) handleRetroNext() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		retroID := r.PathValue("retroId")
		if idErr := validate.Var(retroID, "required,uuid"); idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}
		var nr retroNextRequestBody
		if jsonErr := json.Unmarshal(body, &nr); jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}
		nr.RetroName = strings.TrimSpace(nr.RetroName)
		if inputErr := validate.Struct(nr); inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		source, err := s.RetroDataSvc.RetroGetByID(retroID, sessionUserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_NOT_FOUND"))
			return
		}
		isAdmin := userType == thunderdome.AdminUserType
		if !isAdmin && !slices.Contains(source.Facilitators, sessionUserID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		if source.Phase != "completed" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "RETRO_NOT_COMPLETED"))
			return
		}
		// the team and its templates are the team's to give to a retro, so someone who has left it can't start one there
		if source.TeamID != "" && !isAdmin {
			if _, roleErr := s.TeamDataSvc.TeamUserRoleByUserID(ctx, sessionUserID, source.TeamID); roleErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
				return
			}
		}

		var sprint *thunderdome.SprintChoice
		if nr.SprintID != "" {
			var ok bool
			if sprint, ok = s.confirmSprint(w, r, nr.SprintID); !ok {
				return
			}
		}

		anonymous, discussion := source.AnonymousItems, source.DiscussionPhase
		next, err := s.RetroDataSvc.CreateRetro(ctx, sessionUserID, source.TeamID, nr.RetroName, source.JoinCode,
			source.FacilitatorCode, source.MaxVotes, source.BrainstormVisibility, source.PhaseAutoAdvance,
			source.AllowCumulativeVoting, source.HideVotesDuringVoting, false, source.TemplateID,
			thunderdome.RetroFlowSettings{
				PhaseLimits:     source.PhaseTimeLimits,
				AnonymousItems:  &anonymous,
				DiscussionPhase: &discussion,
			})
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleRetroNext error", zap.Error(err), zap.String("retro_id", retroID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if sprint != nil {
			if err := s.ProjectDataSvc.SetRetroSprint(ctx, next.ID, sprint.ProjectID, sprint.ID); err != nil {
				s.sprintFailure(w, r, "set next retro sprint", err)
				return
			}
		}

		web.Success(w, http.StatusOK, next, nil)
	}
}
