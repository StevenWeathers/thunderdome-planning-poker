package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type definitionCriterionUpdateRequestBody struct {
	Text string `json:"text"`
} //	@name	http.definitionCriterionUpdateRequestBody

type definitionRulesRequestBody struct {
	Rules []*thunderdome.DefinitionRule `json:"rules"`
} //	@name	http.definitionRulesRequestBody

// DefinitionOverride tells the service that a request goes past the criteria an item has unticked, which it asks for
// with the X-Definition-Override header. Only an administrator of the project gets past a rule that blocks.
func (s *Service) DefinitionOverride(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Definition-Override") != "true" {
			h(w, r)
			return
		}

		ctx := r.Context()
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		override := thunderdome.DefinitionOverride{
			Acknowledged: true,
			Admin:        role == thunderdome.AdminUserType || userType == thunderdome.AdminUserType,
		}
		h(w, r.WithContext(thunderdome.WithDefinitionOverride(ctx, override)))
	}
}

// handleGetProjectDefinition gets the definitions of done and ready of a project
//
//	@Summary		Get Project Definition
//	@Description	get the criteria of a project's definitions of done and ready, and the rules they are held to
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectDefinition}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/definition [get]
func (s *Service) handleGetProjectDefinition() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		definition, err := s.WorkItemDataSvc.GetProjectDefinition(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get project definition", err)
			return
		}

		web.Success(w, http.StatusOK, definition, nil)
	}
}

// handleDefinitionCriterionCreate adds a criterion to a definition
//
//	@Summary		Create Definition Criterion
//	@Description	adds a criterion to the end of a project's definition of done or ready, for one item type or all of
//	@Description	them. Items that aren't done get it as an unticked checklist entry. A definition has at most 50.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string									true	"the project ID"
//	@Param			criterion	body		thunderdome.DefinitionCriterionInput	true	"the criterion"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DefinitionCriterion}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/definition/criteria [post]
func (s *Service) handleDefinitionCriterionCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var input thunderdome.DefinitionCriterionInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create definition criterion", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		criterion, err := s.WorkItemDataSvc.CreateDefinitionCriterion(r.Context(), ids[0], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create definition criterion", err)
			return
		}

		web.Success(w, http.StatusOK, criterion, nil)
	}
}

// handleDefinitionCriterionUpdate changes the text of a criterion
//
//	@Summary		Update Definition Criterion
//	@Description	changes the text of a criterion, which changes the entries of the items that aren't done
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string									true	"the project ID"
//	@Param			criterionId	path		string									true	"the criterion ID"
//	@Param			criterion	body		definitionCriterionUpdateRequestBody	true	"the text"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.DefinitionCriterion}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/definition/criteria/{criterionId} [put]
func (s *Service) handleDefinitionCriterionUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "criterionId")
		if !ok {
			return
		}
		var body definitionCriterionUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		text, err := thunderdome.NormalizeItemChecklistText(body.Text)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update definition criterion", thunderdome.ErrDefinitionInvalid)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		criterion, err := s.WorkItemDataSvc.UpdateDefinitionCriterion(r.Context(), ids[0], ids[1], userID, text)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update definition criterion", err)
			return
		}

		web.Success(w, http.StatusOK, criterion, nil)
	}
}

// handleDefinitionCriterionDelete removes a criterion
//
//	@Summary		Delete Definition Criterion
//	@Description	removes a criterion, and its entries from the items that aren't done. Done items keep theirs.
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			criterionId	path		string	true	"the criterion ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/definition/criteria/{criterionId} [delete]
func (s *Service) handleDefinitionCriterionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "criterionId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DeleteDefinitionCriterion(r.Context(), ids[0], ids[1], userID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete definition criterion", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDefinitionRulesSave replaces the rules of a project's definitions
//
//	@Summary		Save Definition Rules
//	@Description	replaces what happens when an item enters a status, or a sprint, with criteria unticked: warn asks
//	@Description	to confirm, block refuses unless an administrator of the project overrides it. The override is the
//	@Description	X-Definition-Override: true header on the request that moves the item.
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			rules		body		definitionRulesRequestBody	true	"the rules"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DefinitionRule}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/definition/rules [put]
func (s *Service) handleDefinitionRulesSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body definitionRulesRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if body.Rules == nil {
			body.Rules = make([]*thunderdome.DefinitionRule, 0)
		}
		if err := thunderdome.NormalizeDefinitionRules(body.Rules); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save definition rules", err)
			return
		}

		if err := s.WorkItemDataSvc.SetDefinitionRules(r.Context(), ids[0], body.Rules); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save definition rules", err)
			return
		}

		web.Success(w, http.StatusOK, body.Rules, nil)
	}
}
