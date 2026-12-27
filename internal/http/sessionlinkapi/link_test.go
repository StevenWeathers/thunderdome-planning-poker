package sessionlinkapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	retroID = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"
	pageID  = "0b8f7f8e-1c3d-4f55-8a61-2b7f0c9d4e21"
	linkID  = "9a0c1d2e-3f40-4a5b-8c6d-7e8f90a1b2c3"
)

type dataStub struct {
	DataSvc
	err     error
	viewers []thunderdome.SessionLinkViewer
	calls   []string
	outside bool
}

func (s *dataStub) Uses(context.Context, thunderdome.SessionLinkViewer, string, string,
) ([]*thunderdome.SessionLinkUse, error) {
	return nil, s.err
}

func (s *dataStub) CanRead(context.Context, thunderdome.LinkSession, string) (bool, error) {
	return !s.outside, nil
}

func (s *dataStub) List(_ context.Context, session thunderdome.LinkSession,
	viewer thunderdome.SessionLinkViewer,
) (*thunderdome.SessionLinkList, error) {
	s.viewers = append(s.viewers, viewer)
	s.calls = append(s.calls, "list "+session.ID)

	return &thunderdome.SessionLinkList{Links: []*thunderdome.SessionLink{}, Restricted: 1}, s.err
}

func (s *dataStub) Targets(_ context.Context, _ thunderdome.LinkSession, _ thunderdome.SessionLinkViewer,
	search string,
) ([]*thunderdome.SessionLinkTarget, error) {
	s.calls = append(s.calls, "targets "+search)

	return []*thunderdome.SessionLinkTarget{}, s.err
}

func (s *dataStub) Link(_ context.Context, _ thunderdome.LinkSession, userID string,
	_ thunderdome.SessionLinkViewer, kind string, targetID string,
) error {
	s.calls = append(s.calls, strings.Join([]string{"link", userID, kind, targetID}, " "))

	return s.err
}

func (s *dataStub) Unlink(_ context.Context, _ thunderdome.LinkSession, id string) error {
	s.calls = append(s.calls, "unlink "+id)

	return s.err
}

func TestSessionLinkHandlers(t *testing.T) {
	const base = "/api/retros/" + retroID + "/links"
	page := `{"kind":"wiki_page","id":"` + pageID + `"}`

	tests := []struct {
		name        string
		method      string
		url         string
		body        string
		userType    string
		facilitator bool
		err         error
		wantStatus  int
		wantCalls   []string
		wantChanged bool
		outside     bool
	}{
		{name: "anyone in the session reads them", method: "GET", url: base, wantStatus: http.StatusOK,
			wantCalls: []string{"list " + retroID}},
		{name: "not someone outside a session with a join code", method: "GET", url: base, outside: true,
			wantStatus: http.StatusForbidden},
		{name: "only facilitators search", method: "GET", url: base + "/targets", wantStatus: http.StatusForbidden},
		{name: "a facilitator searches", method: "GET", url: base + "/targets?search=run", facilitator: true,
			wantStatus: http.StatusOK, wantCalls: []string{"targets run"}},
		{name: "only facilitators link", method: "POST", url: base, body: page, wantStatus: http.StatusForbidden},
		{name: "a facilitator links", method: "POST", url: base, body: page, facilitator: true,
			wantStatus: http.StatusOK,
			wantCalls:  []string{"link session-user wiki_page " + pageID, "list " + retroID}, wantChanged: true},
		{name: "a global admin links", method: "POST", url: base, body: page, userType: thunderdome.AdminUserType,
			wantStatus:  http.StatusOK,
			wantCalls:   []string{"link session-user wiki_page " + pageID, "list " + retroID},
			wantChanged: true},
		{name: "what is linked has a kind", method: "POST", url: base, body: `{"kind":"file","id":"` + pageID + `"}`,
			facilitator: true, wantStatus: http.StatusBadRequest},
		{name: "a target that can't be opened", method: "POST", url: base, body: page, facilitator: true,
			err: thunderdome.ErrSessionLinkTarget, wantStatus: http.StatusNotFound,
			wantCalls: []string{"link session-user wiki_page " + pageID}},
		{name: "a full session", method: "POST", url: base, body: page, facilitator: true,
			err: thunderdome.ErrSessionLinkLimit, wantStatus: http.StatusConflict,
			wantCalls: []string{"link session-user wiki_page " + pageID}},
		{name: "only facilitators unlink", method: "DELETE", url: base + "/" + linkID,
			wantStatus: http.StatusForbidden},
		{name: "a facilitator unlinkes", method: "DELETE", url: base + "/" + linkID, facilitator: true,
			wantStatus: http.StatusOK, wantCalls: []string{"unlink " + linkID}, wantChanged: true},
		{name: "a link that isn't there", method: "DELETE", url: base + "/" + linkID, facilitator: true,
			err: thunderdome.ErrSessionLinkNotFound, wantStatus: http.StatusNotFound,
			wantCalls: []string{"unlink " + linkID}},
		{name: "a failure says nothing of itself", method: "GET", url: base, err: errors.New("secret"),
			wantStatus: http.StatusInternalServerError, wantCalls: []string{"list " + retroID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &dataStub{err: tt.err, outside: tt.outside}
			changed := false
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: data, Kinds: thunderdome.SessionLinkKinds}
			router := http.NewServeMux()
			open := func(h http.HandlerFunc) http.HandlerFunc { return h }
			s.RegisterRoutes(router, "/api/retros/{retroId}", Guards{SignedIn: open, Member: open},
				Session{
					Type: thunderdome.SessionTypeRetro, IDParam: "retroId",
					ConfirmReader: func(http.ResponseWriter, *http.Request, string) bool { return true },
					ConfirmFacilitator: func(string, string) error {
						if tt.facilitator {
							return nil
						}

						return errors.New("not a facilitator")
					},
					Changed: func(id string) { changed = id == retroID },
				})

			request := httptest.NewRequest(tt.method, tt.url, strings.NewReader(tt.body))
			ctx := context.WithValue(request.Context(), web.ContextKeyUserID, "session-user")
			ctx = context.WithValue(ctx, web.ContextKeyUserType, tt.userType)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, response.Code, response.Body.String())
			assert.Equal(t, tt.wantCalls, data.calls)
			assert.Equal(t, tt.wantChanged, changed)
			assert.NotContains(t, response.Body.String(), "secret")
		})
	}
}

