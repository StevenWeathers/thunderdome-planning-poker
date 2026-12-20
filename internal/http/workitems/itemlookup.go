package workitems

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type ItemLookupRequestBody struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"max=500"`
	// Color is one of the item colors, or empty for none
	Color string `json:"color"`
	// SortOrder is a status's position or a priority's level, lower comes first
	SortOrder int `json:"sortOrder" validate:"min=0,max=100000"`
	// Category is a status's: todo (the default), in_progress or done
	Category string `json:"category"`
	// NotDelivered marks a done status as closing work without delivering it, ignored for other statuses
	NotDelivered bool `json:"notDelivered"`
} //	@name	http.itemLookupRequestBody

type ItemLookupHiddenRequestBody struct {
	Hidden *bool `json:"hidden" validate:"required"`
} //	@name	http.itemLookupHiddenRequestBody

var itemLookupKinds = map[string]thunderdome.ItemLookupKind{
	"types":      thunderdome.ItemLookupType,
	"statuses":   thunderdome.ItemLookupStatus,
	"priorities": thunderdome.ItemLookupPriority,
}

// ItemScope reads the owning organization, department, team or project from the route
func (s *Service) ItemScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.ItemScope, bool) {
	var scope thunderdome.ItemScope
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}

	switch pathName {
	case "projectId":
		scope.ProjectID = ids[0]
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// itemLookupKind reads which list the route is for
func (s *Service) itemLookupKind(w http.ResponseWriter, r *http.Request) (thunderdome.ItemLookupKind, bool) {
	kind, ok := itemLookupKinds[r.PathValue("kind")]
	if !ok {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrItemLookupNotFound.Error()))
	}

	return kind, ok
}

func (s *Service) listItemLookups(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.ItemScope(w, r, pathName)
		if !ok {
			return
		}

		lookups, err := s.WorkItemDataSvc.GetItemLookups(r.Context(), scope)
		if err != nil {
			s.failures().WorkItem(w, r, "list item lookups", err)
			return
		}

		web.Success(w, http.StatusOK, lookups, nil)
	}
}

// saveItemLookup creates a custom entry, or updates it when the route includes its ID
func (s *Service) saveItemLookup(pathName string, update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.ItemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		var id string
		if update {
			ids, ok := web.PathIDs(w, r, "lookupId")
			if !ok {
				return
			}
			id = ids[0]
		}

		var body ItemLookupRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Name = strings.TrimSpace(body.Name)
		body.Description = strings.TrimSpace(body.Description)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		entry := &thunderdome.ItemLookup{
			ID: id, Name: body.Name, Description: body.Description, Color: body.Color,
			SortOrder: body.SortOrder, Category: body.Category,
			NotDelivered: body.NotDelivered,
		}
		if err := thunderdome.NormalizeItemLookup(entry); err != nil {
			s.failures().WorkItem(w, r, "save item lookup", err)
			return
		}

		var err error
		if update {
			err = s.WorkItemDataSvc.UpdateItemLookup(r.Context(), scope, kind, entry)
		} else {
			err = s.WorkItemDataSvc.CreateItemLookup(r.Context(), scope, kind, entry)
		}
		if err != nil {
			s.failures().WorkItem(w, r, "save item lookup", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

func (s *Service) deleteItemLookup(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.ItemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "lookupId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteItemLookup(r.Context(), scope, kind, ids[0]); err != nil {
			s.failures().WorkItem(w, r, "delete item lookup", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

func (s *Service) setItemLookupHidden(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.ItemScope(w, r, pathName)
		if !ok {
			return
		}
		kind, ok := s.itemLookupKind(w, r)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "lookupId")
		if !ok {
			return
		}

		var body ItemLookupHiddenRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.WorkItemDataSvc.SetItemLookupHidden(r.Context(), scope, kind, ids[0], *body.Hidden); err != nil {
			s.failures().WorkItem(w, r, "set item lookup hidden", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizationItemLookups gets an organization's item types, statuses and priorities
//
//	@Summary		Get Organization Item Lookups
//	@Description	get the item types, statuses and priorities available to an organization, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups [get]
func (s *Service) handleGetOrganizationItemLookups() http.HandlerFunc {
	return s.listItemLookups("orgId")
}

// handleOrganizationItemLookupCreate creates a custom item type, status or priority for an organization
//
//	@Summary		Create Organization Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			kind	path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry	body		ItemLookupRequestBody	true	"the new entry"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind} [post]
func (s *Service) handleOrganizationItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("orgId", false)
}

// handleOrganizationItemLookupUpdate updates a custom item type, status or priority of an organization
//
//	@Summary		Update Organization Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string					true	"the organization ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string					true	"the entry ID"
//	@Param			entry		body		ItemLookupRequestBody	true	"the entry"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleOrganizationItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("orgId", true)
}

// handleOrganizationItemLookupDelete deletes a custom item type, status or priority of an organization
//
//	@Summary		Delete Organization Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			kind		path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string	true	"the entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleOrganizationItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("orgId")
}

// handleOrganizationItemLookupHidden hides or shows an item type, status or priority for an organization
//
//	@Summary		Hide Organization Item Lookup
//	@Description	stops or resumes offering an entry in the organization and everything under it
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId		path		string						true	"the organization ID"
//	@Param			kind		path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string						true	"the entry ID"
//	@Param			hidden		body		ItemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleOrganizationItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("orgId")
}

// handleGetDepartmentItemLookups gets a department's item types, statuses and priorities
//
//	@Summary		Get Department Item Lookups
//	@Description	get the item types, statuses and priorities available to a department, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups [get]
func (s *Service) handleGetDepartmentItemLookups() http.HandlerFunc {
	return s.listItemLookups("departmentId")
}

// handleDepartmentItemLookupCreate creates a custom item type, status or priority for a department
//
//	@Summary		Create Department Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			departmentId	path		string					true	"the department ID"
//	@Param			kind			path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry			body		ItemLookupRequestBody	true	"the new entry"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind} [post]
func (s *Service) handleDepartmentItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("departmentId", false)
}

// handleDepartmentItemLookupUpdate updates a custom item type, status or priority of a department
//
//	@Summary		Update Department Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			departmentId	path		string					true	"the department ID"
//	@Param			kind			path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string					true	"the entry ID"
//	@Param			entry			body		ItemLookupRequestBody	true	"the entry"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleDepartmentItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("departmentId", true)
}

// handleDepartmentItemLookupDelete deletes a custom item type, status or priority of a department
//
//	@Summary		Delete Department Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			departmentId	path		string	true	"the department ID"
//	@Param			kind			path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string	true	"the entry ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleDepartmentItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("departmentId")
}

// handleDepartmentItemLookupHidden hides or shows an item type, status or priority for a department
//
//	@Summary		Hide Department Item Lookup
//	@Description	stops or resumes offering an entry in the department and its teams
//	@Tags			workItem
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			kind			path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId		path		string						true	"the entry ID"
//	@Param			hidden			body		ItemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleDepartmentItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("departmentId")
}

// handleGetTeamItemLookups gets a team's item types, statuses and priorities
//
//	@Summary		Get Team Item Lookups
//	@Description	get the item types, statuses and priorities available to a team, including hidden ones
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups [get]
func (s *Service) handleGetTeamItemLookups() http.HandlerFunc {
	return s.listItemLookups("teamId")
}

// handleTeamItemLookupCreate creates a custom item type, status or priority for a team
//
//	@Summary		Create Team Item Lookup
//	@Description	creates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId	path		string					true	"the team ID"
//	@Param			kind	path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry	body		ItemLookupRequestBody	true	"the new entry"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind} [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind} [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind} [post]
func (s *Service) handleTeamItemLookupCreate() http.HandlerFunc {
	return s.saveItemLookup("teamId", false)
}

// handleTeamItemLookupUpdate updates a custom item type, status or priority of a team
//
//	@Summary		Update Team Item Lookup
//	@Description	updates a custom item type, status or priority
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string					true	"the team ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string					true	"the entry ID"
//	@Param			entry		body		ItemLookupRequestBody	true	"the entry"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleTeamItemLookupUpdate() http.HandlerFunc {
	return s.saveItemLookup("teamId", true)
}

// handleTeamItemLookupDelete deletes a custom item type, status or priority of a team
//
//	@Summary		Delete Team Item Lookup
//	@Description	deletes a custom item type, status or priority that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string	true	"the team ID"
//	@Param			kind		path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string	true	"the entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleTeamItemLookupDelete() http.HandlerFunc {
	return s.deleteItemLookup("teamId")
}

// handleTeamItemLookupHidden hides or shows an item type, status or priority for a team
//
//	@Summary		Hide Team Item Lookup
//	@Description	stops or resumes offering an entry in the team's projects
//	@Tags			workItem
//	@Produce		json
//	@Param			teamId		path		string						true	"the team ID"
//	@Param			kind		path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string						true	"the entry ID"
//	@Param			hidden		body		ItemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleTeamItemLookupHidden() http.HandlerFunc {
	return s.setItemLookupHidden("teamId")
}
