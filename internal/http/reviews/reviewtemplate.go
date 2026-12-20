package reviews

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *Service) reviewTemplateFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrReviewTemplateInvalid):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrReviewTemplateNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// reviewTemplateBody reads and checks the content of a template
func (s *Service) reviewTemplateBody(w http.ResponseWriter, r *http.Request) (thunderdome.ReviewTemplateContent, bool) {
	content := thunderdome.ReviewTemplateContent{}
	if !web.DecodeBody(w, r, &content) {
		return content, false
	}
	if err := content.Normalize(); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return content, false
	}

	return content, true
}

// handleGetReviewTemplates lists the review templates of an organization, department or team
//
//	@Summary		Get Review Templates
//	@Description	lists the review templates of the organization, and at a department's or team's path those of the
//	@Description	department or team as well as those it inherits, which are marked as not its own. The same is done
//	@Description	for a department at `/organizations/{orgId}/departments/{departmentId}/review-templates` and for a
//	@Description	team at `/teams/{teamId}/review-templates` and its organization and department paths. Admins only.
//	@Tags			review-templates
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ReviewTemplate}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-templates [get]
func (s *Service) handleGetReviewTemplates(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind])
		if !ok {
			return
		}

		templates, err := s.ReviewTemplateDataSvc.ReviewTemplates(r.Context(), kind, ids[0])
		if err != nil {
			s.reviewTemplateFailure(w, r, "handleGetReviewTemplates", err)
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// handleCreateReviewTemplate adds a review template
//
//	@Summary		Create Review Template
//	@Description	adds a review template to the organization, or at their paths to a department or team. On the
//	@Description	hosted service this needs a subscription. Admins only.
//	@Accept			json
//	@Tags			review-templates
//	@Produce		json
//	@Param			orgId		path		string								true	"the organization ID"
//	@Param			template	body		thunderdome.ReviewTemplateContent	true	"the template"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-templates [post]
func (s *Service) handleCreateReviewTemplate(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind])
		if !ok {
			return
		}
		content, ok := s.reviewTemplateBody(w, r)
		if !ok {
			return
		}

		id, err := s.ReviewTemplateDataSvc.ReviewTemplateCreate(r.Context(), kind, ids[0], web.SessionUserID(r), content)
		if err != nil {
			s.reviewTemplateFailure(w, r, "handleCreateReviewTemplate", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handleUpdateReviewTemplate saves a new version of a review template
//
//	@Summary		Update Review Template
//	@Description	saves a new version of a template the organization owns, or at their paths one a department or team
//	@Description	owns. Earlier versions are kept. On the hosted service this needs a subscription. Admins only.
//	@Accept			json
//	@Tags			review-templates
//	@Produce		json
//	@Param			orgId		path		string								true	"the organization ID"
//	@Param			templateId	path		string								true	"the template ID"
//	@Param			template	body		thunderdome.ReviewTemplateContent	true	"the template"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-templates/{templateId} [put]
func (s *Service) handleUpdateReviewTemplate(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "templateId")
		if !ok {
			return
		}
		content, ok := s.reviewTemplateBody(w, r)
		if !ok {
			return
		}

		err := s.ReviewTemplateDataSvc.ReviewTemplateUpdate(r.Context(), kind, ids[0], ids[1], web.SessionUserID(r), content)
		if err != nil {
			s.reviewTemplateFailure(w, r, "handleUpdateReviewTemplate", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDeleteReviewTemplate deletes a review template
//
//	@Summary		Delete Review Template
//	@Description	deletes a template the organization owns, or at their paths one a department or team owns. Admins
//	@Description	only.
//	@Tags			review-templates
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			templateId	path		string	true	"the template ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/review-templates/{templateId} [delete]
func (s *Service) handleDeleteReviewTemplate(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, web.ScopeFeaturePathNames[kind], "templateId")
		if !ok {
			return
		}

		if err := s.ReviewTemplateDataSvc.ReviewTemplateDelete(r.Context(), kind, ids[0], ids[1]); err != nil {
			s.reviewTemplateFailure(w, r, "handleDeleteReviewTemplate", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// registerReviewTemplateRoutes serves the review templates of organizations, departments and teams to their admins.
// Making and changing them needs a subscription, reading and deleting them doesn't.
func (s *Service) registerReviewTemplateRoutes(router *http.ServeMux, prefix string) {
	type wrap = func(http.HandlerFunc) http.HandlerFunc
	register := func(path string, kind thunderdome.ScopeFeatureKind, admin wrap, subscribed wrap) {
		path = prefix + path + "/review-templates"
		router.Handle("GET "+path, s.Guard.UserOnly(admin(s.handleGetReviewTemplates(kind))))
		router.Handle("POST "+path, s.Guard.UserOnly(admin(subscribed(s.handleCreateReviewTemplate(kind)))))
		router.Handle("PUT "+path+"/{templateId}", s.Guard.UserOnly(admin(subscribed(s.handleUpdateReviewTemplate(kind)))))
		router.Handle("DELETE "+path+"/{templateId}", s.Guard.UserOnly(admin(s.handleDeleteReviewTemplate(kind))))
	}

	register("/api/organizations/{orgId}", thunderdome.ScopeFeatureOrganization, s.Guard.OrgAdminOnly, s.Guard.SubscribedOrgOnly)
	register("/api/organizations/{orgId}/departments/{departmentId}", thunderdome.ScopeFeatureDepartment,
		s.Guard.DepartmentAdminOnly, s.Guard.SubscribedOrgOnly)
	teamAdmin := func(h http.HandlerFunc) http.HandlerFunc { return s.Guard.TeamUserOnly(s.Guard.TeamAdminOnly(h)) }
	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		register(teamPath, thunderdome.ScopeFeatureTeam, teamAdmin, s.Guard.SubscribedTeamOnly)
	}
}
