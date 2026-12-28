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
	allowed bool
	deleted string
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
}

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
