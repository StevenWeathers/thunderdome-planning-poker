package orgapi

import (
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type organizationStructureRequestBody struct {
	Enabled *bool `json:"enabled" validate:"required"`
	// TreeAdminsOnly is left as it is when not given
	TreeAdminsOnly *bool `json:"treeAdminsOnly"`
} //	@name	http.organizationStructureRequestBody

type organizationReportingRequestBody struct {
	UserIDs []string `json:"userIds" validate:"required,min=1,max=200,unique,dive,uuid"`
	LeadID  string   `json:"leadId" validate:"required,uuid"`
	// RoleID is a role the lead holds, whose kind makes the link a reporting or a support one
	RoleID string `json:"roleId" validate:"required,uuid"`
	// Primary makes a reporting link the primary one, the first is primary either way
	Primary bool `json:"primary"`
} //	@name	http.organizationReportingRequestBody

// requestActorID gets the user making the request
func requestActorID(r *http.Request) string {
	id, _ := r.Context().Value(web.ContextKeyUserID).(string)
	return id
}

// OrgStructureEnabled refuses requests about roles and reporting lines while the organization has them switched off
func (s *Service) OrgStructureEnabled(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := s.OrganizationRoleDataSvc.OrganizationStructureSettings(r.Context(), r.PathValue("orgId"))
		if err != nil {
			s.organizationRoleFailure(w, r, "OrgStructureEnabled", err)
			return
		}
		if !settings.Enabled {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrOrganizationStructureDisabled.Error()))
			return
		}

		h(w, r)
	}
}

func (s *Service) organizationReportingFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrOrganizationReportingSelf),
		errors.Is(err, thunderdome.ErrOrganizationReviewHistorySelf),
		errors.Is(err, thunderdome.ErrOrganizationLeadWithoutRole),
		errors.Is(err, thunderdome.ErrOrganizationNotInDepartment):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationReportingLoop),
		errors.Is(err, thunderdome.ErrOrganizationReportingExists),
		errors.Is(err, thunderdome.ErrOrganizationPrimaryOutsideDepartment):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationReportingNotFound),
		errors.Is(err, thunderdome.ErrOrganizationMemberNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.organizationRoleFailure(w, r, action, err)
	}
}

