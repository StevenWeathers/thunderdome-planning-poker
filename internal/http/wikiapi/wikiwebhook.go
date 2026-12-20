package wikiapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The outbound webhooks of a team, department or organization tell of what happens in its wiki, as a project's do.
// They share the project webhooks' request body, limits and errors.

// confirmWikiWebhookSubscribed rejects what only a subscribed owner may do, with bypass for global admins. It writes
// the failure response.
func (s *Service) confirmWikiWebhookSubscribed(w http.ResponseWriter, r *http.Request, scope thunderdome.WikiScope,
) bool {
	ctx := r.Context()
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType ||
		!s.Config.SubscriptionsEnabled {
		return true
	}

	var subscribed bool
	var err error
	code := "ORGANIZATION_SUBSCRIPTION_REQUIRED"
	if scope.TeamID != "" {
		code = "TEAM_SUBSCRIPTION_REQUIRED"
		subscribed, err = s.TeamDataSvc.TeamIsSubscribed(ctx, scope.TeamID)
	} else {
		orgID := r.PathValue("orgId")
		if validate.Var(orgID, "required,uuid") != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_ORGANIZATION_ID"))
			return false
		}
		subscribed, err = s.OrganizationDataSvc.OrganizationIsSubscribed(ctx, orgID)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("check wiki webhook subscription error", zap.Error(err))
		web.Failure(w, http.StatusInternalServerError, web.Errorf(web.EINTERNAL, "INTERNAL_ERROR"))
		return false
	}
	if !subscribed {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, code))
		return false
	}

	return true
}

// wikiWebhookRequest reads the owner of the wiki from the route and the webhook's ID if the route has one
func (s *Service) wikiWebhookRequest(w http.ResponseWriter, r *http.Request, pathName string, more ...string,
) (thunderdome.WikiScope, []string, bool) {
	access, ok := s.wikiRequest(w, r, pathName)
	if !ok {
		return access.scope, nil, false
	}
	var ids []string
	if len(more) > 0 {
		if ids, ok = web.PathIDs(w, r, more...); !ok {
			return access.scope, nil, false
		}
	}

	return access.scope, ids, true
}

// handleGetWikiWebhooks gets the outbound webhooks of the owner of a wiki
//
//	@Summary		Get Wiki Outbound Webhooks
//	@Description	gets the addresses a team, department or organization tells of what happens in its wiki, never their
//	@Description	secrets. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.ProjectWebhook}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks [get]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks [get]
func (s *Service) handleGetWikiWebhooks(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, _, ok := s.wikiWebhookRequest(w, r, pathName)
		if !ok {
			return
		}

		webhooks, err := s.WikiDataSvc.ListWikiWebhooks(r.Context(), scope)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list wiki webhooks", err)
			return
		}

		web.Success(w, http.StatusOK, webhooks, nil)
	}
}

// handleWikiWebhookCreate adds an outbound webhook to the owner of a wiki
//
//	@Summary		Create Wiki Outbound Webhook
//	@Description	adds an address that a team, department or organization tells of what happens in its wiki, signing
//	@Description	what it sends with a secret that is in the response only and can't be read again. Events are
//	@Description	wiki.page_created, wiki.page_updated, wiki.page_moved, wiki.page_deleted, wiki.page_restored,
//	@Description	wiki.approval_requested and wiki.approval_decided. Pages that only some can read are never told of.
//	@Description	An owner has at most 10. Admins of the owner only, and the owner must be subscribed when
//	@Description	subscriptions are on.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's wiki"
//	@Param			webhook			body		web.ProjectWebhookRequestBody	true	"the address and events"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks [post]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks [post]
func (s *Service) handleWikiWebhookCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, _, ok := s.wikiWebhookRequest(w, r, pathName)
		if !ok {
			return
		}
		var body web.ProjectWebhookRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Trim()
		if !s.confirmWikiWebhookSubscribed(w, r, scope) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		webhook, err := s.WikiDataSvc.CreateWikiWebhook(r.Context(), scope, userID, body.URL, body.Events)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create wiki webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleWikiWebhookUpdate changes an outbound webhook
//
//	@Summary		Update Wiki Outbound Webhook
//	@Description	changes where an outbound webhook is sent, what, and whether it is on. Admins of the owner only, and
//	@Description	the owner must be subscribed when subscriptions are on to turn one on.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string							true	"the webhook ID"
//	@Param			webhook			body		web.ProjectWebhookRequestBody	true	"the address, events and whether it is on"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId} [put]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId} [put]
func (s *Service) handleWikiWebhookUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId")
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
		if active && !s.confirmWikiWebhookSubscribed(w, r, scope) {
			return
		}

		webhook, err := s.WikiDataSvc.UpdateWikiWebhook(r.Context(), scope, ids[0], body.URL, body.Events, active)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update wiki webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleWikiWebhookDelete removes an outbound webhook
