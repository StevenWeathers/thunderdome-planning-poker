package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// itemTemplateInput reads and validates a template from a request
func (s *Service) itemTemplateInput(w http.ResponseWriter, r *http.Request) (thunderdome.ItemTemplateInput, bool) {
	var input thunderdome.ItemTemplateInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	for _, id := range []string{input.TypeID, input.PriorityID} {
		if err := validate.Var(id, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return input, false
		}
	}
	if err := input.Normalize(); err != nil {
		s.failures().WorkItem(w, r, "validate item template", err)
		return input, false
	}

	return input, true
}

// handleGetItemTemplates gets the item templates of a project
//
//	@Summary		Get Item Templates
//	@Description	gets what the project's new work items can start with, by name
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemTemplate}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-templates [get]
func (s *Service) handleGetItemTemplates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		templates, err := s.WorkItemDataSvc.ListItemTemplates(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list item templates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// handleItemTemplateCreate adds an item template to a project
//
//	@Summary		Create Item Template
//	@Description	adds a template that new work items of the project can start from, with a title prefix, type,
//	@Description	priority, description, labels, story points and sub-items. A project has at most 50. Project admins
//	@Description	only, and the project must be subscribed when subscriptions are on.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			template	body		thunderdome.ItemTemplateInput	true	"the template"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-templates [post]
func (s *Service) handleItemTemplateCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.itemTemplateInput(w, r)
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		template, err := s.WorkItemDataSvc.CreateItemTemplate(r.Context(), ids[0], input)
		if err != nil {
			s.failures().WorkItem(w, r, "create item template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleItemTemplateUpdate replaces an item template
//
//	@Summary		Update Item Template
//	@Description	replaces the values of an item template. Project admins only, and the project must be subscribed when
//	@Description	subscriptions are on.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			templateId	path		string							true	"the template ID"
//	@Param			template	body		thunderdome.ItemTemplateInput	true	"the template"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemTemplate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-templates/{templateId} [put]
func (s *Service) handleItemTemplateUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "templateId")
		if !ok {
			return
		}
		input, ok := s.itemTemplateInput(w, r)
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		template, err := s.WorkItemDataSvc.UpdateItemTemplate(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failures().WorkItem(w, r, "update item template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleItemTemplateDelete removes an item template
//
//	@Summary		Delete Item Template
//	@Description	removes an item template, work items made from it stay as they are. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			templateId	path		string	true	"the template ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-templates/{templateId} [delete]
func (s *Service) handleItemTemplateDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "templateId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteItemTemplate(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete item template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemFormSubmit makes a work item from an intake form
//
//	@Summary		Submit Item Form
//	@Description	makes a work item from what the person filled in on an intake form: the template gives the type, title
//	@Description	prefix and any field the form doesn't ask for, the person becomes its reporter, and it takes the first
//	@Description	status the project offers. Any member of the project may send a form, viewers included, up to 20 an
//	@Description	hour for each project. The project must be subscribed when subscriptions are on.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			templateId	path		string							true	"the form's template ID"
//	@Param			form		body		thunderdome.ItemFormSubmission	true	"what the form asked for"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		429			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-forms/{templateId} [post]
func (s *Service) handleItemFormSubmit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "templateId")
		if !ok {
			return
		}
		var submission thunderdome.ItemFormSubmission
		if !web.DecodeBody(w, r, &submission) {
			return
		}
		if err := validate.Var(submission.PriorityID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		item, err := s.WorkItemDataSvc.SubmitItemForm(r.Context(), ids[0], ids[1], userID, submission)
		if err != nil {
			s.failures().WorkItem(w, r, "submit item form", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}
