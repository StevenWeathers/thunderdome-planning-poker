package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type supportReplyAdminStub struct {
	AdminDataSvc
	err    error
	author string
}

func (s *supportReplyAdminStub) ReplyToSupportTicket(
	_ context.Context, _ string, adminID string, body string,
) (*thunderdome.AdminSupportTicketMessage, error) {
	s.author = adminID
	return &thunderdome.AdminSupportTicketMessage{}, s.err
}

func TestHandleSupportTicketReply(t *testing.T) {
	validate = validator.New()
	const ticketID = "7d444840-9dc0-11d1-b245-5ffdce74fad2"
	const adminID = "9b2d4c6e-1f3a-4b5c-8d7e-0a1b2c3d4e5f"

	tests := []struct {
		name string
		body string
		err  error
		code int
	}{
		{name: "replied", body: `{"body":"Try again"}`, code: http.StatusOK},
		{name: "empty", body: `{"body":" "}`, code: http.StatusBadRequest},
		{name: "too long", body: `{"body":"` + strings.Repeat("a", thunderdome.SupportTicketMessageMaxLength+1) + `"}`, code: http.StatusBadRequest},
		{name: "no ticket", body: `{"body":"hi"}`, err: thunderdome.ErrSupportTicketNotFound, code: http.StatusNotFound},
		{name: "submitter deleted", body: `{"body":"hi"}`, err: thunderdome.ErrSupportTicketNoSubmitter,
			code: http.StatusConflict},
		{name: "failure", body: `{"body":"hi"}`, err: errors.New("nope"), code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &supportReplyAdminStub{err: tt.err}
			notified := &submitterNotifyStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), AdminDataSvc: data, NotificationDataSvc: notified}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, adminID)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("ticketId", ticketID)
			rec := httptest.NewRecorder()

			s.handleSupportTicketReply()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			if tt.code == http.StatusOK {
				assert.Equal(t, adminID, data.author)
				assert.Equal(t, []string{thunderdome.NotificationTypeSupportTicketAnswered}, notified.types)
			} else {
				assert.Empty(t, notified.types)
			}
		})
	}
}

func TestHandleSupportTicketReplyIsRateLimited(t *testing.T) {
	validate = validator.New()
	s := &Service{Logger: otelzap.New(zap.NewNop()), AdminDataSvc: &supportReplyAdminStub{},
		NotificationDataSvc: &submitterNotifyStub{}}
	handler := s.handleSupportTicketReply()
	send := func() int {
		ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "9b2d4c6e-1f3a-4b5c-8d7e-0a1b2c3d4e5f")
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(`{"body":"hi"}`))
		req.SetPathValue("ticketId", "7d444840-9dc0-11d1-b245-5ffdce74fad2")
		rec := httptest.NewRecorder()
		handler(rec, req)

		return rec.Code
	}

	for range adminReplyLimit {
		assert.Equal(t, http.StatusOK, send())
	}
	assert.Equal(t, http.StatusTooManyRequests, send())
}

type supportUpdateStub struct {
	AdminDataSvc
	news  bool
	saved *thunderdome.SupportTicket
}

func (s *supportUpdateStub) UpdateSupportTicket(_ context.Context, ticket *thunderdome.SupportTicket) (bool, error) {
	s.saved = ticket
	return s.news, nil
}

func TestHandleUpdateSupportTicketResolution(t *testing.T) {
	validate = validator.New()
	const base = `{"fullName":"Ada","email":"ada@example.com","inquiry":"help","markResolved":true`

	tests := []struct {
		name string
		body string
		code int
		want *string
	}{
		{name: "none given", body: base + `}`, code: http.StatusOK},
		{name: "trimmed", body: base + `,"resolution":" Fixed "}`, code: http.StatusOK, want: new("Fixed")},
		{name: "too long", body: base + `,"resolution":"` + strings.Repeat("a", thunderdome.SupportTicketMessageMaxLength+1) + `"}`, code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &supportUpdateStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), AdminDataSvc: data}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "9b2d4c6e-1f3a-4b5c-8d7e-0a1b2c3d4e5f")
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("ticketId", "7d444840-9dc0-11d1-b245-5ffdce74fad2")
			rec := httptest.NewRecorder()

			s.handleUpdateSupportTicket()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			if tt.code == http.StatusOK {
				assert.Equal(t, tt.want, data.saved.Resolution)
			}
		})
	}
}

type submitterNotifyStub struct {
	NotificationDataSvc
	email string
	types []string
}

func (s *submitterNotifyStub) NotifySupportTicketSubmitter(
	_ context.Context, _ string, notificationType string, _ string,
) (string, error) {
	s.types = append(s.types, notificationType)
	return s.email, nil
}

type submitterEmailStub struct {
	EmailSvc
	sent chan bool
}

func (s *submitterEmailStub) SendSupportTicketUpdate(_ string, _ string, resolved bool) error {
	s.sent <- resolved
	return nil
}

func TestHandleUpdateSupportTicketTellsSubmitter(t *testing.T) {
	validate = validator.New()
	for _, news := range []bool{true, false} {
		notified := &submitterNotifyStub{email: "ada@example.com"}
		email := &submitterEmailStub{sent: make(chan bool, 1)}
		s := &Service{Logger: otelzap.New(zap.NewNop()), AdminDataSvc: &supportUpdateStub{news: news},
			NotificationDataSvc: notified, Email: email}
		ctx := context.WithValue(context.Background(), web.ContextKeyUserID, "9b2d4c6e-1f3a-4b5c-8d7e-0a1b2c3d4e5f")
		req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/", strings.NewReader(
			`{"fullName":"Ada","email":"ada@example.com","inquiry":"help","markResolved":true}`))
		req.SetPathValue("ticketId", "7d444840-9dc0-11d1-b245-5ffdce74fad2")

		s.handleUpdateSupportTicket()(httptest.NewRecorder(), req)

		if news {
			assert.Equal(t, []string{thunderdome.NotificationTypeSupportTicketResolved}, notified.types)
			select {
			case resolved := <-email.sent:
				assert.True(t, resolved)
			case <-time.After(time.Second):
				t.Fatal("no email sent")
			}
		} else {
			assert.Empty(t, notified.types)
		}
	}
}
