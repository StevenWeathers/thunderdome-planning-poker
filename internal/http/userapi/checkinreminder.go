package userapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetCheckinReminderPreference gets whether the user is reminded to check in
//
//	@Summary		Get Check-in Reminder Preference
//	@Description	Gets whether the user is reminded to check in with their teams
//	@Tags			user
//	@Produce		json
//	@Param			userId	path		string	true	"the user ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CheckinReminderPreference}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/checkin-reminders [get]
func (s *Service) handleGetCheckinReminderPreference() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}

		preference, err := s.CheckinReminderDataSvc.CheckinReminderPreferenceGet(ctx, ids[0])
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetCheckinReminderPreference error", zap.Error(err),
				zap.String("entity_user_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, preference, nil)
	}
}

// handleSetCheckinReminderPreference saves whether the user is reminded to check in
//
//	@Summary		Update Check-in Reminder Preference
//	@Description	Saves whether the user is reminded to check in with their teams, by email and in the app
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId		path		string									true	"the user ID"
//	@Param			preference	body		thunderdome.CheckinReminderPreference	true	"the preference"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CheckinReminderPreference}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/notifications/checkin-reminders [put]
func (s *Service) handleSetCheckinReminderPreference() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		var preference thunderdome.CheckinReminderPreference
		if !web.DecodeBody(w, r, &preference) {
			return
		}

		if err := s.CheckinReminderDataSvc.CheckinReminderPreferenceSave(ctx, ids[0], preference); err != nil {
			s.Logger.Ctx(ctx).Error("handleSetCheckinReminderPreference error", zap.Error(err),
				zap.String("entity_user_id", ids[0]))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, preference, nil)
	}
}
