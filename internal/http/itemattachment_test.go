package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type attachmentStub struct {
	WorkItemDataSvc
	err      error
	saved    thunderdome.ItemAttachmentFile
	maxTotal int64
	deleted  string
	admin    bool
}

func (s *attachmentStub) ListItemAttachments(context.Context, string, string) ([]*thunderdome.ItemAttachment, int64, error) {
	return []*thunderdome.ItemAttachment{{ID: "a1", Name: "notes.txt"}}, 42, s.err
}

func (s *attachmentStub) CreateItemAttachment(_ context.Context, _ string, _ string, _ string,
	file thunderdome.ItemAttachmentFile, maxTotal int64,
) (*thunderdome.ItemAttachment, error) {
	s.saved, s.maxTotal = file, maxTotal
	return &thunderdome.ItemAttachment{ID: "a1", Name: file.Name}, s.err
}

func (s *attachmentStub) GetItemAttachment(context.Context, string, string, string,
) (*thunderdome.ItemAttachment, []byte, error) {
	return &thunderdome.ItemAttachment{ID: "a1", Name: "my \"notes\"\r\nX-Evil: 1.txt", ContentType: "text/plain"},
		[]byte("<script>alert(1)</script>"), s.err
}

func (s *attachmentStub) DeleteItemAttachment(_ context.Context, _ string, _ string, id string, _ string, isAdmin bool) error {
	s.deleted, s.admin = id, isAdmin
	return s.err
}

func attachmentHandler(member bool, stub *attachmentStub, enabled bool) http.Handler {
	return attachmentRouter(member, stub, &Config{
		FeatureProject: true, FeatureProjectAttachments: enabled,
		AttachmentMaxBytes: 1 << 20, ProjectAttachmentsMaxBytes: 5 << 20,
	}, nil)
}

func attachmentRouter(member bool, stub *attachmentStub, config *Config, subscriptions SubscriptionDataSvc) http.Handler {
	return New(Service{
		Config:              config,
		SubscriptionDataSvc: subscriptions,
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		ProjectDataSvc:      routeProjectStub{member: member},
		WorkItemDataSvc:     stub,
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func attachmentPath(rest string) string {
	return "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/attachments" + rest
}

func TestItemAttachmentUpload(t *testing.T) {
	// larger than the limit on JSON requests, which doesn't apply here
	large := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("a"), int(2*maxJSONRequestBodyBytes))...)
	tooLarge := bytes.Repeat([]byte("a"), 2<<20)

	tests := []struct {
		name        string
		fileName    string
		contentType string
		body        []byte
		member      bool
		enabled     bool
		err         error
		status      int
	}{
		{"a member attaches", "spec.pdf", "application/octet-stream", large, true, true, nil, http.StatusOK},
		{"an outsider doesn't", "spec.pdf", "application/octet-stream", large, false, true, nil, http.StatusForbidden},
		{"not set up", "spec.pdf", "application/octet-stream", []byte("%PDF-1"), true, false, nil, http.StatusNotFound},
		{"too large", "notes.txt", "application/octet-stream", tooLarge, true, true, nil, http.StatusRequestEntityTooLarge},
		{"text a page could send", "notes.txt", "text/plain", []byte("notes"), true, true, nil, http.StatusBadRequest},
		{"a form post", "notes.txt", "multipart/form-data; boundary=x", []byte("notes"), true, true, nil, http.StatusBadRequest},
		{"not what the name says", "spec.pdf", "application/octet-stream", []byte("hello"), true, true, nil, http.StatusBadRequest},
		{"a type that isn't allowed", "page.html", "application/octet-stream", []byte("<html>"), true, true, nil, http.StatusBadRequest},
		{"no name", "", "application/octet-stream", []byte("notes"), true, true, nil, http.StatusBadRequest},
		{"project full", "notes.txt", "application/octet-stream", []byte("notes"), true, true, thunderdome.ErrAttachmentQuotaReached, http.StatusConflict},
		{"item archived", "notes.txt", "application/octet-stream", []byte("notes"), true, true, thunderdome.ErrItemArchived, http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &attachmentStub{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, attachmentPath("?name="+tt.fileName), bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			attachmentHandler(tt.member, stub, tt.enabled).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.fileName, stub.saved.Name)
				assert.Equal(t, int64(5<<20), stub.maxTotal)
				assert.Equal(t, "application/pdf", stub.saved.ContentType)
			}
		})
	}
}

