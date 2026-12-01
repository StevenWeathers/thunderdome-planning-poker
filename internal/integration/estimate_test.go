package integration_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type estimateStore struct {
	integration.EstimateStore
	enabled bool
	points  string
	ref     thunderdome.ExternalRef
	refErr  error
	field   string

	queued   *thunderdome.Job
	claim    thunderdome.Job
	state    string
	reason   string
	detail   string
	runAfter time.Duration
}

func (s *estimateStore) SendEstimates(context.Context, string) (bool, error) { return s.enabled, nil }

func (s *estimateStore) EstimateSource(context.Context, string, string) (string, thunderdome.ExternalRef, error) {
	return s.points, s.ref, s.refErr
}

func (s *estimateStore) EstimateField(context.Context, string, thunderdome.ExternalRef) (string, error) {
	return s.field, nil
}

func (s *estimateStore) UserIsAdmin(context.Context, string) (bool, error) { return false, nil }

func (s *estimateStore) Enqueue(_ context.Context, job thunderdome.Job) error {
	s.queued = &job
	return nil
}

func (s *estimateStore) Claim(context.Context, time.Duration) (thunderdome.Job, bool, error) {
	return s.claim, true, nil
}

func (s *estimateStore) Finish(_ context.Context, _ thunderdome.Job, state string, reason string, detail string,
	runAfter time.Duration,
) error {
	s.state, s.reason, s.detail, s.runAfter = state, reason, detail, runAfter
	return nil
}

type connectionsStore struct {
	store
	connections []thunderdome.Connection
}

func (s *connectionsStore) ListConnections(context.Context, string) ([]thunderdome.Connection, error) {
	return s.connections, nil
}

const site = "https://jira.example.com"

func writable(change func(*thunderdome.Connection)) thunderdome.Connection {
	c := connectionTo(site)
	c.Access, c.Status = thunderdome.ConnectionAccessWrite, thunderdome.ConnectionStatusOK
	if change != nil {
		change(&c)
	}
	return c
}

var storyRef = thunderdome.ExternalRef{
	Provider: thunderdome.ProviderJiraDataCenter, BaseURL: site, ContainerKey: "ABC", ExternalID: "10001", ExternalKey: "ABC-1",
}

// what is queued, and with whose connection
func TestQueueEstimate(t *testing.T) {
	tests := []struct {
		name        string
		points      string
		disabled    bool
		unlinked    bool
		subscribed  bool
		connections []thunderdome.Connection
		wantNothing bool
		wantState   string
		wantReason  string
		wantConn    string
	}{
		{name: "sends with the person's connection to the site", points: "5", subscribed: true,
			connections: []thunderdome.Connection{
				writable(func(c *thunderdome.Connection) { c.ID, c.BaseURL = "elsewhere", "https://other.example.com" }),
				writable(func(c *thunderdome.Connection) { c.ID, c.BaseURL = "mine", "HTTPS://Jira.example.com/" }),
			},
			wantState: thunderdome.JobStatePending, wantConn: "mine"},
		{name: "no connection", points: "5", subscribed: true,
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonNoConnection},
		{name: "a connection to another kind of Jira at the address", points: "5", subscribed: true,
			connections: []thunderdome.Connection{
				writable(func(c *thunderdome.Connection) { c.Provider = thunderdome.ProviderJiraCloud }),
			},
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonNoConnection},
		{name: "read only", points: "5", subscribed: true,
			connections: []thunderdome.Connection{
				writable(func(c *thunderdome.Connection) { c.Access = thunderdome.ConnectionAccessRead }),
			},
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonReadOnly},
		{name: "waiting to be reconnected", points: "5", subscribed: true,
			connections: []thunderdome.Connection{
				writable(func(c *thunderdome.Connection) { c.Status = thunderdome.ConnectionStatusReconnect }),
			},
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonReconnect},
		{name: "no subscription", points: "5", connections: []thunderdome.Connection{writable(nil)},
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonSubscription},
		{name: "sending is off", points: "5", disabled: true, subscribed: true, wantNothing: true},
		{name: "a story from no tool", points: "5", unlinked: true, subscribed: true, wantNothing: true},
		{name: "not an estimate", points: "?", subscribed: true, wantNothing: true},
		{name: "cleared points", points: "", subscribed: true, wantNothing: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			estimates := &estimateStore{enabled: !tt.disabled, points: tt.points, ref: storyRef}
			if tt.unlinked {
				estimates.refErr = thunderdome.ErrEstimateStoryNotLinked
			}
			service := newService(nil, tt.subscribed)
			service.Store = &connectionsStore{connections: tt.connections}
			service.Estimates = estimates

			require.NoError(t, service.QueueEstimate(context.Background(), "game", owner, "story"))

			if tt.wantNothing {
				assert.Nil(t, estimates.queued)
				return
			}
			require.NotNil(t, estimates.queued)
			assert.Equal(t, tt.wantState, estimates.queued.State)
			assert.Equal(t, tt.wantReason, estimates.queued.Reason)
			assert.Equal(t, tt.wantConn, estimates.queued.ConnectionID)
			assert.Equal(t, owner, estimates.queued.UserID)
			var payload thunderdome.EstimatePayload
			require.NoError(t, json.Unmarshal(estimates.queued.Payload, &payload))
			assert.Equal(t, tt.points, payload.Value)
		})
	}
}

const storyPoints = `"customfield_10016":{"name":"Story point estimate","schema":{"type":"number","custom":"com.pyxis.greenhopper.jira:jsw-story-points"}}`

