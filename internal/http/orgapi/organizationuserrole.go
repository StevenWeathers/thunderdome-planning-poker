package orgapi

import (
	"errors"
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type organizationUserRolesRequestBody struct {
	RoleIDs []string `json:"roleIds" validate:"max=20,unique,dive,uuid"`
	// PrimaryRoleID is one of RoleIDs, the first of them when empty
	PrimaryRoleID string `json:"primaryRoleId" validate:"omitempty,uuid"`
	// FillTitle gives a member without a title the name of their primary role
	FillTitle bool `json:"fillTitle"`
} //	@name	http.organizationUserRolesRequestBody

// handleGetOrganizationUserRoles gets the roles held by the members of an organization
//
//	@Summary		Get Organization Member Roles
//	@Description	get the roles held by the organization's members, each member's primary role first
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrganizationUserRole}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/user-roles [get]
func (s *Service) handleGetOrganizationUserRoles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID := r.PathValue("orgId")
		if err := validate.Var(orgID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		roles, err := s.OrganizationRoleDataSvc.OrganizationUserRoleList(r.Context(), orgID)
		if err != nil {
			s.organizationRoleFailure(w, r, "handleGetOrganizationUserRoles", err)
			return
		}

		web.Success(w, http.StatusOK, roles, nil)
	}
}

// handleOrganizationUserRolesSet replaces the roles a member of an organization holds
//
//	@Summary		Set Organization Member Roles
//	@Description	Replaces the roles held by a member of the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string								true	"the organization ID"
//	@Param			userId	path	string								true	"the member's user ID"
//	@Param			roles	body	organizationUserRolesRequestBody	true	"the roles the member holds"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/roles [put]
func (s *Service) handleOrganizationUserRolesSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID := r.PathValue("orgId")
		userID := r.PathValue("userId")
		for _, id := range []string{orgID, userID} {
			if err := validate.Var(id, "required,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		request := organizationUserRolesRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if request.PrimaryRoleID == "" && len(request.RoleIDs) > 0 {
			request.PrimaryRoleID = request.RoleIDs[0]
		}
		if request.PrimaryRoleID != "" && !slices.Contains(request.RoleIDs, request.PrimaryRoleID) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrganizationRoleInvalid.Error()))
			return
		}

		err := s.OrganizationRoleDataSvc.OrganizationUserRoleSet(
			r.Context(), requestActorID(r), orgID, userID, request.RoleIDs, request.PrimaryRoleID, request.FillTitle)
		if errors.Is(err, thunderdome.ErrOrganizationMemberNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		}
		if err != nil {
			s.organizationRoleFailure(w, r, "handleOrganizationUserRolesSet", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
