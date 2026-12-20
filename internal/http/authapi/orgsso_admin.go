package authapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// maxOrgSSOAdminPage is the most organizations the instance admin overview returns at once
const maxOrgSSOAdminPage = 100

// orgSSOAlreadyStopped is returned when there is nothing for an instance admin to stop
const orgSSOAlreadyStopped = "SSO_ALREADY_STOPPED"

type orgSSOAdminStatus struct {
	// Available is whether organizations can set up SSO on this server
	Available bool `json:"available"`
	// Reasons are why it isn't: disabled, auth_method, organizations or aes_key
	Reasons []string `json:"reasons"`
	// EmailConfirmation is whether the server sends email, which confirming an email the identity provider didn't
	// verify, and moving identities to another identity provider, need
	EmailConfirmation bool `json:"emailConfirmation"`
	// SubscriptionRequired is whether an organization needs a subscription to use SSO
	SubscriptionRequired bool `json:"subscriptionRequired"`
	// AllowedPrivateNetworks is how many private address ranges identity providers may be reached at
	AllowedPrivateNetworks int `json:"allowedPrivateNetworks"`
} //	@name	http.orgSSOAdminStatus

type orgSSOAdminResponse struct {
	Status        orgSSOAdminStatus             `json:"status"`
	Organizations []*thunderdome.OrgSSOOverview `json:"organizations"`
} //	@name	http.orgSSOAdminResponse

// handleAdminGetOrgSSO gets whether organization SSO works on this server and the organizations that set it up
//
//	@Summary		Get Organization SSO Overview
//	@Description	Gets whether organizations can set up SSO on this server, and why not, and the organizations that
//	@Description	did, with whether it is on and required, their domains and how many accounts have linked. Admins
//	@Description	only, from a signed in session.
//	@Tags			admin
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return, up to 100"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=orgSSOAdminResponse}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/organization-sso [get]
func (s *Service) handleAdminGetOrgSSO() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)
		if limit > maxOrgSSOAdminPage {
			limit = maxOrgSSOAdminPage
		}

		reasons := s.Config.OrgSSOUnavailable
		if reasons == nil {
			reasons = make([]string, 0)
		}
		res := orgSSOAdminResponse{
			Status: orgSSOAdminStatus{
				Available:              s.Config.OrgSSOEnabled && s.OrgSSODataSvc != nil,
				Reasons:                reasons,
				EmailConfirmation:      s.Config.SMTPEnabled,
				SubscriptionRequired:   s.Config.SubscriptionsEnabled,
				AllowedPrivateNetworks: len(s.Config.OrgSSOAllowedPrefixes),
			},
			Organizations: make([]*thunderdome.OrgSSOOverview, 0),
		}

		count := 0
		if res.Status.Available {
			overview, total, err := s.OrgSSODataSvc.ListOverview(ctx, limit, offset)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleAdminGetOrgSSO error", zap.Error(err))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
			for _, o := range overview {
				o.Subscribed = s.orgSSOSubscribed(ctx, o.OrganizationID)
			}
			res.Organizations, count = overview, total
		}

		web.Success(w, http.StatusOK, res, &web.Pagination{Count: count, Limit: limit, Offset: offset})
	}
}

// handleAdminOrgSSOUnenforce stops an organization requiring its SSO
//
//	@Summary		Stop Requiring Organization SSO
//	@Description	Stops an organization requiring its SSO, so its members can sign in other ways again, for when its
//	@Description	identity provider is down and no break-glass admin can sign in. SSO stays on and the organization's
//	@Description	break-glass admin is cleared. Recorded in the organization's SSO audit log. Admins only, from a signed
//	@Description	in session.
//	@Tags			admin
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrgSSOConfig}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/organizations/{orgId}/sso/unenforce [post]
func (s *Service) handleAdminOrgSSOUnenforce() http.HandlerFunc {
	return s.adminOrgSSOStop(false)
}

// handleAdminOrgSSODisable turns an organization's SSO off
//
//	@Summary		Turn Off Organization SSO
//	@Description	Turns an organization's SSO off and ends the sessions that came through it, for when its identity
//	@Description	provider can't be fixed by its admins. Its configuration, domains and linked accounts are kept, and
//	@Description	so are API keys made in SSO sessions. Recorded in the organization's SSO audit log. Admins only,
//	@Description	from a signed in session.
//	@Tags			admin
//	@Produce		json
//	@Param			orgId	path	string	true	"the organization ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.OrgSSOConfig}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/organizations/{orgId}/sso/disable [post]
func (s *Service) handleAdminOrgSSODisable() http.HandlerFunc {
	return s.adminOrgSSOStop(true)
}

// adminOrgSSOStop is what an instance admin can do about an organization's SSO: turn it off, or only stop it being
// required. Neither needs the organization's admins, who may be locked out, and neither can turn anything on or
// change how anyone signs in, so an instance admin can't use it to get into an account.
func (s *Service) adminOrgSSOStop(disable bool) http.HandlerFunc {
	action := "unenforce"
	if disable {
		action = "disable"
	}

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID := r.PathValue("orgId")
		adminID := ctx.Value(web.ContextKeyUserID).(string)

		if err := validate.Var(orgID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !s.Config.OrgSSOEnabled || s.OrgSSODataSvc == nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrOrgSSOUnavailable.Error()))
			return
		}

		cfg, err := s.OrgSSODataSvc.GetConfig(ctx, orgID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "adminOrgSSOStop error", zap.String("organization_id", orgID),
				zap.String("session_user_id", adminID))
			return
		}
		if (disable && !cfg.Enabled) || (!disable && !cfg.Enforced) {
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, orgSSOAlreadyStopped))
			return
		}

		// turning it off keeps it off, stopping the requirement leaves it on
		revoked, err := s.OrgSSODataSvc.SetStatus(ctx, orgID, adminID, !disable, false, "", false)
		if err != nil {
			s.orgSSOFailure(w, r, err, "adminOrgSSOStop error", zap.String("organization_id", orgID),
				zap.String("session_user_id", adminID))
			return
		}
		s.orgSSOEnded(orgID, revoked)

		s.Logger.Ctx(ctx).Warn("instance admin stopped organization sso", zap.String("organization_id", orgID),
			zap.String("session_user_id", adminID), zap.String("action", action))
		if err := s.OrgSSODataSvc.Audit(ctx, orgID, adminID, thunderdome.OrgSSOEventAdminAction,
			map[string]string{"action": action}); err != nil {
			s.Logger.Ctx(ctx).Error("adminOrgSSOStop audit error", zap.Error(err), zap.String("organization_id", orgID))
		}

		cfg, err = s.OrgSSODataSvc.GetConfig(ctx, orgID)
		if err != nil {
			s.orgSSOFailure(w, r, err, "adminOrgSSOStop error", zap.String("organization_id", orgID))
			return
		}

		web.Success(w, http.StatusOK, cfg, nil)
	}
}
