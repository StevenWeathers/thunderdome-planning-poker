package scimapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

type contextKey string

const contextKeyOrg contextKey = "scimOrganization"

const contentType = "application/scim+json"

type supported map[string]any

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, scimType string, detail string) {
	write(w, status, scim.Error{
		Schemas: []string{scim.SchemaError}, Status: strconv.Itoa(status), ScimType: scimType, Detail: detail,
	})
}

// failure responds with what an error means to the identity provider
func (s *Service) failure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrSCIMUserNotFound):
		writeError(w, http.StatusNotFound, "", "User not found")
	case errors.Is(err, thunderdome.ErrSCIMUserExists):
		writeError(w, http.StatusConflict, "uniqueness", "A user with that userName already exists")
	case errors.Is(err, thunderdome.ErrSCIMInvalidFilter):
		writeError(w, http.StatusBadRequest, "invalidFilter", "Only an equality on userName, externalId, id or email is supported")
	case errors.Is(err, thunderdome.ErrSCIMInvalidValue):
		writeError(w, http.StatusBadRequest, "invalidValue", err.Error())
	default:
		s.Logger.Ctx(r.Context()).Error("scim request error", zap.Error(err), zap.String("organization_id", orgOf(r)))
		writeError(w, http.StatusInternalServerError, "", "Internal error.")
	}
}

func orgOf(r *http.Request) string {
	orgID, _ := r.Context().Value(contextKeyOrg).(string)

	return orgID
}

func unauthorized(w http.ResponseWriter, detail string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, "", detail)
}

// provider admits the identity provider of an organization by its bearer token, while the organization has SSO, a
// verified domain and, where they are on, a subscription
func (s *Service) provider(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !strings.HasPrefix(token, thunderdome.SCIMTokenPrefix) {
			unauthorized(w, "A SCIM bearer token is required")
			return
		}
		orgID, err := s.DataSvc.Authenticate(ctx, token)
		if errors.Is(err, thunderdome.ErrSCIMNotOn) {
			unauthorized(w, "The token is not valid")
			return
		} else if err != nil {
			s.failure(w, r, err)
			return
		}

		ready, err := s.DataSvc.Ready(ctx, orgID)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		if !ready {
			writeError(w, http.StatusForbidden, "", "The organization needs SSO turned on and a verified domain")
			return
		}
		if s.Config.SubscriptionsEnabled {
			subscribed, err := s.IsSubscribed(ctx, orgID)
			if err != nil {
				s.failure(w, r, err)
				return
			}
			if !subscribed {
				writeError(w, http.StatusForbidden, "", "The organization needs a subscription")
				return
			}
		}

		h(w, r.WithContext(context.WithValue(ctx, contextKeyOrg, orgID)))
	}
}

func (s *Service) location() string {
	return strings.TrimSuffix(s.Config.BaseURL, "/") + basePath
}

// reconcile applies a change once the organization's first sync was approved. The provider's request is kept either
// way, what fails here is tried again later.
func (s *Service) reconcile(r *http.Request, id string) {
	ctx := context.WithoutCancel(r.Context())
	if err := s.Reconciler.Reconcile(ctx, orgOf(r), id); err != nil {
		s.Logger.Ctx(ctx).Error("scim reconcile error", zap.Error(err), zap.String("organization_id", orgOf(r)),
			zap.String("scim_user_id", id))
	}
}

func readUser(r *http.Request) (*thunderdome.OrgSCIMUser, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, errors.Join(thunderdome.ErrSCIMInvalidValue, err)
	}

	return scim.ParseUser(body)
}

func (s *Service) respondUser(w http.ResponseWriter, status int, user *thunderdome.OrgSCIMUser) {
	resource := scim.UserResource(user, s.location())
	w.Header().Set("Location", resource.Meta.Location)
	write(w, status, resource)
}

// queryInt is a query number, fallback when it isn't one
func queryInt(r *http.Request, name string, fallback int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return fallback
	}

	return v
}

