package wshub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type fakeSessions map[string]*thunderdome.User

func (f fakeSessions) GetSessionUserByID(_ context.Context, id string) (*thunderdome.User, error) {
	if u, ok := f[id]; ok {
		return u, nil
	}

	return nil, errors.New("not found")
}

type fakeGuests map[string]*thunderdome.User

func (f fakeGuests) GetGuestUserByID(_ context.Context, id string) (*thunderdome.User, error) {
	if u, ok := f[id]; ok {
		return u, nil
	}

	return nil, errors.New("not found")
}

func cookie(value string, err error) func(http.ResponseWriter, *http.Request) (string, error) {
	return func(http.ResponseWriter, *http.Request) (string, error) { return value, err }
}

func TestIdentity(t *testing.T) {
	member, guest := &thunderdome.User{ID: "member"}, &thunderdome.User{ID: "guest"}
	missing := errors.New(ErrCookieNotFound)

	tests := []struct {
		name     string
		identity Identity
		want     *thunderdome.User
	}{
		{"a session's user", Identity{
			SessionCookie: cookie("s1", nil), UserCookie: cookie("", missing),
			Sessions: fakeSessions{"s1": member}, Guests: fakeGuests{},
		}, member},
		{"a guest when there is no session cookie", Identity{
			SessionCookie: cookie("", missing), UserCookie: cookie("g1", nil),
			Sessions: fakeSessions{}, Guests: fakeGuests{"g1": guest},
		}, guest},
		{"nobody when the session is unknown, even with a guest cookie", Identity{
			SessionCookie: cookie("old", nil), UserCookie: cookie("g1", nil),
			Sessions: fakeSessions{}, Guests: fakeGuests{"g1": guest},
		}, nil},
		{"nobody when the session cookie is bad", Identity{
			SessionCookie: cookie("", errors.New("BAD_COOKIE")), UserCookie: cookie("g1", nil),
			Sessions: fakeSessions{}, Guests: fakeGuests{"g1": guest},
		}, nil},
		{"nobody without either cookie", Identity{
			SessionCookie: cookie("", missing), UserCookie: cookie("", missing),
			Sessions: fakeSessions{}, Guests: fakeGuests{},
		}, nil},
		{"nobody when the guest is unknown", Identity{
			SessionCookie: cookie("", missing), UserCookie: cookie("g2", nil),
			Sessions: fakeSessions{}, Guests: fakeGuests{"g1": guest},
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, authErr := tt.identity.User(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

			if tt.want == nil {
				assert.Nil(t, user)
				if assert.NotNil(t, authErr) {
					assert.Equal(t, 4001, authErr.Code)
					assert.Equal(t, "unauthorized", authErr.Message)
				}
				return
			}
			assert.Nil(t, authErr)
			assert.Equal(t, tt.want, user)
		})
	}
}

func TestTransportRoom(t *testing.T) {
	cluster := &Cluster{}
	config := Transport{Cluster: cluster, WriteWaitSec: 1, PongWaitSec: 2, PingPeriodSec: 3, AppDomain: "a", WebsocketSubdomain: "ws"}.
		Room("poker")

	assert.Equal(t, Config{
		Cluster: cluster, WriteWaitSec: 1, PongWaitSec: 2, PingPeriodSec: 3, AppDomain: "a", WebsocketSubdomain: "ws",
		Namespace: "poker",
	}, config)
	assert.True(t, config.ReportingEventErrors().ReportEventErrors)
	assert.True(t, config.IgnoringClientEvents().IgnoreClientEvents)
	assert.False(t, config.ReportEventErrors, "the original is not changed")
}
