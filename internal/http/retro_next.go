package http

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type retroNextRequestBody struct {
	RetroName string `json:"retroName" example:"sprint 11 retro" validate:"required,max=256"`
}

// handleRetroNext starts the next retro of a completed one
//
//	@Summary		Start Next Retro
//	@Description	for facilitators, starts a new retro from a completed one with the same team, template and settings, made
//	@Description	by the user. Its feedback, votes and action items are not copied, the open action items of the team are
//	@Description	carried over to the new retro's introduction as they are for any retro of the team. Projects are not copied.
//	@Tags			retro
//	@Produce		json
//	@Param			retroId	path	string					true	"the completed retro ID"
//	@Param			retro	body	retroNextRequestBody	true	"the name of the new retro"
//	@Success		200		object	standardJsonResponse{data=thunderdome.Retro}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/next [post]
func (s *Service) handleRetroNext() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(contextKeyUserID).(string)
		userType, _ := ctx.Value(contextKeyUserType).(string)
		retroID := r.PathValue("retroId")
		if idErr := validate.Var(retroID, "required,uuid"); idErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, bodyErr.Error()))
			return
		}
		var nr retroNextRequestBody
		if jsonErr := json.Unmarshal(body, &nr); jsonErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, jsonErr.Error()))
			return
		}
		nr.RetroName = strings.TrimSpace(nr.RetroName)
		if inputErr := validate.Struct(nr); inputErr != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, inputErr.Error()))
			return
		}

		source, err := s.RetroDataSvc.RetroGetByID(retroID, sessionUserID)
		if err != nil {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, "RETRO_NOT_FOUND"))
			return
		}
		isAdmin := userType == thunderdome.AdminUserType
		if !isAdmin && !slices.Contains(source.Facilitators, sessionUserID) {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
		if source.Phase != "completed" {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "RETRO_NOT_COMPLETED"))
			return
		}
		// the team and its templates are the team's to give to a retro, so someone who has left it can't start one there
		if source.TeamID != "" && !isAdmin {
			if _, roleErr := s.TeamDataSvc.TeamUserRoleByUserID(ctx, sessionUserID, source.TeamID); roleErr != nil {
				s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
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
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, next, nil)
	}
}
