package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiTemplateRequestBody struct {
	// PageID is the page to copy
	PageID string `json:"pageId" validate:"required,uuid"`
	Name   string `json:"name" validate:"required"`
} //	@name	http.wikiTemplateRequestBody

// wikiTemplate reads which wiki and which of its templates a request is about, answering for itself when it can't
func (s *Service) wikiTemplate(w http.ResponseWriter, r *http.Request, pathName string) (wikiID string,
	templateID string, ok bool,
) {
	access, ok := s.wikiRequest(w, r, pathName)
	if !ok {
		return "", "", false
	}
	ids, ok := web.PathIDs(w, r, "templateId")
	if !ok {
		return "", "", false
	}
	wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), access.scope)
	if err != nil {
		s.wikiFailure(w, r, "get wiki", err)
		return "", "", false
	}

	return wikiID, ids[0], true
}

// handleGetWikiTemplates gets the names of a wiki's page templates
//
//	@Summary		Get Wiki Templates
//	@Description	gets the templates a new page of the wiki can start with, by name
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiTemplateSummary}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/templates [get]
//	@Router			/teams/{teamId}/wiki/templates [get]
//	@Router			/organizations/{orgId}/wiki/templates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/templates [get]
func (s *Service) handleGetWikiTemplates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki", err)
			return
		}
		templates, err := s.WikiDataSvc.ListTemplates(r.Context(), wikiID)
		if err != nil {
			s.wikiFailure(w, r, "list wiki templates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// handleGetWikiTemplate gets one of a wiki's page templates, with its content
//
//	@Summary		Get Wiki Template
//	@Description	gets what a new page started from the template holds
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			templateId		path		string	true	"the template ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiTemplate}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/templates/{templateId} [get]
//	@Router			/teams/{teamId}/wiki/templates/{templateId} [get]
//	@Router			/organizations/{orgId}/wiki/templates/{templateId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/templates/{templateId} [get]
func (s *Service) handleGetWikiTemplate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, templateID, ok := s.wikiTemplate(w, r, pathName)
		if !ok {
			return
		}
		template, err := s.WikiDataSvc.GetTemplate(r.Context(), wikiID, templateID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki template", err)
			return
		}

		web.Success(w, http.StatusOK, template, nil)
	}
}

// handleWikiTemplateCreate saves a wiki page as a template
//
//	@Summary		Create Wiki Template
//	@Description	copies what a page holds as a template new pages can start with. A wiki has at most 50, of names that
//	@Description	differ. Admins of the owner only, and it must be subscribed when subscriptions are on.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			template		body		wikiTemplateRequestBody	true	"the page to copy and the template's name"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiTemplateSummary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/templates [post]
//	@Router			/teams/{teamId}/wiki/templates [post]
//	@Router			/organizations/{orgId}/wiki/templates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/templates [post]
func (s *Service) handleWikiTemplateCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		paid, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "check wiki subscription", err)
			return
		}
		if !paid {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}

		var body wikiTemplateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		name, err := thunderdome.WikiTemplateName(body.Name)
		if err != nil {
			s.wikiFailure(w, r, "validate wiki template", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki", err)
			return
		}
		id, err := s.WikiDataSvc.CreateTemplate(r.Context(), wikiID, body.PageID, name)
		if err != nil {
			s.wikiFailure(w, r, "create wiki template", err)
			return
		}

		web.Success(w, http.StatusOK, thunderdome.WikiTemplateSummary{ID: id, Name: name}, nil)
	}
}

// handleWikiTemplateDelete removes a wiki page template
//
//	@Summary		Delete Wiki Template
//	@Description	removes a template, the pages started from it are left as they are. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			templateId		path		string	true	"the template ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/templates/{templateId} [delete]
//	@Router			/teams/{teamId}/wiki/templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/wiki/templates/{templateId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/templates/{templateId} [delete]
func (s *Service) handleWikiTemplateDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wikiID, templateID, ok := s.wikiTemplate(w, r, pathName)
		if !ok {
			return
		}
		if err := s.WikiDataSvc.DeleteTemplate(r.Context(), wikiID, templateID); err != nil {
			s.wikiFailure(w, r, "delete wiki template", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type wikiTemplateUpdateRequestBody struct {
	Name string `json:"name" validate:"required"`
	// Format is rich, the default, or markdown
	Format   string `json:"format" validate:"omitempty,oneof=rich markdown"`
	BodyHTML string `json:"bodyHtml"`
	Markdown string `json:"markdown"`
} //	@name	http.wikiTemplateUpdateRequestBody

// handleWikiTemplateUpdate changes a wiki page template
//
//	@Summary		Update Wiki Template
//	@Description	changes a template's name and body, written as rich text or Markdown, as a page's is saved. The name
//	@Description	has to differ from the wiki's other templates'. Pages started from it are left as they are. Admins of
//	@Description	the owner only, and it must be subscribed when subscriptions are on.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			templateId		path		string							true	"the template ID"
//	@Param			template		body		wikiTemplateUpdateRequestBody	true	"the template's name and body"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiTemplateSummary}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/templates/{templateId} [put]
//	@Router			/teams/{teamId}/wiki/templates/{templateId} [put]
//	@Router			/organizations/{orgId}/wiki/templates/{templateId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/templates/{templateId} [put]
func (s *Service) handleWikiTemplateUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		paid, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "check wiki subscription", err)
			return
		}
		if !paid {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}
		ids, ok := web.PathIDs(w, r, "templateId")
		if !ok {
			return
		}

		var body wikiTemplateUpdateRequestBody
		if !s.decodeWikiPage(w, r, &body) {
			return
		}
		name, err := thunderdome.WikiTemplateName(body.Name)
		if err != nil {
			s.wikiFailure(w, r, "validate wiki template", err)
			return
		}
		// the name stands in for a title, which a template doesn't have, to have the body checked as a page's is
		input := thunderdome.WikiPageInput{Title: name, Format: body.Format, BodyHTML: body.BodyHTML, Markdown: body.Markdown}
		if err := input.Normalize(); err != nil {
			s.wikiFailure(w, r, "validate wiki template", err)
			return
		}
		wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), access.scope)
		if err != nil {
			s.wikiFailure(w, r, "get wiki", err)
			return
		}
		if err := s.WikiDataSvc.UpdateTemplate(r.Context(), wikiID, ids[0], name, input); err != nil {
			s.wikiFailure(w, r, "update wiki template", err)
			return
		}

		web.Success(w, http.StatusOK, thunderdome.WikiTemplateSummary{ID: ids[0], Name: name}, nil)
	}
}
