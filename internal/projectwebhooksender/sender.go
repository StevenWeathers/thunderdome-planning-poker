// Package projectwebhooksender sends the events that projects queued for their outbound webhooks, trying again those
// that fail
package projectwebhooksender

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// interval is how often what is waiting is looked at
	Interval = 10 * time.Second
	// pruneInterval is how often old deliveries are removed
	pruneInterval = time.Hour
	// workers is how many deliveries are sent at once
	workers = 8
	// maxErrorBytes is how much of what an endpoint answered with is kept
	maxErrorBytes = 200
)

// Queue is where the deliveries are kept
type Queue interface {
	WebhookDeliveryClaim(ctx context.Context, retryDelay time.Duration, limit int,
	) ([]thunderdome.QueuedWebhookDelivery, error)
	WebhookDeliverySent(ctx context.Context, deliveryID string, status int) error
	WebhookDeliveryFailed(ctx context.Context, deliveryID string, result thunderdome.WebhookResult) error
	WebhookDeliveryPrune(ctx context.Context, keep time.Duration) error
}

// Sender sends the queued deliveries
type Sender struct {
	Queue Queue
	// Collect queues what has to be found by looking rather than was queued as it happened, before each batch is taken
	Collect func(ctx context.Context) error
	// Client sends them, it should not follow redirects since a signed event is meant for the address that was typed
	Client *http.Client
	Logger *otelzap.Logger
	// MaxAttempts is how many times a delivery is tried, RetryDelay what a try waits before the next is multiplied
	// by (the number of tries made, squared), BatchSize how many are taken at a time, and Keep how long a delivery
	// is kept
	MaxAttempts int
	RetryDelay  time.Duration
	BatchSize   int
	Keep        time.Duration

	lastPrune time.Time
}

// Sign gives the signature of a delivery, which the receiver makes the same way from the secret it was given. The
// time is signed too so that a delivery can't be played again later.
func Sign(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)

	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// RunOnce sends a batch of what is queued, returning what went wrong with the queue. A delivery that the other end
// turns down is recorded with the delivery, and isn't the job's failure.
func (s *Sender) RunOnce(ctx context.Context) error {
	var errs []error
	if time.Since(s.lastPrune) >= pruneInterval {
		s.lastPrune = time.Now()
		if err := s.Queue.WebhookDeliveryPrune(ctx, s.Keep); err != nil {
			s.Logger.Ctx(ctx).Error("project webhook sender prune error", zap.Error(err))
			errs = append(errs, fmt.Errorf("prune webhook deliveries: %w", err))
		}
	}

	if s.Collect != nil {
		if err := s.Collect(ctx); err != nil {
			s.Logger.Ctx(ctx).Error("project webhook sender collect error", zap.Error(err))
			errs = append(errs, fmt.Errorf("collect webhook deliveries: %w", err))
		}
	}

	queued, err := s.Queue.WebhookDeliveryClaim(ctx, s.RetryDelay, s.BatchSize)
	if err != nil {
		s.Logger.Ctx(ctx).Error("project webhook sender claim error", zap.Error(err))
		return errors.Join(append(errs, fmt.Errorf("claim webhook deliveries: %w", err))...)
	}

	jobs := make(chan thunderdome.QueuedWebhookDelivery)
	failures := make(chan error, len(queued))
	var wg sync.WaitGroup
	for range min(workers, len(queued)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for q := range jobs {
				failures <- s.deliver(ctx, q)
			}
		}()
	}
	for _, q := range queued {
		jobs <- q
	}
	close(jobs)
	wg.Wait()
	close(failures)
	for err := range failures {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// deliver sends one delivery and records how it went, returning an error when that couldn't be recorded
func (s *Sender) deliver(ctx context.Context, q thunderdome.QueuedWebhookDelivery) error {
	status, err := s.send(ctx, q)
	if err == nil {
		err = s.Queue.WebhookDeliverySent(ctx, q.ID, status)
	} else {
		result := thunderdome.WebhookResult{Status: status, Error: err.Error(), Final: q.Attempts >= s.MaxAttempts}
		err = s.Queue.WebhookDeliveryFailed(ctx, q.ID, result)
	}
	if err != nil {
		s.Logger.Ctx(ctx).Error("project webhook sender queue error", zap.Error(err),
			zap.String("delivery_id", q.ID))
		return fmt.Errorf("update webhook delivery queue: %w", err)
	}

	return nil
}

// send makes the request, it returns what the endpoint answered with and an error unless that was a success
func (s *Sender) send(ctx context.Context, q thunderdome.QueuedWebhookDelivery) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, q.URL, bytes.NewReader(q.Payload))
	if err != nil {
		return 0, fmt.Errorf("bad request: %w", err)
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Thunderdome-Webhook")
	req.Header.Set("X-Thunderdome-Event", q.Event)
	req.Header.Set("X-Thunderdome-Delivery", q.ID)
	req.Header.Set("X-Thunderdome-Timestamp", timestamp)
	req.Header.Set("X-Thunderdome-Signature", Sign(q.Secret, timestamp, q.Payload))

	res, err := s.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", unwrapURLError(err))
	}
	defer res.Body.Close()

	// only enough of the answer to tell what went wrong is read
	snippet, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBytes))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		message := fmt.Sprintf("HTTP %d", res.StatusCode)
		if len(snippet) > 0 {
			message += ": " + string(bytes.TrimSpace(snippet))
		}

		return res.StatusCode, fmt.Errorf("%s", message)
	}

	return res.StatusCode, nil
}

// unwrapURLError drops the address the client adds to its errors, which the person already knows
func unwrapURLError(err error) error {
	if u, ok := err.(interface{ Unwrap() error }); ok && u.Unwrap() != nil {
		return u.Unwrap()
	}

	return err
}

// NewClient makes the client that sends deliveries. It doesn't follow redirects, since a signed event is meant for the
// address that was typed, and takes 10 seconds at most.
func NewClient(blockPrivateAddresses bool) *http.Client {
	client := httpx.New(httpx.Options{BlockPrivateAddresses: blockPrivateAddresses, Timeout: 10 * time.Second})
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return client
}
