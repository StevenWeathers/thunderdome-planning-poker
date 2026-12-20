package retroapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"go.uber.org/zap"
)

// confirmSettingsTemplate is confirmRetroTemplate for default settings, where choosing a template is optional
func (s *Service) confirmSettingsTemplate(w http.ResponseWriter, r *http.Request, templateID *string) bool {
	return templateID == nil || *templateID == "" || s.confirmRetroTemplate(w, r, *templateID)
}

// confirmRetroTemplate rejects the request unless the retro may use the template. It writes the failure response.
func (s *Service) confirmRetroTemplate(w http.ResponseWriter, r *http.Request, templateID string) bool {
	ctx := r.Context()
	template, err := s.RetroTemplateDataSvc.GetTemplateByID(ctx, templateID)
	if err != nil {
		s.Logger.Ctx(ctx).Warn("confirmRetroTemplate error", zap.Error(err), zap.String("template_id", templateID))
	}

	var organizationID, teamID string
	if err == nil && template.OrganizationID != nil {
		organizationID = *template.OrganizationID
	}
	if err == nil && template.TeamID != nil {
		teamID = *template.TeamID
	}
	if err != nil || !access.OwnedByRequestScope(r, template.IsPublic, organizationID, teamID) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "RETRO_TEMPLATE_NOT_FOUND"))
		return false
	}

	return true
}
