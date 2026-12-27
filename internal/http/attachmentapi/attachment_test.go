package attachmentapi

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
	retroID      = "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10"
	pageID       = "0b8f7f8e-1c3d-4f55-8a61-2b7f0c9d4e21"
	attachmentID = "9a0c1d2e-3f40-4a5b-8c6d-7e8f90a1b2c3"
)

type dataStub struct {
	DataSvc
	err     error
	viewers []thunderdome.AttachmentViewer
	calls   []string
	outside bool
}

func (s *dataStub) Uses(context.Context, thunderdome.AttachmentViewer, string, string,
) ([]*thunderdome.AttachmentUse, error) {
	return nil, s.err
}

func (s *dataStub) CanRead(context.Context, thunderdome.AttachmentSession, string) (bool, error) {
	return !s.outside, nil
}

func (s *dataStub) List(_ context.Context, session thunderdome.AttachmentSession,
	viewer thunderdome.AttachmentViewer,
) (*thunderdome.SessionAttachmentList, error) {
	s.viewers = append(s.viewers, viewer)
	s.calls = append(s.calls, "list "+session.ID)

	return &thunderdome.SessionAttachmentList{Attachments: []*thunderdome.SessionAttachment{}, Restricted: 1}, s.err
}

func (s *dataStub) Targets(_ context.Context, _ thunderdome.AttachmentSession, _ thunderdome.AttachmentViewer,
	search string,
) ([]*thunderdome.AttachmentTarget, error) {
	s.calls = append(s.calls, "targets "+search)

	return []*thunderdome.AttachmentTarget{}, s.err
}

func (s *dataStub) Attach(_ context.Context, _ thunderdome.AttachmentSession, userID string,
	_ thunderdome.AttachmentViewer, kind string, targetID string,
) error {
	s.calls = append(s.calls, strings.Join([]string{"attach", userID, kind, targetID}, " "))

	return s.err
}

func (s *dataStub) Detach(_ context.Context, _ thunderdome.AttachmentSession, id string) error {
	s.calls = append(s.calls, "detach "+id)

	return s.err
}

func TestSessionAttachmentHandlers(t *testing.T) {
	const base = "/api/retros/" + retroID + "/attachments"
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
		{name: "only facilitators attach", method: "POST", url: base, body: page, wantStatus: http.StatusForbidden},
		{name: "a facilitator attaches", method: "POST", url: base, body: page, facilitator: true,
			wantStatus: http.StatusOK,
			wantCalls:  []string{"attach session-user wiki_page " + pageID, "list " + retroID}, wantChanged: true},
		{name: "a global admin attaches", method: "POST", url: base, body: page, userType: thunderdome.AdminUserType,
			wantStatus:  http.StatusOK,
			wantCalls:   []string{"attach session-user wiki_page " + pageID, "list " + retroID},
			wantChanged: true},
		{name: "what is attached has a kind", method: "POST", url: base, body: `{"kind":"file","id":"` + pageID + `"}`,
			facilitator: true, wantStatus: http.StatusBadRequest},
		{name: "a target that can't be opened", method: "POST", url: base, body: page, facilitator: true,
			err: thunderdome.ErrSessionAttachmentTarget, wantStatus: http.StatusNotFound,
			wantCalls: []string{"attach session-user wiki_page " + pageID}},
		{name: "a full session", method: "POST", url: base, body: page, facilitator: true,
			err: thunderdome.ErrSessionAttachmentLimit, wantStatus: http.StatusConflict,
			wantCalls: []string{"attach session-user wiki_page " + pageID}},
		{name: "only facilitators detach", method: "DELETE", url: base + "/" + attachmentID,
			wantStatus: http.StatusForbidden},
		{name: "a facilitator detaches", method: "DELETE", url: base + "/" + attachmentID, facilitator: true,
			wantStatus: http.StatusOK, wantCalls: []string{"detach " + attachmentID}, wantChanged: true},
		{name: "an attachment that isn't there", method: "DELETE", url: base + "/" + attachmentID, facilitator: true,
			err: thunderdome.ErrSessionAttachmentNotFound, wantStatus: http.StatusNotFound,
			wantCalls: []string{"detach " + attachmentID}},
		{name: "a failure says nothing of itself", method: "GET", url: base, err: errors.New("secret"),
			wantStatus: http.StatusInternalServerError, wantCalls: []string{"list " + retroID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &dataStub{err: tt.err, outside: tt.outside}
			changed := false
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: data, Kinds: thunderdome.AttachmentKinds}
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
