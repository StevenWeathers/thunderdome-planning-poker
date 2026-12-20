package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// projectSubscribedOnly lets only a project of a subscribed owner through, where subscriptions are used. It reads the
// project ID from the route.
func (s *Service) projectSubscribedOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		h(w, r)
	}
}

// handleGetProjectItemLookups gets the types, statuses and priorities a project's admins can change
//
//	@Summary		Get Project Item Lookups
//	@Description	get the item types, statuses and priorities available to a project, including hidden ones, with those it inherited marked
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookups}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-lookups [get]
func (s *Service) handleGetProjectItemLookups() http.HandlerFunc {
	return s.projectSubscribedOnly(s.listItemLookups("projectId"))
}

// handleProjectItemLookupCreate creates a custom item type, status or priority for a project
//
//	@Summary		Create Project Item Lookup
//	@Description	creates a custom item type, status or priority that only the project offers
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			entry		body		ItemLookupRequestBody	true	"the new entry"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-lookups/{kind} [post]
func (s *Service) handleProjectItemLookupCreate() http.HandlerFunc {
	return s.projectSubscribedOnly(s.saveItemLookup("projectId", false))
}

// handleProjectItemLookupUpdate updates a custom item type, status or priority of a project
//
//	@Summary		Update Project Item Lookup
//	@Description	updates a custom item type, status or priority of the project
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			kind		path		string					true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string					true	"the entry ID"
//	@Param			entry		body		ItemLookupRequestBody	true	"the entry"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLookup}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-lookups/{kind}/{lookupId} [put]
func (s *Service) handleProjectItemLookupUpdate() http.HandlerFunc {
	return s.projectSubscribedOnly(s.saveItemLookup("projectId", true))
}

// handleProjectItemLookupDelete deletes a custom item type, status or priority of a project
//
//	@Summary		Delete Project Item Lookup
//	@Description	deletes a custom item type, status or priority of the project that no work item uses
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			kind		path		string	true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string	true	"the entry ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-lookups/{kind}/{lookupId} [delete]
func (s *Service) handleProjectItemLookupDelete() http.HandlerFunc {
	return s.projectSubscribedOnly(s.deleteItemLookup("projectId"))
}

// handleProjectItemLookupHidden hides or shows an item type, status or priority for a project
//
//	@Summary		Hide Project Item Lookup
//	@Description	stops or resumes offering an entry in the project, a project can't show what its owner hides
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			kind		path		string						true	"which list"	Enums(types, statuses, priorities)
//	@Param			lookupId	path		string						true	"the entry ID"
//	@Param			hidden		body		ItemLookupHiddenRequestBody	true	"whether to hide it"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-lookups/{kind}/{lookupId}/hidden [put]
func (s *Service) handleProjectItemLookupHidden() http.HandlerFunc {
	return s.projectSubscribedOnly(s.setItemLookupHidden("projectId"))
}

// handleProjectItemWorkflowSave sets the workflow of an item type for a project
//
//	@Summary		Save Project Item Workflow
//	@Description	replaces the project's workflow of an item type, sending none removes it so that its owner's applies
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			typeId		path		string					true	"the item type ID"
//	@Param			workflow	body		ItemWorkflowRequestBody	true	"the workflow"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemWorkflow}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-workflow/{typeId} [put]
func (s *Service) handleProjectItemWorkflowSave() http.HandlerFunc {
	return s.projectSubscribedOnly(s.saveItemWorkflow("projectId"))
}
