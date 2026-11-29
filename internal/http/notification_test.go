package http

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	notificationUserID   = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
	notificationInviteID = "0f8fad5b-d9cb-469f-a165-70867728950e"
)

type notificationUserStub struct {
	UserDataSvc
	verified bool
}

func (s *notificationUserStub) GetUserByID(context.Context, string) (*thunderdome.User, error) {
	return &thunderdome.User{ID: notificationUserID, Email: "invitee@example.com", Verified: s.verified}, nil
}

type notificationStub struct {
	NotificationDataSvc
	includeInvites  bool
	includeProjects bool
	read            []string
	dismissed       []string
}

func (s *notificationStub) GetUserNotifications(
	_ context.Context, _ string, invites bool, projects bool,
) ([]*thunderdome.Notification, error) {
	s.includeInvites, s.includeProjects = invites, projects
	return []*thunderdome.Notification{}, nil
}

func (s *notificationStub) MarkNotificationsRead(_ context.Context, _ string, ids []string) error {
	s.read = ids
	return nil
}

func (s *notificationStub) DismissNotification(_ context.Context, userID string, id string) error {
	s.dismissed = []string{userID, id}
	return nil
}

func TestHandleDismissUserNotification(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name      string
		id        string
		code      int
		dismissed []string
	}{
		{"dismisses the user's notification", notificationInviteID, http.StatusOK,
			[]string{notificationUserID, notificationInviteID}},
		{"invalid id", "nope", http.StatusBadRequest, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &notificationStub{}
			s := &Service{Config: &Config{}, NotificationDataSvc: stub}
			req := notificationRequest(http.MethodDelete, "")
			req.SetPathValue("notificationId", tt.id)
			rec := httptest.NewRecorder()

			s.handleDismissUserNotification()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.dismissed, stub.dismissed)
		})
	}
}

type inviteTeamStub struct {
	TeamDataSvc
	email string
	err   error
}

func (s *inviteTeamStub) TeamUserGetInviteByID(context.Context, string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{TeamID: "t1", Email: s.email, Role: "MEMBER"}, s.err
}

func (s *inviteTeamStub) TeamGetByID(context.Context, string) (*thunderdome.Team, error) {
	return &thunderdome.Team{Name: "Apollo"}, nil
}

func notificationRequest(method string, body string) *http.Request {
	ctx := context.WithValue(context.Background(), contextKeyUserID, notificationUserID)
	req := httptest.NewRequestWithContext(ctx, method, "/", strings.NewReader(body))
	req.SetPathValue("userId", notificationUserID)

	return req
}

func TestHandleGetUserNotifications(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		verified bool
		ldap     bool
		header   bool
		projects bool
		want     bool
	}{
		{name: "verified user", verified: true, projects: true, want: true},
		{name: "unverified user", want: false},
		{name: "unverified LDAP user", ldap: true, want: true},
		{name: "unverified header auth user", header: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &notificationStub{}
			s := &Service{
				Config:              &Config{LdapEnabled: tt.ldap, HeaderAuthEnabled: tt.header, FeatureProject: tt.projects},
				UserDataSvc:         &notificationUserStub{verified: tt.verified},
				NotificationDataSvc: stub,
			}
			rec := httptest.NewRecorder()

			s.handleGetUserNotifications()(rec, notificationRequest(http.MethodGet, ""))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.want, stub.includeInvites)
			assert.Equal(t, tt.projects, stub.includeProjects)
		})
	}
}

func TestHandleMarkUserNotificationsRead(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name string
		body string
		code int
		read []string
	}{
		{"marks the ids", `{"ids":["` + notificationInviteID + `"]}`, http.StatusOK, []string{notificationInviteID}},
		{"no ids", `{"ids":[]}`, http.StatusBadRequest, nil},
		{"invalid id", `{"ids":["nope"]}`, http.StatusBadRequest, nil},
		{"invalid body", `nope`, http.StatusBadRequest, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &notificationStub{}
			s := &Service{Config: &Config{}, NotificationDataSvc: stub}
			rec := httptest.NewRecorder()

			s.handleMarkUserNotificationsRead()(rec, notificationRequest(http.MethodPut, tt.body))

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.read, stub.read)
		})
	}
}

func TestHandleGetUserInvite(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		inviteType string
		email      string
		err        error
		code       int
		contains   string
	}{
		{name: "own invite", inviteType: "team", email: "Invitee@Example.com", code: http.StatusOK,
			contains: `"name":"Apollo"`},
		{name: "someone else's invite", inviteType: "team", email: "other@example.com",
			code: http.StatusBadRequest, contains: "INVITE_EMAIL_MISMATCH"},
		{name: "missing or expired", inviteType: "team", err: fmt.Errorf("query: %w", sql.ErrNoRows),
			code: http.StatusNotFound, contains: "INVITE_NOT_FOUND"},
		{name: "unknown type", inviteType: "galaxy", code: http.StatusNotFound, contains: "INVITE_NOT_FOUND"},
		{name: "projects disabled", inviteType: "project", code: http.StatusNotFound, contains: "INVITE_NOT_FOUND"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config:      &Config{},
				Logger:      otelzap.New(zap.NewNop()),
				UserDataSvc: &notificationUserStub{},
				TeamDataSvc: &inviteTeamStub{email: tt.email, err: tt.err},
			}
			req := notificationRequest(http.MethodGet, "")
			req.SetPathValue("inviteType", tt.inviteType)
			req.SetPathValue("inviteId", notificationInviteID)
			rec := httptest.NewRecorder()

			s.handleGetUserInvite()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.contains)
		})
	}
}
