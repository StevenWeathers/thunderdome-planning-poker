package ritualapi

import (
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// handleCheckinReminderGet gets when a team is reminded to check in
//
//	@Summary		Get Team Check-in Reminder
//	@Description	Gets when the team's members are reminded to check in, for its admins
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CheckinReminderSetting}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkin-reminder [get]
func (s *Service) handleCheckinReminderGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}

		setting, err := s.CheckinDataSvc.CheckinReminderGet(ctx, ids[0])
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCheckinReminderGet error", zap.Error(err), zap.String("team_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, setting, nil)
	}
}

type checkinReminderRequestBody struct {
	Enabled bool `json:"enabled"`
	// SendTime is the time of day, HH:MM, in the team's check-in time zone
	SendTime string `json:"sendTime" validate:"required,len=5,datetime=15:04"`
} //	@name	http.checkinReminderRequestBody

// handleCheckinReminderSave saves when a team is reminded to check in
//
//	@Summary		Update Team Check-in Reminder
//	@Description	Saves when the team's members are reminded to check in, by email and in the app
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId		path		string						true	"the team ID"
//	@Param			reminder	body		checkinReminderRequestBody	true	"the reminder"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CheckinReminderSetting}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/checkin-reminder [put]
func (s *Service) handleCheckinReminderSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		var body checkinReminderRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		setting, err := s.CheckinDataSvc.CheckinReminderSave(ctx, ids[0], body.Enabled, body.SendTime, time.Now())
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleCheckinReminderSave error", zap.Error(err), zap.String("team_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, setting, nil)
	}
}
