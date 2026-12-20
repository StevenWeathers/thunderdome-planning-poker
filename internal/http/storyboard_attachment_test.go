package http

import (
	"bytes"
	"context"
	"errors"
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

const (
	attachmentBoardID = "77777777-7777-4777-8777-777777777777"
	attachmentStoryID = "88888888-8888-4888-8888-888888888888"
	attachmentTeamID  = "99999999-9999-4999-8999-999999999999"
)

type storyboardAttachmentStub struct {
	StoryboardDataSvc
	err         error
	hidden      bool
	saved       thunderdome.ItemAttachmentFile
	maxTotal    int64
	deleted     string
	facilitator bool
	ownerID     string
	teamID      string
}

func (s *storyboardAttachmentStub) CanUserAccessStoryboard(context.Context, string, string) (bool, error) {
	return true, nil
}

func (s *storyboardAttachmentStub) StoryHiddenFrom(context.Context, string, string, string) (bool, error) {
	return s.hidden, nil
}

func (s *storyboardAttachmentStub) GetStoryboardWorkshop(context.Context, string, string) (*thunderdome.StoryboardWorkshop, error) {
	return thunderdome.NewStoryboardWorkshop(), nil
}

func (s *storyboardAttachmentStub) GetStoryboardOwnership(context.Context, string) (string, string, error) {
	return s.ownerID, s.teamID, nil
}

func (s *storyboardAttachmentStub) ConfirmStoryboardFacilitator(string, string) error {
	if s.facilitator {
		return nil
	}

	return errors.New("not a facilitator")
}

func (s *storyboardAttachmentStub) GetStoryboardGoals(string) []*thunderdome.StoryboardGoal {
	return []*thunderdome.StoryboardGoal{}
}

func (s *storyboardAttachmentStub) ListStoryAttachments(context.Context, string, string) ([]*thunderdome.ItemAttachment, int64, error) {
	return []*thunderdome.ItemAttachment{{ID: "a1", Name: "notes.txt"}}, 42, s.err
}

func (s *storyboardAttachmentStub) CreateStoryAttachment(_ context.Context, _ string, _ string, _ string,
	file thunderdome.ItemAttachmentFile, maxTotal int64,
) (*thunderdome.ItemAttachment, error) {
	s.saved, s.maxTotal = file, maxTotal
	return &thunderdome.ItemAttachment{ID: "a1", Name: file.Name}, s.err
}

func (s *storyboardAttachmentStub) GetStoryAttachment(context.Context, string, string, string,
) (*thunderdome.ItemAttachment, []byte, error) {
	return &thunderdome.ItemAttachment{ID: "a1", Name: "my \"notes\"\r\nX-Evil: 1.txt", ContentType: "text/plain"},
		[]byte("<script>alert(1)</script>"), s.err
}

func (s *storyboardAttachmentStub) DeleteStoryAttachment(_ context.Context, _ string, _ string, id string, _ string,
	isFacilitator bool,
) error {
	s.deleted, s.facilitator = id, isFacilitator
	return s.err
}

type attachmentTeamStub struct {
	TeamDataSvc
	subscribed bool
}

func (attachmentTeamStub) ViewerSessionScope(context.Context, thunderdome.SessionType, string, string) (*thunderdome.SessionScope, error) {
	return nil, nil
}

func (s attachmentTeamStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

// attachmentSubscriptions is who is subscribed, by user ID
type attachmentSubscriptions struct {
	SubscriptionDataSvc
	users map[string]bool
}

func (s attachmentSubscriptions) CheckActiveSubscriber(_ context.Context, userID string) error {
	if s.users[userID] {
		return nil
	}

	return errors.New("not subscribed")
}

func storyboardAttachmentRouter(stub *storyboardAttachmentStub, config *Config, subscriptions SubscriptionDataSvc, team TeamDataSvc) http.Handler {
	return New(Service{
		Config: config,
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			SubscriptionDataSvc: subscriptions,
			AuthDataSvc:         routeAuthStub{},
			AlertDataSvc:        routeAlertStub{},
		},
		TeamServices: TeamServices{TeamDataSvc: team},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func storyboardAttachmentConfig(enabled bool, subscriptions bool) *Config {
	return &Config{
		FeatureStoryboard: true, FeatureStoryboardAttachments: enabled, SubscriptionsEnabled: subscriptions,
		AttachmentMaxBytes: 1 << 20, ProjectAttachmentsMaxBytes: 5 << 20,
	}
}

func storyboardAttachmentPath(rest string) string {
	return "/api/storyboards/" + attachmentBoardID + "/stories/" + attachmentStoryID + "/attachments" + rest
}

func TestStoryboardAttachmentUpload(t *testing.T) {
	// larger than the limit on JSON requests, which doesn't apply here
	large := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("a"), int(2*maxJSONRequestBodyBytes))...)
	tooLarge := bytes.Repeat([]byte("a"), 2<<20)

	tests := []struct {
		name        string
		fileName    string
		contentType string
		body        []byte
		enabled     bool
		err         error
		status      int
	}{
		{"a participant attaches", "spec.pdf", "application/octet-stream", large, true, nil, http.StatusOK},
		{"not turned on", "spec.pdf", "application/octet-stream", []byte("%PDF-1"), false, nil, http.StatusNotFound},
		{"too large", "notes.txt", "application/octet-stream", tooLarge, true, nil, http.StatusRequestEntityTooLarge},
		{"text a page could send", "notes.txt", "text/plain", []byte("notes"), true, nil, http.StatusBadRequest},
		{"not what the name says", "spec.pdf", "application/octet-stream", []byte("hello"), true, nil, http.StatusBadRequest},
		{"a type that isn't allowed", "page.html", "application/octet-stream", []byte("<html>"), true, nil, http.StatusBadRequest},
		{"storyboard full", "notes.txt", "application/octet-stream", []byte("notes"), true, thunderdome.ErrAttachmentQuotaReached, http.StatusConflict},
		{"no such story", "notes.txt", "application/octet-stream", []byte("notes"), true, thunderdome.ErrStoryboardStoryNotFound, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &storyboardAttachmentStub{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, storyboardAttachmentPath("?name="+tt.fileName), bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			storyboardAttachmentRouter(stub, storyboardAttachmentConfig(tt.enabled, false), nil, attachmentTeamStub{}).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK {
				assert.Equal(t, tt.fileName, stub.saved.Name)
				assert.Equal(t, int64(5<<20), stub.maxTotal)
			}
		})
	}
}

func TestStoryboardAttachmentNeedsSubscription(t *testing.T) {
	tests := []struct {
		name          string
		subscriptions bool
		users         map[string]bool
		teamID        string
		ownerID       string
		teamSubscribe bool
		uploadStatus  int
		canUpload     string
	}{
		{"subscriptions are off", false, nil, "", "", false, http.StatusOK, `"canUpload":true`},
		{"a subscribed user", true, map[string]bool{ownerUserID: true}, "", "", false, http.StatusOK, `"canUpload":true`},
		{"a subscribed owner", true, map[string]bool{"owner": true}, "", "owner", false, http.StatusOK, `"canUpload":true`},
		{"a subscribed team", true, nil, attachmentTeamID, "owner", true, http.StatusOK, `"canUpload":true`},
		{"a team without a subscription", true, nil, attachmentTeamID, "owner", false, http.StatusForbidden, `"canUpload":false`},
		{"no one subscribed", true, nil, "", "owner", false, http.StatusForbidden, `"canUpload":false`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &storyboardAttachmentStub{ownerID: tt.ownerID, teamID: tt.teamID}
			handler := storyboardAttachmentRouter(stub, storyboardAttachmentConfig(true, tt.subscriptions),
				attachmentSubscriptions{users: tt.users}, attachmentTeamStub{subscribed: tt.teamSubscribe})

			req := httptest.NewRequest(http.MethodPost, storyboardAttachmentPath("?name=notes.txt"), strings.NewReader("notes"))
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
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, storyboardAttachmentPath(""), nil))
			require.Equal(t, http.StatusOK, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.canUpload)
			assert.Contains(t, rec.Body.String(), `"notes.txt"`)

			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, storyboardAttachmentPath("/"+attachmentStoryID), nil))
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, attachmentStoryID, stub.deleted)
		})
	}
}

