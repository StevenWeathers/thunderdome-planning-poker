package storyboardapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storyboardActivityAddRequestBody struct {
	Name string `json:"name" validate:"required,max=500"`
	// ColumnIDs are neighbouring columns of one goal that are in no activity
	ColumnIDs []string `json:"columnIds" validate:"required,min=1,dive,uuid"`
} //	@name	http.storyboardActivityAddRequestBody

type storyboardActivityUpdateRequestBody struct {
	Name string `json:"name" validate:"required,max=500"`
} //	@name	http.storyboardActivityUpdateRequestBody

func (b *storyboardActivityAddRequestBody) trim() { b.Name = strings.TrimSpace(b.Name) }

func (b *storyboardActivityUpdateRequestBody) trim() { b.Name = strings.TrimSpace(b.Name) }

type storyboardActivityPositionRequestBody struct {
	// PlaceBefore is the column of the activity's goal to move it in front of, empty for the end
	PlaceBefore string `json:"placeBefore" validate:"omitempty,uuid"`
} //	@name	http.storyboardActivityPositionRequestBody

type storyboardColumnActivityRequestBody struct {
	// ActivityID is the activity to put the column in, empty to take it out of its activity
	ActivityID string `json:"activityId" validate:"omitempty,uuid"`
} //	@name	http.storyboardColumnActivityRequestBody

// activityEvent reads the body into the request type when there is one, sends the event made of it and the path ids,
// and writes the response matching what came of it
func (s *Service) activityEvent(w http.ResponseWriter, r *http.Request, sb *storyboard.Service, eventType string,
	body any, value func(ids []string) any, params ...string,
) {
	ctx := r.Context()
	ids, ok := web.PathIDs(w, r, params...)
	if !ok {
		return
	}
	sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

	if body != nil {
		raw, err := io.ReadAll(r.Body)
		if err == nil {
			err = json.Unmarshal(raw, body)
		}
		if err == nil {
			if t, ok := body.(interface{ trim() }); ok {
				t.trim()
			}
			err = validate.Struct(body)
		}
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
	}

	var eventValue string
	switch v := value(ids).(type) {
	case string:
		eventValue = v
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		eventValue = string(encoded)
	}

	result, err := sb.APIEvent(ctx, ids[0], sessionUserID, eventType, eventValue)
	switch {
	case errors.Is(err, thunderdome.ErrStoryboardActivityInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrStoryboardActivityNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case err != nil:
		s.Logger.Ctx(ctx).Error("handle storyboard activity error", zap.Error(err), zap.String("event_type", eventType),
			zap.String("storyboard_id", ids[0]), zap.String("session_user_id", sessionUserID))
		web.Failure(w, http.StatusInternalServerError, err)
	default:
		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleStoryboardActivityAdd handles grouping columns of a storyboard goal under a new activity
//
//	@Summary		Storyboard Activity Add
//	@Description	Group neighbouring columns of a goal under a new activity
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			activity		body	storyboardActivityAddRequestBody	true	"the activity to add"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.StoryboardActivity}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/activities [post]
func (s *Service) handleStoryboardActivityAdd(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := &storyboardActivityAddRequestBody{}
		s.activityEvent(w, r, sb, "add_activity", body, func([]string) any { return body }, "storyboardId")
	}
}

// handleStoryboardActivityUpdate handles renaming an activity
//
//	@Summary		Storyboard Activity Update
//	@Description	Rename an activity of a storyboard
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			activityId		path	string								true	"the activity ID"
//	@Param			activity		body	storyboardActivityUpdateRequestBody	true	"the activity's new name"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/activities/{activityId} [put]
func (s *Service) handleStoryboardActivityUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := &storyboardActivityUpdateRequestBody{}
		s.activityEvent(w, r, sb, "revise_activity", body, func(ids []string) any {
			return map[string]string{"activityId": ids[1], "name": body.Name}
		}, "storyboardId", "activityId")
	}
}

// handleStoryboardActivityDelete handles removing an activity
//
//	@Summary		Storyboard Activity Delete
//	@Description	Remove an activity from a storyboard, its columns are kept
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			activityId		path	string	true	"the activity ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/activities/{activityId} [delete]
func (s *Service) handleStoryboardActivityDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.activityEvent(w, r, sb, "delete_activity", nil, func(ids []string) any { return ids[1] },
			"storyboardId", "activityId")
	}
}

// handleStoryboardActivityMove handles reordering an activity
//
//	@Summary		Storyboard Activity Move
//	@Description	Move an activity, with its columns, within its goal
//	@Param			storyboardId	path	string									true	"the storyboard ID"
//	@Param			activityId		path	string									true	"the activity ID"
//	@Param			position		body	storyboardActivityPositionRequestBody	true	"where to move it"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/activities/{activityId}/position [put]
func (s *Service) handleStoryboardActivityMove(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := &storyboardActivityPositionRequestBody{}
		s.activityEvent(w, r, sb, "move_activity", body, func(ids []string) any {
			return map[string]string{"activityId": ids[1], "placeBefore": body.PlaceBefore}
		}, "storyboardId", "activityId")
	}
}

// handleStoryboardColumnActivityUpdate handles putting a column in an activity or taking it out of one
//
//	@Summary		Storyboard Column Activity Update
//	@Description	Put a column in an activity, or take it out of its activity with an empty one. The column moves as
//	@Description	needed to stay next to the other columns of its activity.
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			columnId		path	string								true	"the column ID"
//	@Param			activity		body	storyboardColumnActivityRequestBody	true	"the activity, empty for none"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		404	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/columns/{columnId}/activity [put]
func (s *Service) handleStoryboardColumnActivityUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := &storyboardColumnActivityRequestBody{}
		s.activityEvent(w, r, sb, "set_column_activity", body, func(ids []string) any {
			return map[string]string{"columnId": ids[1], "activityId": body.ActivityID}
		}, "storyboardId", "columnId")
	}
}
