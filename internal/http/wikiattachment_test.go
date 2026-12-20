package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiAttachmentStub struct {
	*wikiStub
	file     thunderdome.ItemAttachmentFile
	maxTotal int64
}

func (s *wikiAttachmentStub) CreateAttachment(_ context.Context, _ thunderdome.WikiScope, _ string, _ string,
	file thunderdome.ItemAttachmentFile, maxTotal int64,
) (string, error) {
	s.calls++
	s.file, s.maxTotal = file, maxTotal
	return testPageID, s.err
}

func (s *wikiAttachmentStub) GetAttachment(context.Context, string, string,
) (*thunderdome.WikiAttachment, []byte, error) {
	return &thunderdome.WikiAttachment{Name: "plan.txt", ContentType: "text/plain"}, []byte("words"), s.err
}

// the whole router, so the global body limit and each owner's access apply as they do in production
func wikiAttachmentRouter(stub *wikiAttachmentStub, roles wikiOwnerRoles, subscriptions bool, subscribed bool,
	enabled bool,
) http.Handler {
	return New(Service{
		Config: &Config{
			FeatureWiki: true, FeatureProjectAttachments: enabled, SubscriptionsEnabled: subscriptions,
			AttachmentMaxBytes: 4 * maxJSONRequestBodyBytes, ProjectAttachmentsMaxBytes: 1 << 30,
		},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		TeamServices: TeamServices{
			OrganizationDataSvc: wikiOwnerOrgStub{roles: roles, subscribed: subscribed},
			TeamDataSvc:         wikiOwnerTeamStub{roles: roles, subscribed: subscribed},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{WikiDataSvc: stub},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestWikiAttachmentRoutes(t *testing.T) {
	files := "/api/organizations/" + scopeOrgID + "/wiki/attachments"
	member, viewer := wikiOwnerRoles{org: "MEMBER"}, wikiOwnerRoles{org: "VIEWER"}
	// larger than the limit on JSON requests
	text := strings.Repeat("a", int(2*maxJSONRequestBodyBytes))
	octets := "application/octet-stream"

	tests := []struct {
		name        string
		method      string
		path        string
		contentType string
		body        string
		roles       wikiOwnerRoles
		// subscriptions says the instance requires one, subscribed that the owner has one
		subscriptions bool
		subscribed    bool
		disabled      bool
		wantStatus    int
		wantBody      string
		wantCalls     int
	}{
		{name: "takes a large file", method: http.MethodPost, path: files + "?name=notes.txt", contentType: octets,
			body: text, roles: member, wantStatus: http.StatusOK, wantBody: `"name":"notes.txt"`, wantCalls: 1},
		{name: "only what the name says it is", method: http.MethodPost, path: files + "?name=notes.pdf",
			contentType: octets, body: text, roles: member, wantStatus: http.StatusBadRequest,
			wantBody: "ATTACHMENT_INVALID"},
		{name: "only the types allowed", method: http.MethodPost, path: files + "?name=page.html", contentType: octets,
			body: "<p>", roles: member, wantStatus: http.StatusBadRequest, wantBody: "ATTACHMENT_INVALID"},
		{name: "not as another content type", method: http.MethodPost, path: files + "?name=notes.txt",
			contentType: "text/plain", body: "a", roles: member, wantStatus: http.StatusBadRequest,
			wantBody: "ATTACHMENT_INVALID"},
		{name: "no larger than a file may be", method: http.MethodPost, path: files + "?name=notes.txt",
			contentType: octets, body: strings.Repeat("a", int(4*maxJSONRequestBodyBytes)+1), roles: member,
			wantStatus: http.StatusRequestEntityTooLarge, wantBody: "ATTACHMENT_TOO_LARGE"},
		{name: "not from viewers", method: http.MethodPost, path: files + "?name=notes.txt", contentType: octets,
			body: "a", roles: viewer, wantStatus: http.StatusForbidden},
		{name: "not from outsiders", method: http.MethodPost, path: files + "?name=notes.txt", contentType: octets,
			body: "a", wantStatus: http.StatusForbidden},
		{name: "needs a subscription where one is required", method: http.MethodPost, path: files + "?name=notes.txt",
			contentType: octets, body: "a", roles: member, subscriptions: true, wantStatus: http.StatusForbidden,
			wantBody: "SUBSCRIPTION_REQUIRED"},
		{name: "takes a file from a subscriber", method: http.MethodPost, path: files + "?name=notes.txt",
			contentType: octets, body: "a", roles: member, subscriptions: true, subscribed: true,
			wantStatus: http.StatusOK, wantCalls: 1},
		{name: "says a member may add files", method: http.MethodGet, path: files, roles: member,
			wantStatus: http.StatusOK, wantBody: `"canUpload":true`},
		{name: "says a viewer may not", method: http.MethodGet, path: files, roles: viewer,
			wantStatus: http.StatusOK, wantBody: `"canUpload":false`},
		{name: "says an owner without a subscription may not", method: http.MethodGet, path: files, roles: member,
			subscriptions: true, wantStatus: http.StatusOK, wantBody: `"canUpload":false`},
		{name: "readers download", method: http.MethodGet, path: files + "/" + testPageID, roles: viewer,
			wantStatus: http.StatusOK, wantBody: "words"},
		{name: "outsiders don't", method: http.MethodGet, path: files + "/" + testPageID,
			wantStatus: http.StatusForbidden},
		{name: "a lapsed subscription keeps them", method: http.MethodGet, path: files + "/" + testPageID,
			roles: member, subscriptions: true, wantStatus: http.StatusOK, wantBody: "words"},
		{name: "as does turning files off", method: http.MethodGet, path: files + "/" + testPageID, roles: member,
			disabled: true, wantStatus: http.StatusOK, wantBody: "words"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiAttachmentStub{wikiStub: &wikiStub{wikiID: "w1"}}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			rec := httptest.NewRecorder()

			wikiAttachmentRouter(stub, tt.roles, tt.subscriptions, tt.subscribed, !tt.disabled).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.wantCalls > 0 {
				assert.Len(t, stub.file.Data, len(tt.body))
				assert.Equal(t, int64(1<<30), stub.maxTotal)
			}
			if tt.method == http.MethodGet && tt.wantBody == "words" {
				assert.Equal(t, "attachment; filename=plan.txt", rec.Header().Get("Content-Disposition"))
				assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
				assert.Equal(t, "default-src 'none'; sandbox", rec.Header().Get("Content-Security-Policy"))
			}
		})
	}
}
