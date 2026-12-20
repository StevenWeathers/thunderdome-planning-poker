package orgapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// setupOrganization reads the organization a setup request is for, having answered when there is none
func (s *Service) setupOrganization(w http.ResponseWriter, r *http.Request) (string, bool) {
	if !s.Config.OrganizationsEnabled {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
		return "", false
	}
	orgID := r.PathValue("orgId")
	if err := validate.Var(orgID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}

	return orgID, true
}

func (s *Service) setupFailure(w http.ResponseWriter, r *http.Request, action string, orgID string, err error) {
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
		zap.String("session_user_id", web.SessionUserID(r)), zap.String("organization_id", orgID))
	web.Failure(w, http.StatusInternalServerError, err)
}

// handleGetOrganizationSetup gets how far the setting up of an organization has got
//
//	@Summary		Get Organization Setup Checklist
//	@Description	get which steps of setting up an organization are done, and whether an admin dismissed the checklist
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrganizationSetup}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/setup-checklist [get]
func (s *Service) handleGetOrganizationSetup() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, ok := s.setupOrganization(w, r)
		if !ok {
			return
		}

		setup, err := s.OrganizationDataSvc.OrganizationSetup(r.Context(), orgID)
		if err != nil {
			s.setupFailure(w, r, "handleGetOrganizationSetup", orgID, err)
			return
		}

		web.Success(w, http.StatusOK, setup, nil)
	}
}

// handleDismissOrganizationSetup puts an organization's setup checklist away
//
//	@Summary		Dismiss Organization Setup Checklist
//	@Description	dismisses the setup checklist for the organization's admins
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/setup-checklist [delete]
func (s *Service) handleDismissOrganizationSetup() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, ok := s.setupOrganization(w, r)
		if !ok {
			return
		}

		if err := s.OrganizationDataSvc.OrganizationSetupDismiss(r.Context(), orgID); err != nil {
			s.setupFailure(w, r, "handleDismissOrganizationSetup", orgID, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
