package orgapi

import (
	"context"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The outbound webhooks of an organization tell of changes to its people. They share the project webhooks' request
// body, limits and errors, and are for the organization's admins only.

// organizationWebhookIDs reads the organization's ID from the route and the others named
func (s *Service) organizationWebhookIDs(w http.ResponseWriter, r *http.Request, more ...string) ([]string, bool) {
	return web.PathIDs(w, r, append([]string{"orgId"}, more...)...)
}

// confirmOrganizationWebhookSubscribed rejects what only a subscribed organization may do, with bypass for global
// admins. It writes the failure response.
func (s *Service) confirmOrganizationWebhookSubscribed(w http.ResponseWriter, r *http.Request, orgID string) bool {
	ctx := r.Context()
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType ||
		!s.Config.SubscriptionsEnabled {
		return true
	}

	subscribed, err := s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, orgID)
	if err != nil {
		s.Logger.Ctx(ctx).Error("check organization webhook subscription error", zap.Error(err))
		web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, "INTERNAL_ERROR"))
		return false
	}
	if !subscribed {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_SUBSCRIPTION_REQUIRED"))
		return false
	}

	return true
}

// handleGetOrganizationWebhooks gets the outbound webhooks of an organization
//
//	@Summary		Get Organization Outbound Webhooks
//	@Description	gets the addresses an organization tells of changes to its people, never their secrets.
//	@Description	Organization admins only.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.ProjectWebhook}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks [get]
func (s *Service) handleGetOrganizationWebhooks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r)
		if !ok {
			return
		}

		webhooks, err := s.OrganizationWebhookDataSvc.ListOrganizationWebhooks(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list organization webhooks", err)
			return
		}

		web.Success(w, http.StatusOK, webhooks, nil)
	}
}

// handleOrganizationWebhookCreate adds an outbound webhook to an organization
//
//	@Summary		Create Organization Outbound Webhook
//	@Description	adds an address that an organization tells of changes to its people, signing what it sends with a
//	@Description	secret that is in the response only and can't be read again. Events are member.roles_changed,
//	@Description	member.reporting_line_changed, member.joined, member.left, member.disabled and member.enabled, which
//	@Description	carry IDs and what changed only. An organization has at most 10. Organization admins only, and the
//	@Description	organization must be subscribed when subscriptions are on.
//	@Tags			organization
//	@Accept			json
//	@Produce		json
//	@Param			orgId	path		string							true	"the organization ID"
//	@Param			webhook	body		web.ProjectWebhookRequestBody	true	"the address and events"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks [post]
func (s *Service) handleOrganizationWebhookCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r)
		if !ok {
			return
		}
		var body web.ProjectWebhookRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Trim()
		if !s.confirmOrganizationWebhookSubscribed(w, r, ids[0]) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		webhook, err := s.OrganizationWebhookDataSvc.CreateOrganizationWebhook(
			r.Context(), ids[0], userID, body.URL, body.Events)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create organization webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleOrganizationWebhookUpdate changes an outbound webhook
//
//	@Summary		Update Organization Outbound Webhook
//	@Description	changes where an outbound webhook is sent, what, and whether it is on. Organization admins only, and
//	@Description	the organization must be subscribed when subscriptions are on to turn one on.
//	@Tags			organization
//	@Accept			json
//	@Produce		json
//	@Param			orgId		path		string							true	"the organization ID"
//	@Param			webhookId	path		string							true	"the webhook ID"
//	@Param			webhook		body		web.ProjectWebhookRequestBody	true	"the address, events and whether it is on"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId} [put]
func (s *Service) handleOrganizationWebhookUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r, "webhookId")
		if !ok {
			return
		}
		var body web.ProjectWebhookRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Trim()
		active := body.Active == nil || *body.Active
		// turning one off is always allowed, so that a subscription ending doesn't leave it running
		if active && !s.confirmOrganizationWebhookSubscribed(w, r, ids[0]) {
			return
		}

		webhook, err := s.OrganizationWebhookDataSvc.UpdateOrganizationWebhook(
			r.Context(), ids[0], ids[1], body.URL, body.Events, active)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update organization webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// organizationWebhookAction is the handlers that do something to one webhook and answer with nothing. paid ones are
// refused to an organization without a subscription when subscriptions are on.
func (s *Service) organizationWebhookAction(action string, paid bool,
	do func(ctx context.Context, ids []string) error, more ...string,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r, more...)
		if !ok || paid && !s.confirmOrganizationWebhookSubscribed(w, r, ids[0]) {
			return
		}

		if err := do(r.Context(), ids); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, action, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOrganizationWebhookDelete removes an outbound webhook
