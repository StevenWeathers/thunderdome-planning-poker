package storyboardapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type storyboardStoryAddRequestBody struct {
	GoalID   string  `json:"goalId" validate:"required,uuid"`
	ColumnID string  `json:"columnId" validate:"required,uuid"`
	Color    *string `json:"color"`
} //	@name	http.storyboardStoryAddRequestBody

// handleStoryboardStoryAdd handles adding a story to a storyboard goal column
//
//	@Summary		Storyboard Story Add
//	@Description	Add a story to a storyboard goal column
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyboard		body	storyboardStoryAddRequestBody	false	"request body for adding a story"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.StoryboardStory}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories [post]
func (s *Service) handleStoryboardStoryAdd(sb *storyboard.Service) http.HandlerFunc {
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

		var sbm = storyboardStoryAddRequestBody{}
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

		newStory, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "add_story", string(eventValue))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story add error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newStory, nil)
	}
}

type storyboardStoryNameRequestBody struct {
	Name string `json:"name" validate:"required"`
} //	@name	http.storyboardStoryNameRequestBody

// handleStoryboardStoryNameUpdate handles updating a story name in a storyboard
//
//	@Summary		Storyboard Story Name Update
//	@Description	Updates a story name in a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyId			path	string							true	"the story ID"
//	@Param			storyboard		body	storyboardStoryMoveRequestBody	false	"new story name"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/name [put]
func (s *Service) handleStoryboardStoryNameUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryNameRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type nameEvent struct {
			StoryID string `json:"storyId"`
			Name    string `json:"name"`
		}
		sbue := nameEvent{
			StoryID: storyID,
			Name:    ub.Name,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_name", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story name update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryContentRequestBody struct {
	Content string `json:"content" validate:"required"`
} //	@name	http.storyboardStoryContentRequestBody

// handleStoryboardStoryContentUpdate handles updating a story content in a storyboard
//
//	@Summary		Storyboard Story Content Update
//	@Description	Updates a story content in a storyboard
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			storyId			path	string								true	"the story ID"
//	@Param			storyboard		body	storyboardStoryContentRequestBody	false	"new story content"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/content [put]
func (s *Service) handleStoryboardStoryContentUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryContentRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type contentEvent struct {
			StoryID string `json:"storyId"`
			Content string `json:"content"`
		}
		sbue := contentEvent{
			StoryID: storyID,
			Content: ub.Content,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_content", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story content update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryColorRequestBody struct {
	Color string `json:"color" validate:"required"`
} //	@name	http.storyboardStoryColorRequestBody

// handleStoryboardStoryColorUpdate handles updating a story color in a storyboard
//
//	@Summary		Storyboard Story Color Update
//	@Description	Updates a story color in a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyId			path	string							true	"the story ID"
//	@Param			storyboard		body	storyboardStoryMoveRequestBody	false	"new story color"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/color [put]
func (s *Service) handleStoryboardStoryColorUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryColorRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type colorEvent struct {
			StoryID string `json:"storyId"`
			Color   string `json:"color"`
		}
		sbue := colorEvent{
			StoryID: storyID,
			Color:   ub.Color,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_color", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story color update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryPointsRequestBody struct {
	Points string `json:"points" validate:"max=8"`
} //	@name	http.storyboardStoryPointsRequestBody

// handleStoryboardStoryPointsUpdate handles updating a story points in a storyboard
//
//	@Summary		Storyboard Story Points Update
//	@Description	Updates a story points in a storyboard
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			storyId			path	string								true	"the story ID"
//	@Param			storyboard		body	storyboardStoryPointsRequestBody	false	"new story points"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/points [put]
func (s *Service) handleStoryboardStoryPointsUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryPointsRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type pointsEvent struct {
			StoryID string `json:"storyId"`
			Points  string `json:"points"`
		}
		sbue := pointsEvent{
			StoryID: storyID,
			Points:  ub.Points,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_points", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story points update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryClosedRequestBody struct {
	Closed string `json:"closed" validate:"required"`
} //	@name	http.storyboardStoryClosedRequestBody

// handleStoryboardStoryClosedUpdate handles updating a story closed in a storyboard
//
//	@Summary		Storyboard Story Closed Update
//	@Description	Updates a story closed in a storyboard, done by setting the status to done or back to todo. Use the story status instead
//	@Deprecated
//	@Param		storyboardId	path	string							true	"the storyboard ID"
//	@Param		storyId			path	string							true	"the story ID"
//	@Param		storyboard		body	storyboardStoryMoveRequestBody	false	"new story closed"
//	@Tags		storyboard
//	@Produce	json
//	@Success	200	object	http.standardJsonResponse{}
//	@Success	403	object	http.standardJsonResponse{}
//	@Success	500	object	http.standardJsonResponse{}
//	@Security	ApiKeyAuth
//	@Router		/storyboards/{storyboardId}/stories/{storyId}/closed [put]
func (s *Service) handleStoryboardStoryClosedUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryClosedRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type closedEvent struct {
			StoryID string `json:"storyId"`
			Closed  string `json:"closed"`
		}
		sbue := closedEvent{
			StoryID: storyID,
			Closed:  ub.Closed,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_closed", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story closed update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryLinkRequestBody struct {
	Link string `json:"link" validate:"required"`
} //	@name	http.storyboardStoryLinkRequestBody

