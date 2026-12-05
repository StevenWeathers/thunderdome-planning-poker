package projectwebhooksender

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type fakeQueue struct {
	mu      sync.Mutex
	queued  []thunderdome.QueuedWebhookDelivery
	sent    map[string]int
	failed  map[string]thunderdome.WebhookResult
	pruned  int
	claimed int
}

func (q *fakeQueue) WebhookDeliveryClaim(_ context.Context, _ time.Duration, _ int,
) ([]thunderdome.QueuedWebhookDelivery, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.claimed++
	out := q.queued
	q.queued = nil

	return out, nil
}

func (q *fakeQueue) WebhookDeliverySent(_ context.Context, id string, status int) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.sent[id] = status

	return nil
}

func (q *fakeQueue) WebhookDeliveryFailed(_ context.Context, id string, result thunderdome.WebhookResult) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.failed[id] = result

	return nil
}

func (q *fakeQueue) WebhookDeliveryPrune(context.Context, time.Duration) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.pruned++

	return nil
}

func newSender(queue *fakeQueue, blockPrivate bool) *Sender {
	return &Sender{
		Queue: queue, Client: NewClient(blockPrivate), Logger: otelzap.New(zap.NewNop()),
		MaxAttempts: 3, RetryDelay: time.Minute, BatchSize: 10, Keep: time.Hour,
	}
}

func TestSign(t *testing.T) {
	// a receiver makes the same from the secret, the time it was sent and the body it got
	signature := Sign("secret", "1700000000", []byte(`{"a":1}`))
	assert.Regexp(t, `^sha256=[0-9a-f]{64}$`, signature)
	assert.Equal(t, signature, Sign("secret", "1700000000", []byte(`{"a":1}`)))
	assert.NotEqual(t, signature, Sign("other", "1700000000", []byte(`{"a":1}`)))
	assert.NotEqual(t, signature, Sign("secret", "1700000001", []byte(`{"a":1}`)))
	assert.NotEqual(t, signature, Sign("secret", "1700000000", []byte(`{"a":2}`)))
}

func TestRunOnce(t *testing.T) {
	t.Run("a delivery is signed and sent", func(t *testing.T) {
		var got http.Header
		var body []byte
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			body, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusNoContent)
		}))
		defer server.Close()

		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}, queued: []thunderdome.QueuedWebhookDelivery{
			{ID: "d1", URL: server.URL, Secret: "s3cret", Event: "item.created", Payload: []byte(`{"event":"item.created"}`),
				Attempts: 1},
		}}
		newSender(queue, false).RunOnce(context.Background())

		assert.Equal(t, map[string]int{"d1": http.StatusNoContent}, queue.sent)
		assert.Empty(t, queue.failed)
		assert.JSONEq(t, `{"event":"item.created"}`, string(body))
		assert.Equal(t, "item.created", got.Get("X-Thunderdome-Event"))
		assert.Equal(t, "d1", got.Get("X-Thunderdome-Delivery"))
		assert.Equal(t, "application/json", got.Get("Content-Type"))
		timestamp := got.Get("X-Thunderdome-Timestamp")
		sent, err := strconv.ParseInt(timestamp, 10, 64)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now(), time.Unix(sent, 0), time.Minute)
		assert.Equal(t, Sign("s3cret", timestamp, body), got.Get("X-Thunderdome-Signature"))
	})

	t.Run("an error answer fails the try, and the last try ends the delivery", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer server.Close()

		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}, queued: []thunderdome.QueuedWebhookDelivery{
			{ID: "d1", URL: server.URL, Secret: "s", Event: "ping", Payload: []byte(`{}`), Attempts: 1},
			{ID: "d2", URL: server.URL, Secret: "s", Event: "ping", Payload: []byte(`{}`), Attempts: 3},
		}}
		newSender(queue, false).RunOnce(context.Background())

		assert.Empty(t, queue.sent)
		assert.Equal(t, 500, queue.failed["d1"].Status)
		assert.Contains(t, queue.failed["d1"].Error, "boom")
		assert.False(t, queue.failed["d1"].Final)
		assert.True(t, queue.failed["d2"].Final)
	})

	t.Run("a redirect is not followed", func(t *testing.T) {
		var followed bool
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { followed = true }))
		defer target.Close()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
		}))
		defer server.Close()

		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}, queued: []thunderdome.QueuedWebhookDelivery{
			{ID: "d1", URL: server.URL, Secret: "s", Event: "ping", Payload: []byte(`{}`), Attempts: 1},
		}}
		newSender(queue, false).RunOnce(context.Background())

		assert.False(t, followed)
		assert.Equal(t, http.StatusTemporaryRedirect, queue.failed["d1"].Status)
	})

	t.Run("a 410 is passed on so that the endpoint is turned off", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusGone)
		}))
		defer server.Close()

		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}, queued: []thunderdome.QueuedWebhookDelivery{
			{ID: "d1", URL: server.URL, Secret: "s", Event: "ping", Payload: []byte(`{}`), Attempts: 1},
		}}
		newSender(queue, false).RunOnce(context.Background())

		assert.Equal(t, http.StatusGone, queue.failed["d1"].Status)
	})

	t.Run("an address on a private network is refused when that is turned on", func(t *testing.T) {
		var reached bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
		defer server.Close()

		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}, queued: []thunderdome.QueuedWebhookDelivery{
			{ID: "d1", URL: server.URL, Secret: "s", Event: "ping", Payload: []byte(`{}`), Attempts: 1},
		}}
		newSender(queue, true).RunOnce(context.Background())

		assert.False(t, reached)
		assert.Empty(t, queue.sent)
		assert.Contains(t, queue.failed["d1"].Error, "ADDRESS_NOT_ALLOWED")
	})

	t.Run("old deliveries are removed once in a while", func(t *testing.T) {
		queue := &fakeQueue{sent: map[string]int{}, failed: map[string]thunderdome.WebhookResult{}}
		sender := newSender(queue, false)
		sender.RunOnce(context.Background())
		sender.RunOnce(context.Background())

		assert.Equal(t, 1, queue.pruned)
		assert.Equal(t, 2, queue.claimed)
	})
}
