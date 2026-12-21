package scimapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

var validate = validator.New()

type statusResponse struct {
	// Config is null while provisioning is off
	Config *thunderdome.OrgSCIMConfig `json:"config"`
	// Ready is whether the organization has SSO turned on and a verified domain, which provisioning needs
	Ready bool `json:"ready"`
	// BaseURL is the SCIM address to give the identity provider
	BaseURL string `json:"baseUrl"`
} //	@name	scimapi.statusResponse

type tokenResponse struct {
	// Token is returned only now, only its hash is kept
	Token string `json:"token"`
} //	@name	scimapi.tokenResponse

type applyRequestBody struct {
	Version string `json:"version" validate:"required,hexadecimal,len=64"`
}

type saveRequestBody struct {
	ReportingRoleID string `json:"reportingRoleId" validate:"omitempty,uuid"`
} //	@name	scimapi.saveRequestBody

type approveRequestBody struct {
	// IDs are the SCIM users whose held changes the admin saw and approves
	IDs []string `json:"ids" validate:"required,min=1,max=1000,dive,uuid"`
} //	@name	scimapi.approveRequestBody

type waitingUser struct {
	ID       string `json:"id"`
	UserName string `json:"userName"`
	Name     string `json:"name"`
	// Held is whether disabling them waits for approval, and Deleted whether the provider deleted them
	Held    bool   `json:"held"`
	Deleted bool   `json:"deleted"`
	Issue   string `json:"issue"`
} //	@name	scimapi.waitingUser

func (s *Service) adminFailure(w http.ResponseWriter, r *http.Request, err error, action string) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{thunderdome.ErrSCIMRequiresSSO, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrSCIMRoleInvalid, http.StatusBadRequest, web.EINVALID},
		{thunderdome.ErrSCIMNotOn, http.StatusNotFound, web.ENOTFOUND},
		{thunderdome.ErrSCIMAlreadyApplied, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSCIMPreviewChanged, http.StatusConflict, web.ECONFLICT},
		{thunderdome.ErrSCIMNotApplied, http.StatusConflict, web.ECONFLICT},
	} {
		if errors.Is(err, known.err) {
			web.Failure(w, known.status, web.Errorf(known.code, known.err.Error()))
			return
		}
	}
	s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("organization_id", r.PathValue("orgId")))
	web.Failure(w, http.StatusInternalServerError, err)
}

// ids returns the organization of the path and the signed in admin
func ids(r *http.Request) (orgID string, userID string) {
	userID, _ = r.Context().Value(web.ContextKeyUserID).(string)

	return r.PathValue("orgId"), userID
}

func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	err := json.NewDecoder(r.Body).Decode(into)
	if err == nil {
		err = validate.Struct(into)
	}
	if err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// handleGetSCIM returns the organization's provisioning
//
//	@Summary		Get Organization SCIM
//	@Description	Gets the organization's SCIM provisioning and the address to give its identity provider
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{data=scimapi.statusResponse}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim [get]
func (s *Service) handleGetSCIM() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, _ := ids(r)
		config, err := s.DataSvc.Config(r.Context(), orgID)
		if err != nil {
			s.adminFailure(w, r, err, "handleGetSCIM")
			return
		}
		ready, err := s.DataSvc.Ready(r.Context(), orgID)
		if err != nil {
			s.adminFailure(w, r, err, "handleGetSCIM")
			return
		}
		web.Success(w, http.StatusOK, statusResponse{Config: config, Ready: ready, BaseURL: s.location()}, nil)
	}
}

// handleSaveSCIM changes the organization's provisioning settings
//
//	@Summary		Save Organization SCIM
//	@Description	Picks the organization wide reporting role given to a manager who holds none
//	@Tags			organization
//	@Accept			json
//	@Produce		json
//	@Param			orgId		path	string					true	"organization id"
//	@Param			settings	body	scimapi.saveRequestBody	true	"settings"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim [put]
func (s *Service) handleSaveSCIM() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID := ids(r)
		var body saveRequestBody
		if !decode(w, r, &body) {
			return
		}
		if err := s.DataSvc.SetReportingRole(r.Context(), orgID, userID, body.ReportingRoleID); err != nil {
			s.adminFailure(w, r, err, "handleSaveSCIM")
			return
		}
		ctx := context.WithoutCancel(r.Context())
		if err := s.Reconciler.Reconcile(ctx, orgID); err != nil {
			s.Logger.Ctx(ctx).Error("handleSaveSCIM reconcile error", zap.Error(err), zap.String("organization_id", orgID))
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleTurnOffSCIM turns provisioning off
//
//	@Summary		Turn Off Organization SCIM
//	@Description	Turns SCIM provisioning off, its token stops working. Members stay as they are.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim [delete]
func (s *Service) handleTurnOffSCIM() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID := ids(r)
		if err := s.DataSvc.TurnOff(r.Context(), orgID, userID); err != nil {
			s.adminFailure(w, r, err, "handleTurnOffSCIM")
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCreateToken makes the identity provider's token
//
//	@Summary		Create Organization SCIM Token
//	@Description	Turns SCIM on with a new token, or rotates the token. It is only returned now.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{data=scimapi.tokenResponse}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/token [post]
func (s *Service) handleCreateToken() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID := ids(r)
		token, err := s.DataSvc.CreateToken(r.Context(), orgID, userID)
		if err != nil {
			s.adminFailure(w, r, err, "handleCreateToken")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, tokenResponse{Token: token}, nil)
	}
}

