package orgapi

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // zone validation must not depend on the host having zone files
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type directoryProfileRequestBody struct {
	Skills         []string `json:"skills"`
	Timezone       string   `json:"timezone"`
	AskMeAbout     string   `json:"askMeAbout"`
	ShowTitle      bool     `json:"showTitle"`
	ShowSkills     bool     `json:"showSkills"`
	ShowTimezone   bool     `json:"showTimezone"`
	ShowAskMeAbout bool     `json:"showAskMeAbout"`
} //	@name	http.directoryProfileRequestBody

// cleanSkills trims skills, drops blanks and case insensitive duplicates, and reports a skill that is too long
// or a list that is too large
func cleanSkills(skills []string) ([]string, bool) {
	clean := make([]string, 0, len(skills))
	seen := map[string]bool{}
	for _, skill := range skills {
		skill = strings.Join(strings.Fields(skill), " ")
		if skill == "" || seen[strings.ToLower(skill)] {
			continue
		}
		if utf8.RuneCountInString(skill) > thunderdome.DirectorySkillMaxLength {
			return nil, false
		}
		seen[strings.ToLower(skill)] = true
		clean = append(clean, skill)
	}

	return clean, len(clean) <= thunderdome.DirectoryMaxSkills
}

type directoryProfileResponse struct {
	thunderdome.DirectoryProfile
	thunderdome.DirectoryProfileContext
} //	@name	http.directoryProfileResponse

// handleDirectoryProfileGet gets what the user shares in directories
//
//	@Summary		Get Directory Profile
//	@Description	Gets the user's people directory profile, what they fill in and which parts others may see
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=directoryProfileResponse}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/directory-profile [get]
func (s *Service) handleDirectoryProfileGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		profile, err := s.DirectoryDataSvc.DirectoryProfileGet(r.Context(), userID)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileGet error", zap.Error(err), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		used, err := s.DirectoryDataSvc.DirectoryProfileContext(r.Context(), userID)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileGet context error", zap.Error(err), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, directoryProfileResponse{DirectoryProfile: *profile, DirectoryProfileContext: *used}, nil)
	}
}

// handleDirectoryProfileSave saves what the user shares in directories
//
//	@Summary		Save Directory Profile
//	@Description	Saves the user's people directory profile, nothing is visible to others until its show flag is set
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string						true	"the user ID"
//	@Param			profile	body	directoryProfileRequestBody	true	"directory profile"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DirectoryProfile}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/directory-profile [put]
func (s *Service) handleDirectoryProfileSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		request := directoryProfileRequestBody{}
		if err := json.Unmarshal(body, &request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		skills, ok := cleanSkills(request.Skills)
		if !ok {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIRECTORY_SKILLS"))
			return
		}
		timezone := strings.TrimSpace(request.Timezone)
		if timezone != "" {
			// "Local" and zone files outside the IANA names would make the profile mean different things per server
			if _, err := time.LoadLocation(timezone); err != nil || timezone == "Local" ||
				len(timezone) > thunderdome.DirectoryTimezoneMaxLength {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIRECTORY_TIMEZONE"))
				return
			}
		}
		askMeAbout := strings.TrimSpace(request.AskMeAbout)
		if utf8.RuneCountInString(askMeAbout) > thunderdome.DirectoryAskMeAboutMaxLen {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIRECTORY_ASK_ME_ABOUT"))
			return
		}

		profile := &thunderdome.DirectoryProfile{
			Skills: skills, Timezone: timezone, AskMeAbout: askMeAbout,
			ShowTitle: request.ShowTitle, ShowSkills: request.ShowSkills,
			ShowTimezone: request.ShowTimezone, ShowAskMeAbout: request.ShowAskMeAbout,
		}
		if err := s.DirectoryDataSvc.DirectoryProfileSave(r.Context(), userID, profile); err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileSave error", zap.Error(err), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, profile, nil)
	}
}

// directoryScope reads the organization, department and team a directory route is under
func (s *Service) directoryScope(w http.ResponseWriter, r *http.Request) (thunderdome.DirectoryScope, bool) {
	scope := thunderdome.DirectoryScope{
		OrganizationID: r.PathValue("orgId"),
		DepartmentID:   r.PathValue("departmentId"),
		TeamID:         r.PathValue("teamId"),
	}
	for _, id := range []string{scope.OrganizationID, scope.DepartmentID, scope.TeamID} {
		if id == "" {
			continue
		}
		if err := validate.Var(id, "uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return scope, false
		}
	}

	return scope, true
}

// directoryPage reads the limit and offset of a directory listing, the most there may be when no limit is given
func directoryPage(r *http.Request, most int) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 || limit > most {
		limit = most
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	return limit, offset
}

