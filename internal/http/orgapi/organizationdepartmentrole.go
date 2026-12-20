package orgapi

import (
	"errors"
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type departmentUserRolesRequestBody struct {
	RoleIDs []string `json:"roleIds" validate:"max=20,unique,dive,uuid"`
} //	@name	http.departmentUserRolesRequestBody

// departmentScope limits a change to the department of the route, when it has one
func departmentScope(r *http.Request) []string {
	if id := r.PathValue("departmentId"); id != "" {
		return []string{id}
	}

	return nil
}

// handleGetDepartmentRoles gets the roles a department uses
//
//	@Summary		Get Department Roles
//	@Description	get the organization's roles and the department's own
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.OrganizationRole}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/roles [get]
func (s *Service) handleGetDepartmentRoles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "departmentId")
		if !ok {
			return
		}
		roles, err := s.OrganizationRoleDataSvc.OrganizationRoleList(r.Context(), ids[0],
			thunderdome.OrganizationRoleFilter{DepartmentID: ids[1]})
		if err != nil {
			s.organizationRoleFailure(w, r, "handleGetDepartmentRoles", err)
			return
		}

		web.Success(w, http.StatusOK, roles, nil)
	}
}

// handleDepartmentRoleCreate adds a role to a department
//
//	@Summary		Create Department Role
//	@Description	Adds a role only the department uses. Only an organization admin's review settings are kept.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string						true	"the organization ID"
//	@Param			departmentId	path	string						true	"the department ID"
//	@Param			role			body	organizationRoleRequestBody	true	"new role object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.OrganizationRole}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/roles [post]
func (s *Service) handleDepartmentRoleCreate() http.HandlerFunc {
	return s.saveOrganizationRole(false)
}

// handleDepartmentRoleUpdate changes a department role
//
//	@Summary		Update Department Role
//	@Description	Changes a role of the department. Only an organization admin's review settings are kept.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string						true	"the organization ID"
//	@Param			departmentId	path	string						true	"the department ID"
//	@Param			roleId			path	string						true	"the role ID"
//	@Param			role			body	organizationRoleRequestBody	true	"updated role object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.OrganizationRole}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/roles/{roleId} [put]
func (s *Service) handleDepartmentRoleUpdate() http.HandlerFunc {
	return s.saveOrganizationRole(true)
}

// handleDepartmentRoleDelete removes a department role
//
//	@Summary		Delete Department Role
//	@Description	Removes a role of the department, its members get the replacement role when one is given
//	@Tags			organization
//	@Produce		json
//	@Param			orgId				path	string	true	"the organization ID"
//	@Param			departmentId		path	string	true	"the department ID"
//	@Param			roleId				path	string	true	"the role ID"
//	@Param			replacementRoleId	query	string	false	"another role of the department given to the members instead"
//	@Success		200					object	http.standardJsonResponse{}
//	@Failure		404					object	http.standardJsonResponse{}
//	@Failure		500					object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/roles/{roleId} [delete]
func (s *Service) handleDepartmentRoleDelete() http.HandlerFunc {
	return s.handleOrganizationRoleDelete()
}

// handleOrganizationRoleMerge adds an organization role in place of department roles with its name
//
//	@Summary		Merge Department Roles
//	@Description	Adds an organization role that takes the place of the department roles with its name
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string						true	"the organization ID"
//	@Param			preview	query	bool						false	"report who would gain review access without saving"
//	@Param			role	body	organizationRoleRequestBody	true	"the organization role"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationRoleMergeResult}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles/merge [post]
func (s *Service) handleOrganizationRoleMerge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		role := &thunderdome.OrganizationRole{OrganizationID: ids[0]}
		if !s.roleRequest(w, r, role) {
			return
		}
		result, err := s.OrganizationRoleDataSvc.OrganizationRoleMerge(
			r.Context(), requestActorID(r), role, r.URL.Query().Get("preview") == "true")
		if err != nil {
			s.organizationRoleFailure(w, r, "handleOrganizationRoleMerge", err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleGetDepartmentUserRoles gets the roles held by the members of a department
//
//	@Summary		Get Department Member Roles
//	@Description	get the roles held by the department's members
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.OrganizationUserRole}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/user-roles [get]
func (s *Service) handleGetDepartmentUserRoles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "departmentId")
		if !ok {
			return
		}
		roles, err := s.OrganizationRoleDataSvc.OrganizationUserRoleList(r.Context(), ids[0], ids[1])
		if err != nil {
			s.organizationRoleFailure(w, r, "handleGetDepartmentUserRoles", err)
			return
		}

		web.Success(w, http.StatusOK, roles, nil)
	}
}