// handlePreview returns what applying would change
//
//	@Summary		Preview Organization SCIM
//	@Description	Lists the changes what the identity provider sent would make, without making them
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{data=scim.Preview}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/preview [get]
func (s *Service) handlePreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, _ := ids(r)
		preview, err := s.Reconciler.Preview(r.Context(), orgID)
		if err != nil {
			s.adminFailure(w, r, err, "handlePreview")
			return
		}
		web.Success(w, http.StatusOK, preview, nil)
	}
}

// handleApply applies the first sync
//
//	@Summary		Apply Organization SCIM
//	@Description	Makes the previewed changes. Later changes from the identity provider are then applied as they come.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string						true	"organization id"
//	@Param			preview	body	scimapi.applyRequestBody	true	"the preview to apply"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/apply [post]
func (s *Service) handleApply() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID := ids(r)
		var body applyRequestBody
		if !decode(w, r, &body) {
			return
		}
		ctx := context.WithoutCancel(r.Context())
		err := s.Reconciler.Apply(ctx, orgID, userID, body.Version, func(ctx context.Context) error {
			return s.DataSvc.MarkApplied(ctx, orgID)
		})
		if err != nil {
			s.adminFailure(w, r, err, "handleApply")
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleApprove makes changes held for approval
//
//	@Summary		Approve Organization SCIM Changes
//	@Description	Disables the members held because too many would have been at once
//	@Tags			organization
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path	string						true	"organization id"
//	@Param			users	body	scimapi.approveRequestBody	true	"SCIM users to approve"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/approve [post]
func (s *Service) handleApprove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, userID := ids(r)
		var body approveRequestBody
		if !decode(w, r, &body) {
			return
		}
		if err := s.Reconciler.Approve(context.WithoutCancel(r.Context()), orgID, userID, body.IDs); err != nil {
			s.adminFailure(w, r, err, "handleApprove")
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleWaiting lists what needs an admin
//
//	@Summary		List Organization SCIM Waiting Users
//	@Description	Lists users held for approval, and those a change couldn't be made for
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{data=[]scimapi.waitingUser}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/waiting [get]
func (s *Service) handleWaiting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, _ := ids(r)
		records, err := s.DataSvc.Waiting(r.Context(), orgID)
		if err != nil {
			s.adminFailure(w, r, err, "handleWaiting")
			return
		}
		users := make([]waitingUser, 0, len(records))
		for _, u := range records {
			users = append(users, waitingUser{
				ID: u.ID, UserName: u.UserName, Name: u.DisplayName, Held: u.Held, Deleted: u.Deleted != nil, Issue: u.Issue,
			})
		}
		web.Success(w, http.StatusOK, users, nil)
	}
}

// handleLog returns the audit log
//
//	@Summary		Get Organization SCIM Audit Log
//	@Description	Lists what SCIM and its admins changed, newest first
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Param			limit	query	int		false	"entries, at most 100"
//	@Param			offset	query	int		false	"entries to skip"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.OrgSCIMAuditEvent}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/log [get]
func (s *Service) handleLog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, _ := ids(r)
		limit := min(max(queryInt(r, "limit", 50), 1), 100)
		events, err := s.DataSvc.AuditList(r.Context(), orgID, limit, max(queryInt(r, "offset", 0), 0))
		if err != nil {
			s.adminFailure(w, r, err, "handleLog")
			return
		}
		web.Success(w, http.StatusOK, events, nil)
	}
}

// handleSyncedFields returns what the identity provider keeps of members
//
//	@Summary		List Organization SCIM Synced Fields
//	@Description	Lists the members' fields the identity provider keeps, which are read only
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path	string	true	"organization id"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.SCIMSyncedFields}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/scim/synced-fields [get]
func (s *Service) handleSyncedFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, _ := ids(r)
		fields, err := s.DataSvc.SyncedFields(r.Context(), orgID, "")
		if err != nil {
			s.adminFailure(w, r, err, "handleSyncedFields")
			return
		}
		web.Success(w, http.StatusOK, fields, nil)
	}
}
