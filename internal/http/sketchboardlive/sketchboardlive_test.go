package sketchboardlive

import (
	"context"
	"encoding/json"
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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type users struct{}

func (users) GetUserByID(_ context.Context, id string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: id, Name: strings.ToUpper(id)}, nil
}

// server signs a request in as its "as" query, lets "outsider" nowhere and "viewer" only look
func server(t *testing.T) (*Service, func(who string) *websocket.Conn) {
	s := New(wshub.Transport{}, otelzap.New(zap.NewNop()), users{})
	check := func(refused ...string) func(http.HandlerFunc) http.HandlerFunc {
		return func(h http.HandlerFunc) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				who := r.URL.Query().Get("as")
				for _, no := range refused {
					if who == no && (no == "outsider" || r.Method == http.MethodPatch) {
						w.WriteHeader(http.StatusForbidden)
						return
					}
				}
				h(w, r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, who)))
			}
		}
	}
	router := http.NewServeMux()
	router.Handle("GET /{sketchboardId}/live", s.ServeWs(Access{
		Read: check("outsider"), Write: check("outsider", "viewer"),
		Exists: func(r *http.Request) bool { return r.PathValue("sketchboardId") == "board" },
	}))
	httpServer := httptest.NewServer(router)
	t.Cleanup(httpServer.Close)

	return s, func(who string) *websocket.Conn {
		url := "ws" + strings.TrimPrefix(httpServer.URL, "http") + "/board/live?as=" + who
		conn, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": {httpServer.URL}})
		if err != nil {
			return nil
		}
		t.Cleanup(func() { _ = conn.Close() })

		return conn
	}
}

type event struct {
	Type   string `json:"type"`
	Value  string `json:"value"`
	UserID string `json:"userId"`
}

// next reads until an event of the type arrives
func next(t *testing.T, conn *websocket.Conn, eventType string) (event, map[string]any) {
	t.Helper()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	for {
		var e event
		require.NoError(t, conn.ReadJSON(&e))
		if e.Type == eventType {
			value := map[string]any{}
			if e.Value != "" {
				require.NoError(t, json.Unmarshal([]byte(e.Value), &value))
			}
			return e, value
		}
	}
}

func send(t *testing.T, conn *websocket.Conn, eventType string, value string) {
	t.Helper()
	require.NoError(t, conn.WriteJSON(map[string]string{"type": eventType, "value": value}))
}

func TestWorkingTogether(t *testing.T) {
	s, join := server(t)

	assert.Nil(t, join("outsider"), "someone the route refuses isn't connected")

	ann, bob, viewer := join("ann"), join("bob"), join("viewer")
	require.NotNil(t, ann)
	require.NotNil(t, bob)
	require.NotNil(t, viewer)
	for _, conn := range []*websocket.Conn{ann, bob, viewer} {
		next(t, conn, "init")
	}

	// presence goes out under the person's own name, and a viewer's drawing does not
	send(t, ann, EventPresence, `{"clientId":"a","name":"Mallory","x":1,"draft":[]}`)
	e, value := next(t, bob, EventPresence)
	assert.Equal(t, "ann", e.UserID)
	assert.Equal(t, "ANN", value["name"])
	assert.Contains(t, value, "draft")
	next(t, viewer, EventPresence)
	// those who only look can still point
	send(t, viewer, EventLaser, `{"clientId":"v","trail":"t","points":[1,2]}`)
	_, pointed := next(t, bob, EventLaser)
	assert.Contains(t, pointed, "points")
	send(t, viewer, EventPresence, `{"clientId":"v","draft":[],"stroke":{}}`)
	_, value = next(t, bob, EventPresence)
	assert.NotContains(t, value, "draft")
	assert.NotContains(t, value, "stroke")

	// an element is one person's at a time
	send(t, ann, EventLock, `{"clientId":"a","claim":["e1"]}`)
	_, value = next(t, bob, EventLock)
	assert.Equal(t, []any{"e1"}, value["granted"])
	send(t, bob, EventLock, `{"clientId":"b","claim":["e1","e2"]}`)
	_, value = next(t, bob, EventLock)
	assert.Equal(t, []any{"e2"}, value["granted"])
	assert.Equal(t, []any{"e1"}, value["denied"])
	assert.Equal(t, []string{"e1"}, s.Held("board", "bob", []string{"e1", "e2", "e3"}))
	assert.Equal(t, []string{"e2"}, s.Held("board", "ann", []string{"e1", "e2", "e3"}))

	// those who only look take nothing
	send(t, viewer, EventLock, `{"clientId":"v","claim":["e3"]}`)

	s.Changed("board", 4, thunderdome.SketchboardChange{Remove: []string{"e9"}, ClientID: "a"})
	_, value = next(t, bob, EventChanges)
	assert.EqualValues(t, 4, value["revision"])
	assert.Equal(t, "a", value["clientId"])
	assert.Empty(t, s.Held("board", "ann", []string{"e3"}))

	// leaving frees what was held
	require.NoError(t, ann.Close())
	assert.Eventually(t, func() bool { return len(s.Held("board", "bob", []string{"e1"})) == 0 },
		5*time.Second, 20*time.Millisecond)

	s.Deleted("board")
	next(t, bob, EventGone)
}
