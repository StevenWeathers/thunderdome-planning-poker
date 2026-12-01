package integration_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// searching and fetching follow the same rules, and neither calls the tool when refused
func TestReading(t *testing.T) {
	const found = `{"issues":[{"id":"1","key":"ABC-1","fields":{"summary":"First"}}],"total":1}`

	tests := []struct {
		name          string
		actor         integration.Actor
		subscribed    bool
		connStatus    string
		status        int
		wantErr       error
		wantCalled    bool
		wantReconnect bool
	}{
		{name: "the owner", actor: integration.Actor{UserID: owner}, subscribed: true, status: http.StatusOK, wantCalled: true},
		{name: "another person", actor: integration.Actor{UserID: other}, subscribed: true,
			wantErr: thunderdome.ErrConnectionNotFound},
		{name: "a global admin using someone else's", actor: integration.Actor{UserID: other, IsAdmin: true},
			wantErr: thunderdome.ErrConnectionNotFound},
		{name: "a lapsed subscription", actor: integration.Actor{UserID: owner},
			wantErr: thunderdome.ErrConnectionSubscriptionNeeded},
		{name: "waiting to be reconnected", actor: integration.Actor{UserID: owner}, subscribed: true,
			connStatus: thunderdome.ConnectionStatusReconnect, wantErr: thunderdome.ErrConnectionReconnectRequired},
		{name: "a rejected token", actor: integration.Actor{UserID: owner}, subscribed: true, status: http.StatusUnauthorized,
			wantErr: thunderdome.ErrConnectionUnauthorized, wantCalled: true, wantReconnect: true},
		{name: "the tool failing", actor: integration.Actor{UserID: owner}, subscribed: true, status: http.StatusBadGateway,
			wantErr: thunderdome.ErrConnectionFailed, wantCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, calls := jiraAnswering(t, tt.status, found)
			conn := connectionTo(server.URL)
			conn.Status = tt.connStatus
			s := &store{conn: conn, secret: thunderdome.ConnectionSecret{Token: "token"}}
			service := newService(s, tt.subscribed)

			page, err := service.Search(context.Background(), tt.actor, "c1", "project = ABC", "")
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantCalled, *calls > 0)
			assert.Equal(t, tt.wantReconnect, s.reconnect)
			if tt.wantErr == nil {
				assert.Len(t, page.Issues, 1)
				assert.Equal(t, integration.UsedForSearch, s.used)
			}

			_, issues, err := service.Issues(context.Background(), tt.actor, "c1", []string{"ABC-1"})
			assert.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil {
				assert.Len(t, issues, 1)
				assert.Equal(t, integration.UsedForPokerImport, s.used)
			}
		})
	}
}

func TestIssuesLimits(t *testing.T) {
	service := newService(&store{}, true)

	for _, keys := range [][]string{nil, make([]string, thunderdome.ImportMaxIssues+1)} {
		for i := range keys {
			keys[i] = "ABC-" + string(rune('0'+i%10))
		}
		_, _, err := service.Issues(context.Background(), integration.Actor{UserID: owner}, "c1", keys)
		assert.ErrorIs(t, err, thunderdome.ErrIssueSelectionInvalid)
	}
}
