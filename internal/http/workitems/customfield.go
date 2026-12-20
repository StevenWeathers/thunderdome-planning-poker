package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetOrganizationCustomFields lists an organization's custom fields
//
//	@Summary		Get Organization Custom Fields
//	@Description	lists the custom fields an organization adds to the work items of its projects
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.CustomField}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/custom-fields [get]
func (s *Service) handleGetOrganizationCustomFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}

		fields, err := s.WorkItemDataSvc.ListOrganizationCustomFields(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list organization custom fields", err)
			return
		}

		web.Success(w, http.StatusOK, fields, nil)
	}
}

// handleOrganizationCustomFieldCreate adds a custom field to an organization
//
//	@Summary		Create Organization Custom Field
//	@Description	adds a text, number, date, select or checkbox field to the work items of an organization's projects.
//	@Description	A select field offers up to 50 choices, and an organization may define up to 50 fields.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string							true	"the organization ID"
//	@Param			field	body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		201		{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/custom-fields [post]
func (s *Service) handleOrganizationCustomFieldCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.CreateOrganizationCustomField(r.Context(), ids[0], body)
		if err != nil {
			s.failures().WorkItem(w, r, "create organization custom field", err)
			return
		}

		web.Success(w, http.StatusCreated, field, nil)
	}
}

// handleOrganizationCustomFieldUpdate changes an organization's custom field
//
//	@Summary		Update Organization Custom Field
//	@Description	changes the name, choices and place of a custom field. Its type stays as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string							true	"the organization ID"
//	@Param			fieldId	path		string							true	"the field ID"
//	@Param			field	body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/custom-fields/{fieldId} [put]
func (s *Service) handleOrganizationCustomFieldUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "fieldId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.UpdateOrganizationCustomField(r.Context(), ids[0], ids[1], body)
		if err != nil {
			s.failures().WorkItem(w, r, "update organization custom field", err)
			return
		}

		web.Success(w, http.StatusOK, field, nil)
	}
}

// handleOrganizationCustomFieldDelete removes an organization's custom field
//
//	@Summary		Delete Organization Custom Field
//	@Description	removes a custom field from the organization's work items. The values they hold for it are left unread.
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			fieldId	path		string	true	"the field ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/custom-fields/{fieldId} [delete]
func (s *Service) handleOrganizationCustomFieldDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "fieldId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteOrganizationCustomField(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete organization custom field", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectCustomFields lists the custom fields a project's work items have
//
//	@Summary		Get Project Custom Fields
//	@Description	lists the custom fields of the organization a project belongs to, none when it belongs to none or,
//	@Description	where subscriptions are required, has no subscription
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.CustomField}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/custom-fields [get]
func (s *Service) handleGetProjectCustomFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		fields, err := s.WorkItemDataSvc.GetProjectCustomFields(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get project custom fields", err)
			return
		}

		web.Success(w, http.StatusOK, fields, nil)
	}
}

// handleItemCustomFieldsSet changes the values of a work item's custom fields
//
//	@Summary		Set Item Custom Fields
//	@Description	changes the values of a work item's custom fields, by field ID. A null value or an empty one clears a
//	@Description	field, and fields left out are kept. Returns all the values the item holds. An archived item can't be
//	@Description	changed.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			itemId		path		string								true	"the item ID"
//	@Param			values		body		thunderdome.CustomFieldValuesInput	true	"the values"
//	@Success		200			{object}	http.standardJsonResponse{data=map[string]interface{}}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/custom-fields [put]
func (s *Service) handleItemCustomFieldsSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		var body thunderdome.CustomFieldValuesInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		values, err := s.WorkItemDataSvc.SetItemCustomFields(r.Context(), ids[0], ids[1], userID, body.Values)
		if err != nil {
			s.failures().WorkItem(w, r, "set item custom fields", err)
			return
		}

		web.Success(w, http.StatusOK, values, nil)
	}
}

// handleGetTeamCustomFields lists the custom fields of a team that isn't in an organization
//
//	@Summary		Get Team Custom Fields
//	@Description	lists the custom fields a team outside an organization adds to the work items of its projects. A team
//	@Description	of an organization has none, it uses the organization's.
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.CustomField}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/custom-fields [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/custom-fields [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/custom-fields [get]
func (s *Service) handleGetTeamCustomFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}

		fields, err := s.WorkItemDataSvc.ListTeamCustomFields(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list team custom fields", err)
			return
		}

		web.Success(w, http.StatusOK, fields, nil)
	}
}

