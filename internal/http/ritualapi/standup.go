package ritualapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/checkin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleStandupGet gets the team's running stand-up
//
//	@Summary		Get Team Stand-up
//	@Description	Gets the guided stand-up the team is stepping through, with no data when none is running
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Standup}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/standup [get]
func (s *Service) handleStandupGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}

		standup, err := s.CheckinDataSvc.StandupGet(ctx, ids[0])
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleStandupGet error", zap.Error(err), zap.String("team_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, standup, nil)
	}
}

type standupStartRequestBody struct {
	// Date is the day of the check-ins to go through
	Date string `json:"date" validate:"required,datetime=2006-01-02"`
	// UserIDs are the people in the order of their turns
	UserIDs []string `json:"userIds" validate:"required,min=1,max=1000,unique,dive,uuid"`
	// TimerSeconds is how long each turn is meant to take, zero to not time them
	TimerSeconds int `json:"timerSeconds" validate:"min=0,max=3600"`
} //	@name	http.standupStartRequestBody

// handleStandupStart starts a stand-up
//
//	@Summary		Start Team Stand-up
//	@Description	Starts a guided stand-up, which everyone on the team's check-in page follows
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string					true	"the team ID"
//	@Param			standup	body		standupStartRequestBody	true	"the stand-up"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/standup [post]
func (s *Service) handleStandupStart(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body standupStartRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		s.standupEvent(w, r, tc, "standup_start", body)
	}
}

type standupStepRequestBody struct {
	// Position is whose turn it is, one past the last person being the parking lot
	Position int `json:"position" validate:"min=0,max=1000"`
} //	@name	http.standupStepRequestBody

// handleStandupStep moves a stand-up to another turn
//
//	@Summary		Update Team Stand-up
//	@Description	Moves the team's stand-up to another person's turn, or to the parking lot
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string					true	"the team ID"
//	@Param			turn	body		standupStepRequestBody	true	"the turn"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/standup [put]
func (s *Service) handleStandupStep(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body standupStepRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		s.standupEvent(w, r, tc, "standup_step", body)
	}
}

// handleStandupEnd ends a stand-up
//
//	@Summary		End Team Stand-up
//	@Description	Ends the team's stand-up for everyone
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/standup [delete]
func (s *Service) handleStandupEnd(tc *checkin.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.standupEvent(w, r, tc, "standup_end", nil)
	}
}

// standupEvent changes the stand-up through the check-in room, which is then told of it
func (s *Service) standupEvent(
	w http.ResponseWriter, r *http.Request, tc *checkin.Service, eventType string, value any,
) {
	ctx := r.Context()
	ids, ok := web.PathIDs(w, r, "teamId")
	if !ok {
		return
	}
	event, err := json.Marshal(value)
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}

	_, err = tc.APIEvent(ctx, ids[0], web.SessionUserID(r), eventType, string(event))
	switch {
	case err == nil:
		web.Success(w, http.StatusOK, nil, nil)
	case errors.Is(err, thunderdome.ErrStandupInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrStandupNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(ctx).Error("standup "+eventType+" error", zap.Error(err), zap.String("team_id", ids[0]))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}
