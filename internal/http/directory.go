package http

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata" // zone validation must not depend on the host having zone files
	"unicode/utf8"

	"go.uber.org/zap"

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
}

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
}

// handleDirectoryProfileGet gets what the user shares in directories
//
//	@Summary		Get Directory Profile
//	@Description	Gets the user's people directory profile, what they fill in and which parts others may see
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	standardJsonResponse{data=directoryProfileResponse}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/directory-profile [get]
func (s *Service) handleDirectoryProfileGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		profile, err := s.DirectoryDataSvc.DirectoryProfileGet(r.Context(), userID)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileGet error", zap.Error(err), zap.String("user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		used, err := s.DirectoryDataSvc.DirectoryProfileContext(r.Context(), userID)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileGet context error", zap.Error(err), zap.String("user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, directoryProfileResponse{DirectoryProfile: *profile, DirectoryProfileContext: *used}, nil)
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
//	@Success		200		object	standardJsonResponse{data=thunderdome.DirectoryProfile}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/directory-profile [put]
func (s *Service) handleDirectoryProfileSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		request := directoryProfileRequestBody{}
		if err := json.Unmarshal(body, &request); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		skills, ok := cleanSkills(request.Skills)
		if !ok {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_DIRECTORY_SKILLS"))
			return
		}
		timezone := strings.TrimSpace(request.Timezone)
		if timezone != "" {
			// "Local" and zone files outside the IANA names would make the profile mean different things per server
			if _, err := time.LoadLocation(timezone); err != nil || timezone == "Local" ||
				len(timezone) > thunderdome.DirectoryTimezoneMaxLength {
				s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_DIRECTORY_TIMEZONE"))
				return
			}
		}
		askMeAbout := strings.TrimSpace(request.AskMeAbout)
		if utf8.RuneCountInString(askMeAbout) > thunderdome.DirectoryAskMeAboutMaxLen {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_DIRECTORY_ASK_ME_ABOUT"))
			return
		}

		profile := &thunderdome.DirectoryProfile{
			Skills: skills, Timezone: timezone, AskMeAbout: askMeAbout,
			ShowTitle: request.ShowTitle, ShowSkills: request.ShowSkills,
			ShowTimezone: request.ShowTimezone, ShowAskMeAbout: request.ShowAskMeAbout,
		}
		if err := s.DirectoryDataSvc.DirectoryProfileSave(r.Context(), userID, profile); err != nil {
			s.Logger.Ctx(r.Context()).Error("handleDirectoryProfileSave error", zap.Error(err), zap.String("user_id", userID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, profile, nil)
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
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return scope, false
		}
	}

	return scope, true
}

// handleGetDirectory lists the people of a team, department or organization and what they chose to share
//
//	@Summary		Get Directory
//	@Description	Lists the members of an organization with what they chose to share, searchable by name, title and skill
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			search	query	string	false	"matches name and shared title, skills and ask me about"
//	@Param			skill	query	string	false	"matches people who share exactly this skill"
//	@Param			team	query	string	false	"matches people on this team ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.DirectoryEntry}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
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
			ViewerID: requestActorID(r), ViewerGlobalAdmin: requestIsGlobalAdmin(r),
			Query:  strings.TrimSpace(query.Get("search")),
			Skill:  strings.TrimSpace(query.Get("skill")),
			TeamID: strings.TrimSpace(query.Get("team")),
		}
		if filter.TeamID != "" {
			if err := validate.Var(filter.TeamID, "uuid"); err != nil {
				s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
				return
			}
		}
		if utf8.RuneCountInString(filter.Query) > thunderdome.DirectorySearchMaxLength ||
			utf8.RuneCountInString(filter.Skill) > thunderdome.DirectorySkillMaxLength {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_DIRECTORY_SEARCH"))
			return
		}

		entries, err := s.DirectoryDataSvc.DirectoryList(r.Context(), scope, filter)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleGetDirectory error", zap.Error(err),
				zap.String("organization_id", scope.OrganizationID),
				zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, entries, nil)
	}
}

// handleGetDirectorySkills lists the skills members of a team, department or organization share
//
//	@Summary		Get Directory Skills
//	@Description	Lists the skills members of an organization chose to share, with how many share each
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.DirectorySkill}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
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

		skills, err := s.DirectoryDataSvc.DirectorySkills(r.Context(), scope)
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("handleGetDirectorySkills error", zap.Error(err),
				zap.String("organization_id", scope.OrganizationID),
				zap.String("department_id", scope.DepartmentID), zap.String("team_id", scope.TeamID))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, skills, nil)
	}
}
