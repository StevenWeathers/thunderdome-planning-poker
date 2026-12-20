package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type ItemAcceptanceAddRequestBody struct {
	Text  string `json:"text"`
	Given string `json:"given"`
	When  string `json:"when"`
	Then  string `json:"then"`
} //	@name	http.itemAcceptanceAddRequestBody

type ItemAcceptanceUpdateRequestBody struct {
	Text     *string `json:"text"`
	Given    *string `json:"given"`
	When     *string `json:"when"`
	Then     *string `json:"then"`
	Met      *bool   `json:"met"`
	Position *int    `json:"position"`
} //	@name	http.itemAcceptanceUpdateRequestBody

// handleGetItemAcceptanceCriteria gets a work item's acceptance criteria
//
//	@Summary		Get Item Acceptance Criteria
//	@Description	get the acceptance criteria of a work item in order, each with whether it is met, and who met it and when
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemAcceptanceCriterion}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/acceptance-criteria [get]
func (s *Service) handleGetItemAcceptanceCriteria() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		criteria, err := s.WorkItemDataSvc.ListItemAcceptanceCriteria(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item acceptance criteria", err)
			return
		}

		web.Success(w, http.StatusOK, criteria, nil)
	}
}

// handleItemAcceptanceAdd adds an acceptance criterion to a work item
//
//	@Summary		Add Item Acceptance Criterion
//	@Description	adds an acceptance criterion to the end of a work item's, with text of up to 255 characters and an
//	@Description	optional Given, When and Then of up to 500 each. An item has at most 50. A project can require every
//	@Description	criterion to be met before an item enters a status, through its workflow.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			criterion	body		ItemAcceptanceAddRequestBody	true	"the criterion"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemAcceptanceCriterion}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/acceptance-criteria [post]
func (s *Service) handleItemAcceptanceAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body ItemAcceptanceAddRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		input := thunderdome.ItemAcceptanceCriterionInput{Text: body.Text, Given: body.Given, When: body.When, Then: body.Then}
		if err := input.Normalize(); err != nil {
			s.failures().WorkItem(w, r, "add item acceptance criterion", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		criterion, err := s.WorkItemDataSvc.AddItemAcceptanceCriterion(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "add item acceptance criterion", err)
			return
		}

		web.Success(w, http.StatusOK, criterion, nil)
	}
}

// handleItemAcceptanceUpdate changes an acceptance criterion of a work item
//
//	@Summary		Update Item Acceptance Criterion
//	@Description	changes the text or the Given, When and Then of an acceptance criterion, marks it met or not met, or
//	@Description	moves it to a position, counting from 0. Marking it met records who did and when. What isn't sent stays
//	@Description	as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			criterionId	path		string							true	"the acceptance criterion ID"
//	@Param			criterion	body		ItemAcceptanceUpdateRequestBody	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemAcceptanceCriterion}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId} [put]
func (s *Service) handleItemAcceptanceUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "criterionId")
		if !ok {
			return
		}
		var body ItemAcceptanceUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		patch := thunderdome.ItemAcceptanceCriterionPatch{Met: body.Met, Position: body.Position}
		if body.Text != nil {
			text, err := thunderdome.NormalizeItemAcceptanceText(*body.Text)
			if err != nil {
				s.failures().WorkItem(w, r, "update item acceptance criterion", err)
				return
			}
			patch.Text = &text
		}
		for _, pair := range []struct{ from, to **string }{
			{&body.Given, &patch.Given}, {&body.When, &patch.When}, {&body.Then, &patch.Then},
		} {
			if *pair.from == nil {
				continue
			}
			step, err := thunderdome.NormalizeItemAcceptanceStep(**pair.from)
			if err != nil {
				s.failures().WorkItem(w, r, "update item acceptance criterion", err)
				return
			}
			*pair.to = &step
		}
		if body.Position != nil && *body.Position < 0 {
			s.failures().WorkItem(w, r, "update item acceptance criterion", thunderdome.ErrAcceptanceCriterionInvalid)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		criterion, err := s.WorkItemDataSvc.UpdateItemAcceptanceCriterion(r.Context(), ids[0], ids[1], ids[2], userID, patch)
		if err != nil {
			s.failures().WorkItem(w, r, "update item acceptance criterion", err)
			return
		}

		web.Success(w, http.StatusOK, criterion, nil)
	}
}

// handleItemAcceptanceDelete removes an acceptance criterion from a work item
//
//	@Summary		Delete Item Acceptance Criterion
//	@Description	removes an acceptance criterion from a work item
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			criterionId	path		string	true	"the acceptance criterion ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/acceptance-criteria/{criterionId} [delete]
func (s *Service) handleItemAcceptanceDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "criterionId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DeleteItemAcceptanceCriterion(r.Context(), ids[0], ids[1], ids[2], userID); err != nil {
			s.failures().WorkItem(w, r, "delete item acceptance criterion", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
