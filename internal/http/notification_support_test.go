package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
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
	assignedTo *string
	updateErr  error
	updated    *thunderdome.SupportTicket
}

func (s *supportAdminStub) GetSupportTicketByID(context.Context, string) (*thunderdome.SupportTicket, error) {
	return &thunderdome.SupportTicket{ID: supportTicketID, AssignedTo: s.assignedTo}, nil
}

func (s *supportAdminStub) UpdateSupportTicket(_ context.Context, ticket *thunderdome.SupportTicket) error {
	s.updated = ticket
	return s.updateErr
}

func (s *supportAdminStub) ListAdminUsers(context.Context, int, int) ([]*thunderdome.User, int, error) {
	return []*thunderdome.User{}, 0, nil
}

type supportUserStub struct {
	UserDataSvc
	err error
}

func (s *supportUserStub) CreateSupportTicket(context.Context, string, string, string, string) (thunderdome.SupportTicket, error) {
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

func TestHandleUpdateSupportTicketNotifiesAssignee(t *testing.T) {
	validate = validator.New()
	otherAdmin, self, empty := otherAdminID, notificationUserID, ""
	assigned := []string{supportTicketID + " " + otherAdminID}

	tests := []struct {
		name      string
		previous  *string
		assignTo  string
		updateErr error
		code      int
		notified  []string
	}{
		{name: "assigned to someone else", assignTo: `"` + otherAdmin + `"`, code: http.StatusOK, notified: assigned},
		{name: "reassigned", previous: &self, assignTo: `"` + otherAdmin + `"`, code: http.StatusOK, notified: assigned},
		{name: "already assigned to them", previous: &otherAdmin, assignTo: `"` + otherAdmin + `"`, code: http.StatusOK},
		{name: "assigned to yourself", assignTo: `"` + self + `"`, code: http.StatusOK},
		{name: "unassigned", previous: &otherAdmin, assignTo: `null`, code: http.StatusOK},
		{name: "unselected assignee", previous: &otherAdmin, assignTo: `"` + empty + `"`, code: http.StatusOK},
		{name: "update fails", assignTo: `"` + otherAdmin + `"`, updateErr: errors.New("nope"),
			code: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notified := &supportNotificationStub{}
			admin := &supportAdminStub{assignedTo: tt.previous, updateErr: tt.updateErr}
			s := &Service{
				Config:              &Config{},
				Logger:              otelzap.New(zap.NewNop()),
				AdminDataSvc:        admin,
				NotificationDataSvc: notified,
			}
			req := notificationRequest(http.MethodPut,
				`{"fullName":"Ada","email":"ada@example.com","inquiry":"Help","assignedTo":`+tt.assignTo+`}`)
			req.SetPathValue("ticketId", supportTicketID)
			rec := httptest.NewRecorder()

			s.handleUpdateSupportTicket()(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.notified, notified.assigned)
			if tt.assignTo == `""` {
				assert.Nil(t, admin.updated.AssignedTo)
			}
		})
	}
}
