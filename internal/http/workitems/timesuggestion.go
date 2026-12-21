package workitems

import (
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTimeSuggestions lists the time the person may have spent on the project's games, retros and storyboards
//
//	@Summary		Get Project Time Suggestions
//	@Description	lists the time the person may have spent on the project's Planning Poker games, retros and storyboards
//	@Description	that ended in the last 14 days and that they haven't confirmed or dismissed. Nothing is logged until
//	@Description	they confirm it. Minutes are empty when they can't be worked out.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TimeSuggestion}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-suggestions [get]
func (s *Service) handleGetTimeSuggestions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		suggestions, err := s.WorkItemDataSvc.ListTimeSuggestions(r.Context(), ids[0], userID, time.Now().UTC())
		if err != nil {
			s.failures().WorkItem(w, r, "list time suggestions", err)
			return
		}

		web.Success(w, http.StatusOK, suggestions, nil)
	}
}

type timeSuggestionConfirmRequestBody struct {
	CategoryID  string `json:"categoryId"`
	Minutes     int    `json:"minutes"`
	Description string `json:"description"`
}

// timeSuggestionSource reads the type and ID of a suggestion's source from the path
func (s *Service) timeSuggestionSource(w http.ResponseWriter, r *http.Request) (string, string, string, bool) {
	ids, ok := web.PathIDs(w, r, "projectId", "sourceId")
	if !ok {
		return "", "", "", false
	}
	sourceType := strings.ToUpper(r.PathValue("sourceType"))
	if !thunderdome.IsTimeSource(sourceType) {
		s.failures().WorkItem(w, r, "read time suggestion source", thunderdome.ErrTimeSuggestionNotFound)
		return "", "", "", false
	}

	return ids[0], sourceType, ids[1], true
}

// handleTimeSuggestionConfirm logs a suggested time
//
//	@Summary		Confirm Project Time Suggestion
//	@Description	logs the time suggested from a game, retro or storyboard, with the category, minutes (1 to 1440) and
//	@Description	description the person gives. The source type is poker, retro or storyboard.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			sourceType	path		string								true	"poker, retro or storyboard"
//	@Param			sourceId	path		string								true	"the game, retro or storyboard ID"
//	@Param			body		body		timeSuggestionConfirmRequestBody	true	"the time to log"
//	@Success		201			{object}	http.standardJsonResponse{data=thunderdome.TimeEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-suggestions/{sourceType}/{sourceId}/confirm [post]
func (s *Service) handleTimeSuggestionConfirm() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, sourceType, sourceID, ok := s.timeSuggestionSource(w, r)
		if !ok {
			return
		}
		var body timeSuggestionConfirmRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		// the same checks as time logged by hand
		input, err := thunderdome.NewTimeEntryInput(strings.TrimSpace(body.CategoryID), "", body.Minutes, "",
			body.Description, time.Now().UTC())
		if err == nil && validate.Var(input.CategoryID, "required,uuid") != nil {
			err = thunderdome.ErrTimeEntryInvalid
		}
		if err != nil {
			s.failures().WorkItem(w, r, "read time suggestion", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.ConfirmTimeSuggestion(r.Context(), projectID, userID, sourceType, sourceID,
			thunderdome.TimeSuggestionConfirmation{
				CategoryID: input.CategoryID, Minutes: input.Minutes, Description: input.Description,
			}, time.Now().UTC())
		if err != nil {
			s.failures().WorkItem(w, r, "confirm time suggestion", err)
			return
		}

		web.Success(w, http.StatusCreated, entry, nil)
	}
}

// handleTimeSuggestionDismiss drops a suggested time
//
//	@Summary		Dismiss Project Time Suggestion
//	@Description	records that the person spent no time on the game, retro or storyboard, so it isn't suggested again
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sourceType	path		string	true	"poker, retro or storyboard"
//	@Param			sourceId	path		string	true	"the game, retro or storyboard ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/time-suggestions/{sourceType}/{sourceId}/dismiss [post]
func (s *Service) handleTimeSuggestionDismiss() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, sourceType, sourceID, ok := s.timeSuggestionSource(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DismissTimeSuggestion(r.Context(), projectID, userID, sourceType, sourceID,
			time.Now().UTC()); err != nil {
			s.failures().WorkItem(w, r, "dismiss time suggestion", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
