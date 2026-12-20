package projectapi

import (
	"net/http"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The service catalog handlers serve every owner of a catalog: a team, a department or an organization. Each is made
// with the name of the path value holding the owner's ID.

type catalogLinkRequestBody struct {
	Kind string `json:"kind" validate:"omitempty,oneof=repository dashboard on_call documentation other"`
	Name string `json:"name"`
	URL  string `json:"url"`
} //	@name	http.catalogLinkRequestBody

type catalogServiceRequestBody struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	// Lifecycle is experimental, production or deprecated, experimental when empty
	Lifecycle string `json:"lifecycle" validate:"omitempty,oneof=experimental production deprecated"`
	// Tier is 1, the most critical, to 4, and 0 when it isn't set
	Tier int `json:"tier" validate:"min=0,max=4"`
	// OwnerTeamID is the team that runs the service, one of the owner's teams
	OwnerTeamID string                   `json:"ownerTeamId" validate:"omitempty,uuid"`
	Labels      []string                 `json:"labels"`
	Links       []catalogLinkRequestBody `json:"links" validate:"dive"`
	// DependsOn are the IDs of services of the same owner that this one depends on
	DependsOn []string `json:"dependsOn" validate:"dive,uuid"`
} //	@name	http.catalogServiceRequestBody

type catalogRelatedRequestBody struct {
	// ID is the project, wiki page, work item or release to link to
	ID string `json:"id" validate:"required,uuid"`
} //	@name	http.catalogRelatedRequestBody

// catalogScope reads the owner of the catalog from the route
func (s *Service) catalogScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.CatalogScope, bool) {
	var scope thunderdome.CatalogScope
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}

	switch pathName {
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// catalogInput reads and validates the service in the request body
func (s *Service) catalogInput(w http.ResponseWriter, r *http.Request) (thunderdome.CatalogServiceInput, bool) {
	var input thunderdome.CatalogServiceInput
	var body catalogServiceRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.CatalogServiceInput{
		Name:        body.Name,
		Description: body.Description,
		Lifecycle:   body.Lifecycle,
		Tier:        body.Tier,
		OwnerTeamID: body.OwnerTeamID,
		Labels:      body.Labels,
		DependsOn:   body.DependsOn,
	}
	for _, link := range body.Links {
		input.Links = append(input.Links, thunderdome.CatalogLink{Kind: link.Kind, Name: link.Name, URL: link.URL})
	}
	if err := input.Normalize(); err != nil {
		s.catalogFailure(w, r, "validate catalog service", err)
		return input, false
	}

	return input, true
}

// catalogFailure writes the response matching a catalog data service error, logging unexpected ones
func (s *Service) catalogFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	failure.Reporter{Logger: s.Logger}.WorkItem(w, r, action, err)
}

// handleGetCatalogServices gets the services of a team, department or organization
//
//	@Summary		Get Catalog Services
//	@Description	get the services of a team, department or organization by name, narrowed by the filters given
//	@Tags			catalog
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's services"
//	@Param			departmentId	path		string	false	"the department ID, for a department's services"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's services"
//	@Param			q				query		string	false	"text found in the name or description"
//	@Param			ownerTeamId		query		string	false	"the ID of the team that runs the services"
//	@Param			unowned			query		bool	false	"only the services that no team runs"
//	@Param			tier			query		int		false	"only the services of the tier, 1 to 4"
//	@Param			lifecycle		query		string	false	"only the services in the lifecycle"
//	@Param			label			query		string	false	"only the services with the label"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.CatalogService}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/services [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services [get]
//	@Router			/organizations/{orgId}/services [get]
func (s *Service) handleGetCatalogServices(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		query := r.URL.Query()
		filter := thunderdome.CatalogFilter{
			Text:        query.Get("q"),
			OwnerTeamID: query.Get("ownerTeamId"),
			Lifecycle:   query.Get("lifecycle"),
			Label:       query.Get("label"),
			Unowned:     query.Get("unowned") == "true",
		}
		if filter.OwnerTeamID != "" {
			if err := validate.Var(filter.OwnerTeamID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
				return
			}
		}
		if tier := query.Get("tier"); tier != "" {
			value, err := strconv.Atoi(tier)
			if err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrCatalogServiceInvalid.Error()))
				return
			}
			filter.Tier = value
		}
		if err := filter.Normalize(); err != nil {
			s.catalogFailure(w, r, "validate catalog filter", err)
			return
		}

		services, err := s.CatalogDataSvc.ListServices(r.Context(), scope, filter)
		if err != nil {
			s.catalogFailure(w, r, "list catalog services", err)
			return
		}

		web.Success(w, http.StatusOK, services, nil)
	}
}

