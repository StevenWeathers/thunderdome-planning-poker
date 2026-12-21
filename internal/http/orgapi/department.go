package orgapi

import (
	"encoding/json"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type departmentResponse struct {
	Organization     *thunderdome.Organization `json:"organization"`
	Department       *thunderdome.Department   `json:"department"`
	OrganizationRole string                    `json:"organizationRole"`
	DepartmentRole   string                    `json:"departmentRole"`
} //	@name	http.departmentResponse

type departmentTeamResponse struct {
	Organization     *thunderdome.Organization `json:"organization"`
	Department       *thunderdome.Department   `json:"department"`
	Team             *thunderdome.Team         `json:"team"`
	OrganizationRole string                    `json:"organizationRole"`
	DepartmentRole   string                    `json:"departmentRole"`
	TeamRole         string                    `json:"teamRole"`
} //	@name	http.departmentTeamResponse

// handleGetOrganizationDepartments gets a list of departments associated to the organization
//
//	@Summary		Get Departments
//	@Description	get list of organizations departments, non organization admins only get departments they are a member of
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID to get departments for"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Department}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments [get]
func (s *Service) handleGetOrganizationDepartments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		var departments []*thunderdome.Department
		if ctx.Value(web.ContextKeyOrgRole).(string) == thunderdome.AdminUserType {
			departments = s.OrganizationDataSvc.OrganizationDepartmentList(ctx, orgID, limit, offset)
		} else {
			sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
			departments = s.OrganizationDataSvc.OrganizationDepartmentListByUser(ctx, orgID, sessionUserID, limit, offset)
		}

		web.Success(w, http.StatusOK, departments, nil)
	}
}

// handleGetDepartmentByUser gets a department with user role
//
//	@Summary		Get Department
//	@Description	Gets an organization department with users role
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID to get"
//	@Success		200				object	http.standardJsonResponse{data=departmentResponse}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId} [get]
func (s *Service) handleGetDepartmentByUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		orgRole := ctx.Value(web.ContextKeyOrgRole).(string)
		departmentRole := ctx.Value(web.ContextKeyDepartmentRole).(string)
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		organization, err := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleGetDepartmentByUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("organization_role", orgRole), zap.String("department_role", departmentRole))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		department, err := s.OrganizationDataSvc.DepartmentGetByID(ctx, departmentID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleGetDepartmentByUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("organization_role", orgRole), zap.String("department_role", departmentRole))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		result := &departmentResponse{
			Organization:     organization,
			Department:       department,
			OrganizationRole: orgRole,
			DepartmentRole:   departmentRole,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleCreateDepartment handles creating an organization department
//
//	@Summary		Create Department
//	@Description	Create an organization department
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string					true	"the organization ID to create department for"
//	@Param			department	body	teamCreateRequestBody	true	"new department object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Department}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments [post]
func (s *Service) handleCreateDepartment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}

		var team = teamCreateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &team)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		color, colorErr := thunderdome.NormalizeEntityColor(team.Color)
		if colorErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, colorErr.Error()))
			return
		}

		newDepartment, err := s.OrganizationDataSvc.DepartmentCreate(r.Context(), orgID, team.Name, color)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCreateDepartment error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_name", team.Name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newDepartment, nil)
	}
}

// handleDepartmentUpdate handles updating an organization department
//
//	@Summary		Update Department
//	@Description	Update an organization department
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string					true	"the organization ID"
//	@Param			deptId		path	string					true	"the department ID"
//	@Param			department	body	teamCreateRequestBody	true	"updated department object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.Department}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId} [put]
func (s *Service) handleDepartmentUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		deptID := r.PathValue("departmentId")
		didErr := validate.Var(deptID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		var team = teamCreateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &team)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		color, colorErr := thunderdome.NormalizeEntityColor(team.Color)
		if colorErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, colorErr.Error()))
			return
		}

		newDepartment, err := s.OrganizationDataSvc.DepartmentUpdate(r.Context(), deptID, team.Name, color)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentUpdate error", zap.Error(err),
				zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID),
				zap.String("department_id", deptID),
				zap.String("department_name", team.Name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newDepartment, nil)
	}
}