// handleGetDirectory lists the people of a team, department or organization and what they chose to share
//
//	@Summary		Get Directory
//	@Description	Lists the members of an organization with what they chose to share, searchable by name, title and skill
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			search			query	string	false	"matches name and shared title, skills and ask me about"
//	@Param			skill			query	string	false	"matches people who share exactly this skill"
//	@Param			team			query	string	false	"matches people on this team ID"
//	@Param			department		query	string	false	"matches people in this department ID or its teams"
//	@Param			role			query	string	false	"matches people with this organization role ID"
//	@Param			user			query	string	false	"only the person with this ID"
//	@Param			level			query	string	false	"beginner, intermediate, advanced or expert: that level or higher, in skill when given"
//	@Param			mentor			query	bool	false	"matches people happy to mentor, in skill when given"
//	@Param			certification	query	string	false	"matches people with an unexpired certification of this name"
//	@Param			limit			query	int		false	"most people to return, 1000 by default and at most"
//	@Param			offset			query	int		false	"people to skip"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.DirectoryEntry}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory [get]
//	@Router			/teams/{teamId}/directory [get]
func (s *Service) handleGetDirectory() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.directoryScope(w, r)
		if !ok {
			return
		}
		query := r.URL.Query()
		filter := thunderdome.DirectoryFilter{
			ViewerID: requestActorID(r), ViewerGlobalAdmin: access.IsGlobalAdmin(r),
			Query:  strings.TrimSpace(query.Get("search")),
			Skill:  strings.TrimSpace(query.Get("skill")),
			TeamID: strings.TrimSpace(query.Get("team")),
		}
		filter.DepartmentID = strings.TrimSpace(query.Get("department"))
		filter.RoleID = strings.TrimSpace(query.Get("role"))
		person := strings.TrimSpace(query.Get("user"))
		if person != "" {
			filter.IDs = []string{person}
		}
		for _, id := range []string{filter.TeamID, filter.DepartmentID, filter.RoleID, person} {
			if id == "" {
				continue
			}
			if err := validate.Var(id, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		filter.Certification = strings.TrimSpace(query.Get("certification"))
		filter.Mentor = query.Get("mentor") == "true"
		filter.Level = slices.Index(thunderdome.MemberSkillLevels, query.Get("level"))
		filter.Limit, filter.Offset = directoryPage(r, thunderdome.DirectoryMaxEntries)
		// organization skills can have longer names than account ones
		if filter.Level < 0 || utf8.RuneCountInString(filter.Query) > thunderdome.DirectorySearchMaxLength ||
			utf8.RuneCountInString(filter.Skill) > thunderdome.OrganizationSkillNameMaxLength ||
			utf8.RuneCountInString(filter.Certification) > thunderdome.CredentialNameMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIRECTORY_SEARCH"))
			return
		}

		entries, total, err := s.DirectoryDataSvc.DirectoryPage(r.Context(), scope, filter)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleGetDirectory error", zap.Error(err),
				zap.String("organization_id", scope.OrganizationID),
				zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, entries, &web.Pagination{Count: total, Limit: filter.Limit, Offset: filter.Offset})
	}
}

// handleGetDirectorySkills lists the skills members of a team, department or organization share
//
//	@Summary		Get Directory Skills
//	@Description	Lists the skills members of an organization chose to share, with how many share each
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			search	query	string	false	"matches the skill name"
//	@Param			limit	query	int		false	"most skills to return, 200 by default and at most"
//	@Param			offset	query	int		false	"skills to skip"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.DirectorySkill}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/skills [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/skills [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/skills [get]
//	@Router			/teams/{teamId}/directory/skills [get]
func (s *Service) handleGetDirectorySkills() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.directoryScope(w, r)
		if !ok {
			return
		}

		filter := thunderdome.DirectorySkillFilter{Query: strings.TrimSpace(r.URL.Query().Get("search"))}
		filter.Limit, filter.Offset = directoryPage(r, thunderdome.DirectoryMaxSkillResults)
		if utf8.RuneCountInString(filter.Query) > thunderdome.DirectorySearchMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_DIRECTORY_SEARCH"))
			return
		}

		skills, total, err := s.DirectoryDataSvc.DirectorySkills(r.Context(), scope, filter)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleGetDirectorySkills error", zap.Error(err),
				zap.String("organization_id", scope.OrganizationID),
				zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, skills, &web.Pagination{Count: total, Limit: filter.Limit, Offset: filter.Offset})
	}
}

// handleGetDirectoryFilters lists what a directory can be filtered by
//
//	@Summary		Get Directory Filters
//	@Description	Lists the teams, departments and organization roles a directory can be filtered by
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.DirectoryFilterOptions}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/directory/filters [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/directory/filters [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/directory/filters [get]
//	@Router			/teams/{teamId}/directory/filters [get]
func (s *Service) handleGetDirectoryFilters() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.directoryScope(w, r)
		if !ok {
			return
		}

		options, err := s.DirectoryDataSvc.DirectoryFilterOptions(r.Context(), scope, requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleGetDirectoryFilters error", zap.Error(err),
				zap.String("organization_id", scope.OrganizationID),
				zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, options, nil)
	}
}