func TestItemAttachmentNeedsSubscription(t *testing.T) {
	config := func(subscriptions bool) *Config {
		return &Config{
			FeatureProject: true, FeatureProjectAttachments: true, SubscriptionsEnabled: subscriptions,
			AttachmentMaxBytes: 1 << 20, ProjectAttachmentsMaxBytes: 5 << 20,
		}
	}

	tests := []struct {
		name          string
		subscriptions bool
		subscribed    bool
		uploadStatus  int
		canUpload     string
	}{
		{"subscriptions are off", false, false, http.StatusOK, `"canUpload":true`},
		{"a subscribed project", true, true, http.StatusOK, `"canUpload":true`},
		{"a project without a subscription", true, false, http.StatusForbidden, `"canUpload":false`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &attachmentStub{}
			handler := attachmentRouter(true, stub, config(tt.subscriptions), imageSubscriptionStub{subscribed: tt.subscribed})

			req := httptest.NewRequest(http.MethodPost, attachmentPath("?name=notes.txt"), strings.NewReader("notes"))
			req.Header.Set("Content-Type", "application/octet-stream")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, tt.uploadStatus, rec.Code, rec.Body.String())
			if tt.uploadStatus == http.StatusForbidden {
				assert.Contains(t, rec.Body.String(), "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED")
				assert.Empty(t, stub.saved.Name, "nothing is stored")
			}

			// what is attached stays listed and can be removed without a subscription
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentPath(""), nil))
			require.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.canUpload)
			assert.Contains(t, rec.Body.String(), `"notes.txt"`)

			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, attachmentPath("/"+scopeItemID), nil))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, scopeItemID, stub.deleted)
		})
	}
}

func TestItemAttachmentDownloadIsNeverShown(t *testing.T) {
	stub := &attachmentStub{}
	req := httptest.NewRequest(http.MethodGet, attachmentPath("/"+scopeItemID), nil)
	rec := httptest.NewRecorder()

	attachmentHandler(true, stub, true).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/plain", rec.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "sandbox")
	assert.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))

	// a name can't end the header or add one
	disposition := rec.Header().Get("Content-Disposition")
	assert.True(t, strings.HasPrefix(disposition, "attachment"), disposition)
	assert.NotContains(t, disposition, "\n")
	assert.Empty(t, rec.Header().Get("X-Evil"))

	t.Run("an outsider can't download", func(t *testing.T) {
		rec := httptest.NewRecorder()
		attachmentHandler(false, stub, true).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentPath("/"+scopeItemID), nil))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("a file that is gone", func(t *testing.T) {
		rec := httptest.NewRecorder()
		attachmentHandler(true, &attachmentStub{err: thunderdome.ErrAttachmentNotFound}, true).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentPath("/"+scopeItemID), nil))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestItemAttachmentListAndDelete(t *testing.T) {
	t.Run("the list says how much room is used", func(t *testing.T) {
		rec := httptest.NewRecorder()
		attachmentHandler(true, &attachmentStub{}, true).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentPath(""), nil))

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"usedBytes":42`)
		assert.Contains(t, rec.Body.String(), `"limitBytes":5242880`)
		assert.Contains(t, rec.Body.String(), `"maxFileBytes":1048576`)
	})

	t.Run("they can still be listed and removed when attaching is off", func(t *testing.T) {
		stub := &attachmentStub{}
		handler := attachmentHandler(true, stub, false)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, attachmentPath(""), nil))
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, attachmentPath("/"+scopeItemID), nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, scopeItemID, stub.deleted)
	})

	t.Run("who may remove is the service's to say", func(t *testing.T) {
		rec := httptest.NewRecorder()
		attachmentHandler(true, &attachmentStub{err: thunderdome.ErrAttachmentForbidden}, true).
			ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, attachmentPath("/"+scopeItemID), nil))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestIsAttachmentUpload(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/p/api/projects/1/items/2/attachments", true},
		{http.MethodGet, "/p/api/projects/1/items/2/attachments", false},
		{http.MethodPost, "/p/api/projects/1/items/2/attachments/3", false},
		{http.MethodPost, "/p/api/projects/1/items/2/comments", false},
		{http.MethodPost, "/p/api/projects//items/2/attachments", false},
		{http.MethodPost, "/p/api/projects/1/items//attachments", false},
		{http.MethodPost, "/api/projects/1/items/2/attachments", false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", strings.NewReader(""))
		req.URL.Path = tt.path
		assert.Equal(t, tt.want, isAttachmentUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