// handleUserList returns the users the provider has sent
//
//	@Summary		List SCIM Users
//	@Description	Lists the organization's SCIM users, or those matching a filter of the form attribute eq "value" on
//	@Description	userName, externalId, id or emails.value
//	@Tags			scim
//	@Produce		json
//	@Param			filter		query		string	false	"SCIM filter"
//	@Param			startIndex	query		int		false	"1 based index of the first user"
//	@Param			count		query		int		false	"users per page, at most 200"
//	@Success		200			{object}	scim.ListResponse
//	@Failure		400			{object}	scim.Error
//	@Failure		401			{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users [get]
func (s *Service) handleUserList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		attribute, value, err := scim.ParseFilter(r.URL.Query().Get("filter"))
		if err != nil {
			s.failure(w, r, err)
			return
		}
		start := max(queryInt(r, "startIndex", 1), 1)
		count := min(max(queryInt(r, "count", thunderdome.SCIMMaxPageSize), 0), thunderdome.SCIMMaxPageSize)

		users, total, err := s.DataSvc.UserList(r.Context(), orgOf(r), attribute, value, start-1, count)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		resources := make([]any, 0, len(users))
		for _, u := range users {
			resources = append(resources, scim.UserResource(u, s.location()))
		}
		write(w, http.StatusOK, scim.ListResponse{
			Schemas: []string{scim.SchemaList}, TotalResults: total, StartIndex: start, ItemsPerPage: len(resources),
			Resources: resources,
		})
	}
}

// handleUserGet returns a user
//
//	@Summary		Get SCIM User
//	@Description	Gets one of the organization's SCIM users
//	@Tags			scim
//	@Produce		json
//	@Param			id	path		string	true	"SCIM user ID"
//	@Success		200	{object}	scim.User
//	@Failure		401	{object}	scim.Error
//	@Failure		404	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users/{id} [get]
func (s *Service) handleUserGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.pathID(w, r)
		if !ok {
			return
		}
		user, err := s.DataSvc.UserGet(r.Context(), orgOf(r), id)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		s.respondUser(w, http.StatusOK, user)
	}
}

// handleUserCreate keeps a user the provider sends
//
//	@Summary		Create SCIM User
//	@Description	Provisions a user. Until an admin approves the first sync it is only previewed.
//	@Tags			scim
//	@Accept			json
//	@Produce		json
//	@Param			user	body		scim.User	true	"the user"
//	@Success		201		{object}	scim.User
//	@Failure		400		{object}	scim.Error
//	@Failure		401		{object}	scim.Error
//	@Failure		409		{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users [post]
func (s *Service) handleUserCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := readUser(r)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		created, err := s.DataSvc.UserCreate(r.Context(), orgOf(r), user)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		s.reconcile(r, created.ID)
		s.respondUser(w, http.StatusCreated, created)
	}
}

// handleUserReplace replaces what the provider says of a user
//
//	@Summary		Replace SCIM User
//	@Description	Replaces a user's attributes
//	@Tags			scim
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string		true	"SCIM user ID"
//	@Param			user	body		scim.User	true	"the user"
//	@Success		200		{object}	scim.User
//	@Failure		400		{object}	scim.Error
//	@Failure		401		{object}	scim.Error
//	@Failure		404		{object}	scim.Error
//	@Failure		409		{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users/{id} [put]
func (s *Service) handleUserReplace() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.pathID(w, r)
		if !ok {
			return
		}
		user, err := readUser(r)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		user.ID = id
		s.update(w, r, user)
	}
}

// handleUserPatch changes some of a user's attributes
//
//	@Summary		Patch SCIM User
//	@Description	Changes some of a user's attributes, such as deactivating them
//	@Tags			scim
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string				true	"SCIM user ID"
//	@Param			patch	body		scim.PatchRequest	true	"the operations"
//	@Success		200		{object}	scim.User
//	@Failure		400		{object}	scim.Error
//	@Failure		401		{object}	scim.Error
//	@Failure		404		{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users/{id} [patch]
func (s *Service) handleUserPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			s.failure(w, r, errors.Join(thunderdome.ErrSCIMInvalidValue, err))
			return
		}
		id, ok := s.pathID(w, r)
		if !ok {
			return
		}
		user, err := s.DataSvc.UserGet(r.Context(), orgOf(r), id)
		if err != nil {
			s.failure(w, r, err)
			return
		}
		if err := scim.PatchUser(user, body); err != nil {
			s.failure(w, r, err)
			return
		}
		s.update(w, r, user)
	}
}

func (s *Service) update(w http.ResponseWriter, r *http.Request, user *thunderdome.OrgSCIMUser) {
	updated, err := s.DataSvc.UserUpdate(r.Context(), orgOf(r), user)
	if err != nil {
		s.failure(w, r, err)
		return
	}
	s.reconcile(r, updated.ID)
	s.respondUser(w, http.StatusOK, updated)
}

