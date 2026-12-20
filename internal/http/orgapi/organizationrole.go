package orgapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

type organizationRoleRequestBody struct {
	Name               string `json:"name" validate:"required,max=128"`
	Group              string `json:"group" validate:"max=64"`
	Kind               string `json:"kind" validate:"required,oneof=reporting support"`
	CanRequestFeedback bool   `json:"canRequestFeedback"`
	CanWriteReviews    bool   `json:"canWriteReviews"`
	ReviewAccess       string `json:"reviewAccess" validate:"required,oneof=none direct all"`
} //	@name	http.organizationRoleRequestBody

type organizationRoleOrderRequestBody struct {
	RoleIDs []string `json:"roleIds" validate:"required,min=1,max=200,unique,dive,uuid"`
} //	@name	http.organizationRoleOrderRequestBody

func (s *Service) organizationRoleFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrDuplicateOrganizationRole), errors.Is(err, thunderdome.ErrOrganizationRoleLimit),
		errors.Is(err, thunderdome.ErrOrganizationRoleInUse), errors.Is(err, thunderdome.ErrOrganizationRoleUsedByDepartment):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationRoleNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")),
			zap.String("role_id", r.PathValue("roleId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// organizationRoleRequest reads and validates a request body, responding with the failure when it can't be used
func (s *Service) organizationRoleRequest(w http.ResponseWriter, r *http.Request, request any) bool {
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, request)
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// handleGetOrganizationRoles gets the roles of an organization
//
//	@Summary		Get Organization Roles
//	@Description	get the positions the organization describes its members with, its departments' own roles included
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	query	string	false	"only departments this member is in"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrganizationRole}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles [get]
func (s *Service) handleGetOrganizationRoles() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID := r.PathValue("orgId")
		if err := validate.Var(orgID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID := r.URL.Query().Get("userId")
		if err := validate.Var(userID, "omitempty,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		roles, err := s.OrganizationRoleDataSvc.OrganizationRoleList(r.Context(), orgID,
			thunderdome.OrganizationRoleFilter{UserID: userID})
		if err != nil {
			s.organizationRoleFailure(w, r, "handleGetOrganizationRoles", err)
			return
		}

		web.Success(w, http.StatusOK, roles, nil)
	}
}

// roleRequest reads a role from the request, responding with the failure when it can't be used
func (s *Service) roleRequest(w http.ResponseWriter, r *http.Request, role *thunderdome.OrganizationRole) bool {
	request := organizationRoleRequestBody{}
	if !s.organizationRoleRequest(w, r, &request) {
		return false
	}
	request.Name = strings.TrimSpace(request.Name)
	request.Group = strings.TrimSpace(request.Group)
	if err := validate.Struct(request); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	role.Name = request.Name
	role.Group = request.Group
	role.Kind = request.Kind
	role.CanRequestFeedback = request.CanRequestFeedback
	role.CanWriteReviews = request.CanWriteReviews
	role.ReviewAccess = request.ReviewAccess
	if err := role.Validate(); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// saveOrganizationRole creates a role, or changes it when the route includes a role ID
func (s *Service) saveOrganizationRole(update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := &thunderdome.OrganizationRole{OrganizationID: r.PathValue("orgId")}
		if err := validate.Var(role.OrganizationID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if update {
			role.ID = r.PathValue("roleId")
			if err := validate.Var(role.ID, "required,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		// set on a department's route, whose admins can't grant review permissions
		role.DepartmentID = r.PathValue("departmentId")
		if orgRole, _ := r.Context().Value(web.ContextKeyOrgRole).(string); role.DepartmentID != "" {
			role.KeepReviewSettings = orgRole != thunderdome.AdminUserType
		}
		if !s.roleRequest(w, r, role) {
			return
		}

		var err error
		if update {
			err = s.OrganizationRoleDataSvc.OrganizationRoleUpdate(r.Context(), requestActorID(r), role)
		} else {
			err = s.OrganizationRoleDataSvc.OrganizationRoleCreate(r.Context(), requestActorID(r), role)
		}
		if err != nil {
			s.organizationRoleFailure(w, r, "saveOrganizationRole", err)
			return
		}

		web.Success(w, http.StatusOK, role, nil)
	}
}

// handleOrganizationRoleCreate adds a role to an organization
//
//	@Summary		Create Organization Role
//	@Description	Adds a role to the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string						true	"the organization ID"
//	@Param			role	body	organizationRoleRequestBody	true	"new role object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationRole}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles [post]
func (s *Service) handleOrganizationRoleCreate() http.HandlerFunc {
	return s.saveOrganizationRole(false)
}

// handleOrganizationRoleUpdate changes an organization role
//
//	@Summary		Update Organization Role
//	@Description	Changes a role of the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string						true	"the organization ID"
//	@Param			roleId	path	string						true	"the role ID"
//	@Param			role	body	organizationRoleRequestBody	true	"updated role object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationRole}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles/{roleId} [put]
func (s *Service) handleOrganizationRoleUpdate() http.HandlerFunc {
	return s.saveOrganizationRole(true)
}

// handleOrganizationRoleDelete removes an organization role
//
//	@Summary		Delete Organization Role
//	@Description	Removes a role from the organization, its members get the replacement role when one is given
//	@Tags			organization
//	@Produce		json
//	@Param			orgId				path	string	true	"the organization ID"
//	@Param			roleId				path	string	true	"the role ID"
//	@Param			replacementRoleId	query	string	false	"the role given to the members instead"
//	@Success		200					object	http.standardJsonResponse{}
//	@Failure		400					object	http.standardJsonResponse{}
//	@Failure		404					object	http.standardJsonResponse{}
//	@Failure		500					object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles/{roleId} [delete]
func (s *Service) handleOrganizationRoleDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID := r.PathValue("orgId")
		roleID := r.PathValue("roleId")
		for _, id := range []string{orgID, roleID} {
			if err := validate.Var(id, "required,uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}

		replacementID := r.URL.Query().Get("replacementRoleId")
		if replacementID != "" {
			if err := validate.Var(replacementID, "uuid"); err != nil || replacementID == roleID {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrganizationRoleInvalid.Error()))
				return
			}
		}

		if err := s.OrganizationRoleDataSvc.OrganizationRoleDelete(r.Context(), requestActorID(r), orgID, roleID, replacementID, departmentScope(r)...); err != nil {
			s.organizationRoleFailure(w, r, "handleOrganizationRoleDelete", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrganizationRoleReorder changes the order of an organization's roles
//
//	@Summary		Reorder Organization Roles
//	@Description	Puts the organization's roles in the order given
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string								true	"the organization ID"
//	@Param			order	body	organizationRoleOrderRequestBody	true	"every role ID in order"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/roles/order [put]
func (s *Service) handleOrganizationRoleReorder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID := r.PathValue("orgId")
		if err := validate.Var(orgID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		request := organizationRoleOrderRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OrganizationRoleDataSvc.OrganizationRoleReorder(r.Context(), requestActorID(r), orgID, request.RoleIDs); err != nil {
			s.organizationRoleFailure(w, r, "handleOrganizationRoleReorder", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
