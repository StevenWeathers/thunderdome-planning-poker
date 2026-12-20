package userapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

const (
	supportTicketID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	otherAdminID    = "9b2d4c6e-1f3a-4b5c-8d7e-0a1b2c3d4e5f"
)

type supportNotificationStub struct {
	NotificationDataSvc
	err      error
	created  []string
	assigned []string
}

func (s *supportNotificationStub) NotifyNewSupportTicket(_ context.Context, ticketID string) error {
	s.created = append(s.created, ticketID)
	return s.err
}

func (s *supportNotificationStub) NotifySupportTicketAssigned(_ context.Context, ticketID string, userID string) error {
	s.assigned = append(s.assigned, ticketID+" "+userID)
	return s.err
}

type supportAdminStub struct {
	AdminDataSvc
}

func (s *supportAdminStub) ListAdminUsers(context.Context, int, int) ([]*thunderdome.User, int, error) {
	return []*thunderdome.User{}, 0, nil
}

type supportUserStub struct {
	UserDataSvc
	err    error
	stored []string
}

func (s *supportUserStub) CreateSupportTicket(
	_ context.Context, _, fullName, email, inquiry string,
) (thunderdome.SupportTicket, error) {
	s.stored = []string{fullName, email, inquiry}
	return thunderdome.SupportTicket{ID: supportTicketID}, s.err
}

func TestHandleCreateSupportTicketNotifiesAdmins(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name      string
		createErr error
		notifyErr error
		code      int
		notified  []string
	}{
		{name: "created", code: http.StatusOK, notified: []string{supportTicketID}},
		{name: "notification failure doesn't fail the request", notifyErr: errors.New("nope"), code: http.StatusOK,
			notified: []string{supportTicketID}},
		{name: "not created", createErr: errors.New("nope"), code: http.StatusInternalServerError},
		{name: "at the open ticket limit", createErr: thunderdome.ErrSupportTicketLimit, code: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notified := &supportNotificationStub{err: tt.notifyErr}
			s := &Service{
				Config:              &Config{},
				Logger:              otelzap.New(zap.NewNop()),
				UserDataSvc:         &supportUserStub{err: tt.createErr},
				AdminDataSvc:        &supportAdminStub{},
				NotificationDataSvc: notified,
			}
			rec := httptest.NewRecorder()

			s.handleCreateSupportTicket()(rec, notificationRequest(http.MethodPost,
				`{"fullName":"Ada","email":"ada@example.com","inquiry":"It does not work"}`))

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.notified, notified.created)
			if tt.code == http.StatusConflict {
				assert.Contains(t, rec.Body.String(), "EXCEEDED_PENDING_TICKET_LIMIT")
			}
		})
	}
}

func TestHandleCreateSupportTicketKeepsTextAsTyped(t *testing.T) {
	validate = validator.New()
	stored := &supportUserStub{}
	s := &Service{
		Config:              &Config{},
		Logger:              otelzap.New(zap.NewNop()),
		UserDataSvc:         stored,
		AdminDataSvc:        &supportAdminStub{},
		NotificationDataSvc: &supportNotificationStub{},
	}
	rec := httptest.NewRecorder()

	s.handleCreateSupportTicket()(rec, notificationRequest(http.MethodPost,
		`{"fullName":" Ada O'Brien ","email":"o'brien@example.com","inquiry":"I can't open <games> & retros"}`))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, []string{"Ada O'Brien", "o'brien@example.com", "I can't open <games> & retros"}, stored.stored)
}

type supportReadStub struct {
	UserDataSvc
	err    error
	asked  []string
	ticket thunderdome.UserSupportTicket
}

func (s *supportReadStub) ListUserSupportTickets(
	_ context.Context, userID string, _, _ int,
) ([]*thunderdome.UserSupportTicket, int, error) {
	s.asked = []string{userID}
	return []*thunderdome.UserSupportTicket{&s.ticket}, 1, s.err
}

func (s *supportReadStub) GetUserSupportTicket(
	_ context.Context, userID string, ticketID string,
) (*thunderdome.UserSupportTicket, error) {
	s.asked = []string{userID, ticketID}
	return &s.ticket, s.err
}