//
//	@Summary		Delete Wiki Outbound Webhook
//	@Description	removes an outbound webhook and what was waiting to be sent to it. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string	true	"the webhook ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId} [delete]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId} [delete]
func (s *Service) handleWikiWebhookDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId")
		if !ok {
			return
		}

		if err := s.WikiDataSvc.DeleteWikiWebhook(r.Context(), scope, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete wiki webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleWikiWebhookRotate replaces the secret of an outbound webhook
//
//	@Summary		Rotate Wiki Outbound Webhook Secret
//	@Description	replaces the secret an outbound webhook is signed with, so that the old one stops working. The new
//	@Description	secret is in the response only. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string	true	"the webhook ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/secret [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/secret [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/secret [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId}/secret [post]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId}/secret [post]
func (s *Service) handleWikiWebhookRotate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId")
		if !ok {
			return
		}

		webhook, err := s.WikiDataSvc.RotateWikiWebhookSecret(r.Context(), scope, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "rotate wiki webhook secret", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleWikiWebhookPing sends a test event to an outbound webhook
//
//	@Summary		Test Wiki Outbound Webhook
//	@Description	queues a ping event for an outbound webhook, to try its address and secret. Admins of the owner only,
//	@Description	and the owner must be subscribed when subscriptions are on.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string	true	"the webhook ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/ping [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/ping [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/ping [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId}/ping [post]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId}/ping [post]
func (s *Service) handleWikiWebhookPing(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId")
		if !ok {
			return
		}
		if !s.confirmWikiWebhookSubscribed(w, r, scope) {
			return
		}

		if err := s.WikiDataSvc.PingWikiWebhook(r.Context(), scope, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "ping wiki webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetWikiWebhookDeliveries gets what was sent to an outbound webhook
//
//	@Summary		Get Wiki Outbound Webhook Deliveries
//	@Description	gets the events sent to an outbound webhook and how each ended, newest first. They are kept for 30
//	@Description	days. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string	true	"the webhook ID"
//	@Param			limit			query		int		false	"Max number of results to return, at most 50"
//	@Param			offset			query		int		false	"Starting point to return rows from"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WebhookDelivery}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId}/deliveries [get]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId}/deliveries [get]
func (s *Service) handleGetWikiWebhookDeliveries(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, web.WebhookDeliveriesMaxLimit)

		deliveries, count, err := s.WikiDataSvc.ListWikiWebhookDeliveries(r.Context(), scope, ids[0], limit, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list wiki webhook deliveries", err)
			return
		}

		web.Success(w, http.StatusOK, deliveries, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleWikiWebhookRedeliver sends a delivery again
//
//	@Summary		Redeliver Wiki Outbound Webhook Delivery
//	@Description	queues what was sent in a delivery to be sent again, as a new delivery. Admins of the owner only, and
//	@Description	the owner must be subscribed when subscriptions are on.
//	@Tags			wiki
//	@Produce		json
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			webhookId		path		string	true	"the webhook ID"
//	@Param			deliveryId		path		string	true	"the delivery ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
//	@Router			/organizations/{orgId}/wiki/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
func (s *Service) handleWikiWebhookRedeliver(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ids, ok := s.wikiWebhookRequest(w, r, pathName, "webhookId", "deliveryId")
		if !ok {
			return
		}
		if !s.confirmWikiWebhookSubscribed(w, r, scope) {
			return
		}

		if err := s.WikiDataSvc.RedeliverWikiWebhook(r.Context(), scope, ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "redeliver wiki webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// registerWebhookRoutes registers the outbound webhooks of a wiki's owner, for its admins
func (s *Service) registerWebhookRoutes(router *http.ServeMux, path string, pathName string,
	admin func(http.HandlerFunc) http.HandlerFunc,
) {
	hooks := path + "/outbound-webhooks"
	router.Handle("GET "+hooks, admin(s.handleGetWikiWebhooks(pathName)))
	router.Handle("POST "+hooks, admin(s.handleWikiWebhookCreate(pathName)))
	router.Handle("PUT "+hooks+"/{webhookId}", admin(s.handleWikiWebhookUpdate(pathName)))
	router.Handle("DELETE "+hooks+"/{webhookId}", admin(s.handleWikiWebhookDelete(pathName)))
	router.Handle("POST "+hooks+"/{webhookId}/secret", admin(s.handleWikiWebhookRotate(pathName)))
	router.Handle("POST "+hooks+"/{webhookId}/ping", admin(s.handleWikiWebhookPing(pathName)))
	router.Handle("GET "+hooks+"/{webhookId}/deliveries", admin(s.handleGetWikiWebhookDeliveries(pathName)))
	router.Handle("POST "+hooks+"/{webhookId}/deliveries/{deliveryId}/redeliver",
		admin(s.handleWikiWebhookRedeliver(pathName)))
}