// handleTeamCustomFieldCreate adds a custom field to a team
//
//	@Summary		Create Team Custom Field
//	@Description	adds a text, number, date, select or checkbox field to the work items of the projects of a team that
//	@Description	isn't in an organization. A select field offers up to 50 choices, and a team may define up to 50 fields.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string							true	"the team ID"
//	@Param			field	body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		201		{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/custom-fields [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/custom-fields [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/custom-fields [post]
func (s *Service) handleTeamCustomFieldCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.CreateTeamCustomField(r.Context(), ids[0], body)
		if err != nil {
			s.failures().WorkItem(w, r, "create team custom field", err)
			return
		}

		web.Success(w, http.StatusCreated, field, nil)
	}
}

// handleTeamCustomFieldUpdate changes a team's custom field
//
//	@Summary		Update Team Custom Field
//	@Description	changes the name, choices and place of a custom field. Its type stays as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			teamId	path		string							true	"the team ID"
//	@Param			fieldId	path		string							true	"the field ID"
//	@Param			field	body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/custom-fields/{fieldId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/custom-fields/{fieldId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/custom-fields/{fieldId} [put]
func (s *Service) handleTeamCustomFieldUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "fieldId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.UpdateTeamCustomField(r.Context(), ids[0], ids[1], body)
		if err != nil {
			s.failures().WorkItem(w, r, "update team custom field", err)
			return
		}

		web.Success(w, http.StatusOK, field, nil)
	}
}

// handleTeamCustomFieldDelete removes a team's custom field
//
//	@Summary		Delete Team Custom Field
//	@Description	removes a custom field from the team's work items. The values they hold for it are left unread.
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Param			fieldId	path		string	true	"the field ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/custom-fields/{fieldId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/custom-fields/{fieldId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/custom-fields/{fieldId} [delete]
func (s *Service) handleTeamCustomFieldDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "teamId", "fieldId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteTeamCustomField(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete team custom field", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectCustomFieldCreate adds a custom field to a project
//
//	@Summary		Create Project Custom Field
//	@Description	adds a text, number, date, select or checkbox field to the work items of one project, besides those of
//	@Description	its organization or team. It can be limited to some item types. A project may define up to 50 fields, and
//	@Description	not one named like a field it has from its organization or team.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			field		body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		201			{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/custom-fields [post]
func (s *Service) handleProjectCustomFieldCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.CreateProjectCustomField(r.Context(), ids[0], body)
		if err != nil {
			s.failures().WorkItem(w, r, "create project custom field", err)
			return
		}

		web.Success(w, http.StatusCreated, field, nil)
	}
}

// handleProjectCustomFieldUpdate changes a project's own custom field
//
//	@Summary		Update Project Custom Field
//	@Description	changes the name, choices, place and item types of a custom field the project defined. Its type stays
//	@Description	as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			fieldId		path		string							true	"the field ID"
//	@Param			field		body		thunderdome.CustomFieldInput	true	"the field"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CustomField}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/custom-fields/{fieldId} [put]
func (s *Service) handleProjectCustomFieldUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "fieldId")
		if !ok {
			return
		}
		var body thunderdome.CustomFieldInput
		if !web.DecodeBody(w, r, &body) {
			return
		}

		field, err := s.WorkItemDataSvc.UpdateProjectCustomField(r.Context(), ids[0], ids[1], body)
		if err != nil {
			s.failures().WorkItem(w, r, "update project custom field", err)
			return
		}

		web.Success(w, http.StatusOK, field, nil)
	}
}

// handleProjectCustomFieldDelete removes a project's own custom field
//
//	@Summary		Delete Project Custom Field
//	@Description	removes a custom field the project defined. The values items hold for it are left unread.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			fieldId		path		string	true	"the field ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/custom-fields/{fieldId} [delete]
func (s *Service) handleProjectCustomFieldDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "fieldId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteProjectCustomField(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete project custom field", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
