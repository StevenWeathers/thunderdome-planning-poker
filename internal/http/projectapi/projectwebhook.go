package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// handleGetProjectWebhooks gets the outbound webhooks of a project
//
//	@Summary		Get Project Outbound Webhooks
//	@Description	gets the addresses a project tells of what happens in it, never their secrets. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectWebhook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks [get]
func (s *Service) handleGetProjectWebhooks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		webhooks, err := s.WorkItemDataSvc.ListProjectWebhooks(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list project webhooks", err)
			return
		}

		web.Success(w, http.StatusOK, webhooks, nil)
	}
}

// handleProjectWebhookCreate adds an outbound webhook to a project
//
//	@Summary		Create Project Outbound Webhook
//	@Description	adds an address that a project tells of what happens in it, signing what it sends with a secret that is
//	@Description	in the response only and can't be read again. Events are item.created, item.updated,
//	@Description	item.status_changed, item.deleted, item.commented, sprint.started, sprint.completed,
//	@Description	release.released, release.notes_published, test.run_created, test.run_closed and test.result_recorded,
//	@Description	among others. A project has at most 10. Project admins only, and the project must be subscribed
//	@Description	when subscriptions are on.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			webhook		body		web.ProjectWebhookRequestBody	true	"the address and events"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks [post]
func (s *Service) handleProjectWebhookCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body web.ProjectWebhookRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Trim()
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		webhook, err := s.WorkItemDataSvc.CreateProjectWebhook(r.Context(), ids[0], userID, body.URL, body.Events)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create project webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleProjectWebhookUpdate changes an outbound webhook
//
//	@Summary		Update Project Outbound Webhook
//	@Description	changes where an outbound webhook is sent, what, and whether it is on. Project admins only, and the
//	@Description	project must be subscribed when subscriptions are on to turn one on.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			webhookId	path		string							true	"the webhook ID"
//	@Param			webhook		body		web.ProjectWebhookRequestBody	true	"the address, events and whether it is on"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId} [put]
func (s *Service) handleProjectWebhookUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId")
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
		if active && !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		webhook, err := s.WorkItemDataSvc.UpdateProjectWebhook(r.Context(), ids[0], ids[1], body.URL, body.Events,
			active)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update project webhook", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleProjectWebhookDelete removes an outbound webhook
//
//	@Summary		Delete Project Outbound Webhook
//	@Description	removes an outbound webhook and what was waiting to be sent to it. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId} [delete]
func (s *Service) handleProjectWebhookDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteProjectWebhook(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete project webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectWebhookRotate replaces the secret of an outbound webhook
//
//	@Summary		Rotate Project Outbound Webhook Secret
//	@Description	replaces the secret an outbound webhook is signed with, so that the old one stops working. The new
//	@Description	secret is in the response only. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectWebhook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId}/secret [post]
func (s *Service) handleProjectWebhookRotate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId")
		if !ok {
			return
		}

		webhook, err := s.WorkItemDataSvc.RotateProjectWebhookSecret(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "rotate project webhook secret", err)
			return
		}

		web.Success(w, http.StatusOK, webhook, nil)
	}
}

// handleProjectWebhookPing sends a test event to an outbound webhook
//
//	@Summary		Test Project Outbound Webhook
//	@Description	queues a ping event for an outbound webhook, to try its address and secret. Project admins only, and
//	@Description	the project must be subscribed when subscriptions are on.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId}/ping [post]
func (s *Service) handleProjectWebhookPing() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId")
		if !ok {
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		if err := s.WorkItemDataSvc.PingProjectWebhook(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "ping project webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectWebhookDeliveries gets what was sent to an outbound webhook
//
//	@Summary		Get Project Outbound Webhook Deliveries
//	@Description	gets the events sent to an outbound webhook and how each ended, newest first. They are kept for 30
//	@Description	days. Project admins only.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Param			limit		query		int		false	"Max number of results to return, at most 50"
//	@Param			offset		query		int		false	"Starting point to return rows from"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.WebhookDelivery}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId}/deliveries [get]
func (s *Service) handleGetProjectWebhookDeliveries() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId")
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)
		limit = min(limit, web.WebhookDeliveriesMaxLimit)

		deliveries, count, err := s.WorkItemDataSvc.ListWebhookDeliveries(r.Context(), ids[0], ids[1], limit, offset)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list webhook deliveries", err)
			return
		}

		web.Success(w, http.StatusOK, deliveries, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleProjectWebhookRedeliver sends a delivery again
//
//	@Summary		Redeliver Project Outbound Webhook Delivery
//	@Description	queues what was sent in a delivery to be sent again, as a new delivery. Project admins only, and the
//	@Description	project must be subscribed when subscriptions are on.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			webhookId	path		string	true	"the webhook ID"
//	@Param			deliveryId	path		string	true	"the delivery ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/outbound-webhooks/{webhookId}/deliveries/{deliveryId}/redeliver [post]
func (s *Service) handleProjectWebhookRedeliver() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "webhookId", "deliveryId")
		if !ok {
			return
		}
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		if err := s.WorkItemDataSvc.RedeliverWebhook(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "redeliver webhook", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
