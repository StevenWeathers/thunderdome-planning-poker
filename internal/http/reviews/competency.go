package reviews

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type competencyRequestBody struct {
	Name        string   `json:"name" validate:"required"`
	Description string   `json:"description"`
	Levels      []string `json:"levels" validate:"required,min=1,max=10"`
	// Skills are left as they are when left out
	Skills *[]competencySkillRequest `json:"skills" validate:"omitempty,max=10,dive"`
} //	@name	http.competencyRequestBody

type competencySkillRequest struct {
	SkillID string `json:"skillId" validate:"required,uuid"`
	Level   string `json:"level" validate:"omitempty,oneof=beginner intermediate advanced expert"`
} //	@name	http.competencySkillRequest

type competencyExpectationRequest struct {
	CompetencyID string `json:"competencyId" validate:"required,uuid"`
	Level        int    `json:"level" validate:"min=1,max=10"`
} //	@name	http.competencyExpectationRequest

type competencyExpectationsRequestBody struct {
	Expected []competencyExpectationRequest `json:"expected" validate:"max=100,unique=CompetencyID,dive"`
} //	@name	http.competencyExpectationsRequestBody

// registerCompetencyRoutes adds the routes of the competency library. The data service decides who reads it, and which
// roles a department reaches.
func (s *Service) registerCompetencyRoutes(router *http.ServeMux, prefix string) {
	member := func(h http.HandlerFunc) http.HandlerFunc {
		return s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h))
	}
	org := prefix + "/api/organizations/{orgId}"

	router.Handle("GET "+prefix+"/api/competency-organizations", member(s.handleGetCompetencyOrganizations()))
	router.Handle("GET "+org+"/competencies", member(s.Guard.OrgUserOnly(s.handleGetCompetencies())))
	router.Handle("POST "+org+"/competencies", member(s.Guard.OrgAdminOnly(s.handleSaveCompetency())))
	router.Handle("PUT "+org+"/competencies/{competencyId}", member(s.Guard.OrgAdminOnly(s.handleSaveCompetency())))
	router.Handle("DELETE "+org+"/competencies/{competencyId}", member(s.Guard.OrgAdminOnly(s.handleDeleteCompetency())))
	router.Handle("PUT "+org+"/roles/{roleId}/competencies",
		member(s.Guard.OrgAdminOnly(s.OrgStructureEnabled(s.handleSetRoleCompetencies()))))
	router.Handle("PUT "+org+"/departments/{departmentId}/roles/{roleId}/competencies",
		member(s.Guard.DepartmentAdminOnly(s.OrgStructureEnabled(s.handleSetRoleCompetencies()))))
} //	@name	http.competencyExpectationsRequestBody

// competencyLibrary answers with the organization's library as the person sees it
func (s *Service) competencyLibrary(w http.ResponseWriter, r *http.Request, orgID string) {
	library, err := s.CompetencyDataSvc.Library(r.Context(), web.SessionUserID(r), orgID)
	if err != nil {
		s.failures().WorkItem(w, r, "get competencies", err)
		return
	}

	web.Success(w, http.StatusOK, library, nil)
}

// handleGetCompetencyOrganizations lists where competencies can be read
//
//	@Summary		Get Competency Organizations
//	@Description	the organizations whose competencies the person can read
//	@Tags			competency
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.CompetencyOrganization}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/competency-organizations [get]
func (s *Service) handleGetCompetencyOrganizations() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := s.CompetencyDataSvc.Organizations(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.failures().WorkItem(w, r, "list competency organizations", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetCompetencies gets the library
//
//	@Summary		Get Competencies
//	@Description	the organization's competencies with their levels, and the level each role expects
//	@Tags			competency
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CompetencyLibrary}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/competencies [get]
func (s *Service) handleGetCompetencies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		s.competencyLibrary(w, r, ids[0])
	}
}

