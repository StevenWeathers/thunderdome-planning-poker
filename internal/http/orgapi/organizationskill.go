package orgapi

import (
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type skillRequestBody struct {
	Name     string `json:"name"`
	Category string `json:"category"`
} //	@name	http.skillRequestBody

type skillSettingsRequestBody struct {
	OpenCatalog *bool `json:"openCatalog" validate:"required"`
} //	@name	http.skillSettingsRequestBody

type skillCategoryRequestBody struct {
	From string `json:"from"`
	To   string `json:"to"`
} //	@name	http.skillCategoryRequestBody

type skillMergeRequestBody struct {
	IntoID string `json:"intoId" validate:"required,uuid"`
} //	@name	http.skillMergeRequestBody

func (s *Service) skillFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrDuplicateOrganizationSkill), errors.Is(err, thunderdome.ErrOrganizationSkillRetired),
		errors.Is(err, thunderdome.ErrOrganizationSkillLimit):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationSkillNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationSkillInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")),
			zap.String("skill_id", r.PathValue("skillId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// skillText cleans a skill or category name, which is a single line, and reports whether it is short enough
func skillText(value string, maxLength int) (string, bool) {
	value, ok := cleanProfileText(value, maxLength)

	return strings.Join(strings.Fields(value), " "), ok
}

// skillRequest reads a skill's name and category, responding with the failure when they can't be used
func (s *Service) skillRequest(w http.ResponseWriter, r *http.Request) (skillRequestBody, bool) {
	request := skillRequestBody{}
	if !s.organizationRoleRequest(w, r, &request) {
		return request, false
	}
	name, nameFits := skillText(request.Name, thunderdome.OrganizationSkillNameMaxLength)
	category, categoryFits := skillText(request.Category, thunderdome.OrganizationSkillCategoryMaxLength)
	if name == "" || !nameFits || !categoryFits {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrganizationSkillInvalid.Error()))
		return request, false
	}

	return skillRequestBody{Name: name, Category: category}, true
}

// handleGetOrganizationSkills gets the skill catalog of an organization
//
//	@Summary		Get Skill Catalog
//	@Description	get the organization's skills. Admins see all of them, members those in use and their own pending ones
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationSkillCatalog}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills [get]
func (s *Service) handleGetOrganizationSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		catalog, err := s.SkillDataSvc.OrganizationSkillCatalog(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.skillFailure(w, r, "handleGetOrganizationSkills", err)
			return
		}

		web.Success(w, http.StatusOK, catalog, nil)
	}
}

// handleCreateOrganizationSkill adds a skill to the catalog
//
//	@Summary		Add Skill
//	@Description	add a skill to the catalog. A member's skill waits for approval unless the catalog is open
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string				true	"the organization ID"
//	@Param			skill	body	skillRequestBody	true	"the skill"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationSkill}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills [post]
func (s *Service) handleCreateOrganizationSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request, ok := s.skillRequest(w, r)
		if !ok {
			return
		}
		skill := &thunderdome.OrganizationSkill{Name: request.Name, Category: request.Category}
		err := s.SkillDataSvc.OrganizationSkillCreate(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r), skill)
		if err != nil {
			s.skillFailure(w, r, "handleCreateOrganizationSkill", err)
			return
		}

		web.Success(w, http.StatusOK, skill, nil)
	}
}

