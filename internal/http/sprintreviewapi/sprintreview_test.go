package sprintreviewapi

import (
	"context"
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
	reviewID = "0f7c1f0e-6b1f-4b8e-9d55-0f5a1c2e9a11"
	userID   = "5d1e7c2a-3b4f-4a6e-8c9d-1e2f3a4b5c6d"
)

type stubData struct {
	DataSvc
	allowed     bool
	deleted     string
	facilitator bool
	member      bool
	created     string
}

func (s *stubData) CanDelete(context.Context, string, string) (bool, error) { return s.allowed, nil }

func (s *stubData) Delete(_ context.Context, id string) error {
	s.deleted = id

	return nil
}

type stubLive struct {
	err         error
	event       string
	value       string
	toldDeleted string
	refreshed   string
}

func (s *stubLive) Refresh(_ context.Context, id string) { s.refreshed = id }

func (s *stubLive) APIEvent(_ context.Context, _ string, _ string, event string, value string) (any, error) {
	s.event, s.value = event, value

	return nil, s.err
}

func (s *stubLive) Deleted(id string) { s.toldDeleted = id }

func request(method string, body string, userType string) *http.Request {
	r := httptest.NewRequest(method, "/", strings.NewReader(body))
	r.SetPathValue("reviewId", reviewID)
	ctx := context.WithValue(r.Context(), web.ContextKeyUserID, userID)

	return r.WithContext(context.WithValue(ctx, web.ContextKeyUserType, userType))
}

func TestSprintReviewDelete(t *testing.T) {
	tests := []struct {
		name     string
		allowed  bool
		userType string
		code     int
		deleted  string
	}{
		{"facilitator or team admin", true, thunderdome.RegisteredUserType, http.StatusOK, reviewID},
		{"anyone else", false, thunderdome.RegisteredUserType, http.StatusForbidden, ""},
		{"an instance admin", false, thunderdome.AdminUserType, http.StatusOK, reviewID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, live := &stubData{allowed: tc.allowed}, &stubLive{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: data, Live: live}
			rec := httptest.NewRecorder()

			s.handleDelete()(rec, request(http.MethodDelete, "", tc.userType))

			assert.Equal(t, tc.code, rec.Code)
			assert.Equal(t, tc.deleted, data.deleted)
			assert.Equal(t, tc.deleted, live.toldDeleted)
		})
	}
}

func TestSprintReviewAddItems(t *testing.T) {
	tests := []struct {
		name string
		body string
		err  error
		code int
	}{
		{"adds through the running review", `{"items":[{"title":"Login"}]}`, nil, http.StatusOK},
		{"a completed review takes no more", `{}`, thunderdome.ErrSprintReviewCompleted, http.StatusConflict},
		{"too many", `{}`, thunderdome.ErrSprintReviewTooManyItems, http.StatusBadRequest},
		{"a work item ID that isn't one", `{"workItemIds":["nope"]}`, nil, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			live := &stubLive{err: tc.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), Live: live}
			rec := httptest.NewRecorder()

			s.handleAddItems()(rec, request(http.MethodPost, tc.body, thunderdome.RegisteredUserType))

			assert.Equal(t, tc.code, rec.Code)
		})
	}
}

func (s *stubData) ActionRights(context.Context, string, string) (bool, bool, error) {
	return s.facilitator, s.member, nil
}

func (s *stubData) CreateAction(_ context.Context, _ string, _ string, content string, _ string, _ []string) error {
	s.created = content

	return nil
}

func (s *stubData) DeleteAction(_ context.Context, _ string, actionID string) error {
	s.deleted = actionID

	return nil
}

func TestSprintReviewActionRights(t *testing.T) {
	const otherID = "9a1d2c3b-4e5f-4a6b-8c7d-0e1f2a3b4c5d"
	tests := []struct {
		name                string
		facilitator, member bool
		create, delete      int
	}{
		{"a facilitator", true, false, http.StatusOK, http.StatusOK},
		{"a team member changes but doesn't make them", false, true, http.StatusForbidden, http.StatusOK},
		{"anyone else", false, false, http.StatusForbidden, http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, live := &stubData{facilitator: tc.facilitator, member: tc.member}, &stubLive{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), Data: data, Live: live}

			rec := httptest.NewRecorder()
			r := request(http.MethodPost, `{"content":"Speed up"}`, thunderdome.RegisteredUserType)
			r.SetPathValue("feedbackId", otherID)
			s.handleActionCreate()(rec, r)
			assert.Equal(t, tc.create, rec.Code)
			assert.Equal(t, tc.create == http.StatusOK, data.created == "Speed up")
			assert.Equal(t, tc.create == http.StatusOK, live.refreshed == reviewID)

			rec = httptest.NewRecorder()
			r = request(http.MethodDelete, "", thunderdome.RegisteredUserType)
			r.SetPathValue("actionId", otherID)
			s.handleActionDelete()(rec, r)
			assert.Equal(t, tc.delete, rec.Code)
			assert.Equal(t, tc.delete == http.StatusOK, data.deleted == otherID)
		})
	}
}