// handleDepartmentUserRolesSet replaces the department's own roles a member holds
//
//	@Summary		Set Department Member Roles
//	@Description	Replaces the department's own roles a member of it holds, their organization roles stay
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string							true	"the organization ID"
//	@Param			departmentId	path	string							true	"the department ID"
//	@Param			userId			path	string							true	"the member's user ID"
//	@Param			roles			body	departmentUserRolesRequestBody	true	"the department roles the member holds"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users/{userId}/roles [put]
func (s *Service) handleDepartmentUserRolesSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "departmentId", "userId")
		if !ok {
			return
		}
		request := departmentUserRolesRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		err := s.OrganizationRoleDataSvc.DepartmentUserRoleSet(r.Context(), requestActorID(r), ids[0], ids[1], ids[2], request.RoleIDs)
		if errors.Is(err, thunderdome.ErrOrganizationMemberNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		}
		if err != nil {
			s.organizationRoleFailure(w, r, "handleDepartmentUserRolesSet", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetDepartmentReporting gets the links under a department's roles
//
//	@Summary		Get Department Reporting Links
//	@Description	get who reports to, or is supported by, whom under the department's roles
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.OrganizationReportingLink}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/reporting-links [get]
func (s *Service) handleGetDepartmentReporting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "departmentId")
		if !ok {
			return
		}
		roles, err := s.OrganizationRoleDataSvc.OrganizationRoleList(r.Context(), ids[0],
			thunderdome.OrganizationRoleFilter{DepartmentID: ids[1]})
		if err != nil {
			s.organizationReportingFailure(w, r, "handleGetDepartmentReporting", err)
			return
		}
		links, err := s.OrganizationRoleDataSvc.OrganizationReportingList(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.organizationReportingFailure(w, r, "handleGetDepartmentReporting", err)
			return
		}
		links = slices.DeleteFunc(links, func(l *thunderdome.OrganizationReportingLink) bool {
			return !slices.ContainsFunc(roles, func(role *thunderdome.OrganizationRole) bool {
				return role.ID == l.RoleID && role.DepartmentID == ids[1]
			})
		})

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleDepartmentReportingAdd links department members under a department role
//
//	@Summary		Add Department Reporting Links
//	@Description	Links department members to a lead under a department role the lead holds
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string								true	"the organization ID"
//	@Param			departmentId	path	string								true	"the department ID"
//	@Param			link			body	organizationReportingRequestBody	true	"who reports to whom"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/reporting-links [post]
func (s *Service) handleDepartmentReportingAdd() http.HandlerFunc {
	return s.handleOrganizationReportingAdd()
}

// handleDepartmentReportingPrimary makes a department link the member's primary one
//
//	@Summary		Set Department Primary Reporting Link
//	@Description	Makes a link under a department role primary, unless the primary one was set outside the department
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Param			linkId			path	string	true	"the link ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId}/primary [put]
func (s *Service) handleDepartmentReportingPrimary() http.HandlerFunc {
	return s.handleOrganizationReportingPrimary()
}

// handleDepartmentReportingEnd ends a link under a department role
//
//	@Summary		End Department Reporting Link
//	@Description	Ends a link under a department role
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Param			linkId			path	string	true	"the link ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/reporting-links/{linkId} [delete]
func (s *Service) handleDepartmentReportingEnd() http.HandlerFunc {
	return s.handleOrganizationReportingEnd()
}
