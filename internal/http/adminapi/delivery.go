package adminapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type deliveryOverview struct {
	// SMTPEnabled is whether email is sent at all, no queued email goes out while it is off
	SMTPEnabled bool                               `json:"smtpEnabled"`
	Queues      []thunderdome.DeliveryQueueSummary `json:"queues"`
} //	@name	DeliveryOverview

// what an error from a mail server or elsewhere may hold that isn't to be shown, in the order they are removed
var deliveryErrorSecrets = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>]+`), "[link]"},
	{regexp.MustCompile(`[^\s"'<>()\[\]:;,=]+@[^\s"'<>()\[\]:;,=]+`), "[email]"},
	// a named secret: the name may be prefixed or quoted, and the value quoted or led by an authorization scheme
	{regexp.MustCompile(`(?i)\b([\w-]*(?:password|passwd|pwd|secret|token|key|code|authorization))` +
		`((?:\\?["'])?(?:\s*[=:]\s*|\s+is\s+)(?:(?:bearer|basic)\s+)?)` +
		`(\\"[^"]*"?|"(?:\\.|[^"\\])*"?|'[^']*'?|[^\s"']+)`), "$1$2[hidden]"},
	{regexp.MustCompile(`[A-Za-z0-9+/_=-]{24,}`), "[hidden]"},
}

// the most of an error that is shown
const deliveryErrorMaxLength = 300

func trimDeliveryError(reason string) string {
	for _, secret := range deliveryErrorSecrets {
		reason = secret.pattern.ReplaceAllString(reason, secret.replacement)
	}
	if utf8.RuneCountInString(reason) > deliveryErrorMaxLength {
		reason = string([]rune(reason)[:deliveryErrorMaxLength]) + "…"
	}

	return reason
}

// the answer of a webhook endpoint follows its status, and may repeat the payload or address it was sent
var webhookAnswer = regexp.MustCompile(`(?s)^(HTTP \d{3}):.*`)

// trimDeliveryItem removes from an item's error what isn't to be shown
func trimDeliveryItem(queue string, item *thunderdome.DeliveryItem) {
	if queue == thunderdome.DeliveryQueueWebhook {
		item.Error = webhookAnswer.ReplaceAllString(item.Error, "$1")
	}
	if item.URL != "" {
		item.Error = strings.ReplaceAll(item.Error, item.URL, "[link]")
	}
	item.Error = trimDeliveryError(item.Error)
}

// deliveryQueues are the queues of the features that are turned on
func (s *Service) deliveryQueues() []string {
	queues := []string{thunderdome.DeliveryQueueInvite, thunderdome.DeliveryQueueEmail}
	if s.Config.ItemEmailNotifications {
		queues = append(queues, thunderdome.DeliveryQueueNotification)
	}
	if s.Config.FeatureProjectFeedbackPortal {
		queues = append(queues, thunderdome.DeliveryQueueFeedback)
	}
	if s.Config.FeatureProjectWebhooks {
		queues = append(queues, thunderdome.DeliveryQueueWebhook)
	}
	if s.Config.FeaturePoker {
		queues = append(queues, thunderdome.DeliveryQueueIntegration)
	}

	return queues
}

// handleDeliveryOverview counts what is queued and hasn't been sent
//
//	@Summary		Get Delivery Overview
//	@Description	Counts the pending and failed of each queue of email, webhook deliveries and integration jobs, those of features turned off left out
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=DeliveryOverview}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/delivery [get]
func (s *Service) handleDeliveryOverview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		queues, err := s.DeliveryDataSvc.DeliverySummary(ctx, s.deliveryQueues())
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDeliveryOverview error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, deliveryOverview{SMTPEnabled: s.Config.SMTPEnabled, Queues: queues}, nil)
	}
}

// handleDeliveryList lists what is in one queue and hasn't been sent
//
//	@Summary		List Queued Deliveries
//	@Description	Lists what is unsent in a queue, the failed first. Messages, payloads, links, secrets and tokens are never included, and of where it is sent only the host.
//	@Tags			admin
//	@Produce		json
//	@Param			queue	path	string	true	"The queue"	Enums(invite, email, notification, feedback, webhook, integration)
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]DeliveryItem,meta=http.pagination}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/delivery/{queue} [get]
func (s *Service) handleDeliveryList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		queue := r.PathValue("queue")
		if !slices.Contains(s.deliveryQueues(), queue) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrDeliveryNotFound.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		items, count, err := s.DeliveryDataSvc.DeliveryList(ctx, queue, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleDeliveryList error", zap.Error(err), zap.String("queue", queue))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		for _, item := range items {
			trimDeliveryItem(queue, item)
		}

		web.Success(w, http.StatusOK, items, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleDeliveryRetry has something queued tried again
//
//	@Summary		Retry Queued Delivery
//	@Description	Resets the attempts of something unsent for the sender to pick it up again
//	@Tags			admin
//	@Produce		json
//	@Param			queue	path	string	true	"The queue"	Enums(invite, email, notification, feedback, webhook, integration)
//	@Param			id		path	string	true	"The queued delivery ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/delivery/{queue}/{id}/retry [post]
func (s *Service) handleDeliveryRetry() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.changeDelivery(w, r, "handleDeliveryRetry", s.DeliveryDataSvc.DeliveryRetry)
	}
}

// handleDeliveryDiscard stops trying to send something queued
//
//	@Summary		Discard Queued Delivery
//	@Description	Stops trying to send something, without deleting the invite, notification or webhook it is about
//	@Tags			admin
//	@Produce		json
//	@Param			queue	path	string	true	"The queue"	Enums(invite, email, notification, feedback, webhook, integration)
//	@Param			id		path	string	true	"The queued delivery ID"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		409		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/delivery/{queue}/{id} [delete]
func (s *Service) handleDeliveryDiscard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.changeDelivery(w, r, "handleDeliveryDiscard", s.DeliveryDataSvc.DeliveryDiscard)
	}
}

func (s *Service) changeDelivery(
	w http.ResponseWriter, r *http.Request, action string,
	change func(ctx context.Context, queue string, id string) error,
) {
	ctx := r.Context()
	queue := r.PathValue("queue")
	id := r.PathValue("id")
	if err := validate.Var(id, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return
	}

	err := thunderdome.ErrDeliveryNotFound
	if slices.Contains(s.deliveryQueues(), queue) {
		err = change(ctx, queue, id)
	}
	switch {
	case errors.Is(err, thunderdome.ErrDeliveryNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrDeliveryRunning):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	case err != nil:
		s.Logger.Ctx(ctx).Error(action+" error", zap.Error(err), zap.String("queue", queue), zap.String("id", id))
		web.Failure(w, http.StatusInternalServerError, err)
	default:
		web.Success(w, http.StatusOK, nil, nil)
	}
}