// handleSaveCompetency adds a competency, or changes it when the route names one
//
//	@Summary		Save Competency
//	@Description	add or change a competency and the description of each of its levels, organization admins only
//	@Tags			competency
//	@Produce		json
//	@Param			orgId			path		string					true	"the organization ID"
//	@Param			competencyId	path		string					true	"the competency ID"
//	@Param			competency		body		competencyRequestBody	true	"competency"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.CompetencyLibrary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/competencies [post]
//	@Router			/organizations/{orgId}/competencies/{competencyId} [put]
func (s *Service) handleSaveCompetency() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		names := []string{"orgId"}
		if r.PathValue("competencyId") != "" {
			names = append(names, "competencyId")
		}
		ids, ok := web.PathIDs(w, r, names...)
		if !ok {
			return
		}
		var body competencyRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		input := thunderdome.CompetencyInput{Name: body.Name, Description: body.Description, Levels: body.Levels}
		if body.Skills != nil {
			skills := make([]thunderdome.CompetencySkillInput, 0, len(*body.Skills))
			for _, skill := range *body.Skills {
				skills = append(skills, thunderdome.CompetencySkillInput{SkillID: skill.SkillID, Level: skill.Level})
			}
			input.Skills = &skills
		}
		if err := input.Normalize(); err != nil {
			s.failures().WorkItem(w, r, "validate competency", err)
			return
		}
		competencyID := ""
		if len(ids) > 1 {
			competencyID = ids[1]
		}
		if err := s.CompetencyDataSvc.Save(r.Context(), web.SessionUserID(r), ids[0], competencyID, input); err != nil {
			s.failures().WorkItem(w, r, "save competency", err)
			return
		}
		s.competencyLibrary(w, r, ids[0])
	}
}

// handleDeleteCompetency removes a competency
//
//	@Summary		Delete Competency
//	@Description	remove a competency and what roles expected of it, organization admins only
//	@Tags			competency
//	@Produce		json
//	@Param			orgId			path		string	true	"the organization ID"
//	@Param			competencyId	path		string	true	"the competency ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.CompetencyLibrary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/competencies/{competencyId} [delete]
func (s *Service) handleDeleteCompetency() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "competencyId")
		if !ok {
			return
		}
		if err := s.CompetencyDataSvc.Delete(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete competency", err)
			return
		}
		s.competencyLibrary(w, r, ids[0])
	}
}

// handleSetRoleCompetencies replaces what a role expects
//
//	@Summary		Set Role Competencies
//	@Description	replace the levels a role expects. Organization admins reach any role, department admins their own department's.
//	@Tags			competency
//	@Produce		json
//	@Param			orgId			path		string								true	"the organization ID"
//	@Param			departmentId	path		string								true	"the department ID"
//	@Param			roleId			path		string								true	"the role ID"
//	@Param			expected		body		competencyExpectationsRequestBody	true	"expected levels"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.CompetencyLibrary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles/{roleId}/competencies [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roles/{roleId}/competencies [put]
func (s *Service) handleSetRoleCompetencies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		names := []string{"orgId", "roleId"}
		if r.PathValue("departmentId") != "" {
			names = append(names, "departmentId")
		}
		ids, ok := web.PathIDs(w, r, names...)
		if !ok {
			return
		}
		var body competencyExpectationsRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		expected := make([]thunderdome.CompetencyExpectation, 0, len(body.Expected))
		for _, e := range body.Expected {
			expected = append(expected, thunderdome.CompetencyExpectation{CompetencyID: e.CompetencyID, Level: e.Level})
		}
		departmentID := ""
		if len(ids) > 2 {
			departmentID = ids[2]
		}
		if err := s.CompetencyDataSvc.SetExpected(r.Context(), web.SessionUserID(r), ids[0], departmentID, ids[1],
			expected); err != nil {
			s.failures().WorkItem(w, r, "set role competencies", err)
			return
		}
		s.competencyLibrary(w, r, ids[0])
	}
}