func TestHandleUserSupportTickets(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name     string
		ticketID string
		err      error
		code     int
	}{
		{name: "list", code: http.StatusOK},
		{name: "list failure", err: errors.New("nope"), code: http.StatusInternalServerError},
		{name: "one", ticketID: supportTicketID, code: http.StatusOK},
		{name: "not theirs", ticketID: supportTicketID, err: thunderdome.ErrSupportTicketNotFound, code: http.StatusNotFound},
		{name: "not an ID", ticketID: "nope", code: http.StatusBadRequest},
		{name: "one failure", ticketID: supportTicketID, err: errors.New("nope"), code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &supportReadStub{err: tt.err, ticket: thunderdome.UserSupportTicket{ID: supportTicketID}}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), UserDataSvc: stub}
			req := notificationRequest(http.MethodGet, "")
			rec := httptest.NewRecorder()

			if tt.ticketID == "" {
				s.handleUserSupportTickets()(rec, req)
			} else {
				req.SetPathValue("ticketId", tt.ticketID)
				s.handleUserSupportTicket()(rec, req)
			}

			assert.Equal(t, tt.code, rec.Code)
			if tt.code == http.StatusOK {
				assert.Contains(t, rec.Body.String(), supportTicketID)
				assert.NotContains(t, rec.Body.String(), "notes")
				assert.Equal(t, req.PathValue("userId"), stub.asked[0])
			}
		})
	}
}

type supportReplyStub struct {
	UserDataSvc
	err  error
	body string
}

func (s *supportReplyStub) ReplyToUserSupportTicket(
	_ context.Context, _, _ string, body string,
) (*thunderdome.SupportTicketMessage, error) {
	s.body = body
	return &thunderdome.SupportTicketMessage{Body: body}, s.err
}

type supportReplyNotifyStub struct {
	NotificationDataSvc
	replied []string
}

func (s *supportReplyNotifyStub) NotifySupportTicketReply(_ context.Context, ticketID string) ([]*thunderdome.User, error) {
	s.replied = append(s.replied, ticketID)
	return []*thunderdome.User{}, nil
}

func TestHandleUserSupportTicketReply(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name   string
		body   string
		userID string
		err    error
		code   int
		stored string
	}{
		{name: "replied", body: `{"body":" It's <still> broken "}`, code: http.StatusOK, stored: "It's <still> broken"},
		{name: "empty", body: `{"body":"  "}`, code: http.StatusBadRequest},
		{name: "too long", body: `{"body":"` + strings.Repeat("a", thunderdome.SupportTicketMessageMaxLength+1) + `"}`, code: http.StatusBadRequest},
		{name: "not json", body: `nope`, code: http.StatusBadRequest},
		{name: "as someone else", body: `{"body":"hi"}`, userID: otherAdminID, code: http.StatusForbidden},
		{name: "not theirs", body: `{"body":"hi"}`, err: thunderdome.ErrSupportTicketNotFound, code: http.StatusNotFound,
			stored: "hi"},
		{name: "failure", body: `{"body":"hi"}`, err: errors.New("nope"), code: http.StatusInternalServerError,
			stored: "hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &supportReplyStub{err: tt.err}
			notified := &supportReplyNotifyStub{}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), UserDataSvc: data,
				NotificationDataSvc: notified}
			req := notificationRequest(http.MethodPost, tt.body)
			req.SetPathValue("ticketId", supportTicketID)
			if tt.userID != "" {
				req.SetPathValue("userId", tt.userID)
			}
			rec := httptest.NewRecorder()

			s.handleUserSupportTicketReply()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.stored, data.body)
			assert.Equal(t, tt.code == http.StatusOK, len(notified.replied) == 1)
		})
	}

	t.Run("rate limited", func(t *testing.T) {
		s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), UserDataSvc: &supportReplyStub{},
			NotificationDataSvc: &supportReplyNotifyStub{}}
		handler := s.handleUserSupportTicketReply()
		send := func() int {
			req := notificationRequest(http.MethodPost, `{"body":"hi"}`)
			req.SetPathValue("ticketId", supportTicketID)
			rec := httptest.NewRecorder()
			handler(rec, req)

			return rec.Code
		}

		for range supportReplyLimit {
			assert.Equal(t, http.StatusOK, send())
		}
		assert.Equal(t, http.StatusTooManyRequests, send())
	})
}