//
//	@Summary		Delete Organization Outbound Webhook
//	@Description	removes an outbound webhook and what was waiting to be sent to it. Organization admins only.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId} [delete]
func (s *Service) handleOrganizationWebhookDelete() http.HandlerFunc {
	return s.organizationWebhookAction("delete organization webhook", false,
		func(ctx context.Context, ids []string) error {
			return s.OrganizationWebhookDataSvc.DeleteOrganizationWebhook(ctx, ids[0], ids[1])
		}, "webhookId")
}

// handleOrganizationWebhookRotate replaces the secret of an outbound webhook
//
//	@Summary		Rotate Organization Outbound Webhook Secret
//	@Description	replaces the secret an outbound webhook is signed with, so that the old one stops working. The new
//	@Description	secret is in the response only. Organization admins only.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId}/secret [post]
func (s *Service) handleOrganizationWebhookRotate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r, "webhookId")
		if !ok {
			return
		}

		webhook, err := s.OrganizationWebhookDataSvc.RotateOrganizationWebhookSecret(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "rotate organization webhook secret", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleOrganizationWebhookPing sends a test event to an outbound webhook
//
//	@Summary		Test Organization Outbound Webhook
//	@Description	queues a ping event for an outbound webhook, to try its address and secret. Organization admins only,
//	@Description	and the organization must be subscribed when subscriptions are on.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId}/ping [post]
func (s *Service) handleOrganizationWebhookPing() http.HandlerFunc {
	return s.organizationWebhookAction("ping organization webhook", true,
		func(ctx context.Context, ids []string) error {
			return s.OrganizationWebhookDataSvc.PingOrganizationWebhook(ctx, ids[0], ids[1])
		}, "webhookId")
}

// handleGetOrganizationWebhookDeliveries gets what was sent to an outbound webhook
//
//	@Summary		Get Organization Outbound Webhook Deliveries
//	@Description	gets the events sent to an outbound webhook and how each ended, newest first. They are kept for 30
//	@Description	days. Organization admins only.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Param			limit		query		int		false	"Max number of results to return, at most 50"
//	@Param			offset		query		int		false	"Starting point to return rows from"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.WebhookDelivery}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId}/deliveries [get]
func (s *Service) handleGetOrganizationWebhookDeliveries() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.organizationWebhookIDs(w, r, "webhookId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, web.WebhookDeliveriesMaxLimit)

		deliveries, count, err := s.OrganizationWebhookDataSvc.ListOrganizationWebhookDeliveries(
			r.Context(), ids[0], ids[1], limit, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list organization webhook deliveries", err)
			return
		}

		web.Success(w, http.StatusOK, deliveries, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleOrganizationWebhookRedeliver sends a delivery again
//
//	@Summary		Redeliver Organization Outbound Webhook Delivery
//	@Description	queues what was sent in a delivery to be sent again, as a new delivery. Organization admins only, and
//	@Description	the organization must be subscribed when subscriptions are on.
//	@Tags			organization
//	@Produce		json
//	@Param			orgId		path		string	true	"the organization ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Param			deliveryId	path		string	true	"the delivery ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
func (s *Service) handleOrganizationWebhookRedeliver() http.HandlerFunc {
	return s.organizationWebhookAction("redeliver organization webhook", true,
		func(ctx context.Context, ids []string) error {
			return s.OrganizationWebhookDataSvc.RedeliverOrganizationWebhook(ctx, ids[0], ids[1], ids[2])
		}, "webhookId", "deliveryId")
}

// organizationWebhookRoutes registers the outbound webhooks of an organization, for its admins
func (s *Service) organizationWebhookRoutes(router *http.ServeMux, path string,
	admin func(http.HandlerFunc) http.HandlerFunc,
) {
	hooks := path + "/outbound-webhooks"
	router.Handle("GET "+hooks, admin(s.handleGetOrganizationWebhooks()))
	router.Handle("POST "+hooks, admin(s.handleOrganizationWebhookCreate()))
	router.Handle("PUT "+hooks+"/{webhookId}", admin(s.handleOrganizationWebhookUpdate()))
	router.Handle("DELETE "+hooks+"/{webhookId}", admin(s.handleOrganizationWebhookDelete()))
	router.Handle("POST "+hooks+"/{webhookId}/secret", admin(s.handleOrganizationWebhookRotate()))
	router.Handle("POST "+hooks+"/{webhookId}/ping", admin(s.handleOrganizationWebhookPing()))
	router.Handle("GET "+hooks+"/{webhookId}/deliveries", admin(s.handleGetOrganizationWebhookDeliveries()))
	router.Handle("POST "+hooks+"/{webhookId}/deliveries/{deliveryId}/redeliver",
		admin(s.handleOrganizationWebhookRedeliver()))
}
