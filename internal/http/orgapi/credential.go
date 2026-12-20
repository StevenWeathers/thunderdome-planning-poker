package orgapi

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type organizationCredentialRequestBody struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Issuer string `json:"issuer"`
} //	@name	http.organizationCredentialRequestBody

type credentialVerificationRequestBody struct {
	Verified *bool `json:"verified" validate:"required"`
} //	@name	http.credentialVerificationRequestBody

func (s *Service) credentialFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrCredentialInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrCredentialNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrCredentialLimit), errors.Is(err, thunderdome.ErrDuplicateOrganizationCredential):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case errors.Is(err, thunderdome.ErrOrganizationMemberNotFound):
		s.profileFailure(w, r, action, err)
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// credentialDate is whether a date is empty or a sensible YYYY-MM-DD
func credentialDate(value string) bool {
	if value == "" {
		return true
	}
	date, err := time.Parse(time.DateOnly, value)

	return err == nil && date.Year() >= 1900 && date.Year() <= 2200
}

// credentialLink is whether a link is empty or a web address, which is all that can safely be followed
func credentialLink(value string) bool {
	if value == "" {
		return true
	}
	link, err := url.Parse(value)

	return err == nil && (link.Scheme == "http" || link.Scheme == "https") && link.Host != ""
}

// memberCredentialRequest reads a record, responding with the failure when it can't be used
func (s *Service) memberCredentialRequest(w http.ResponseWriter, r *http.Request) (thunderdome.MemberCredentialInput, bool) {
	input := thunderdome.MemberCredentialInput{}
	if !s.organizationRoleRequest(w, r, &input) {
		return input, false
	}
	var nameFits, issuerFits, numberFits, urlFits bool
	input.Name, nameFits = skillText(input.Name, thunderdome.CredentialNameMaxLength)
	input.Issuer, issuerFits = skillText(input.Issuer, thunderdome.CredentialNameMaxLength)
	input.CredentialNumber, numberFits = skillText(input.CredentialNumber, thunderdome.CredentialNameMaxLength)
	input.URL, urlFits = skillText(input.URL, thunderdome.CredentialURLMaxLength)

	valid := input.Name != "" && nameFits && issuerFits && numberFits && urlFits &&
		thunderdome.IsCredentialKind(input.Kind) && credentialLink(input.URL) &&
		credentialDate(input.EarnedDate) && credentialDate(input.ExpiryDate) &&
		(input.EarnedDate == "" || input.ExpiryDate == "" || input.ExpiryDate >= input.EarnedDate) &&
		len(input.SkillIDs) <= thunderdome.CredentialMaxSkills
	for _, id := range input.SkillIDs {
		valid = valid && validate.Var(id, "required,uuid") == nil
	}
	if !valid {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrCredentialInvalid.Error()))
		return input, false
	}

	return input, true
}

// handleGetOrganizationCredentials gets the certifications the organization knows
//
//	@Summary		Get Known Certifications
//	@Description	get the certifications the organization knows
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationCredentialList}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/credentials [get]
func (s *Service) handleGetOrganizationCredentials() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		list, err := s.CredentialDataSvc.OrganizationCredentialList(r.Context(), ids[0], requestActorID(r), access.IsGlobalAdmin(r))
		if err != nil {
			s.credentialFailure(w, r, "handleGetOrganizationCredentials", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

func (s *Service) saveOrganizationCredential(w http.ResponseWriter, r *http.Request, organizationID string, credential *thunderdome.OrganizationCredential) {
	request := organizationCredentialRequestBody{}
	if !s.organizationRoleRequest(w, r, &request) {
		return
	}
	name, nameFits := skillText(request.Name, thunderdome.CredentialNameMaxLength)
	issuer, issuerFits := skillText(request.Issuer, thunderdome.CredentialNameMaxLength)
	if name == "" || !nameFits || !issuerFits || !thunderdome.IsCredentialKind(request.Kind) {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrCredentialInvalid.Error()))
		return
	}
	credential.Kind, credential.Name, credential.Issuer = request.Kind, name, issuer
	if err := s.CredentialDataSvc.OrganizationCredentialSave(r.Context(), organizationID, credential); err != nil {
		s.credentialFailure(w, r, "saveOrganizationCredential", err)
		return
	}

	web.Success(w, http.StatusOK, credential, nil)
}

// handleCreateOrganizationCredential adds a certification to the known list
//
//	@Summary		Add Known Certification
//	@Description	add a certification to the known list, records spelling it the same take its spelling
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string								true	"the organization ID"
//	@Param			credential	body	organizationCredentialRequestBody	true	"kind is certification, course or other"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.OrganizationCredential}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/credentials [post]
func (s *Service) handleCreateOrganizationCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}
		s.saveOrganizationCredential(w, r, ids[0], &thunderdome.OrganizationCredential{})
	}
}