// handleGetOrganizationStructure gets whether an organization uses roles and reporting lines
//
//	@Summary		Get Organization Structure Setting
//	@Description	get whether the organization uses roles and reporting lines
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationStructureSettings}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/structure [get]
func (s *Service) handleGetOrganizationStructure() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		settings, err := s.OrganizationRoleDataSvc.OrganizationStructureSettings(r.Context(), ids[0])
		if err != nil {
			s.organizationRoleFailure(w, r, "handleGetOrganizationStructure", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleSetOrganizationStructure switches an organization's roles and reporting lines on or off
//
//	@Summary		Set Organization Structure Setting
//	@Description	Switches the organization's roles and reporting lines on or off, keeping what was recorded
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string								true	"the organization ID"
//	@Param			settings	body	organizationStructureRequestBody	true	"whether they are used"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.OrganizationStructureSettings}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/structure [put]
func (s *Service) handleSetOrganizationStructure() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := organizationStructureRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		settings, err := s.OrganizationRoleDataSvc.OrganizationStructureSettings(r.Context(), ids[0])
		if err != nil {
			s.organizationRoleFailure(w, r, "handleSetOrganizationStructure", err)
			return
		}
		settings.Enabled = *request.Enabled
		if request.TreeAdminsOnly != nil {
			settings.TreeAdminsOnly = *request.TreeAdminsOnly
		}
		if err := s.OrganizationRoleDataSvc.OrganizationStructureSet(r.Context(), requestActorID(r), ids[0], *settings); err != nil {
			s.organizationRoleFailure(w, r, "handleSetOrganizationStructure", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleGetOrganizationReporting gets the reporting and support links of an organization
//
//	@Summary		Get Organization Reporting Links
//	@Description	get who reports to, or is supported by, whom
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrganizationReportingLink}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links [get]
func (s *Service) handleGetOrganizationReporting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		links, err := s.OrganizationRoleDataSvc.OrganizationReportingList(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.organizationReportingFailure(w, r, "handleGetOrganizationReporting", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleOrganizationReportingAdd sets who one or more members report to
//
//	@Summary		Add Organization Reporting Links
//	@Description	Links members to a lead under a role the lead holds, all of them or none
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string								true	"the organization ID"
//	@Param			link	body	organizationReportingRequestBody	true	"who reports to whom"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links [post]
func (s *Service) handleOrganizationReportingAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := organizationReportingRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if request.Primary && !s.scimAllows(w, r, func(g SCIMGuard) error {
			return g.RefusePrimaryLead(r.Context(), ids[0], request.UserIDs, request.LeadID)
		}) {
			return
		}
		err := s.OrganizationRoleDataSvc.OrganizationReportingAdd(r.Context(), requestActorID(r), ids[0],
			request.UserIDs, request.LeadID, request.RoleID, request.Primary, departmentScope(r)...)
		if err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingAdd", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrganizationReportingPrimary makes a reporting link the member's primary one
//
//	@Summary		Set Primary Reporting Link
//	@Description	Makes a reporting link the member's primary one
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			linkId	path	string	true	"the link ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/{linkId}/primary [put]
func (s *Service) handleOrganizationReportingPrimary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "linkId")
		if !ok {
			return
		}
		if !s.scimAllows(w, r, func(g SCIMGuard) error { return g.RefuseLinkPrimary(r.Context(), ids[0], ids[1]) }) {
			return
		}
		if err := s.OrganizationRoleDataSvc.OrganizationReportingSetPrimary(r.Context(), requestActorID(r), ids[0], ids[1], departmentScope(r)...); err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingPrimary", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrganizationReportingEnd ends a reporting or support link
//
//	@Summary		End Organization Reporting Link
//	@Description	Ends a link, which stays in the history
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			linkId	path	string	true	"the link ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/{linkId} [delete]
func (s *Service) handleOrganizationReportingEnd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "linkId")
		if !ok {
			return
		}
		if !s.scimAllows(w, r, func(g SCIMGuard) error { return g.RefuseLinkEnd(r.Context(), ids[0], ids[1]) }) {
			return
		}
		if err := s.OrganizationRoleDataSvc.OrganizationReportingEnd(r.Context(), requestActorID(r), ids[0], ids[1], departmentScope(r)...); err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingEnd", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizationStructureLog gets the changes to roles and reporting lines the user may see
//
//	@Summary		Get Organization Structure Log
//	@Description	get the changes to roles and reporting lines: all for organization admins, those about their
//	@Description	department's people for department admins, and none for others
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrganizationStructureLogEntry}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/structure-log [get]
func (s *Service) handleGetOrganizationStructureLog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		role, _ := r.Context().Value(web.ContextKeyOrgRole).(string)
		entries, err := s.OrganizationRoleDataSvc.OrganizationStructureLog(r.Context(), ids[0], requestActorID(r),
			role == thunderdome.AdminUserType)
		if err != nil {
			s.organizationReportingFailure(w, r, "handleGetOrganizationStructureLog", err)
			return
		}

		web.Success(w, http.StatusOK, entries, nil)
	}
}

// handleOrganizationReportingReviewHistory set review history access
//
//	@Summary		Set Review History Access
//	@Description	lets the lead of a reporting line read the reviews of cycles set up before it, and with DELETE stops it. Organization admins only.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			linkId	path		string	true	"the link ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/reporting-links/{linkId}/review-history [put]
//	@Router			/organizations/{orgId}/reporting-links/{linkId}/review-history [delete]
func (s *Service) handleOrganizationReportingReviewHistory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "linkId")
		if !ok {
			return
		}

		if err := s.OrganizationRoleDataSvc.OrganizationReportingSetReviewHistory(r.Context(), requestActorID(r), ids[0], ids[1], r.Method == http.MethodPut); err != nil {
			s.organizationReportingFailure(w, r, "handleOrganizationReportingReviewHistory", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
