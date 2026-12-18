package http

import (
	"net/http"
	"strings"
)

type companyValueRequestBody struct {
	Name string `json:"name" validate:"required,max=64"`
}

func (s *Service) registerCompanyValueRoutes(router *http.ServeMux, prefix string) {
	handle := func(method string, path string, h http.HandlerFunc) {
		router.Handle(method+" "+prefix+"/api/organizations/{orgId}/company-values"+path,
			s.userOnly(s.registeredUserOnly(s.orgAdminOnly(h))))
	}
	handle("GET", "", s.handleGetCompanyValues())
	handle("POST", "", s.handleCreateCompanyValue())
	handle("PUT", "/{valueId}", s.handleUpdateCompanyValue())
	handle("DELETE", "/{valueId}", s.handleDeleteCompanyValue())
}

// companyValueBody reads, trims and checks a value
func (s *Service) companyValueBody(w http.ResponseWriter, r *http.Request) (string, bool) {
	body := companyValueRequestBody{}
	if !s.decodeBody(w, r, &body) {
		return "", false
	}
	body.Name = strings.TrimSpace(body.Name)
	if err := validate.Struct(body); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return "", false
	}

	return body.Name, true
}

// handleGetCompanyValues lists what the organization values
//
//	@Summary		Get Company Values
//	@Description	lists the values its shoutouts can carry. Organization admins only; members get them with their shoutout audiences.
//	@Tags			shoutout
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	standardJsonResponse{data=[]thunderdome.CompanyValue}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/company-values [get]
func (s *Service) handleGetCompanyValues() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}

		values, err := s.ShoutoutDataSvc.CompanyValues(r.Context(), ids[0])
		if err != nil {
			s.shoutoutFailure(w, r, "handleGetCompanyValues", err)
			return
		}

		s.Success(w, r, http.StatusOK, values, nil)
	}
}

// handleCreateCompanyValue adds a value
//
//	@Summary		Create Company Value
//	@Description	adds a value of up to 64 characters, to a list of up to 50. Adding one that was removed brings it back. Organization admins only.
//	@Tags			shoutout
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			value	body		companyValueRequestBody	true	"the value"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.CompanyValue}
//	@Failure		400		{object}	standardJsonResponse{}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/company-values [post]
func (s *Service) handleCreateCompanyValue() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId")
		if !ok {
			return
		}
		name, ok := s.companyValueBody(w, r)
		if !ok {
			return
		}

		value, err := s.ShoutoutDataSvc.CompanyValueCreate(r.Context(), ids[0], name)
		if err != nil {
			s.shoutoutFailure(w, r, "handleCreateCompanyValue", err)
			return
		}

		s.Success(w, r, http.StatusOK, value, nil)
	}
}

// handleUpdateCompanyValue renames a value
//
//	@Summary		Update Company Value
//	@Description	renames a value, on the shoutouts that carry it too. Organization admins only.
//	@Tags			shoutout
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string					true	"the organization ID"
//	@Param			valueId	path		string					true	"the value ID"
//	@Param			value	body		companyValueRequestBody	true	"the value"
//	@Success		200		{object}	standardJsonResponse{}
//	@Failure		400		{object}	standardJsonResponse{}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		404		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/company-values/{valueId} [put]
func (s *Service) handleUpdateCompanyValue() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "valueId")
		if !ok {
			return
		}
		name, ok := s.companyValueBody(w, r)
		if !ok {
			return
		}

		if err := s.ShoutoutDataSvc.CompanyValueUpdate(r.Context(), ids[0], ids[1], name); err != nil {
			s.shoutoutFailure(w, r, "handleUpdateCompanyValue", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// handleDeleteCompanyValue removes a value
//
//	@Summary		Delete Company Value
//	@Description	takes a value off the list, keeping it on the shoutouts that carry it. Organization admins only.
//	@Tags			shoutout
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Param			valueId	path		string	true	"the value ID"
//	@Success		200		{object}	standardJsonResponse{}
//	@Failure		403		{object}	standardJsonResponse{}
//	@Failure		404		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/company-values/{valueId} [delete]
func (s *Service) handleDeleteCompanyValue() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "orgId", "valueId")
		if !ok {
			return
		}

		if err := s.ShoutoutDataSvc.CompanyValueDelete(r.Context(), ids[0], ids[1]); err != nil {
			s.shoutoutFailure(w, r, "handleDeleteCompanyValue", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