// handleUpdateOrganizationCredential changes a known certification
//
//	@Summary		Update Known Certification
//	@Description	change a known certification and the records of it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string								true	"the organization ID"
//	@Param			credentialId	path	string								true	"the known certification ID"
//	@Param			credential		body	organizationCredentialRequestBody	true	"kind is certification, course or other"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.OrganizationCredential}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/credentials/{credentialId} [put]
func (s *Service) handleUpdateOrganizationCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "credentialId")
		if !ok {
			return
		}
		s.saveOrganizationCredential(w, r, ids[0], &thunderdome.OrganizationCredential{ID: ids[1]})
	}
}

// handleDeleteOrganizationCredential takes a certification off the known list
//
//	@Summary		Delete Known Certification
//	@Description	take a certification off the known list, records of it stay
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string	true	"the organization ID"
//	@Param			credentialId	path	string	true	"the known certification ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/credentials/{credentialId} [delete]
func (s *Service) handleDeleteOrganizationCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "credentialId")
		if !ok {
			return
		}
		if err := s.CredentialDataSvc.OrganizationCredentialDelete(r.Context(), ids[0], ids[1]); err != nil {
			s.credentialFailure(w, r, "handleDeleteOrganizationCredential", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAddMemberCredential adds a certification or training record
//
//	@Summary		Add Member Certification
//	@Description	add a certification or training record to your own profile. Organization admins can add one for a
//	@Description	member, who is told and can edit or delete it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string								true	"the organization ID"
//	@Param			userId	path	string								true	"the member's user ID"
//	@Param			record	body	thunderdome.MemberCredentialInput	true	"kind is certification, course or other; dates YYYY-MM-DD"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/credentials [post]
func (s *Service) handleAddMemberCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "userId")
		if !ok {
			return
		}
		input, ok := s.memberCredentialRequest(w, r)
		if !ok {
			return
		}
		id, err := s.CredentialDataSvc.MemberCredentialAdd(
			r.Context(), ids[0], requestActorID(r), ids[1], access.IsGlobalAdmin(r), input)
		if err != nil {
			s.credentialFailure(w, r, "handleAddMemberCredential", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleUpdateMemberCredential changes a record
//
//	@Summary		Update Member Certification
//	@Description	change one of your own records. A change to a verified one clears the mark and tells the admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string								true	"the organization ID"
//	@Param			userId		path	string								true	"your user ID"
//	@Param			recordId	path	string								true	"the record ID"
//	@Param			record		body	thunderdome.MemberCredentialInput	true	"the record"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/credentials/{recordId} [put]
func (s *Service) handleUpdateMemberCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "userId", "recordId")
		if !ok {
			return
		}
		if _, ok := s.ownProfileRequest(w, r); !ok {
			return
		}
		input, ok := s.memberCredentialRequest(w, r)
		if !ok {
			return
		}
		if err := s.CredentialDataSvc.MemberCredentialUpdate(r.Context(), ids[0], ids[1], ids[2], input); err != nil {
			s.credentialFailure(w, r, "handleUpdateMemberCredential", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDeleteMemberCredential removes a record
//
//	@Summary		Delete Member Certification
//	@Description	delete one of your own records. Organization admins can delete one an admin added
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string	true	"the organization ID"
//	@Param			userId		path	string	true	"the member's user ID"
//	@Param			recordId	path	string	true	"the record ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/credentials/{recordId} [delete]
func (s *Service) handleDeleteMemberCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "userId", "recordId")
		if !ok {
			return
		}
		err := s.CredentialDataSvc.MemberCredentialDelete(
			r.Context(), ids[0], requestActorID(r), ids[1], ids[2], access.IsGlobalAdmin(r))
		if err != nil {
			s.credentialFailure(w, r, "handleDeleteMemberCredential", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleVerifyMemberCredential marks a record verified, or takes the mark off
//
//	@Summary		Verify Member Certification
//	@Description	mark a member's record verified or not, for organization admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId			path	string								true	"the organization ID"
//	@Param			userId			path	string								true	"the member's user ID"
//	@Param			recordId		path	string								true	"the record ID"
//	@Param			verification	body	credentialVerificationRequestBody	true	"whether it is verified"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/profile/credentials/{recordId}/verification [put]
func (s *Service) handleVerifyMemberCredential() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId", "userId", "recordId")
		if !ok {
			return
		}
		request := credentialVerificationRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		err := s.CredentialDataSvc.MemberCredentialVerify(
			r.Context(), ids[0], requestActorID(r), ids[1], ids[2], *request.Verified)
		if err != nil {
			s.credentialFailure(w, r, "handleVerifyMemberCredential", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
