package http

import (
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// requestIsGlobalAdmin is whether the user making the request administers the instance
func requestIsGlobalAdmin(r *http.Request) bool {
	userType, _ := r.Context().Value(contextKeyUserType).(string)
	return userType == thunderdome.AdminUserType
}

func (s *Service) organizationTreeFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("organization_id", r.PathValue("orgId")),
		zap.String("department_id", r.PathValue("departmentId")), zap.String("team_id", r.PathValue("teamId")))
	s.Failure(w, r, http.StatusInternalServerError, err)
}

// handleGetOrganizationTree gets one branch of the org chart
//
//	@Summary		Get Org Chart Branch
//	@Description	get a page of one branch of the org chart: its top, the people without a reporting link, or the
//	@Description	reports of a person. Departments and teams show their own people and the line above them.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			parent	query	string	false	"a person's ID, or unassigned, the top of the chart when empty"
//	@Param			offset	query	int		false	"how many people of the branch to skip"
//	@Success		200		object	standardJsonResponse{data=thunderdome.OrganizationTreeBranch}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/tree [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/tree [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/tree [get]
func (s *Service) handleGetOrganizationTree() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.directoryScope(w, r)
		if !ok {
			return
		}
		parent := r.URL.Query().Get("parent")
		if parent != "" && parent != thunderdome.OrganizationTreeUnassigned {
			if err := validate.Var(parent, "uuid"); err != nil {
				s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
				return
			}
		}
		offset := 0
		if value := r.URL.Query().Get("offset"); value != "" {
			var err error
			if offset, err = strconv.Atoi(value); err != nil || offset < 0 {
				s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_OFFSET"))
				return
			}
		}

		branch, err := s.DirectoryDataSvc.OrganizationTreeBranch(
			r.Context(), scope, requestActorID(r), requestIsGlobalAdmin(r), parent, offset)
		if err != nil {
			s.organizationTreeFailure(w, r, "handleGetOrganizationTree", err)
			return
		}

		s.Success(w, r, http.StatusOK, branch, nil)
	}
}

// handleGetOrganizationTreePath gets the way from the top of the org chart to a person
//
//	@Summary		Get Org Chart Path
//	@Description	get the IDs from the top of the org chart down to a person, empty when they aren't in it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	query	string	true	"the person to find"
//	@Success		200		object	standardJsonResponse{data=[]string}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/tree/path [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/tree/path [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/tree/path [get]
func (s *Service) handleGetOrganizationTreePath() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.directoryScope(w, r)
		if !ok {
			return
		}
		userID := r.URL.Query().Get("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		path, err := s.DirectoryDataSvc.OrganizationTreePath(
			r.Context(), scope, requestActorID(r), requestIsGlobalAdmin(r), userID)
		if err != nil {
			s.organizationTreeFailure(w, r, "handleGetOrganizationTreePath", err)
			return
		}

		s.Success(w, r, http.StatusOK, path, nil)
	}
}
