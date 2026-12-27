package diagramapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramTemplatesResponse struct {
	Templates []*thunderdome.DiagramTemplate `json:"templates"`
	// NeedsSubscription is set when the project must be subscribed to save or rename templates
	NeedsSubscription bool `json:"needsSubscription"`
} //	@name	http.diagramTemplatesResponse

type diagramTemplateRequestBody struct {
	Name string `json:"name"`
	// DiagramID is the diagram to keep as a template, not needed to rename one
	DiagramID string `json:"diagramId"`
} //	@name	http.diagramTemplateRequestBody

// handleGetDiagramTemplates gets a project's diagram templates
//
//	@Summary		Get Diagram Templates
//	@Description	gets the drawings the project keeps to start new diagrams from
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Success		200				{object}	http.standardJsonResponse{data=diagramTemplatesResponse}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-templates [get]
//	@Router			/teams/{teamId}/diagram-templates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-templates [get]
//	@Router			/organizations/{orgId}/diagram-templates [get]
func (s *Service) handleGetDiagramTemplates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok {
			return
		}
		templates, err := s.DiagramDataSvc.ListDiagramTemplates(r.Context(), ownerScope(pathName, ids[0]))
		if err != nil {
			s.diagramFailure(w, r, "list diagram templates", err)
			return
		}
		response := diagramTemplatesResponse{Templates: templates}
		if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType != thunderdome.AdminUserType {
			paid, err := s.paid(r, ownerScope(pathName, ids[0]))
			if err != nil {
				s.diagramFailure(w, r, "check project subscription", err)
				return
			}
			response.NeedsSubscription = !paid
		}

		web.Success(w, http.StatusOK, response, nil)
	}
}

// templateName reads the request, with a name a template can have
func (s *Service) templateName(w http.ResponseWriter, r *http.Request) (diagramTemplateRequestBody, bool) {
	var body diagramTemplateRequestBody
	if !web.DecodeBody(w, r, &body) {
		return body, false
	}
	name, err := thunderdome.NormalizeDiagramName(body.Name)
	if err != nil {
		s.diagramFailure(w, r, "name diagram template", err)
		return body, false
	}
	body.Name = name

	return body, true
}

// handleDiagramTemplateCreate keeps a diagram as a template
//
//	@Summary		Create Diagram Template
//	@Description	keeps a diagram's drawing as it is as a template of the project, without its shapes' links. Project
//	@Description	admins only, and the project must be subscribed when subscriptions are on. A project keeps up to 50.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			template		body		diagramTemplateRequestBody	true	"the name and the diagram"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-templates [post]
//	@Router			/teams/{teamId}/diagram-templates [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-templates [post]
//	@Router			/organizations/{orgId}/diagram-templates [post]
func (s *Service) handleDiagramTemplateCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName)
		if !ok || !s.confirmPaid(w, r, ownerScope(pathName, ids[0])) {
			return
		}
		body, ok := s.templateName(w, r)
		if !ok {
			return
		}
		if validate.Var(body.DiagramID, "required,uuid") != nil {
			s.diagramFailure(w, r, "create diagram template", thunderdome.ErrDiagramNotFound)
			return
		}
		err := s.DiagramDataSvc.CreateDiagramTemplate(r.Context(), ownerScope(pathName, ids[0]), body.DiagramID, sessionUserID(r), body.Name)
		if err != nil {
			s.diagramFailure(w, r, "create diagram template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramTemplateRename renames a diagram template
//
//	@Summary		Rename Diagram Template
//	@Description	renames a diagram template. Project admins only, and the project must be subscribed when subscriptions
//	@Description	are on.
//	@Tags			diagram
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			templateId		path		string						true	"the template ID"
//	@Param			template		body		diagramTemplateRequestBody	true	"the new name"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-templates/{templateId} [put]
//	@Router			/teams/{teamId}/diagram-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-templates/{templateId} [put]
//	@Router			/organizations/{orgId}/diagram-templates/{templateId} [put]
func (s *Service) handleDiagramTemplateRename(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "templateId")
		if !ok || !s.confirmPaid(w, r, ownerScope(pathName, ids[0])) {
			return
		}
		body, ok := s.templateName(w, r)
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.RenameDiagramTemplate(r.Context(), ownerScope(pathName, ids[0]), ids[1], body.Name); err != nil {
			s.diagramFailure(w, r, "rename diagram template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramTemplateDelete removes a diagram template
//
//	@Summary		Delete Diagram Template
//	@Description	removes a diagram template, leaving the diagrams made from it. Project admins only. It is not a premium
//	@Description	feature, so that what a subscription made can be removed after it ends.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			templateId		path		string	true	"the template ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagram-templates/{templateId} [delete]
//	@Router			/teams/{teamId}/diagram-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagram-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagram-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagram-templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/diagram-templates/{templateId} [delete]
func (s *Service) handleDiagramTemplateDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "templateId")
		if !ok {
			return
		}
		if err := s.DiagramDataSvc.DeleteDiagramTemplate(r.Context(), ownerScope(pathName, ids[0]), ids[1]); err != nil {
			s.diagramFailure(w, r, "delete diagram template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