// handleGetCatalogService gets one service
//
//	@Summary		Get Catalog Service
//	@Description	get a service with its links, what it depends on and is used by, and the projects, wiki pages, work
//	@Description	items and releases it is linked to that the viewer can open
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string	true	"the service ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CatalogServiceDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId} [get]
//	@Router			/organizations/{orgId}/services/{serviceId} [get]
func (s *Service) handleGetCatalogService(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId")
		if !ok {
			return
		}

		service, err := s.CatalogDataSvc.GetService(r.Context(), scope, ids[0], access.ItemViewer(r))
		if err != nil {
			s.catalogFailure(w, r, "get catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, service, nil)
	}
}

// handleCatalogServiceCreate adds a service
//
//	@Summary		Create Catalog Service
//	@Description	adds a service to the catalog of a team, department or organization, for admins of a subscribed owner
//	@Tags			catalog
//	@Produce		json
//	@Param			service	body		catalogServiceRequestBody	true	"the service"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.CatalogService}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/services [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services [post]
//	@Router			/organizations/{orgId}/services [post]
func (s *Service) handleCatalogServiceCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.catalogInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		service, err := s.CatalogDataSvc.CreateService(r.Context(), scope, userID, input)
		if err != nil {
			s.catalogFailure(w, r, "create catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, service, nil)
	}
}

// handleCatalogServiceUpdate replaces a service
//
//	@Summary		Update Catalog Service
//	@Description	replaces what a service says of itself, its links and what it depends on, for admins of a subscribed
//	@Description	owner. What it is linked to stays.
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string						true	"the service ID"
//	@Param			service		body		catalogServiceRequestBody	true	"the service"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CatalogService}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId} [put]
//	@Router			/organizations/{orgId}/services/{serviceId} [put]
func (s *Service) handleCatalogServiceUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId")
		if !ok {
			return
		}
		input, ok := s.catalogInput(w, r)
		if !ok {
			return
		}

		service, err := s.CatalogDataSvc.UpdateService(r.Context(), scope, ids[0], input)
		if err != nil {
			s.catalogFailure(w, r, "update catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, service, nil)
	}
}

// handleCatalogServiceDelete removes a service
//
//	@Summary		Delete Catalog Service
//	@Description	removes a service and what ties it to others, not the things it was linked to, for admins
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string	true	"the service ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId} [delete]
//	@Router			/organizations/{orgId}/services/{serviceId} [delete]
func (s *Service) handleCatalogServiceDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId")
		if !ok {
			return
		}

		if err := s.CatalogDataSvc.DeleteService(r.Context(), scope, ids[0]); err != nil {
			s.catalogFailure(w, r, "delete catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// catalogKind reads which kind of thing a service is linked to from the route
func (s *Service) catalogKind(w http.ResponseWriter, r *http.Request) (string, bool) {
	kind := r.PathValue("kind")
	for _, known := range thunderdome.CatalogRelatedKinds {
		if kind == known {
			return kind, true
		}
	}
	web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrCatalogRelatedInvalid.Error()))

	return "", false
}

// handleGetCatalogCandidates finds what a service can be linked to
//
//	@Summary		Get Catalog Service Candidates
//	@Description	find the projects, wiki pages, work items or releases that a service can be linked to: those of the
//	@Description	owner that the viewer can open and the service isn't linked to yet
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string	true	"the service ID"
//	@Param			kind		path		string	true	"projects, wiki-pages, items or releases"
//	@Param			q			query		string	false	"text found in its title or key"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.CatalogRelated}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId}/candidates/{kind} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId}/candidates/{kind} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId}/candidates/{kind} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId}/candidates/{kind} [get]
//	@Router			/organizations/{orgId}/services/{serviceId}/candidates/{kind} [get]
func (s *Service) handleGetCatalogCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId")
		if !ok {
			return
		}
		kind, ok := s.catalogKind(w, r)
		if !ok {
			return
		}

		candidates, err := s.CatalogDataSvc.ListCandidates(r.Context(), scope, ids[0], access.ItemViewer(r), kind,
			r.URL.Query().Get("q"))
		if err != nil {
			s.catalogFailure(w, r, "list catalog candidates", err)
			return
		}

		web.Success(w, http.StatusOK, candidates, nil)
	}
}

