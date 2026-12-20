package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type incidentStub struct {
	WorkItemDataSvc
	err    error
	input  thunderdome.IncidentInput
	event  thunderdome.IncidentEventInput
	patch  thunderdome.IncidentEventPatch
	action thunderdome.IncidentActionInput
	days   int
	viewer thunderdome.ItemViewer
}

func (s *incidentStub) GetItemIncident(_ context.Context, _ string, itemID string, viewer thunderdome.ItemViewer,
) (*thunderdome.Incident, error) {
	s.viewer = viewer
	return &thunderdome.Incident{ItemID: itemID, Severity: thunderdome.IncidentSeverity3}, s.err
}

func (s *incidentStub) UpdateItemIncident(_ context.Context, _ string, itemID string, _ string,
	viewer thunderdome.ItemViewer, input thunderdome.IncidentInput,
) (*thunderdome.Incident, error) {
	s.input, s.viewer = input, viewer
	return &thunderdome.Incident{ItemID: itemID}, s.err
}

func (s *incidentStub) ListIncidentEvents(context.Context, string, string) ([]*thunderdome.IncidentEvent, error) {
	return []*thunderdome.IncidentEvent{}, s.err
}

func (s *incidentStub) AddIncidentEvent(_ context.Context, _ string, _ string, _ string,
	input thunderdome.IncidentEventInput,
) (*thunderdome.IncidentEvent, error) {
	s.event = input
	return &thunderdome.IncidentEvent{Note: input.Note}, s.err
}

func (s *incidentStub) UpdateIncidentEvent(_ context.Context, _ string, _ string, _ string,
	patch thunderdome.IncidentEventPatch,
) (*thunderdome.IncidentEvent, error) {
	s.patch = patch
	return &thunderdome.IncidentEvent{}, s.err
}

func (s *incidentStub) DeleteIncidentEvent(context.Context, string, string, string) error {
	return s.err
}

func (s *incidentStub) ListIncidentActions(context.Context, string, string, thunderdome.ItemViewer,
) ([]*thunderdome.IncidentAction, error) {
	return []*thunderdome.IncidentAction{}, s.err
}

func (s *incidentStub) CreateIncidentAction(_ context.Context, _ string, _ string, _ string, _ thunderdome.ItemViewer,
	input thunderdome.IncidentActionInput,
) (*thunderdome.IncidentAction, error) {
	s.action = input
	return &thunderdome.IncidentAction{}, s.err
}

func (s *incidentStub) ListIncidentServices(context.Context, string, thunderdome.ItemViewer,
) ([]thunderdome.IncidentService, error) {
	return []thunderdome.IncidentService{}, s.err
}

func (s *incidentStub) ListIncidentRunbooks(_ context.Context, _ string, _ string, viewer thunderdome.ItemViewer,
) ([]thunderdome.IncidentRunbook, error) {
	s.viewer = viewer
	return []thunderdome.IncidentRunbook{{ID: scopeItemID, Title: "Restart checkout", ForServices: true}}, s.err
}

func (s *incidentStub) GetIncidentReport(_ context.Context, _ string, days int, viewer thunderdome.ItemViewer,
) (*thunderdome.IncidentReport, error) {
	s.days, s.viewer = days, viewer
	return &thunderdome.IncidentReport{Days: days}, s.err
}