// handleUserDelete deletes a user
//
//	@Summary		Delete SCIM User
//	@Description	Disables the member at once, and removes them from the organization after 30 days. The account is
//	@Description	never deleted.
//	@Tags			scim
//	@Param			id	path	string	true	"SCIM user ID"
//	@Success		204
//	@Failure		401	{object}	scim.Error
//	@Failure		404	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Users/{id} [delete]
func (s *Service) handleUserDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.pathID(w, r)
		if !ok {
			return
		}
		if err := s.DataSvc.UserDelete(r.Context(), orgOf(r), id); err != nil {
			s.failure(w, r, err)
			return
		}
		s.reconcile(r, id)
		w.WriteHeader(http.StatusNoContent)
	}
}

// pathID is the user a request names, answering for one that can't exist
func (s *Service) pathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if err := validate.Var(id, "required,uuid"); err != nil {
		s.failure(w, r, thunderdome.ErrSCIMUserNotFound)
		return "", false
	}
	return id, true
}

func list(resources ...any) scim.ListResponse {
	if resources == nil {
		resources = []any{}
	}

	return scim.ListResponse{
		Schemas: []string{scim.SchemaList}, TotalResults: len(resources), StartIndex: 1,
		ItemsPerPage: len(resources), Resources: resources,
	}
}

// handleGroupList answers providers that look for groups, which aren't provisioned
//
//	@Summary		List SCIM Groups
//	@Description	Groups aren't provisioned, the list is always empty
//	@Tags			scim
//	@Produce		json
//	@Success		200	{object}	scim.ListResponse
//	@Failure		401	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Groups [get]
func (s *Service) handleGroupList() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, list())
	}
}

// handleServiceProviderConfig says what of SCIM is supported
//
//	@Summary		Get SCIM Service Provider Config
//	@Description	Says which SCIM features are supported
//	@Tags			scim
//	@Produce		json
//	@Success		200	{object}	map[string]any
//	@Failure		401	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/ServiceProviderConfig [get]
func (s *Service) handleServiceProviderConfig() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, supported{
			"schemas":        []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
			"patch":          supported{"supported": true},
			"bulk":           supported{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
			"filter":         supported{"supported": true, "maxResults": thunderdome.SCIMMaxPageSize},
			"changePassword": supported{"supported": false},
			"sort":           supported{"supported": false},
			"etag":           supported{"supported": false},
			"authenticationSchemes": []supported{{
				"type": "oauthbearertoken", "name": "Bearer Token",
				"description": "The token made in the organization's settings", "primary": true,
			}},
		})
	}
}

// handleResourceTypes says which resources there are
//
//	@Summary		List SCIM Resource Types
//	@Description	Lists the supported resource types
//	@Tags			scim
//	@Produce		json
//	@Success		200	{object}	scim.ListResponse
//	@Failure		401	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/ResourceTypes [get]
func (s *Service) handleResourceTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, list(supported{
			"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:ResourceType"},
			"id":      "User", "name": "User", "endpoint": "/Users", "schema": scim.SchemaUser,
			"schemaExtensions": []supported{{"schema": scim.SchemaEnterpriseUser, "required": false}},
		}))
	}
}

func attribute(name string, kind string, sub ...supported) supported {
	a := supported{
		"name": name, "type": kind, "multiValued": name == "emails", "required": name == "userName",
		"mutability": "readWrite", "returned": "default",
	}
	if len(sub) > 0 {
		a["subAttributes"] = sub
	}

	return a
}

// handleSchemas describes the attributes that are kept
//
//	@Summary		List SCIM Schemas
//	@Description	Lists the schemas and the attributes of them that are kept
//	@Tags			scim
//	@Produce		json
//	@Success		200	{object}	scim.ListResponse
//	@Failure		401	{object}	scim.Error
//	@Security		SCIMToken
//	@Router			/scim/v2/Schemas [get]
func (s *Service) handleSchemas() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, list(
			supported{"id": scim.SchemaUser, "name": "User", "attributes": []supported{
				attribute("userName", "string"), attribute("externalId", "string"), attribute("displayName", "string"),
				attribute("name", "complex", attribute("givenName", "string"), attribute("familyName", "string")),
				attribute("emails", "complex", attribute("value", "string"), attribute("type", "string"),
					attribute("primary", "boolean")),
				attribute("active", "boolean"), attribute("title", "string"),
			}},
			supported{"id": scim.SchemaEnterpriseUser, "name": "EnterpriseUser", "attributes": []supported{
				attribute("department", "string"), attribute("manager", "complex", attribute("value", "string")),
			}},
		))
	}
}
