package integration_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	owner = "owner"
	other = "other"
)

type store struct {
	integration.Store
	conn      thunderdome.Connection
	secret    thunderdome.ConnectionSecret
	secretErr error

	created   *thunderdome.Connection
	replaced  string
	used      string
	failure   string
	reconnect bool
	deleted   bool
}

func (s *store) ListConnections(context.Context, string) ([]thunderdome.Connection, error) {
	return []thunderdome.Connection{s.conn}, nil
}

func (s *store) GetConnection(context.Context, string) (thunderdome.Connection, error) {
	return s.conn, nil
}

func (s *store) GetSecret(context.Context, string) (thunderdome.ConnectionSecret, error) {
	return s.secret, s.secretErr
}

func (s *store) CreateConnection(_ context.Context, c thunderdome.Connection, secret thunderdome.ConnectionSecret,
) (thunderdome.Connection, error) {
	s.created, s.secret = &c, secret
	return c, nil
}

func (s *store) ReplaceSecret(_ context.Context, _ string, _ string, secret thunderdome.ConnectionSecret, _ *time.Time,
) (thunderdome.Connection, error) {
	s.replaced = secret.Token
	return s.conn, nil
}

func (s *store) DeleteConnection(context.Context, string, string) error {
	s.deleted = true
	return nil
}

func (s *store) RecordUse(_ context.Context, _ string, usedFor string) error {
	s.used = usedFor
	return nil
}

func (s *store) RecordFailure(_ context.Context, _ string, code string, reconnect bool) error {
	s.failure, s.reconnect = code, reconnect
	return nil
}

type subscriptions struct{ subscribed bool }

func (s subscriptions) CheckActiveSubscriber(context.Context, string) error {
	if s.subscribed {
		return nil
	}
	return errors.New("none")
}

// jiraAnswering is a Jira Data Center that gives every request the same answer
func jiraAnswering(t *testing.T, status int, body string) (*httptest.Server, *int) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server, &calls
}

func newService(s *store, subscribed bool) *integration.Service {
	return &integration.Service{
		Registry: integration.NewRegistry(jira.Cloud{}, jira.DataCenter{}), Store: s,
		Subscriptions: subscriptions{subscribed}, SubscriptionsEnabled: true,
		HTTPClient: httpx.New(httpx.Options{}), Logger: otelzap.New(zap.NewNop()),
	}
}

func connectionTo(address string) thunderdome.Connection {
	return thunderdome.Connection{
		ID: "c1", UserID: owner, Provider: thunderdome.ProviderJiraDataCenter, BaseURL: address, APIURL: address,
	}
}

const myself = `{"key":"jdoe","displayName":"J Doe"}`

func TestCreate(t *testing.T) {
	tests := []struct {
		name       string
		actor      integration.Actor
		subscribed bool
		status     int
		body       string
		change     func(*integration.NewConnection)
		wantErr    error
		wantCalls  int
	}{
		{name: "saved once Jira accepts it", actor: integration.Actor{UserID: owner}, subscribed: true,
			status: http.StatusOK, body: myself, wantCalls: 1},
		{name: "a global admin needs no subscription", actor: integration.Actor{UserID: owner, IsAdmin: true},
			status: http.StatusOK, body: myself, wantCalls: 1},
		{name: "without a subscription", actor: integration.Actor{UserID: owner},
			wantErr: thunderdome.ErrConnectionSubscriptionNeeded},
		{name: "for someone else", actor: integration.Actor{UserID: other, IsAdmin: true}, subscribed: true,
			wantErr: thunderdome.ErrConnectionOwnerOnly},
		{name: "a rejected token", actor: integration.Actor{UserID: owner}, subscribed: true,
			status: http.StatusUnauthorized, body: `{}`, wantErr: thunderdome.ErrConnectionUnauthorized, wantCalls: 1},
		{name: "something that is not Jira", actor: integration.Actor{UserID: owner}, subscribed: true,
			status: http.StatusOK, body: `{}`, wantErr: thunderdome.ErrConnectionFailed, wantCalls: 1},
		{name: "an unknown tool", actor: integration.Actor{UserID: owner}, subscribed: true,
			change: func(c *integration.NewConnection) { c.Provider = "trello" }, wantErr: thunderdome.ErrConnectionProviderUnknown},
		{name: "an address with credentials", actor: integration.Actor{UserID: owner}, subscribed: true,
			change:  func(c *integration.NewConnection) { c.Address = "https://a:b@jira.example.com" },
			wantErr: thunderdome.ErrConnectionAddressInvalid},
		{name: "Jira Cloud over plain HTTP", actor: integration.Actor{UserID: owner}, subscribed: true,
			change: func(c *integration.NewConnection) {
				c.Provider, c.Account = thunderdome.ProviderJiraCloud, "a@example.com"
			},
			wantErr: thunderdome.ErrConnectionAddressInvalid},
		{name: "Jira Cloud without an email", actor: integration.Actor{UserID: owner}, subscribed: true,
			change: func(c *integration.NewConnection) {
				c.Provider, c.Address = thunderdome.ProviderJiraCloud, "https://example.atlassian.net"
			},
			wantErr: thunderdome.ErrConnectionAccountRequired},
		{name: "a blank token", actor: integration.Actor{UserID: owner}, subscribed: true,
			change: func(c *integration.NewConnection) { c.Token = "  " }, wantErr: thunderdome.ErrConnectionInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, calls := jiraAnswering(t, tt.status, tt.body)
			s := &store{}
			input := integration.NewConnection{
				Provider: thunderdome.ProviderJiraDataCenter, Address: server.URL + "/", Token: " token ",
			}
			if tt.change != nil {
				tt.change(&input)
			}

			conn, err := newService(s, tt.subscribed).Create(context.Background(), tt.actor, owner, input)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantCalls, *calls)
			if tt.wantErr != nil {
				assert.Nil(t, s.created)
				return
			}
			assert.Equal(t, server.URL, conn.BaseURL)
			assert.Equal(t, server.Listener.Addr().String(), conn.Name)
			assert.Equal(t, "token", s.secret.Token)
		})
	}
}