// handleGetDepartmentTeams gets a list of teams associated to the department
//
//	@Summary		Get Department Teams
//	@Description	Gets a list of organization department teams, non organization or department admins only get teams they are a member of
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID to get teams for"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.Team}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams [get]
func (s *Service) handleGetDepartmentTeams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		var teams []*thunderdome.Team
		if ctx.Value(web.ContextKeyOrgRole).(string) == thunderdome.AdminUserType ||
			ctx.Value(web.ContextKeyDepartmentRole).(string) == thunderdome.AdminUserType {
			teams = s.OrganizationDataSvc.DepartmentTeamList(ctx, departmentID, limit, offset)
		} else {
			sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
			teams = s.OrganizationDataSvc.DepartmentTeamListByUser(ctx, departmentID, sessionUserID, limit, offset)
		}

		web.Success(w, http.StatusOK, teams, nil)
	}
}

// handleGetDepartmentUsers gets a list of users associated to the department
//
//	@Summary		Get Department Users
//	@Description	Get a list of organization department users
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.DepartmentUser}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users [get]
func (s *Service) handleGetDepartmentUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		users := s.OrganizationDataSvc.DepartmentUserList(ctx, departmentID, limit, offset)

		web.Success(w, http.StatusOK, users, nil)
	}
}

// handleCreateDepartmentTeam handles creating an department team
//
//	@Summary		Create Department Team
//	@Description	Create a department team
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string					true	"the organization ID"
//	@Param			departmentId	path	string					true	"the department ID"
//	@Param			team			body	teamCreateRequestBody	true	"new team object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Team}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams [post]
func (s *Service) handleCreateDepartmentTeam() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		var team = teamCreateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &team)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		color, colorErr := thunderdome.NormalizeEntityColor(team.Color)
		if colorErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, colorErr.Error()))
			return
		}

		newTeam, err := s.OrganizationDataSvc.DepartmentTeamCreate(ctx, departmentID, team.Name, color)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleCreateDepartmentTeam error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_name", team.Name))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, newTeam, nil)
	}
}

// handleDepartmentAddUser handles adding user to an organization department
//
//	@Summary		Add Department User
//	@Description	Add a department User
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string				true	"the organization ID"
//	@Param			departmentId	path	string				true	"the department ID"
//	@Param			user			body	addUserRequestBody	true	"new department user object"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users [post]
func (s *Service) handleDepartmentAddUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		var u = addUserRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, err := s.OrganizationDataSvc.DepartmentAddUser(ctx, departmentID, u.UserID, u.Role)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentAddUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("user_id", u.UserID), zap.String("user_role", u.Role))
			failure.Reporter{Logger: s.Logger}.Member(w, r, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDepartmentUpdateUser handles updating an organization department user
//
//	@Summary		Update Department User
//	@Description	Update a department User
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string						true	"the organization ID"
//	@Param			departmentId	path	string						true	"the department ID"
//	@Param			userId			path	string						true	"the user ID"
//	@Param			user			body	teamUpdateUserRequestBody	true	"department user object"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users/{userId} [put]
func (s *Service) handleDepartmentUpdateUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		userID := r.PathValue("userId")
		uidErr := validate.Var(userID, "required,uuid")
		if uidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, uidErr.Error()))
			return
		}

		var u = teamUpdateUserRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		u.trim()
		if inputErr := validate.Struct(u); inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		_, err := s.OrganizationDataSvc.DepartmentUpdateUser(ctx, departmentID, userID, u.Role, u.Title, u.Notes)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentUpdateUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("user_id", userID), zap.String("user_role", u.Role))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDepartmentRemoveUser handles removing user from a department (and department teams)