func TestIncidentHandlers(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		query   string
		body    string
		err     error
		status  int
		check   func(*testing.T, *incidentStub)
	}{
		{name: "gets an incident as the session user", handler: (*Service).handleGetItemIncident, status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "an item that is not an incident", handler: (*Service).handleGetItemIncident,
			err: thunderdome.ErrIncidentNotFound, status: http.StatusNotFound},
		{name: "updates the severity and the times", handler: (*Service).handleItemIncidentUpdate,
			body:   `{"severity":"sev1","startedAt":"2026-12-15T10:00:00Z","detectedAt":"2026-12-15T10:05:00Z"}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, "sev1", *s.input.Severity)
				assert.True(t, s.input.DetectedAt.Equal(time.Date(2026, 12, 15, 10, 5, 0, 0, time.UTC)))
				assert.Nil(t, s.input.LeadID, "what isn't sent stays")
			}},
		{name: "sets the services and the postmortem", handler: (*Service).handleItemIncidentUpdate,
			body:   `{"serviceIds":["` + scopeItemID + `"],"postmortemPageId":"` + scopeItemID + `","leadId":""}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, []string{scopeItemID}, *s.input.ServiceIDs)
				assert.Empty(t, *s.input.LeadID, "an empty lead removes them")
			}},
		{name: "sets the runbooks used", handler: (*Service).handleItemIncidentUpdate,
			body: `{"runbookIds":["` + scopeItemID + `"]}`, status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) { assert.Equal(t, []string{scopeItemID}, *s.input.RunbookIDs) }},
		{name: "a runbook that is not an ID", handler: (*Service).handleItemIncidentUpdate,
			body: `{"runbookIds":["nope"]}`, status: http.StatusBadRequest},
		{name: "a runbook that is not one", handler: (*Service).handleItemIncidentUpdate, body: `{"severity":"sev2"}`,
			err: thunderdome.ErrIncidentRunbookInvalid, status: http.StatusBadRequest},
		{name: "lists the runbooks as the session user", handler: (*Service).handleGetIncidentRunbooks, status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "a severity that is not one", handler: (*Service).handleItemIncidentUpdate, body: `{"severity":"sev9"}`,
			status: http.StatusBadRequest},
		{name: "an ID that is not one", handler: (*Service).handleItemIncidentUpdate, body: `{"leadId":"nope"}`,
			status: http.StatusBadRequest},
		{name: "a service that is not an ID", handler: (*Service).handleItemIncidentUpdate,
			body: `{"serviceIds":["nope"]}`, status: http.StatusBadRequest},
		{name: "times out of order", handler: (*Service).handleItemIncidentUpdate, body: `{"severity":"sev2"}`,
			err: thunderdome.ErrIncidentInvalid, status: http.StatusBadRequest},
		{name: "too many services", handler: (*Service).handleItemIncidentUpdate, body: `{"severity":"sev2"}`,
			err: thunderdome.ErrIncidentLimitReached, status: http.StatusConflict},
		{name: "a postmortem of another wiki", handler: (*Service).handleItemIncidentUpdate, body: `{"severity":"sev2"}`,
			err: thunderdome.ErrIncidentPostmortemInvalid, status: http.StatusBadRequest},
		{name: "lists the timeline", handler: (*Service).handleGetIncidentEvents, status: http.StatusOK},
		{name: "adds a note with trimmed text", handler: (*Service).handleIncidentEventAdd,
			body: `{"occurredAt":"2026-12-15T10:00:00Z","note":"  Paged the on call "}`, status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) { assert.Equal(t, "Paged the on call", s.event.Note) }},
		{name: "a note without a time", handler: (*Service).handleIncidentEventAdd, body: `{"note":"Paged"}`,
			status: http.StatusBadRequest},
		{name: "a blank note", handler: (*Service).handleIncidentEventAdd,
			body: `{"occurredAt":"2026-12-15T10:00:00Z","note":" "}`, status: http.StatusBadRequest},
		{name: "too many notes", handler: (*Service).handleIncidentEventAdd,
			body: `{"occurredAt":"2026-12-15T10:00:00Z","note":"a"}`, err: thunderdome.ErrIncidentLimitReached,
			status: http.StatusConflict},
		{name: "changes a note", handler: (*Service).handleIncidentEventUpdate, body: `{"note":" Rolled back "}`,
			status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, "Rolled back", *s.patch.Note)
				assert.Nil(t, s.patch.OccurredAt)
			}},
		{name: "blanking a note", handler: (*Service).handleIncidentEventUpdate, body: `{"note":""}`,
			status: http.StatusBadRequest},
		{name: "a note that is gone", handler: (*Service).handleIncidentEventUpdate, body: `{"note":"a"}`,
			err: thunderdome.ErrIncidentEventNotFound, status: http.StatusNotFound},
		{name: "deletes a note", handler: (*Service).handleIncidentEventDelete, status: http.StatusOK},
		{name: "lists the action items", handler: (*Service).handleGetIncidentActions, status: http.StatusOK},
		{name: "makes an action item", handler: (*Service).handleIncidentActionAdd, body: `{"title":"Add a canary"}`,
			status: http.StatusOK,
			check:  func(t *testing.T, s *incidentStub) { assert.Equal(t, "Add a canary", s.action.Title) }},
		{name: "an action item of a bad title", handler: (*Service).handleIncidentActionAdd, body: `{"title":""}`,
			err: thunderdome.ErrItemInvalid, status: http.StatusBadRequest},
		{name: "lists the services", handler: (*Service).handleGetIncidentServices, status: http.StatusOK},
		{name: "reports 90 days by default as the session user", handler: (*Service).handleGetProjectIncidentReport,
			status: http.StatusOK,
			check: func(t *testing.T, s *incidentStub) {
				assert.Equal(t, thunderdome.IncidentReportDefaultDays, s.days)
				assert.Equal(t, thunderdome.ItemViewer{UserID: ownerUserID}, s.viewer)
			}},
		{name: "reports the days asked for", handler: (*Service).handleGetProjectIncidentReport, query: "days=30",
			status: http.StatusOK, check: func(t *testing.T, s *incidentStub) { assert.Equal(t, 30, s.days) }},
		{name: "a report of too many days", handler: (*Service).handleGetProjectIncidentReport, query: "days=9999",
			status: http.StatusBadRequest},
		{name: "a report of no days", handler: (*Service).handleGetProjectIncidentReport, query: "days=x",
			status: http.StatusBadRequest},
		{name: "a report of a missing project", handler: (*Service).handleGetProjectIncidentReport,
			err: thunderdome.ErrProjectNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &incidentStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			ctx := context.WithValue(context.Background(), web.ContextKeyUserID, ownerUserID)
			ctx = context.WithValue(ctx, web.ContextKeyUserType, thunderdome.RegisteredUserType)
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/?"+tt.query, strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			req.SetPathValue("itemId", scopeItemID)
			req.SetPathValue("eventId", scopeLookupID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub)
			}
		})
	}
}
