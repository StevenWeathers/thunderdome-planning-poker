package http

import "net/http"

// handleGetProjectItemSkills gets the skills a project's work items can need
//
//	@Summary		Get Project Item Skills
//	@Description	get the skills of the organization's catalog that the project's work items can be given. Not enabled
//	@Description	for projects without an organization, or with profiles off
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemSkillCatalog}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-skills [get]
func (s *Service) handleGetProjectItemSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		catalog, err := s.WorkItemDataSvc.GetProjectItemSkillCatalog(r.Context(), ids[0])
		if err != nil {
			s.workItemFailure(w, r, "get item skills", err)
			return
		}

		s.Success(w, r, http.StatusOK, catalog, nil)
	}
}

// handleGetItemSkillHolders gets who has the skills a work item needs
//
//	@Summary		Get Work Item Skill Holders
//	@Description	get what those who can be, or are, assigned to the item share about the skills it needs. Only members
//	@Description	of the organization see them, others get an empty list
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.ItemSkillHolder}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/skill-holders [get]
func (s *Service) handleGetItemSkillHolders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		holders, err := s.WorkItemDataSvc.GetItemSkillHolders(r.Context(), ids[0], ids[1], requestActorID(r),
			requestIsGlobalAdmin(r))
		if err != nil {
			s.workItemFailure(w, r, "get item skill holders", err)
			return
		}

		s.Success(w, r, http.StatusOK, holders, nil)
	}
}