// handleUpdateOrganizationSkill renames or recategorizes a skill
//
//	@Summary		Update Skill
//	@Description	rename a skill or move it to another category
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string				true	"the organization ID"
//	@Param			skillId	path	string				true	"the skill ID"
//	@Param			skill	body	skillRequestBody	true	"the skill"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId} [put]
func (s *Service) handleUpdateOrganizationSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		request, ok := s.skillRequest(w, r)
		if !ok {
			return
		}
		err := s.SkillDataSvc.OrganizationSkillUpdate(r.Context(), ids[0], ids[1], request.Name, request.Category)
		if err != nil {
			s.skillFailure(w, r, "handleUpdateOrganizationSkill", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// skillStatusHandler moves a skill from one status to another
func (s *Service) skillStatusHandler(action string, from string, to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillStatusSet(r.Context(), ids[0], ids[1], from, to); err != nil {
			s.skillFailure(w, r, action, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleApproveOrganizationSkill approves a pending skill
//
//	@Summary		Approve Skill
//	@Description	put a pending skill into use
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId}/approve [post]
func (s *Service) handleApproveOrganizationSkill() http.HandlerFunc {
	return s.skillStatusHandler("handleApproveOrganizationSkill",
		thunderdome.OrganizationSkillPending, thunderdome.OrganizationSkillActive)
}

// handleRetireOrganizationSkill retires a skill
//
//	@Summary		Retire Skill
//	@Description	stop new use of a skill, those who have it keep it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId}/retire [post]
func (s *Service) handleRetireOrganizationSkill() http.HandlerFunc {
	return s.skillStatusHandler("handleRetireOrganizationSkill",
		thunderdome.OrganizationSkillActive, thunderdome.OrganizationSkillRetired)
}

// handleRestoreOrganizationSkill restores a retired skill
//
//	@Summary		Restore Skill
//	@Description	put a retired skill back into use
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId}/restore [post]
func (s *Service) handleRestoreOrganizationSkill() http.HandlerFunc {
	return s.skillStatusHandler("handleRestoreOrganizationSkill",
		thunderdome.OrganizationSkillRetired, thunderdome.OrganizationSkillActive)
}

// handleMergeOrganizationSkill folds a skill into another
//
//	@Summary		Merge Skill
//	@Description	fold a skill into one in use
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			skillId	path	string					true	"the skill that goes away"
//	@Param			merge	body	skillMergeRequestBody	true	"the skill that takes its place"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId}/merge [post]
func (s *Service) handleMergeOrganizationSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		request := skillMergeRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillMerge(r.Context(), ids[0], ids[1], request.IntoID); err != nil {
			s.skillFailure(w, r, "handleMergeOrganizationSkill", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRejectOrganizationSkill rejects a pending skill
//
//	@Summary		Reject Skill
//	@Description	remove a pending skill and notify whoever suggested it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId} [delete]
func (s *Service) handleRejectOrganizationSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillReject(r.Context(), ids[0], requestActorID(r), ids[1]); err != nil {
			s.skillFailure(w, r, "handleRejectOrganizationSkill", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRenameSkillCategory renames a category of skills
//
//	@Summary		Rename Skill Category
//	@Description	rename a category on every skill in it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string						true	"the organization ID"
//	@Param			category	body	skillCategoryRequestBody	true	"the old and new names"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skill-categories [put]
func (s *Service) handleRenameSkillCategory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := skillCategoryRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		from, _ := skillText(request.From, thunderdome.OrganizationSkillCategoryMaxLength)
		to, fits := skillText(request.To, thunderdome.OrganizationSkillCategoryMaxLength)
		if from == "" || !fits {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrganizationSkillInvalid.Error()))
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillCategoryRename(r.Context(), ids[0], from, to); err != nil {
			s.skillFailure(w, r, "handleRenameSkillCategory", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleSetSkillSettings changes whether new skills need approval
//
//	@Summary		Set Skill Settings
//	@Description	set whether members' new skills are used without approval
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string						true	"the organization ID"
//	@Param			settings	body	skillSettingsRequestBody	true	"the settings"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skill-settings [put]
func (s *Service) handleSetSkillSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := skillSettingsRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillSettingsSave(r.Context(), ids[0], *request.OpenCatalog); err != nil {
			s.skillFailure(w, r, "handleSetSkillSettings", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAddStarterSkills adds the starter catalog
//
//	@Summary		Add Starter Skills
//	@Description	add a starter set of skills, leaving out names already in the catalog
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/starter [post]
func (s *Service) handleAddStarterSkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		if err := s.SkillDataSvc.OrganizationSkillStarterAdd(r.Context(), ids[0]); err != nil {
			s.skillFailure(w, r, "handleAddStarterSkills", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizationSkill gets one skill of the catalog
//
//	@Summary		Get Organization Skill
//	@Description	get a skill of the organization's catalog, those waiting for approval aren't found
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationSkill}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId} [get]
func (s *Service) handleGetOrganizationSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		skill, err := s.SkillDataSvc.OrganizationSkillGet(r.Context(), ids[0], ids[1])
		if err != nil {
			s.skillFailure(w, r, "handleGetOrganizationSkill", err)
			return
		}

		web.Success(w, http.StatusOK, skill, nil)
	}
}

// handleGetOrganizationSkillPeople lists who has a skill, or wants to learn it
//
//	@Summary		Get Organization Skill People
//	@Description	list the members who show they have a skill, or with learning=true those who want to learn it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			skillId		path	string	true	"the skill ID"
//	@Param			learning	query	bool	false	"those who want to learn it"
//	@Param			limit		query	int		false	"most people to return, 20 by default and 100 at most"
//	@Param			offset		query	int		false	"people to skip"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.SkillPerson}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/skills/{skillId}/people [get]
func (s *Service) handleGetOrganizationSkillPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "skillId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, 100)
		people, total, err := s.SkillDataSvc.OrganizationSkillPeople(
			r.Context(), ids[0], ids[1], r.URL.Query().Get("learning") == "true", limit, offset)
		if err != nil {
			s.skillFailure(w, r, "handleGetOrganizationSkillPeople", err)
			return
		}

		web.Success(w, http.StatusOK, people, &web.Pagination{Count: total, Limit: limit, Offset: offset})
	}
}