func (s *dataStub) StoryCounts(_ context.Context, storyboardID string, userID string,
	_ thunderdome.SessionLinkViewer,
) (map[string]int, error) {
	s.calls = append(s.calls, "counts "+storyboardID+" "+userID)

	return map[string]int{pageID: 2}, s.err
}

func TestStoryboardStoryLinkHandlers(t *testing.T) {
	const board = "/api/storyboards/" + retroID
	const base = board + "/stories/" + linkID + "/links"
	page := `{"kind":"wiki_page","id":"` + pageID + `"}`

	tests := []struct {
		name        string
		method      string
		url         string
		body        string
		readOnly    bool
		hidden      bool
		wantStatus  int
		wantCalls   []string
		wantChanged bool
	}{
		{name: "who may edit searches, without facilitating", method: "GET", url: base + "/targets",
			wantStatus: http.StatusOK, wantCalls: []string{"targets "}},
		{name: "who may edit links", method: "POST", url: base, body: page, wantStatus: http.StatusOK,
			wantCalls: []string{"link session-user wiki_page " + pageID, "list " + retroID}, wantChanged: true},
		{name: "who may edit unlinks", method: "DELETE", url: base + "/" + linkID, wantStatus: http.StatusOK,
			wantCalls: []string{"unlink " + linkID}, wantChanged: true},
		{name: "who may not edit can't search", method: "GET", url: base + "/targets", readOnly: true,
			wantStatus: http.StatusForbidden},
		{name: "who may not edit can't link", method: "POST", url: base, body: page, readOnly: true,
			wantStatus: http.StatusForbidden},
		{name: "who may not edit can't unlink", method: "DELETE", url: base + "/" + linkID, readOnly: true,
			wantStatus: http.StatusForbidden},
		{name: "who may not edit reads them", method: "GET", url: base, readOnly: true,
			wantStatus: http.StatusOK, wantCalls: []string{"list " + retroID}},
		{name: "a story kept from the user tells nothing", method: "GET", url: base, hidden: true,
			wantStatus: http.StatusNotFound},
		{name: "a story kept from the user isn't linked to", method: "POST", url: base, body: page, hidden: true,
			wantStatus: http.StatusNotFound},
		{name: "each story's count", method: "GET", url: board + "/story-link-counts", readOnly: true,
			wantStatus: http.StatusOK, wantCalls: []string{"counts " + retroID + " session-user"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &dataStub{}
			changed := false
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: data, Kinds: thunderdome.SessionLinkKinds}
			router := http.NewServeMux()
			open := func(h http.HandlerFunc) http.HandlerFunc { return h }
			guards := Guards{SignedIn: open, Member: open}
			refuse := func(w http.ResponseWriter, refused bool, status int) bool {
				if refused {
					w.WriteHeader(status)
				}

				return !refused
			}
			session := Session{
				Type: thunderdome.SessionTypeStoryboard, IDParam: "storyboardId",
				ConfirmReader: func(http.ResponseWriter, *http.Request, string) bool { return true },
				ConfirmEditor: func(w http.ResponseWriter, _ *http.Request, _ string) bool {
					return refuse(w, tt.readOnly, http.StatusForbidden)
				},
				ConfirmStory: func(w http.ResponseWriter, _ *http.Request, _ thunderdome.LinkSession) bool {
					return refuse(w, tt.hidden, http.StatusNotFound)
				},
				Changed: func(id string) { changed = id == retroID },
			}
			s.RegisterStoryCountsRoute(router, "/api/storyboards/{storyboardId}", guards, session)
			session.StoryParam = "storyId"
			s.RegisterRoutes(router, "/api/storyboards/{storyboardId}/stories/{storyId}", guards, session)

			request := httptest.NewRequest(tt.method, tt.url, strings.NewReader(tt.body))
			ctx := context.WithValue(request.Context(), web.ContextKeyUserID, "session-user")
			ctx = context.WithValue(ctx, web.ContextKeyUserType, "")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request.WithContext(ctx))

			assert.Equal(t, tt.wantStatus, response.Code, response.Body.String())
			assert.Equal(t, tt.wantCalls, data.calls)
			assert.Equal(t, tt.wantChanged, changed)
		})
	}
}