// handleCatalogRelatedAdd links a service to a project, wiki page, work item or release
//
//	@Summary		Link Catalog Service
//	@Description	links a service to a project, wiki page, work item or release of the owner that the person can open,
//	@Description	for admins of a subscribed owner
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string						true	"the service ID"
//	@Param			kind		path		string						true	"projects, wiki-pages, items or releases"
//	@Param			related		body		catalogRelatedRequestBody	true	"what to link to"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId}/related/{kind} [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId}/related/{kind} [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId}/related/{kind} [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId}/related/{kind} [post]
//	@Router			/organizations/{orgId}/services/{serviceId}/related/{kind} [post]
func (s *Service) handleCatalogRelatedAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId")
		if !ok {
			return
		}
		kind, ok := s.catalogKind(w, r)
		if !ok {
			return
		}
		var body catalogRelatedRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.CatalogDataSvc.AddRelated(r.Context(), scope, ids[0], userID, access.ItemViewer(r), kind, body.ID); err != nil {
			s.catalogFailure(w, r, "link catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCatalogRelatedRemove takes a link off a service
//
//	@Summary		Unlink Catalog Service
//	@Description	takes a project, wiki page, work item or release off a service, for admins
//	@Tags			catalog
//	@Produce		json
//	@Param			serviceId	path		string	true	"the service ID"
//	@Param			kind		path		string	true	"projects, wiki-pages, items or releases"
//	@Param			targetId	path		string	true	"the ID of what it is linked to"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/services/{serviceId}/related/{kind}/{targetId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/services/{serviceId}/related/{kind}/{targetId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/services/{serviceId}/related/{kind}/{targetId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/services/{serviceId}/related/{kind}/{targetId} [delete]
//	@Router			/organizations/{orgId}/services/{serviceId}/related/{kind}/{targetId} [delete]
func (s *Service) handleCatalogRelatedRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.catalogScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "serviceId", "targetId")
		if !ok {
			return
		}
		kind, ok := s.catalogKind(w, r)
		if !ok {
			return
		}

		if err := s.CatalogDataSvc.RemoveRelated(r.Context(), scope, ids[0], kind, ids[1]); err != nil {
			s.catalogFailure(w, r, "unlink catalog service", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectCatalogServices gets the services a project is linked to
//
//	@Summary		Get Project Services
//	@Description	get the services in the catalogs of the project's teams, departments and organizations that the project
//	@Description	is linked to, those whose owner the person is in
//	@Tags			catalog
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.CatalogService}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/services [get]
func (s *Service) handleGetProjectCatalogServices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		services, err := s.CatalogDataSvc.ListProjectServices(r.Context(), ids[0], access.ItemViewer(r))
		if err != nil {
			s.catalogFailure(w, r, "list project catalog services", err)
			return
		}

		web.Success(w, http.StatusOK, services, nil)
	}
}
