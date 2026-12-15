package http

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	action          string
	userID          string
	ids             []string
	prefs           thunderdome.ItemEmailPreferences
}

func (s *notificationStub) GetUserNotifications(
	_ context.Context, _ string, invites bool, projects bool,
) ([]*thunderdome.Notification, error) {
	s.includeInvites, s.includeProjects = invites, projects
	return []*thunderdome.Notification{}, nil
}

func (s *notificationStub) MarkNotificationsRead(_ context.Context, userID string, ids []string) error {
	s.action, s.userID, s.ids = "read", userID, ids
	return nil
}

func (s *notificationStub) MarkNotificationsUnread(_ context.Context, userID string, ids []string) error {
	s.action, s.userID, s.ids = "unread", userID, ids
	return nil
}

func (s *notificationStub) DismissNotifications(_ context.Context, userID string, ids []string) error {
	s.action, s.userID, s.ids = "dismiss", userID, ids
	return nil
}

func (s *notificationStub) NotifyRoadmapUpdate(_ context.Context, roadmapID string, actorID string, health string,
	admins bool,
) error {
	s.action, s.userID, s.ids = "roadmap", actorID, []string{roadmapID, health, strconv.FormatBool(admins)}
	return nil
}

func (s *notificationStub) NotifyAddedToTeam(_ context.Context, teamID string, userID string) error {
	s.action, s.userID, s.ids = "added", userID, []string{teamID}
	return nil
}

func TestNotifyAddedToTeam(t *testing.T) {
	ctx := context.WithValue(context.Background(), contextKeyUserID, notificationUserID)

	t.Run("someone else is notified", func(t *testing.T) {
		stub := &notificationStub{}
		(&Service{NotificationDataSvc: stub}).notifyAddedToTeam(ctx, "t1", "other")

		assert.Equal(t, "other", stub.userID)
		assert.Equal(t, []string{"t1"}, stub.ids)
	})

	t.Run("adding yourself is not", func(t *testing.T) {
		stub := &notificationStub{}
		(&Service{NotificationDataSvc: stub}).notifyAddedToTeam(ctx, "t1", notificationUserID)

		assert.Empty(t, stub.action)
	})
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

func TestHandleUpdateUserNotifications(t *testing.T) {
	validate = validator.New()

	handlers := map[string]func(*Service) http.HandlerFunc{
		"read":    (*Service).handleMarkUserNotificationsRead,
		"unread":  (*Service).handleMarkUserNotificationsUnread,
		"dismiss": (*Service).handleDismissUserNotifications,
	}
	tests := []struct {
		name string
		body string
		code int
		ids  []string
	}{
		{"applies to the ids", `{"ids":["` + notificationInviteID + `"]}`, http.StatusOK, []string{notificationInviteID}},
		{"no ids", `{"ids":[]}`, http.StatusBadRequest, nil},
		{"invalid id", `{"ids":["nope"]}`, http.StatusBadRequest, nil},
		{"invalid body", `nope`, http.StatusBadRequest, nil},
	}

	for action, handler := range handlers {
		for _, tt := range tests {
			t.Run(action+" "+tt.name, func(t *testing.T) {
				stub := &notificationStub{}
				s := &Service{Config: &Config{}, NotificationDataSvc: stub}
				rec := httptest.NewRecorder()

				handler(s)(rec, notificationRequest(http.MethodPut, tt.body))

				assert.Equal(t, tt.code, rec.Code)
				assert.Equal(t, tt.ids, stub.ids)
				if tt.code == http.StatusOK {
					assert.Equal(t, action, stub.action)
					assert.Equal(t, notificationUserID, stub.userID)
				}
			})
		}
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

func (s *notificationStub) GetItemEmailPreferences(context.Context, string) (thunderdome.ItemEmailPreferences, error) {
	return s.prefs, nil
}

func (s *notificationStub) SetItemEmailPreferences(
	_ context.Context, userID string, prefs thunderdome.ItemEmailPreferences,
) error {
	s.action, s.userID, s.prefs = "prefs", userID, prefs
	return nil
}

func TestHandleItemEmailPreferences(t *testing.T) {
	t.Run("gets the preferences", func(t *testing.T) {
		stub := &notificationStub{prefs: thunderdome.ItemEmailPreferences{Assigned: true}}
		rec := httptest.NewRecorder()

		(&Service{NotificationDataSvc: stub}).handleGetItemEmailPreferences()(rec, notificationRequest(http.MethodGet, ""))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"assigned":true`)
		assert.Contains(t, rec.Body.String(), `"mentioned":false`)
	})

	t.Run("saves the preferences", func(t *testing.T) {
		stub := &notificationStub{}
		rec := httptest.NewRecorder()

		(&Service{NotificationDataSvc: stub}).handleSetItemEmailPreferences()(rec,
			notificationRequest(http.MethodPut, `{"assigned":false,"mentioned":true,"watched":false,"replies":true}`))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, notificationUserID, stub.userID)
		assert.Equal(t, thunderdome.ItemEmailPreferences{Mentioned: true, Replies: true, Roadmaps: true, Wiki: true, WikiAutoWatch: true, Retros: true, Digests: true}, stub.prefs,
			"roadmaps, wiki pages and retros stay on for a client that doesn't send them")
	})

	t.Run("saves turning roadmaps off", func(t *testing.T) {
		stub := &notificationStub{}
		rec := httptest.NewRecorder()

		(&Service{NotificationDataSvc: stub}).handleSetItemEmailPreferences()(rec,
			notificationRequest(http.MethodPut, `{"assigned":true,"roadmaps":false}`))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, thunderdome.ItemEmailPreferences{Assigned: true, Wiki: true, WikiAutoWatch: true, Retros: true, Digests: true}, stub.prefs)
	})

	t.Run("saves turning retro emails off", func(t *testing.T) {
		stub := &notificationStub{}
		rec := httptest.NewRecorder()

		(&Service{NotificationDataSvc: stub}).handleSetItemEmailPreferences()(rec,
			notificationRequest(http.MethodPut, `{"assigned":true,"roadmaps":true,"retros":false}`))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, thunderdome.ItemEmailPreferences{Assigned: true, Roadmaps: true, Wiki: true, WikiAutoWatch: true, Digests: true}, stub.prefs)
	})

	t.Run("refuses a body that isn't JSON", func(t *testing.T) {
		stub := &notificationStub{}
		rec := httptest.NewRecorder()

		(&Service{NotificationDataSvc: stub}).handleSetItemEmailPreferences()(rec, notificationRequest(http.MethodPut, "nope"))

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Empty(t, stub.action)
	})
}