func TestStoryboardAttachmentDownloadIsNeverShown(t *testing.T) {
	stub := &storyboardAttachmentStub{}
	rec := httptest.NewRecorder()

	storyboardAttachmentRouter(stub, storyboardAttachmentConfig(true, false), nil, attachmentTeamStub{}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, storyboardAttachmentPath("/"+attachmentStoryID), nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/plain", rec.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, rec.Header().Get("Content-Security-Policy"), "sandbox")
	assert.Equal(t, "private, no-store", rec.Header().Get("Cache-Control"))
	disposition := rec.Header().Get("Content-Disposition")
	assert.True(t, strings.HasPrefix(disposition, "attachment"), disposition)
	assert.NotContains(t, disposition, "\n")
	assert.Empty(t, rec.Header().Get("X-Evil"))
}

func TestStoryboardAttachmentListAndDelete(t *testing.T) {
	t.Run("the list says how much room is used", func(t *testing.T) {
		rec := httptest.NewRecorder()
		storyboardAttachmentRouter(&storyboardAttachmentStub{}, storyboardAttachmentConfig(true, false), nil, attachmentTeamStub{}).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, storyboardAttachmentPath(""), nil))

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"usedBytes":42`)
		assert.Contains(t, rec.Body.String(), `"limitBytes":5242880`)
		assert.Contains(t, rec.Body.String(), `"maxFileBytes":1048576`)
	})

	t.Run("they can still be listed and removed when attaching is off", func(t *testing.T) {
		stub := &storyboardAttachmentStub{}
		handler := storyboardAttachmentRouter(stub, storyboardAttachmentConfig(false, false), nil, attachmentTeamStub{})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, storyboardAttachmentPath(""), nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"canUpload":false`)

		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, storyboardAttachmentPath("/"+attachmentStoryID), nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, attachmentStoryID, stub.deleted)
	})

	t.Run("facilitators remove other people's files, others only their own", func(t *testing.T) {
		for _, facilitator := range []bool{true, false} {
			stub := &storyboardAttachmentStub{facilitator: facilitator}
			rec := httptest.NewRecorder()
			storyboardAttachmentRouter(stub, storyboardAttachmentConfig(true, false), nil, attachmentTeamStub{}).
				ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, storyboardAttachmentPath("/"+attachmentStoryID), nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, facilitator, stub.facilitator)
		}
	})

	t.Run("removing what someone else attached is forbidden", func(t *testing.T) {
		rec := httptest.NewRecorder()
		storyboardAttachmentRouter(&storyboardAttachmentStub{err: thunderdome.ErrAttachmentForbidden}, storyboardAttachmentConfig(true, false), nil, attachmentTeamStub{}).
			ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, storyboardAttachmentPath("/"+attachmentStoryID), nil))

		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestStoryboardAttachmentsOfAHiddenStory(t *testing.T) {
	// a story a brainstorm hides is not there for anyone but its author, whatever they ask of it
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			stub := &storyboardAttachmentStub{hidden: true}
			rec := httptest.NewRecorder()
			path := storyboardAttachmentPath("")
			if method == http.MethodDelete {
				path = storyboardAttachmentPath("/" + attachmentStoryID)
			}
			storyboardAttachmentRouter(stub, storyboardAttachmentConfig(true, false), nil, attachmentTeamStub{}).
				ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("data")))

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.Empty(t, stub.deleted)
			assert.Empty(t, stub.saved.Name)
		})
	}
}
