package orgapi

import (
	"io"
	"net/http"
	"strconv"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgcsv"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// skillMatrixRequest reads the scope and the narrowing of a matrix, responding with the failure when it can't
func (s *Service) skillMatrixRequest(w http.ResponseWriter, r *http.Request) (thunderdome.DirectoryScope, thunderdome.SkillMatrixFilter, bool) {
	filter := thunderdome.SkillMatrixFilter{}
	scope, ok := s.directoryScope(w, r)
	if !ok {
		return scope, filter, false
	}
	query := r.URL.Query()
	// an empty category is that of the skills without one
	if query.Has("category") {
		category := query.Get("category")
		if utf8.RuneCountInString(category) > thunderdome.OrganizationSkillCategoryMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_CATEGORY"))
			return scope, filter, false
		}
		filter.Category = &category
	}
	filter.Focus = query.Get("focus")
	if filter.Focus != "" && filter.Focus != thunderdome.SkillMatrixSingle && filter.Focus != thunderdome.SkillMatrixWanted {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_FOCUS"))
		return scope, filter, false
	}

	return scope, filter, true
}

func (s *Service) skillMatrixFailure(w http.ResponseWriter, r *http.Request, action string, scope thunderdome.DirectoryScope, err error) {
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("organization_id", scope.OrganizationID),
		zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
	web.Failure(w, http.StatusInternalServerError, err)
}

// handleGetSkillMatrix gets people against the skills they share
//
//	@Summary		Get Skills Matrix
//	@Description	a page of the members of an organization, department or team against the skills they share, with
//	@Description	how many have and want to learn each. Members who hide their skills are left out altogether.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			category	query	string	false	"only skills of this category, empty for those without one"
//	@Param			focus		query	string	false	"only skills one person has, or many want to learn"	Enums(single, wanted)
//	@Param			limit		query	int		false	"most people to return, 50 by default and at most"
//	@Param			offset		query	int		false	"people to skip"
//	@Param			skillLimit	query	int		false	"most skills to return, 20 by default and at most"
//	@Param			skillOffset	query	int		false	"skills to skip"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SkillMatrix}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/matrix [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/matrix [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/matrix [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/matrix [get]
func (s *Service) handleGetSkillMatrix() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, filter, ok := s.skillMatrixRequest(w, r)
		if !ok {
			return
		}
		filter.PeopleLimit, filter.PeopleOffset = directoryPage(r, thunderdome.SkillMatrixMaxPeople)
		filter.SkillLimit, filter.SkillOffset = matrixSkillPage(r)

		matrix, err := s.DirectoryDataSvc.DirectorySkillMatrix(r.Context(), scope, filter)
		if err != nil {
			s.skillMatrixFailure(w, r, "handleGetSkillMatrix", scope, err)
			return
		}

		matrix.CanExport = access.IsGlobalAdmin(r)
		if !matrix.CanExport {
			// without the role the matrix is still theirs to see
			role, err := s.OrganizationDataSvc.OrganizationUserRole(r.Context(), requestActorID(r), scope.OrganizationID)
			matrix.CanExport = err == nil && role == thunderdome.AdminUserType
		}

		web.Success(w, http.StatusOK, matrix, nil)
	}
}

// matrixSkillPage reads which skills of a matrix are asked for
func matrixSkillPage(r *http.Request) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("skillLimit"))
	if err != nil || limit <= 0 || limit > thunderdome.SkillMatrixMaxSkills {
		limit = thunderdome.SkillMatrixMaxSkills
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("skillOffset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	return limit, offset
}

// handleExportSkillMatrix exports the whole matrix as a CSV file
//
//	@Summary		Export Skills Matrix
//	@Description	everyone and every skill of the matrix that the filter leaves, for organization admins. Members who
//	@Description	hide their skills are left out.
//	@Tags			organization
//	@Produce		text/csv
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			category	query	string	false	"only skills of this category, empty for those without one"
//	@Param			focus		query	string	false	"only skills one person has, or many want to learn"	Enums(single, wanted)
//	@Success		200			{file}	file
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/matrix/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/matrix/export [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/matrix/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/directory/matrix/export [get]
func (s *Service) handleExportSkillMatrix() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, filter, ok := s.skillMatrixRequest(w, r)
		if !ok {
			return
		}
		matrix, err := s.DirectoryDataSvc.DirectorySkillMatrix(r.Context(), scope, filter)
		if err != nil {
			s.skillMatrixFailure(w, r, "handleExportSkillMatrix", scope, err)
			return
		}

		s.csvFile(w, r, "skills-matrix.csv", func(file io.Writer) error { return orgcsv.WriteSkillMatrix(file, matrix) })
	}
}
