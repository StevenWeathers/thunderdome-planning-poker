package storyboardapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storyboardReleaseRequestBody struct {
	Name string `json:"name" validate:"required,min=1,max=128"`
	// Description is what the release is meant to achieve
	Description string `json:"description" validate:"max=500"`
	// TargetDate is a YYYY-MM-DD date
	TargetDate string `json:"targetDate" validate:"omitempty,datetime=2006-01-02"`
} //	@name	http.storyboardReleaseRequestBody

// storyboardReleaseFailure writes the response matching an error of a release event, logging unexpected ones
func (s *Service) storyboardReleaseFailure(w http.ResponseWriter, r *http.Request, action string, err error, fields ...zap.Field) {
	switch {
	case errors.Is(err, thunderdome.ErrStoryboardReleaseInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrStoryboardReleaseNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action, append(fields, zap.Error(err))...)
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// readStoryboardReleaseBody reads and validates the body of a request to add or update a release
func (s *Service) readStoryboardReleaseBody(w http.ResponseWriter, r *http.Request) (storyboardReleaseRequestBody, bool) {
	var body storyboardReleaseRequestBody
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}

	return body, true
}

// handleStoryboardReleaseAdd handles adding a release to a storyboard
//
//	@Summary		Storyboard Release Add
//	@Description	Add a release to a storyboard, stories are scheduled into it from across all its goals
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			release			body	storyboardReleaseRequestBody	true	"the release to add"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.StoryboardRelease}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/releases [post]
func (s *Service) handleStoryboardReleaseAdd(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "storyboardId")
		if !ok {
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		body, ok := s.readStoryboardReleaseBody(w, r)
		if !ok {
			return
		}

		eventValue, err := json.Marshal(body)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		release, err := sb.APIEvent(ctx, ids[0], sessionUserID, "add_release", string(eventValue))
		if err != nil {
			s.storyboardReleaseFailure(w, r, "handle storyboard release add error", err,
				zap.String("storyboard_id", ids[0]), zap.String("session_user_id", sessionUserID))
			return
		}

		web.Success(w, http.StatusOK, release, nil)
	}
}

// handleStoryboardReleaseUpdate handles updating a release of a storyboard
//
//	@Summary		Storyboard Release Update
//	@Description	Update the name, description and target date of a release of a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			releaseId		path	string							true	"the release ID"
//	@Param			release			body	storyboardReleaseRequestBody	true	"the release's new details"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/releases/{releaseId} [put]
func (s *Service) handleStoryboardReleaseUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "storyboardId", "releaseId")
		if !ok {
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		body, ok := s.readStoryboardReleaseBody(w, r)
		if !ok {
			return
		}

		eventValue, err := json.Marshal(map[string]string{
			"releaseId": ids[1], "name": body.Name, "description": body.Description, "targetDate": body.TargetDate,
		})
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if _, err := sb.APIEvent(ctx, ids[0], sessionUserID, "revise_release", string(eventValue)); err != nil {
			s.storyboardReleaseFailure(w, r, "handle storyboard release update error", err,
				zap.String("storyboard_id", ids[0]), zap.String("release_id", ids[1]),
				zap.String("session_user_id", sessionUserID))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryboardReleaseDelete handles deleting a release from a storyboard
//
//	@Summary		Storyboard Release Delete
//	@Description	Delete a release from a storyboard, its stories return to unscheduled
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			releaseId		path	string	true	"the release ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/releases/{releaseId} [delete]
func (s *Service) handleStoryboardReleaseDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "storyboardId", "releaseId")
		if !ok {
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		if _, err := sb.APIEvent(ctx, ids[0], sessionUserID, "delete_release", ids[1]); err != nil {
			s.storyboardReleaseFailure(w, r, "handle storyboard release delete error", err,
				zap.String("storyboard_id", ids[0]), zap.String("release_id", ids[1]),
				zap.String("session_user_id", sessionUserID))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryReleaseRequestBody struct {
	// ReleaseID is the release to schedule the story into, empty to unschedule it
	ReleaseID string `json:"releaseId" validate:"omitempty,uuid"`
} //	@name	http.storyboardStoryReleaseRequestBody

// handleStoryboardStoryReleaseUpdate handles scheduling a story into a release of its storyboard
//
//	@Summary		Storyboard Story Release Update
//	@Description	Schedule a story into a release of the storyboard, or unschedule it with an empty release
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			storyId			path	string								true	"the story ID"
//	@Param			release			body	storyboardStoryReleaseRequestBody	true	"the release, empty to unschedule"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/release [put]
func (s *Service) handleStoryboardStoryReleaseUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ids, ok := web.PathIDs(w, r, "storyboardId", "storyId")
		if !ok {
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		var body storyboardStoryReleaseRequestBody
		if err := json.Unmarshal(raw, &body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		eventValue, err := json.Marshal(map[string]string{"storyId": ids[1], "releaseId": body.ReleaseID})
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if _, err := sb.APIEvent(ctx, ids[0], sessionUserID, "assign_story_release", string(eventValue)); err != nil {
			s.storyboardReleaseFailure(w, r, "handle storyboard story release update error", err,
				zap.String("storyboard_id", ids[0]), zap.String("story_id", ids[1]),
				zap.String("session_user_id", sessionUserID))
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
