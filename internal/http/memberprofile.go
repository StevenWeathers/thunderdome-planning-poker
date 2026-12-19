package http

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type profileSettingsRequestBody struct {
	Enabled      bool `json:"enabled"`
	ReviewMonths int  `json:"reviewMonths" validate:"oneof=0 3 6 12"`
}

type profileStartDateRequestBody struct {
	StartDate string `json:"startDate" validate:"omitempty,datetime=2006-01-02"`
}

func (s *Service) profileFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrOrganizationMemberNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationProfilesDisabled):
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")))
		s.Failure(w, r, http.StatusInternalServerError, err)
	}
}

// orgProfilesEnabled refuses requests about profiles while the organization has them switched off
func (s *Service) orgProfilesEnabled(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := s.DirectoryDataSvc.OrganizationProfileSettings(r.Context(), r.PathValue("orgId"), requestActorID(r))
		if err == nil && !settings.Enabled {
			err = thunderdome.ErrOrganizationProfilesDisabled
		}
		if err != nil {
			s.profileFailure(w, r, "orgProfilesEnabled", err)
			return
		}

		h(w, r)
	}
}

// cleanProfileText trims text a member wrote, keeping its line breaks but no other control or reordering characters,
// and reports whether it is within the length allowed
func cleanProfileText(value string, maxLength int) (string, bool) {
	value = strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case unicode.IsControl(r),
			unicode.In(r, unicode.Bidi_Control) && r != '\u200e' && r != '\u200f':
			return -1
		}
		return r
	}, value))

	return value, utf8.RuneCountInString(value) <= maxLength
}

// handleGetProfileSettings gets how an organization uses profiles
//
//	@Summary		Get Profile Settings
//	@Description	get whether the organization uses profiles, and whether you have yet to fill yours in
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	standardJsonResponse{data=thunderdome.OrganizationProfileSettings}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/profile-settings [get]
func (s *Service) handleGetProfileSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		settings, err := s.DirectoryDataSvc.OrganizationProfileSettings(r.Context(), ids[0], requestActorID(r))
		if err != nil {
			s.profileFailure(w, r, "handleGetProfileSettings", err)
			return
		}

		s.Success(w, r, http.StatusOK, settings, nil)
	}
}

// handleSetProfileSettings changes how an organization uses profiles
//
//	@Summary		Set Profile Settings
//	@Description	switch profiles on or off, and set after how many months members are reminded to review theirs
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string						true	"the organization ID"
//	@Param			settings	body	profileSettingsRequestBody	true	"the settings"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/profile-settings [put]
func (s *Service) handleSetProfileSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := profileSettingsRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		err := s.DirectoryDataSvc.OrganizationProfileSettingsSave(r.Context(), ids[0], request.Enabled, request.ReviewMonths)
		if err != nil {
			s.profileFailure(w, r, "handleSetProfileSettings", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleGetProfileCompletion counts the members who filled their profile in
//
//	@Summary		Get Profile Completion
//	@Description	count the members who filled in their profile, without naming anyone, for organization admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	standardJsonResponse{data=thunderdome.OrganizationProfileCompletion}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/profile-completion [get]
func (s *Service) handleGetProfileCompletion() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		completion, err := s.DirectoryDataSvc.OrganizationProfileCompletion(r.Context(), ids[0])
		if err != nil {
			s.profileFailure(w, r, "handleGetProfileCompletion", err)
			return
		}

		s.Success(w, r, http.StatusOK, completion, nil)
	}
}

// handleGetMemberProfile gets a member's organization profile
//
//	@Summary		Get Member Profile
//	@Description	get a member's organization profile as you may see it, for members of the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	path	string	true	"the member's user ID"
//	@Success		200		object	standardJsonResponse{data=thunderdome.MemberProfile}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile [get]
func (s *Service) handleGetMemberProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "userId")
		if !ok {
			return
		}
		ctx := r.Context()
		orgID, userID, viewerID := ids[0], ids[1], requestActorID(r)
		profile, err := s.DirectoryDataSvc.MemberProfileGet(ctx, orgID, userID, viewerID, requestIsGlobalAdmin(r))
		if err != nil {
			s.profileFailure(w, r, "handleGetMemberProfile", err)
			return
		}

		// reporting lines follow the same rules here as everywhere else
		structure, err := s.OrganizationRoleDataSvc.OrganizationStructureSettings(ctx, orgID)
		if err != nil {
			s.profileFailure(w, r, "handleGetMemberProfile", err)
			return
		}
		if structure.Enabled {
			links, err := s.OrganizationRoleDataSvc.OrganizationReportingList(ctx, orgID, viewerID, requestIsGlobalAdmin(r))
			if err != nil {
				s.profileFailure(w, r, "handleGetMemberProfile", err)
				return
			}
			for _, l := range links {
				switch userID {
				case l.UserID:
					profile.Leads = append(profile.Leads, thunderdome.OrganizationTreeLead{
						ID: l.LeadID, Name: l.LeadName, RoleName: l.RoleName, RoleKind: l.RoleKind, IsPrimary: l.IsPrimary,
						Disabled: l.LeadDisabled,
					})
				case l.LeadID:
					profile.Reports = append(profile.Reports, thunderdome.MemberProfileReport{
						ID: l.UserID, Name: l.UserName, RoleName: l.RoleName, RoleKind: l.RoleKind, Disabled: l.UserDisabled,
					})
				}
			}
		}

		s.Success(w, r, http.StatusOK, profile, nil)
	}
}

