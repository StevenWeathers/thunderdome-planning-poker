package projectlive

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const projectID = "11111111-1111-4111-8111-111111111111"

type authStub struct{}

func (authStub) GetSessionUserByID(_ context.Context, sessionID string) (*thunderdome.User, error) {
	switch sessionID {
	case "admin":
		return &thunderdome.User{ID: "admin", Type: thunderdome.AdminUserType}, nil
	case "", "gone":
		return nil, errors.New("no session")
	}

	return &thunderdome.User{ID: sessionID, Type: thunderdome.RegisteredUserType}, nil
}

type userStub struct{}

func (userStub) GetGuestUserByID(context.Context, string) (*thunderdome.User, error) {
	return nil, errors.New("no guest")
}

type projectStub struct{ members map[string]bool }

func (p projectStub) IsUserProjectMember(_ context.Context, userID string, _ string) (bool, string, error) {
	return p.members[userID], "MEMBER", nil
}

func newService(members map[string]bool) *Service {
	return New(Config{Transport: wshub.Transport{WriteWaitSec: 5, PongWaitSec: 60, PingPeriodSec: 30}}, otelzap.New(zap.NewNop()),
		func(_ http.ResponseWriter, r *http.Request) (string, error) {
			cookie, err := r.Cookie("session")
			if err != nil {
				return "", errors.New("COOKIE_NOT_FOUND")
			}
			return cookie.Value, nil
		},
		func(http.ResponseWriter, *http.Request) (string, error) { return "", errors.New("COOKIE_NOT_FOUND") },
		userStub{}, authStub{}, projectStub{members: members})
}

func dial(t *testing.T, server *httptest.Server, session string) *websocket.Conn {
	t.Helper()
	header := http.Header{}
	if session != "" {
		header.Set("Cookie", "session="+session)
	}
	address := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/projects/" + projectID + "/live"
	conn, _, err := websocket.DefaultDialer.Dial(address, header)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func read(conn *websocket.Conn) (string, error) {
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := conn.ReadMessage()

	return string(data), err
}

// readType skips other events, such as presence from a previous test's connections closing, which can arrive first
func readType(conn *websocket.Conn, eventType string) (string, error) {
	for {
		event, err := read(conn)
		if err != nil || strings.Contains(event, `"type":"`+eventType+`"`) {
			return event, err
		}
	}
}

func readChanged(conn *websocket.Conn) (string, error) {
	return readType(conn, "changed")
}

func TestProjectLive(t *testing.T) {
	s := newService(map[string]bool{"member": true})
	mux := http.NewServeMux()
	mux.Handle("/api/projects/{projectId}/live", s.ServeWs())
	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("members are told what changed", func(t *testing.T) {
		conn := dial(t, server, "member")
		init, err := read(conn)
		require.NoError(t, err)
		assert.Contains(t, init, `"type":"init"`)

		s.Publish(projectID, "someone", Change{Section: "items", ItemID: "item-1"})

		event, err := readChanged(conn)
		require.NoError(t, err)
		assert.Contains(t, event, `"type":"changed"`)
		assert.Contains(t, event, `"userId":"someone"`)
		assert.Contains(t, event, "item-1")
	})

	t.Run("only those of the project are told", func(t *testing.T) {
		conn := dial(t, server, "member")
		_, err := read(conn)
		require.NoError(t, err)

		s.Publish("22222222-2222-4222-8222-222222222222", "someone", Change{Section: "items"})
		s.Publish(projectID, "someone", Change{Section: "sprints"})

		event, err := readChanged(conn)
		require.NoError(t, err)
		assert.Contains(t, event, "sprints")
	})

	t.Run("global admins may look", func(t *testing.T) {
		conn := dial(t, server, "admin")
		init, err := read(conn)
		require.NoError(t, err)
		assert.Contains(t, init, `"type":"init"`)
	})

	t.Run("outsiders and the signed out are turned away", func(t *testing.T) {
		for session, code := range map[string]int{"outsider": 4005, "gone": 4001, "": 4001} {
			conn := dial(t, server, session)
			_, err := read(conn)
			var closed *websocket.CloseError
			require.ErrorAs(t, err, &closed, session)
			assert.Equal(t, code, closed.Code, session)
		}
	})

	t.Run("those who lose access are disconnected", func(t *testing.T) {
		conn := dial(t, server, "member")
		_, err := read(conn)
		require.NoError(t, err)

		s.projectService = projectStub{members: map[string]bool{}}
		s.hub.DisconnectNonMembers(context.Background())

		// presence events from the earlier connections closing can arrive before the disconnect
		for err == nil {
			_, err = read(conn)
		}
		var closed *websocket.CloseError
		assert.ErrorAs(t, err, &closed)
	})
}
