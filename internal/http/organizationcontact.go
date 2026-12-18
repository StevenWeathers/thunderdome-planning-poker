package http

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type contactFieldRequestBody struct {
	Name           string `json:"name" validate:"required,max=64"`
	Type           string `json:"type" validate:"required,oneof=text phone email link"`
	Visibility     string `json:"visibility" validate:"required,oneof=members admins"`
	MemberEditable bool   `json:"memberEditable"`
	// Section is contact or about, left as it is when not given
	Section string `json:"section" validate:"omitempty,oneof=contact about"`
}

type contactFieldOrderRequestBody struct {
	FieldIDs []string `json:"fieldIds" validate:"required,min=1,max=30,unique,dive,uuid"`
}

func (s *Service) contactFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrContactFieldReserved), errors.Is(err, thunderdome.ErrContactValueInvalid):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrContactFieldLocked):
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, err.Error()))
	case errors.Is(err, thunderdome.ErrContactFieldNotFound), errors.Is(err, thunderdome.ErrOrganizationMemberNotFound):
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrDuplicateContactField), errors.Is(err, thunderdome.ErrContactFieldLimit),
		errors.Is(err, thunderdome.ErrDuplicateExternalID):
		s.Failure(w, r, http.StatusConflict, Errorf(ECONFLICT, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("organization_id", r.PathValue("orgId")))
		s.Failure(w, r, http.StatusInternalServerError, err)
	}
}

// handleGetContactFields gets the contact fields of an organization
//
//	@Summary		Get Contact Fields
//	@Description	get the kinds of contact details the organization holds for its members
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	standardJsonResponse{data=[]thunderdome.ContactField}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/contact-fields [get]
func (s *Service) handleGetContactFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		fields, err := s.OrganizationRoleDataSvc.OrganizationContactFieldList(r.Context(), ids[0])
		if err != nil {
			s.contactFailure(w, r, "handleGetContactFields", err)
			return
		}

		s.Success(w, r, http.StatusOK, fields, nil)
	}
}

// saveContactField creates a field, or changes it when the route includes a field ID
func (s *Service) saveContactField() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		names := []string{"orgId"}
		if r.PathValue("fieldId") != "" {
			names = append(names, "fieldId")
		}
		ids, ok := s.pathIDs(w, r, names...)
		if !ok {
			return
		}
		request := contactFieldRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		request.Name = strings.TrimSpace(request.Name)
		if err := validate.Struct(request); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		field := &thunderdome.ContactField{
			OrganizationID: ids[0], Name: request.Name, Type: request.Type,
			Visibility: request.Visibility, MemberEditable: request.MemberEditable, Section: request.Section,
		}
		if len(ids) > 1 {
			field.ID = ids[1]
		}
		if err := s.OrganizationRoleDataSvc.OrganizationContactFieldSave(r.Context(), field); err != nil {
			s.contactFailure(w, r, "saveContactField", err)
			return
		}

		s.Success(w, r, http.StatusOK, field, nil)
	}
}

// handleContactFieldCreate adds a contact field
//
//	@Summary		Create Contact Field
//	@Description	Adds a kind of contact detail, or a field about members, to the organization
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			field	body	contactFieldRequestBody	true	"new field"
//	@Success		200		object	standardJsonResponse{data=thunderdome.ContactField}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		409		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/contact-fields [post]
func (s *Service) handleContactFieldCreate() http.HandlerFunc {
	return s.saveContactField()
}

// handleContactFieldUpdate changes a contact field
//
//	@Summary		Update Contact Field
//	@Description	Changes a contact field, values already entered are kept
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string					true	"the organization ID"
//	@Param			fieldId	path	string					true	"the field ID"
//	@Param			field	body	contactFieldRequestBody	true	"updated field"
//	@Success		200		object	standardJsonResponse{data=thunderdome.ContactField}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		409		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/contact-fields/{fieldId} [put]
func (s *Service) handleContactFieldUpdate() http.HandlerFunc {
	return s.saveContactField()
}

