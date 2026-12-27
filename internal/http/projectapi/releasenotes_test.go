package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type releaseNotesStub struct {
	WorkItemDataSvc
	err   error
	input thunderdome.ReleaseNotesInput
}

func (s *releaseNotesStub) GetReleaseNotes(context.Context, string, string) (*thunderdome.ReleaseNotes, error) {
	return &thunderdome.ReleaseNotes{}, s.err
}

func (s *releaseNotesStub) SaveReleaseNotes(_ context.Context, _ string, _ string, _ string,
	input thunderdome.ReleaseNotesInput,
) (*thunderdome.ReleaseNotes, error) {
	s.input = input
	return &thunderdome.ReleaseNotes{}, s.err
}

func (s *releaseNotesStub) ListReleaseNotesItems(context.Context, string, string,
) ([]*thunderdome.ReleaseNotesItemGroup, error) {
	return []*thunderdome.ReleaseNotesItemGroup{}, s.err
}

func (s *releaseNotesStub) PublishReleaseNotes(context.Context, string, string, string) (*thunderdome.ReleaseNotes, error) {
	return &thunderdome.ReleaseNotes{PortalSlug: "ideas"}, s.err
}

type unsubscribedStub struct{ access.Subscriptions }

func (unsubscribedStub) ProjectIsSubscribed(context.Context, string) (bool, error) { return false, nil }

func TestPublishingReleaseNotesIsPaid(t *testing.T) {
	// global admins too, as the portal of an unsubscribed project is not served
	s := &Service{
		Guard: &access.Guard{
			Options: access.Options{SubscriptionsEnabled: true}, Subscriptions: unsubscribedStub{},
		},
		Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: &releaseNotesStub{},
	}
	ctx := context.WithValue(context.Background(), web.ContextKeyUserType, thunderdome.AdminUserType)
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	req.SetPathValue("projectId", scopeProjectID)
	req.SetPathValue("releaseId", scopeLookupID)
	rec := httptest.NewRecorder()

	s.handleReleaseNotesPublish()(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
}

func TestReleaseNotesHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		input   thunderdome.ReleaseNotesInput
	}{
		{name: "reads", handler: (*Service).handleGetReleaseNotes, status: http.StatusOK},
		{name: "saves with a tidied title", handler: (*Service).handleReleaseNotesSave,
			body: `{"title":"  Version   2 ","body":"<p>a</p>","version":3}`, status: http.StatusOK,
			input: thunderdome.ReleaseNotesInput{Title: "Version 2", Body: "<p>a</p>", Version: 3}},
		{name: "needs a title", handler: (*Service).handleReleaseNotesSave, body: `{"title":" "}`,
			status: http.StatusBadRequest},
		{name: "saved by someone else", handler: (*Service).handleReleaseNotesSave, body: `{"title":"a"}`,
			err: thunderdome.ErrReleaseNotesChanged, status: http.StatusConflict,
			input: thunderdome.ReleaseNotesInput{Title: "a"}},
		{name: "no such release", handler: (*Service).handleGetReleaseNotesItems,
			err: thunderdome.ErrReleaseNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &releaseNotesStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("releaseId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.input, stub.input)
		})
	}
}