// handleSaveMemberProfile replaces what a member writes about themselves
//
//	@Summary		Save Member Profile
//	@Description	save your own organization profile, no one else can write it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string							true	"the organization ID"
//	@Param			userId	path	string							true	"your user ID"
//	@Param			profile	body	thunderdome.MemberProfileUpdate	true	"the profile"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile [put]
func (s *Service) handleSaveMemberProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.ownProfileRequest(w, r)
		if !ok {
			return
		}
		update := thunderdome.MemberProfileUpdate{}
		if !s.organizationRoleRequest(w, r, &update) {
			return
		}
		var bioFits, askFits bool
		update.Bio, bioFits = cleanProfileText(update.Bio, thunderdome.MemberProfileBioMaxLength)
		update.AskMeAbout, askFits = cleanProfileText(update.AskMeAbout, thunderdome.MemberProfileAskMeAboutMaxLength)
		if !bioFits || !askFits {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_PROFILE_LENGTH"))
			return
		}
		if err := s.DirectoryDataSvc.MemberProfileSave(r.Context(), ids[0], ids[1], update); err != nil {
			s.profileFailure(w, r, "handleSaveMemberProfile", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// ownProfileRequest gets the organization and user IDs of a request about the requester's own profile
func (s *Service) ownProfileRequest(w http.ResponseWriter, r *http.Request) ([]string, bool) {
	ids, ok := s.pathIDs(w, r, "orgId", "userId")
	if ok && ids[1] != requestActorID(r) {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_SELF"))
		return nil, false
	}

	return ids, ok
}

// handleCopyAccountProfile fills a member's profile from their account
//
//	@Summary		Copy Account Profile
//	@Description	copy the "ask me about" of your account into your organization profile, shown or hidden as there
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	path	string	true	"your user ID"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/copy-account [post]
func (s *Service) handleCopyAccountProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.ownProfileRequest(w, r)
		if !ok {
			return
		}
		if err := s.DirectoryDataSvc.MemberProfileCopyAccount(r.Context(), ids[0], ids[1]); err != nil {
			s.profileFailure(w, r, "handleCopyAccountProfile", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleSetProfileStartDate records when a member joined
//
//	@Summary		Set Member Start Date
//	@Description	set or clear when a member joined, for organization admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string						true	"the organization ID"
//	@Param			userId		path	string						true	"the member's user ID"
//	@Param			startDate	body	profileStartDateRequestBody	true	"YYYY-MM-DD, or empty to clear"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/start-date [put]
func (s *Service) handleSetProfileStartDate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "userId")
		if !ok {
			return
		}
		request := profileStartDateRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if date, err := time.Parse(time.DateOnly, request.StartDate); err == nil && date.Year() < 1900 {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_START_DATE"))
			return
		}
		if err := s.DirectoryDataSvc.MemberProfileStartDateSet(r.Context(), ids[0], ids[1], request.StartDate); err != nil {
			s.profileFailure(w, r, "handleSetProfileStartDate", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleRemoveProfileSection clears a section of a member's profile
//
//	@Summary		Remove Member Profile Section
//	@Description	remove a member's bio or "ask me about" and tell them, for organization admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	path	string	true	"the member's user ID"
//	@Param			section	path	string	true	"the section"	Enums(bio, ask-me-about)
//	@Success		200		object	standardJsonResponse{}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/{section} [delete]
func (s *Service) handleRemoveProfileSection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "userId")
		if !ok {
			return
		}
		section := r.PathValue("section")
		if section != thunderdome.MemberProfileSectionBio && section != thunderdome.MemberProfileSectionAskMeAbout {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, "INVALID_PROFILE_SECTION"))
			return
		}
		err := s.DirectoryDataSvc.MemberProfileSectionRemove(r.Context(), ids[0], requestActorID(r), ids[1], section)
		if err != nil {
			s.profileFailure(w, r, "handleRemoveProfileSection", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleSetMemberSkill puts a skill on the requester's profile
//
//	@Summary		Set Member Skill
//	@Description	add a skill to your own organization profile by name, or change the one you have by that name. A name not
//	@Description	in the catalog is added to it, waiting for approval unless the catalog is open
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string							true	"the organization ID"
//	@Param			userId	path	string							true	"your user ID"
//	@Param			skill	body	thunderdome.MemberSkillUpdate	true	"level is empty, beginner, intermediate, advanced or expert"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		409		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/skills [post]
func (s *Service) handleSetMemberSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.ownProfileRequest(w, r)
		if !ok {
			return
		}
		update := thunderdome.MemberSkillUpdate{}
		if !s.organizationRoleRequest(w, r, &update) {
			return
		}
		name, fits := skillText(update.Name, thunderdome.OrganizationSkillNameMaxLength)
		update.Name = name
		if _, levelOK := update.LevelNumber(); name == "" || !fits || !levelOK {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrOrganizationSkillInvalid.Error()))
			return
		}
		if err := s.SkillDataSvc.MemberSkillSet(r.Context(), ids[0], ids[1], update); err != nil {
			s.memberSkillFailure(w, r, "handleSetMemberSkill", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleRemoveMemberSkill takes a skill off a profile
//
//	@Summary		Remove Member Skill
//	@Description	take a skill off your own profile. Organization admins can take one off another member's, who is told
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	path	string	true	"the member's user ID"
//	@Param			skillId	path	string	true	"the skill ID"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/skills/{skillId} [delete]
func (s *Service) handleRemoveMemberSkill() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "userId", "skillId")
		if !ok {
			return
		}
		err := s.SkillDataSvc.MemberSkillRemove(r.Context(), ids[0], requestActorID(r), ids[1], ids[2], requestIsGlobalAdmin(r))
		if err != nil {
			s.memberSkillFailure(w, r, "handleRemoveMemberSkill", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

func (s *Service) memberSkillFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrMemberSkillLimit):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationMemberNotFound):
		s.profileFailure(w, r, action, err)
	default:
		s.skillFailure(w, r, action, err)
	}
}