func TestRunNextJob(t *testing.T) {
	tests := []struct {
		name         string
		value        string
		field        string
		editMeta     string
		putStatus    int
		putBody      string
		attempts     int
		change       func(*thunderdome.Connection)
		disabled     bool
		unsubscribed bool
		wantSent     string
		wantState    string
		wantReason   string
		wantDetail   string
		wantWait     time.Duration
		wantRejected bool
	}{
		{name: "finds the story points field", value: "5", editMeta: storyPoints, putStatus: http.StatusNoContent,
			wantSent: `{"fields":{"customfield_10016":5}}`, wantState: thunderdome.JobStateSent},
		{name: "writes the chosen field", value: "1/2", field: "customfield_2", putStatus: http.StatusNoContent,
			wantSent: `{"fields":{"customfield_2":0.5}}`, wantState: thunderdome.JobStateSent},
		{name: "a number field that isn't clearly for estimates needs choosing", value: "5",
			editMeta:  `"customfield_1":{"name":"Budget","schema":{"type":"number"}}`,
			wantState: thunderdome.JobStateFailed, wantReason: thunderdome.SendReasonNeedsField},
		{name: "no number field", value: "5", editMeta: `"summary":{"name":"Summary","schema":{"type":"string"}}`,
			wantState: thunderdome.JobStateFailed, wantReason: thunderdome.SendReasonNoField},
		{name: "a size isn't a number", value: "XL", field: "customfield_2",
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonUnsupportedValue},
		{name: "Jira refuses", value: "5", field: "customfield_2", putStatus: http.StatusBadRequest,
			putBody:  `{"errors":{"customfield_2":"Field cannot be set."}}`,
			wantSent: `{"fields":{"customfield_2":5}}`, wantState: thunderdome.JobStateFailed,
			wantReason: thunderdome.SendReasonRefused, wantDetail: "Field cannot be set."},
		{name: "a rejected token", value: "5", field: "customfield_2", putStatus: http.StatusUnauthorized,
			wantSent: `{"fields":{"customfield_2":5}}`, wantState: thunderdome.JobStateFailed,
			wantReason: thunderdome.SendReasonReconnect, wantRejected: true},
		{name: "a passing failure is tried again later", value: "5", field: "customfield_2", putStatus: http.StatusBadGateway,
			attempts: 2, wantSent: `{"fields":{"customfield_2":5}}`, wantState: thunderdome.JobStatePending,
			wantWait: 2 * time.Minute},
		{name: "waits as long as Jira asks", value: "5", field: "customfield_2", putStatus: http.StatusTooManyRequests,
			wantSent: `{"fields":{"customfield_2":5}}`, wantState: thunderdome.JobStatePending, wantWait: 90 * time.Second},
		{name: "gives up in the end", value: "5", field: "customfield_2", putStatus: http.StatusBadGateway, attempts: 5,
			wantSent: `{"fields":{"customfield_2":5}}`, wantState: thunderdome.JobStateFailed, wantReason: thunderdome.SendReasonFailed},
		{name: "turned off since", value: "5", disabled: true,
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonDisabled},
		{name: "subscription lapsed since", value: "5", unsubscribed: true,
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonSubscription},
		{name: "made read only since", value: "5",
			change:    func(c *thunderdome.Connection) { c.Access = thunderdome.ConnectionAccessRead },
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonReadOnly},
		{name: "someone else's connection", value: "5", change: func(c *thunderdome.Connection) { c.UserID = other },
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonNoConnection},
		{name: "the connection now goes elsewhere", value: "5",
			change:    func(c *thunderdome.Connection) { c.BaseURL = "https://other.example.com" },
			wantState: thunderdome.JobStateSkipped, wantReason: thunderdome.SendReasonNoConnection},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := ""
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet {
					_, _ = w.Write([]byte(`{"fields":{` + tt.editMeta + `}}`))
					return
				}
				assert.Equal(t, "/rest/api/2/issue/10001", r.URL.Path)
				body, _ := io.ReadAll(r.Body)
				sent = string(body)
				w.Header().Set("Retry-After", "90")
				w.WriteHeader(tt.putStatus)
				_, _ = w.Write([]byte(tt.putBody))
			}))
			defer server.Close()

			conn := writable(func(c *thunderdome.Connection) { c.APIURL = server.URL })
			if tt.change != nil {
				tt.change(&conn)
			}
			connections := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "token"}}
			estimates := &estimateStore{
				enabled: !tt.disabled, ref: storyRef, field: tt.field,
				claim: thunderdome.Job{
					ID: "job", Kind: thunderdome.JobKindEstimate, StoryID: "story", UserID: owner, ConnectionID: "c1",
					Payload:  json.RawMessage(`{"pokerId":"game","value":"` + tt.value + `"}`),
					Attempts: max(tt.attempts, 1),
				},
			}
			service := newService(connections, !tt.unsubscribed)
			service.Estimates = estimates

			ran, err := service.RunNextJob(context.Background())

			require.NoError(t, err)
			assert.True(t, ran)
			if tt.wantSent == "" {
				assert.Empty(t, sent)
			} else {
				assert.JSONEq(t, tt.wantSent, sent)
			}
			assert.Equal(t, tt.wantState, estimates.state)
			assert.Equal(t, tt.wantReason, estimates.reason)
			assert.Equal(t, tt.wantDetail, estimates.detail)
			assert.Equal(t, tt.wantWait, estimates.runAfter)
			assert.Equal(t, tt.wantRejected, connections.reconnect)
		})
	}
}
