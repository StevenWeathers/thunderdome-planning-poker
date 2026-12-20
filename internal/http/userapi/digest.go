package userapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type digestSettingRequestBody struct {
	Enabled  bool   `json:"enabled"`
	Weekdays int    `json:"weekdays" validate:"min=1,max=127"`
	SendHour int    `json:"sendHour" validate:"min=0,max=23"`
	Timezone string `json:"timezone" validate:"max=64"`
} //	@name	http.digestSettingRequestBody

type digestMemberRequestBody struct {
	Frequency string `json:"frequency" validate:"required,oneof=every weekly off"`
} //	@name	http.digestMemberRequestBody

// digestEnabled is whether team digests are on, they need email
func (s *Service) digestEnabled() bool {
	return s.Config.SMTPEnabled
}

// handleDigestGet gets what happened in the team for the viewer
//
//	@Summary		Get Team Digest
//	@Description	Gets a summary of the team's check-ins and, where Projects are on, work item progress over the last day or week. It holds only the work in projects the viewer can open.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Param			period	query	string	false	"daily (the default) or weekly"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.TeamDigest}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/digest [get]
func (s *Service) handleDigestGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		days := 1
		switch r.URL.Query().Get("period") {
		case "", "daily":
		case "weekly":
			days = thunderdome.DigestMaxDays
		default:
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIGEST"))
			return
		}

		// the window ends a little ahead, so that a database clock that is ahead doesn't hide what was just written
		now := time.Now()
		digest, err := s.DigestDataSvc.DigestBuild(ctx, teamID, sessionUserID, now.AddDate(0, 0, -days), now.Add(time.Minute),
			s.Config.FeatureProject)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDigestGet error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, digest, nil)
	}
}

// handleDigestSettingGet gets how the team's digest is scheduled
//
//	@Summary		Get Team Digest Schedule
//	@Description	Gets how the team's digest is scheduled
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DigestSetting}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/digest/settings [get]
func (s *Service) handleDigestSettingGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		setting, err := s.DigestDataSvc.DigestSettingGet(ctx, teamID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDigestSettingGet error", zap.Error(err), zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, setting, nil)
	}
}

// handleDigestSettingSave saves how the team's digest is scheduled
//
//	@Summary		Save Team Digest Schedule
//	@Description	Saves whether the team's digest is emailed, on which weekdays (a bitmask, Sunday is 1), at which hour in which time zone. Team admins only, and needs email to be set up.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string						true	"the team ID"
//	@Param			setting	body	digestSettingRequestBody	true	"the schedule"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DigestSetting}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/digest/settings [put]
func (s *Service) handleDigestSettingSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !s.digestEnabled() {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "DIGEST_NEEDS_EMAIL"))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		request := digestSettingRequestBody{}
		if err := json.Unmarshal(body, &request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if request.Timezone != "" {
			// "Local" would mean a different zone per server
			if _, err := time.LoadLocation(request.Timezone); err != nil || request.Timezone == "Local" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIGEST_TIMEZONE"))
				return
			}
		}

		setting := &thunderdome.DigestSetting{
			Enabled: request.Enabled, Weekdays: request.Weekdays, SendHour: request.SendHour, Timezone: request.Timezone,
		}
		if err := s.DigestDataSvc.DigestSettingSave(ctx, teamID, setting); err != nil {
			s.Logger.Ctx(ctx).Error("handleDigestSettingSave error", zap.Error(err), zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, setting, nil)
	}
}

// handleDigestMemberGet gets what the user chose about the team's digest
//
//	@Summary		Get My Team Digest Choice
//	@Description	Gets how often the user wants the team's digest emailed: every one, weekly, or off
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string	true	"the team ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DigestMember}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/digest/me [get]
func (s *Service) handleDigestMemberGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		member, err := s.DigestDataSvc.DigestMemberGet(ctx, teamID, sessionUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDigestMemberGet error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, member, nil)
	}
}

// handleDigestMemberSave saves what the user chose about the team's digest
//
//	@Summary		Save My Team Digest Choice
//	@Description	Saves how often the user wants the team's digest emailed: every one, weekly, or off
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path	string					true	"the team ID"
//	@Param			choice	body	digestMemberRequestBody	true	"the choice"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DigestMember}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/digest/me [put]
func (s *Service) handleDigestMemberSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamID := r.PathValue("teamId")
		if err := validate.Var(teamID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		request := digestMemberRequestBody{}
		if err := json.Unmarshal(body, &request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.DigestDataSvc.DigestMemberSave(ctx, teamID, sessionUserID, request.Frequency); err != nil {
			s.Logger.Ctx(ctx).Error("handleDigestMemberSave error", zap.Error(err), zap.String("team_id", teamID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, &thunderdome.DigestMember{Frequency: request.Frequency}, nil)
	}
}
