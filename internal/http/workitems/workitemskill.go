package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// handleGetProjectItemSkills gets the skills a project's work items can need
//
//	@Summary		Get Project Item Skills
//	@Description	get the skills of the organization's catalog that the project's work items can be given. Not enabled
//	@Description	for projects without an organization, or with profiles off
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemSkillCatalog}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-skills [get]
func (s *Service) handleGetProjectItemSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		catalog, err := s.WorkItemDataSvc.GetProjectItemSkillCatalog(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get item skills", err)
			return
		}

		web.Success(w, http.StatusOK, catalog, nil)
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
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemSkillHolder}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/skill-holders [get]
func (s *Service) handleGetItemSkillHolders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		holders, err := s.WorkItemDataSvc.GetItemSkillHolders(r.Context(), ids[0], ids[1], web.SessionUserID(r),
			access.IsGlobalAdmin(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get item skill holders", err)
			return
		}

		web.Success(w, http.StatusOK, holders, nil)
	}
}

// handleGetProjectSprintSkillGaps gets the skills a sprint's unfinished work needs that are thinly held
//
//	@Summary		Get Project Sprint Skill Gaps
//	@Description	get the skills needed by the sprint's unfinished items that nobody, only learners or one person has,
//	@Description	counted in the sprint's team, or among everyone assignable for a sprint of the whole project. Not enabled for projects
//	@Description	without an organization, with profiles off, or for those outside the organization
//	@Tags			sprint
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			sprintId	path		string	true	"the sprint ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SkillGaps}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sprints/{sprintId}/skill-gaps [get]
func (s *Service) handleGetProjectSprintSkillGaps() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "sprintId")
		if !ok {
			return
		}

		gaps, err := s.WorkItemDataSvc.GetSprintSkillGaps(r.Context(), ids[0], ids[1], web.SessionUserID(r),
			access.IsGlobalAdmin(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get sprint skill gaps", err)
			return
		}

		web.Success(w, http.StatusOK, gaps, nil)
	}
}

// handleGetProjectReleaseSkillGaps gets the skills a release's unfinished work needs that are thinly held
//
//	@Summary		Get Project Release Skill Gaps
//	@Description	get the skills needed by the release's unfinished items that nobody, only learners or one person has,
//	@Description	counted among everyone the items can be assigned to. Not enabled for projects
//	@Description	without an organization, with profiles off, or for those outside the organization
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.SkillGaps}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/skill-gaps [get]
func (s *Service) handleGetProjectReleaseSkillGaps() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}

		gaps, err := s.WorkItemDataSvc.GetReleaseSkillGaps(r.Context(), ids[0], ids[1], web.SessionUserID(r),
			access.IsGlobalAdmin(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get release skill gaps", err)
			return
		}

		web.Success(w, http.StatusOK, gaps, nil)
	}
}