// handleContactFieldDelete removes a contact field
//
//	@Summary		Delete Contact Field
//	@Description	Removes a contact field and every member's value for it
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			fieldId	path	string	true	"the field ID"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/contact-fields/{fieldId} [delete]
func (s *Service) handleContactFieldDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "fieldId")
		if !ok {
			return
		}
		if err := s.OrganizationRoleDataSvc.OrganizationContactFieldDelete(r.Context(), ids[0], ids[1]); err != nil {
			s.contactFailure(w, r, "handleContactFieldDelete", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleContactFieldReorder changes the order of the contact fields
//
//	@Summary		Reorder Contact Fields
//	@Description	Puts the organization's contact fields in the order given
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string							true	"the organization ID"
//	@Param			order	body	contactFieldOrderRequestBody	true	"every field ID in order"
//	@Success		200		object	standardJsonResponse{}
//	@Failure		400		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/contact-fields/order [put]
func (s *Service) handleContactFieldReorder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		request := contactFieldOrderRequestBody{}
		if !s.organizationRoleRequest(w, r, &request) {
			return
		}
		if err := validate.Struct(request); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if err := s.OrganizationRoleDataSvc.OrganizationContactFieldReorder(r.Context(), ids[0], request.FieldIDs); err != nil {
			s.contactFailure(w, r, "handleContactFieldReorder", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// memberContactsRequest checks that the person asking is the member or an admin of the organization
func (s *Service) memberContactsRequest(w http.ResponseWriter, r *http.Request) (orgID string, userID string, admin bool, ok bool) {
	ids, ok := s.pathIDs(w, r, "orgId", "userId")
	if !ok {
		return "", "", false, false
	}
	role, _ := r.Context().Value(contextKeyOrgRole).(string)
	admin = role == thunderdome.AdminUserType
	userType, _ := r.Context().Value(contextKeyUserType).(string)
	if userType == thunderdome.GuestUserType || (!admin && requestActorID(r) != ids[1]) {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "REQUIRES_ADMIN_OR_SELF"))
		return "", "", false, false
	}

	return ids[0], ids[1], admin, true
}

// handleGetMemberContacts gets a member's contact details
//
//	@Summary		Get Member Contact Details
//	@Description	get a member's contact details, for that member or an organization admin
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Param			userId	path	string	true	"the member's user ID"
//	@Success		200		object	standardJsonResponse{data=thunderdome.MemberContacts}
//	@Failure		403		object	standardJsonResponse{}
//	@Failure		404		object	standardJsonResponse{}
//	@Failure		500		object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/contacts [get]
func (s *Service) handleGetMemberContacts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID, admin, ok := s.memberContactsRequest(w, r)
		if !ok {
			return
		}
		contacts, err := s.OrganizationRoleDataSvc.OrganizationMemberContacts(r.Context(), orgID, userID, admin)
		if err != nil {
			s.contactFailure(w, r, "handleGetMemberContacts", err)
			return
		}

		s.Success(w, r, http.StatusOK, contacts, nil)
	}
}

// handleSetMemberContacts changes a member's contact details
//
//	@Summary		Set Member Contact Details
//	@Description	Changes the fields given. A member may change only the fields they are allowed to edit.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path	string							true	"the organization ID"
//	@Param			userId		path	string							true	"the member's user ID"
//	@Param			contacts	body	thunderdome.MemberContactUpdate	true	"the changes"
//	@Success		200			object	standardJsonResponse{}
//	@Failure		400			object	standardJsonResponse{}
//	@Failure		403			object	standardJsonResponse{}
//	@Failure		404			object	standardJsonResponse{}
//	@Failure		409			object	standardJsonResponse{}
//	@Failure		500			object	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/users/{userId}/contacts [put]
func (s *Service) handleSetMemberContacts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID, admin, ok := s.memberContactsRequest(w, r)
		if !ok {
			return
		}
		update := thunderdome.MemberContactUpdate{}
		if !s.organizationRoleRequest(w, r, &update) {
			return
		}
		if err := validate.Struct(update); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}
		if update.ExternalID != nil && utf8.RuneCountInString(*update.ExternalID) > thunderdome.ExternalIDMaxLength {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrContactValueInvalid.Error()))
			return
		}
		err := s.OrganizationRoleDataSvc.OrganizationMemberContactsSave(r.Context(), requestActorID(r), orgID, userID, admin, update)
		if err != nil {
			s.contactFailure(w, r, "handleSetMemberContacts", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
