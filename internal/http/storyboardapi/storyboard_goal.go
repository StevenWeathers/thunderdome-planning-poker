package storyboardapi

import (
	"encoding/json"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type storyboardGoalAddRequestBody struct {
	Name              string  `json:"name" validate:"required,min=1"`
	DefaultStoryColor *string `json:"defaultStoryColor"`
	Description       string  `json:"description" validate:"max=1000"`
} //	@name	http.storyboardGoalAddRequestBody

// handleStoryboardGoalAdd handles adding a goal to a storyboard
//
//	@Summary		Storyboard Goal Add
//	@Description	Add a goal to a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyboard		body	storyboardGoalAddRequestBody	false	"the goal to add"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.StoryboardGoal}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/goals [post]
func (s *Service) handleStoryboardGoalAdd(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body) // check for errors
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var sbm = storyboardGoalAddRequestBody{}
		jsonErr := json.Unmarshal(body, &sbm)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sbm)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		eventValue, err := json.Marshal(sbm)
		if err != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		newGoal, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "add_goal", string(eventValue))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard goal add error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newGoal, nil)
	}
}

type storyboardGoalUpdateRequestBody struct {
	Name              string  `json:"name" validate:"required,min=1"`
	DefaultStoryColor *string `json:"defaultStoryColor"`
	Description       *string `json:"description" validate:"omitempty,max=1000"`
} //	@name	http.storyboardGoalUpdateRequestBody

// handleStoryboardGoalUpdate handles updating a goal in a storyboard
//
//	@Summary		Storyboard Goal Update
//	@Description	Update a goal in a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			goalId			path	string							true	"the goal ID"
//	@Param			storyboard		body	storyboardGoalUpdateRequestBody	false	"the goal to update"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/goals/{goalId} [put]
func (s *Service) handleStoryboardGoalUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		goalID := r.PathValue("goalId")
		idErr = validate.Var(goalID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body) // check for errors
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var sbm = storyboardGoalUpdateRequestBody{}
		jsonErr := json.Unmarshal(body, &sbm)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sbm)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type updateEvent struct {
			GoalID            string  `json:"goalId"`
			Name              string  `json:"name"`
			DefaultStoryColor *string `json:"defaultStoryColor,omitempty"`
			Description       *string `json:"description,omitempty"`
		}
		sbue := updateEvent{
			GoalID:            goalID,
			Name:              sbm.Name,
			DefaultStoryColor: sbm.DefaultStoryColor,
			Description:       sbm.Description,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "revise_goal", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard goal update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryboardGoalDelete handles the deletion of a goal from a storyboard
//
//	@Summary		Storyboard Goal Delete
//	@Description	Delete a goal from a storyboard
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			goalId			path	string	true	"the goal ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/goals/{goalId} [delete]
func (s *Service) handleStoryboardGoalDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		goalID := r.PathValue("goalId")
		idErr = validate.Var(goalID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "delete_goal", goalID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard goal delete error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