// only the owner may call another tool with a connection, whatever else a global admin may do
func TestUsingAConnectionIsOwnerOnly(t *testing.T) {
	server, calls := jiraAnswering(t, http.StatusOK, myself)
	s := &store{conn: connectionTo(server.URL), secret: thunderdome.ConnectionSecret{Token: "token"}}
	service := newService(s, true)

	for _, actor := range []integration.Actor{{UserID: other}, {UserID: other, IsAdmin: true}} {
		_, err := service.Test(context.Background(), actor, "c1")
		assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)
		_, err = service.ReplaceToken(context.Background(), actor, "c1", "new", nil)
		assert.ErrorIs(t, err, thunderdome.ErrConnectionNotFound)
	}

	assert.Zero(t, *calls)
	assert.Empty(t, s.replaced)
}

func TestListAndDeleteAfterASubscriptionEnds(t *testing.T) {
	s := &store{conn: connectionTo("https://jira.example.com")}
	service := newService(s, false)
	ctx := context.Background()

	_, err := service.List(ctx, integration.Actor{UserID: owner}, owner)
	require.NoError(t, err)
	require.NoError(t, service.Delete(ctx, integration.Actor{UserID: owner}, owner, "c1"))
	_, err = service.Test(ctx, integration.Actor{UserID: owner}, "c1")
	assert.ErrorIs(t, err, thunderdome.ErrConnectionSubscriptionNeeded)

	// a global admin may see and remove, another person may not
	_, err = service.List(ctx, integration.Actor{UserID: other, IsAdmin: true}, owner)
	assert.NoError(t, err)
	_, err = service.List(ctx, integration.Actor{UserID: other}, owner)
	assert.ErrorIs(t, err, thunderdome.ErrConnectionOwnerOnly)
	assert.ErrorIs(t, service.Delete(ctx, integration.Actor{UserID: other}, owner, "c1"), thunderdome.ErrConnectionOwnerOnly)
}

func TestTestRecordsTheOutcome(t *testing.T) {
	tests := []struct {
		name          string
		status        int
		secretErr     error
		wantErr       error
		wantUsed      string
		wantFailure   string
		wantReconnect bool
	}{
		{name: "working", status: http.StatusOK, wantUsed: integration.UsedForTest},
		{name: "rejected token", status: http.StatusUnauthorized, wantErr: thunderdome.ErrConnectionUnauthorized,
			wantFailure: "CONNECTION_UNAUTHORIZED", wantReconnect: true},
		{name: "tool unavailable", status: http.StatusBadGateway, wantErr: thunderdome.ErrConnectionFailed,
			wantFailure: "CONNECTION_FAILED"},
		{name: "secret can't be decrypted", status: http.StatusOK, secretErr: thunderdome.ErrConnectionReconnectRequired,
			wantErr: thunderdome.ErrConnectionReconnectRequired, wantFailure: "CONNECTION_RECONNECT_REQUIRED", wantReconnect: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := jiraAnswering(t, tt.status, myself)
			s := &store{conn: connectionTo(server.URL), secretErr: tt.secretErr}

			account, err := newService(s, true).Test(context.Background(), integration.Actor{UserID: owner}, "c1")

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantUsed, s.used)
			assert.Equal(t, tt.wantFailure, s.failure)
			assert.Equal(t, tt.wantReconnect, s.reconnect)
			if tt.wantErr == nil {
				assert.Equal(t, "J Doe", account.Name)
			}
		})
	}
}

func TestReplaceTokenKeepsTheOldOneWhenTheNewOneIsRejected(t *testing.T) {
	server, _ := jiraAnswering(t, http.StatusUnauthorized, `{}`)
	s := &store{conn: connectionTo(server.URL)}

	_, err := newService(s, true).ReplaceToken(context.Background(), integration.Actor{UserID: owner}, "c1", "new", nil)

	assert.ErrorIs(t, err, thunderdome.ErrConnectionUnauthorized)
	assert.Empty(t, s.replaced)
	assert.False(t, s.reconnect)
}