//
//	@Summary		Remove Department User
//	@Description	Remove a department User
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Param			userId			path	string	true	"the user ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/users/{userId} [delete]
func (s *Service) handleDepartmentRemoveUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		userID := r.PathValue("userId")
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if !s.scimAllows(w, r, func(g SCIMGuard) error {
			return g.RefuseDepartmentRemove(ctx, orgID, departmentID, userID)
		}) {
			return
		}

		err := s.OrganizationDataSvc.DepartmentRemoveUser(ctx, departmentID, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentRemoveUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.DisconnectFormerTeamMembers(ctx)
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDepartmentTeamAddUser handles adding user to a team so long as they are in the department
//
//	@Summary		Add Department Team User
//	@Description	Add a User to Department Team
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string				true	"the organization ID"
//	@Param			departmentId	path	string				true	"the department ID"
//	@Param			teamId			path	string				true	"the team ID"
//	@Param			user			body	addUserRequestBody	true	"new team user object"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/users [post]
func (s *Service) handleDepartmentTeamAddUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		tidErr := validate.Var(teamID, "required,uuid")
		if tidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, tidErr.Error()))
			return
		}

		var u = addUserRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		_, departmentRole, roleErr := s.OrganizationDataSvc.DepartmentUserRole(ctx, u.UserID, orgID, departmentID)
		if departmentRole == "" || roleErr != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentTeamAddUser error", zap.Error(roleErr), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_id", teamID), zap.String("user_id", u.UserID))
			web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EUNAUTHORIZED, "DEPARTMENT_USER_REQUIRED"))
			return
		}

		_, err := s.TeamDataSvc.TeamAddUser(ctx, teamID, u.UserID, u.Role)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentTeamAddUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_id", teamID), zap.String("user_id", u.UserID))
			failure.Reporter{Logger: s.Logger}.Member(w, r, err)
			return
		}
		s.notifyAddedToTeam(ctx, teamID, u.UserID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDepartmentTeamByUser gets a team with users roles
//
//	@Summary		Get Department Team
//	@Description	Get a department team with users role
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			departmentId	path	string	true	"the department ID"
//	@Param			teamId			path	string	true	"the team ID"
//	@Success		200				object	http.standardJsonResponse{data=departmentTeamResponse}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId} [get]
func (s *Service) handleDepartmentTeamByUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		teamUserRoles := ctx.Value(web.ContextKeyUserTeamRoles).(*thunderdome.UserTeamRoleInfo)
		var emptyRole = ""
		orgRole := teamUserRoles.OrganizationRole
		if orgRole == nil {
			orgRole = &emptyRole
		}
		departmentRole := teamUserRoles.DepartmentRole
		if departmentRole == nil {
			departmentRole = &emptyRole
		}
		teamRole := teamUserRoles.TeamRole
		if teamRole == nil {
			teamRole = &emptyRole
		}

		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		teamID := r.PathValue("teamId")
		tidErr := validate.Var(teamID, "required,uuid")
		if tidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, tidErr.Error()))
			return
		}

		organization, err := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentTeamByUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		department, err := s.OrganizationDataSvc.DepartmentGetByID(ctx, departmentID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentTeamByUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		team, err := s.TeamDataSvc.TeamGetByID(ctx, teamID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDepartmentTeamByUser error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID),
				zap.String("team_id", teamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		result := &departmentTeamResponse{
			Organization:     organization,
			Department:       department,
			Team:             team,
			OrganizationRole: *orgRole,
			DepartmentRole:   *departmentRole,
			TeamRole:         *teamRole,
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleDeleteDepartment handles deleting a department
//
//	@Summary		Delete Department
//	@Description	Delete a Department
//	@Tags			organization
//	@Produce		json
//	@Param			departmentId	path	string	true	"the department ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Success		403				object	http.standardJsonResponse{}
//	@Success		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId} [delete]
func (s *Service) handleDeleteDepartment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		idErr := validate.Var(departmentID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.OrganizationDataSvc.DepartmentDelete(ctx, departmentID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDeleteDepartment error", zap.Error(err), zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID), zap.String("department_id", departmentID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.DisconnectFormerTeamMembers(ctx)
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetDepartmentUserInvites gets a list of user invites associated to the department
//
//	@Summary		Get Department User Invites
//	@Description	Get a list of user invites associated to the department
//	@Tags			organization
//	@Produce		json
//	@Param			organizationId	path	string	true	"the org ID"
//	@Param			departmentId	path	string	true	"the dept ID"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.DepartmentUserInvite}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/invites [get]
func (s *Service) handleGetDepartmentUserInvites() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		deptID := r.PathValue("departmentId")
		didErr := validate.Var(deptID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		invites, err := s.OrganizationDataSvc.DepartmentGetUserInvites(ctx, deptID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetDepartmentUserInvites error", zap.Error(err), zap.String("department_id", deptID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, invites, nil)
	}
}

// handleDeleteDepartmentUserInvite handles deleting user invite from an department
//
//	@Summary		Delete Department User Invite
//	@Description	Delete user invite from department
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"organization id"
//	@Param			departmentId	path	string	true	"the dept ID"
//	@Param			inviteId		path	string	true	"invite id"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/invites/{inviteId} [delete]
func (s *Service) handleDeleteDepartmentUserInvite() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		deptID := r.PathValue("departmentId")
		didErr := validate.Var(deptID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}
		inviteID := r.PathValue("inviteId")
		idErr := validate.Var(inviteID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.OrganizationDataSvc.DepartmentDeleteUserInvite(ctx, deptID, inviteID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleDeleteDepartmentUserInvite error", zap.Error(err),
				zap.String("invite_id", inviteID),
				zap.String("session_user_id", sessionUserID),
				zap.String("organization_id", orgID),
				zap.String("department_id", deptID),
			)
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDepartmentInviteUser handles inviting user to an organization department
//
//	@Summary		Invite Department User
//	@Description	Invite a department User
//	@Description	An email that fails to send is queued to be tried again.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path		string						true	"the organization ID"
//	@Param			departmentId	path		string						true	"the department ID"
//	@Param			user			body		TeamInviteUserRequestBody	true	"new department user object"
//	@Success		200				{object}	http.standardJsonResponse{meta=UserAddMeta}
//	@Failure		500				object		http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/departments/{departmentId}/invites [post]
func (s *Service) handleDepartmentInviteUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		orgID := r.PathValue("orgId")
		oidErr := validate.Var(orgID, "required,uuid")
		if oidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, oidErr.Error()))
			return
		}
		departmentID := r.PathValue("departmentId")
		didErr := validate.Var(departmentID, "required,uuid")
		if didErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, didErr.Error()))
			return
		}

		var u = TeamInviteUserRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		userEmail, addressErr := s.InviteEmail(ctx, u.Email)
		if addressErr != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentInviteUser error", zap.Error(addressErr))
			web.Failure(w, http.StatusInternalServerError, addressErr)
			return
		}

		inviteID, inviteErr := s.OrganizationDataSvc.DepartmentInviteUser(ctx, departmentID, userEmail, u.Role)
		if inviteErr != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentInviteUser error", zap.Error(inviteErr),
				zap.String("organization_id", orgID),
				zap.String("department_id", departmentID),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_email", userEmail),
			)
			failure.Reporter{Logger: s.Logger}.Member(w, r, inviteErr)
			return
		}

		org, orgErr := s.OrganizationDataSvc.OrganizationGetByID(ctx, orgID)
		if orgErr != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentInviteUser error", zap.Error(orgErr),
				zap.String("organization_id", orgID),
				zap.String("department_id", departmentID),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_email", userEmail),
			)
			web.Failure(w, http.StatusInternalServerError, orgErr)
			return
		}
		dept, deptErr := s.OrganizationDataSvc.DepartmentGetByID(ctx, departmentID)
		if deptErr != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentInviteUser error", zap.Error(orgErr),
				zap.String("organization_id", orgID),
				zap.String("department_id", departmentID),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_email", userEmail),
			)
			web.Failure(w, http.StatusInternalServerError, orgErr)
			return
		}
		queued, emailErr := s.SendInviteEmail(ctx, thunderdome.InviteKindDepartment, inviteID, func(code string) error {
			return s.Email.SendDepartmentInvite(org.Name, dept.Name, userEmail, code)
		})
		if emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleDepartmentInviteUser error", zap.Error(emailErr),
				zap.String("organization_id", orgID),
				zap.String("department_id", departmentID),
				zap.String("session_user_id", sessionUserID),
				zap.String("user_email", userEmail),
			)
			web.Failure(w, http.StatusInternalServerError, emailErr)
			return
		}
		web.Success(w, http.StatusOK, nil, UserAddMeta{Invited: true, Added: false, EmailQueued: queued})
	}
}