// handleStoryboardStoryLinkUpdate handles updating a story link in a storyboard
//
//	@Summary		Storyboard Story Link Update
//	@Description	Updates a story link in a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyId			path	string							true	"the story ID"
//	@Param			storyboard		body	storyboardStoryMoveRequestBody	false	"new story link"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/link [put]
func (s *Service) handleStoryboardStoryLinkUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var ub = storyboardStoryLinkRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		type linkEvent struct {
			StoryID string `json:"storyId"`
			Link    string `json:"link"`
		}
		sbue := linkEvent{
			StoryID: storyID,
			Link:    ub.Link,
		}
		updateEventJSON, updateEventErr := json.Marshal(sbue)
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_link", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story link update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryMoveRequestBody struct {
	PlaceBefore string `json:"placeBefore" validate:"omitempty,uuid"`
	GoalID      string `json:"goalId" validate:"required,uuid"`
	ColumnID    string `json:"columnId" validate:"required,uuid"`
} //	@name	http.storyboardStoryMoveRequestBody

// handleStoryboardStoryMove handles moving a story in a storyboard
//
//	@Summary		Storyboard Story Move
//	@Description	Move a story in a storyboard
//	@Param			storyboardId	path	string							true	"the storyboard ID"
//	@Param			storyId			path	string							true	"the story ID"
//	@Param			storyboard		body	storyboardStoryMoveRequestBody	false	"target goal column and place before story"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/move [put]
func (s *Service) handleStoryboardStoryMove(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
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

		var sbm = storyboardStoryMoveRequestBody{}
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

		type moveEvent struct {
			StoryID     string `json:"storyId"`
			PlaceBefore string `json:"placeBefore"`
			GoalID      string `json:"goalId"`
			ColumnID    string `json:"columnId"`
		}
		sbme := moveEvent{
			StoryID:     storyID,
			PlaceBefore: sbm.PlaceBefore,
			GoalID:      sbm.GoalID,
			ColumnID:    sbm.ColumnID,
		}
		moveEventJSON, moveEventErr := json.Marshal(sbme)
		if moveEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, moveEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "move_story", string(moveEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story move error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryboardStoryDelete handles deleting a story in a storyboard
//
//	@Summary		Storyboard Story delete
//	@Description	Deletes a story in a storyboard
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Param			storyId			path	string	true	"the story ID"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId} [delete]
func (s *Service) handleStoryboardStoryDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "delete_story", storyID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story delete error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type storyboardStoryStatusRequestBody struct {
	// Status is a default status, StatusID a status of the project the storyboard belongs to
	Status   string `json:"status" validate:"required_without=StatusID,omitempty,oneof=todo in_progress done"`
	StatusID string `json:"statusId" validate:"required_without=Status,omitempty,uuid"`
} //	@name	http.storyboardStoryStatusRequestBody

// handleStoryboardStoryStatusUpdate handles updating a story status in a storyboard
//
//	@Summary		Storyboard Story Status Update
//	@Description	Updates a story status in a storyboard, either a default status or one of its project's, a done story is also closed
//	@Param			storyboardId	path	string								true	"the storyboard ID"
//	@Param			storyId			path	string								true	"the story ID"
//	@Param			storyboard		body	storyboardStoryStatusRequestBody	true	"new story status: todo, in_progress or done, or the ID of a status of the storyboard's project"
//	@Tags			storyboard
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{}
//	@Success		400	object	http.standardJsonResponse{}
//	@Success		403	object	http.standardJsonResponse{}
//	@Success		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/status [put]
func (s *Service) handleStoryboardStoryStatusUpdate(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		storyboardID := r.PathValue("storyboardId")
		idErr := validate.Var(storyboardID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		storyID := r.PathValue("storyId")
		idErr = validate.Var(storyID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		sessionUserID := r.Context().Value(web.ContextKeyUserID).(string)

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var ub = storyboardStoryStatusRequestBody{}
		jsonErr := json.Unmarshal(body, &ub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}
		ub.Status = strings.TrimSpace(ub.Status)
		ub.StatusID = strings.TrimSpace(ub.StatusID)

		inputErr := validate.Struct(ub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		updateEventJSON, updateEventErr := json.Marshal(map[string]string{"storyId": storyID, "status": ub.Status, "statusId": ub.StatusID})
		if updateEventErr != nil {
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINVALID, updateEventErr.Error()))
			return
		}

		_, err := sb.APIEvent(ctx, storyboardID, sessionUserID, "update_story_status", string(updateEventJSON))
		if err != nil {
			s.Logger.Ctx(ctx).Error("handle storyboard story status update error",
				zap.Error(err),
				zap.String("storyboard_id", storyboardID),
				zap.String("story_id", storyID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
