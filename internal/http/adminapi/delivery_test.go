package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type deliveryStub struct {
	DeliveryDataSvc
	items   []*thunderdome.DeliveryItem
	err     error
	queues  []string
	changed []string
}

func (s *deliveryStub) DeliverySummary(
	_ context.Context, queues []string,
) ([]thunderdome.DeliveryQueueSummary, error) {
	s.queues = queues
	return []thunderdome.DeliveryQueueSummary{}, s.err
}

func (s *deliveryStub) DeliveryList(
	context.Context, string, int, int,
) ([]*thunderdome.DeliveryItem, int, error) {
	return s.items, len(s.items), s.err
}

func (s *deliveryStub) DeliveryRetry(_ context.Context, queue string, id string) error {
	s.changed = append(s.changed, "retry "+queue+" "+id)
	return s.err
}

func (s *deliveryStub) DeliveryDiscard(_ context.Context, queue string, id string) error {
	s.changed = append(s.changed, "discard "+queue+" "+id)
	return s.err
}

func deliveryService(data *deliveryStub, config Config) *Service {
	validate = validator.New()

	return &Service{Logger: otelzap.New(zap.NewNop()), Config: &config, DeliveryDataSvc: data}
}

func deliveryRequest(method string, queue string, id string) *http.Request {
	req := httptest.NewRequestWithContext(context.Background(), method, "/", nil)
	req.SetPathValue("queue", queue)
	req.SetPathValue("id", id)

	return req
}

func TestHandleDeliveryOverview(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		queues []string
	}{
		{name: "only invites", queues: []string{"invite", "email"}},
		{name: "all on", config: Config{SMTPEnabled: true, ItemEmailNotifications: true, FeatureProjectFeedbackPortal: true,
			FeatureProjectWebhooks: true, FeaturePoker: true},
			queues: []string{"invite", "email", "notification", "feedback", "webhook", "integration"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &deliveryStub{}
			rec := httptest.NewRecorder()

			deliveryService(data, tt.config).handleDeliveryOverview()(rec, deliveryRequest(http.MethodGet, "", ""))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.queues, data.queues)
			var response struct {
				Data struct {
					SMTPEnabled bool `json:"smtpEnabled"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			assert.Equal(t, tt.config.SMTPEnabled, response.Data.SMTPEnabled)
		})
	}
}

func TestHandleDeliveryListTrimsErrors(t *testing.T) {
	tests := []struct {
		name    string
		error   string
		want    string
		without []string
	}{
		{name: "plain", error: "535 authentication failed", want: "535 authentication failed"},
		{name: "addresses", error: "550 <ada@example.com> unknown, from smtp.user@mail.example.com",
			without: []string{"ada@", "smtp.user"}},
		{name: "links", error: `Post "https://user:hunter2@relay.example.com/send?key=abc": timeout`,
			without: []string{"hunter2", "key=abc"}},
		{name: "tokens", error: "bad code 0123456789abcdef0123456789abcdef",
			without: []string{"0123456789abcdef"}},
		{name: "credentials", error: "auth failed password=hunter2 token: abc123",
			without: []string{"hunter2", "abc123"}},
		{name: "quoted and worded credentials", error: `rejected {"password":"hunter2"}, api key is abc123`,
			without: []string{"hunter2", "abc123"}},
		{name: "prefixed names", error: `client_secret=abc123 access_token: def456 apiKey=ghi789`,
			without: []string{"abc123", "def456", "ghi789"}},
		{name: "punctuation in a secret", error: `password="ab,cd ef}gh" pwd=ij,kl secret='mn op'`,
			without: []string{"cd", "gh", "kl", "op"}},
		{name: "escaped quotes and schemes", error: `{\"password\":\"qr st\"} Authorization: Bearer uv12`,
			without: []string{"qr", "st\\", "uv12"}},
		{name: "long", error: strings.Repeat("no. ", 200), without: []string{strings.Repeat("no. ", 100)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &deliveryStub{items: []*thunderdome.DeliveryItem{{Error: tt.error}}}
			rec := httptest.NewRecorder()

			deliveryService(data, Config{}).handleDeliveryList()(rec, deliveryRequest(http.MethodGet, "invite", ""))

			assert.Equal(t, http.StatusOK, rec.Code)
			var response struct {
				Data []thunderdome.DeliveryItem `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			require.Len(t, response.Data, 1)
			if tt.want != "" {
				assert.Equal(t, tt.want, response.Data[0].Error)
			}
			for _, secret := range tt.without {
				assert.NotContains(t, response.Data[0].Error, secret)
			}
		})
	}
}

// no payload, secret or full address is part of a response
func TestHandleDeliveryListHidesDestinations(t *testing.T) {
	const address = "https://hooks.example.com/services/T0/path-secret?key=query-secret"
	tests := []struct {
		name  string
		queue string
		error string
		want  string
	}{
		{name: "endpoint answer", queue: "webhook", want: "HTTP 404",
			error: "HTTP 404: Cannot POST /services/T0/path-secret {\"event\":\"item.created\"}"},
		{name: "address in an error", queue: "webhook", want: `bad request: parse "[link]": no`,
			error: `bad request: parse "` + address + `": no`},
		{name: "tool refusal", queue: "integration", want: "see [link]", error: "see " + address},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &deliveryStub{items: []*thunderdome.DeliveryItem{
				{Recipient: "hooks.example.com", Error: tt.error, URL: address},
			}}
			rec := httptest.NewRecorder()
			config := Config{FeatureProjectWebhooks: true, FeaturePoker: true}

			deliveryService(data, config).handleDeliveryList()(rec, deliveryRequest(http.MethodGet, tt.queue, ""))

			assert.Equal(t, http.StatusOK, rec.Code)
			for _, secret := range []string{"path-secret", "query-secret", "/services", "item.created", "payload"} {
				assert.NotContains(t, rec.Body.String(), secret)
			}
			var response struct {
				Data []thunderdome.DeliveryItem `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			require.Len(t, response.Data, 1)
			assert.Equal(t, tt.want, response.Data[0].Error)
		})
	}
}

func TestHandleDeliveryChanges(t *testing.T) {
	const id = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	handlers := map[string]func(*Service) http.HandlerFunc{
		"retry":   (*Service).handleDeliveryRetry,
		"discard": (*Service).handleDeliveryDiscard,
	}
	tests := []struct {
		name  string
		queue string
		id    string
		err   error
		code  int
	}{
		{name: "done", queue: "invite", id: id, code: http.StatusOK},
		{name: "bad id", queue: "invite", id: "1", code: http.StatusBadRequest},
		{name: "unknown queue", queue: "password", id: id, code: http.StatusNotFound},
		{name: "queue turned off", queue: "feedback", id: id, code: http.StatusNotFound},
		{name: "running", queue: "invite", id: id, err: thunderdome.ErrDeliveryRunning, code: http.StatusConflict},
		{name: "gone", queue: "invite", id: id, err: thunderdome.ErrDeliveryNotFound, code: http.StatusNotFound},
		{name: "failure", queue: "invite", id: id, err: errors.New("nope"), code: http.StatusInternalServerError},
	}

	for action, handler := range handlers {
		for _, tt := range tests {
			t.Run(action+" "+tt.name, func(t *testing.T) {
				data := &deliveryStub{err: tt.err}
				rec := httptest.NewRecorder()

				handler(deliveryService(data, Config{}))(rec, deliveryRequest(http.MethodPost, tt.queue, tt.id))

				assert.Equal(t, tt.code, rec.Code)
				if tt.code == http.StatusOK {
					assert.Equal(t, []string{action + " invite " + id}, data.changed)
				}
			})
		}
	}
}
