package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type timesheetStub struct {
	WorkItemDataSvc
	err    error
	called bool
	from   time.Time
	to     time.Time
	offset int
	userID string
}

func (s *timesheetStub) ListTimesheet(_ context.Context, _ string, from time.Time, to time.Time, offset int,
	userID string,
) (*thunderdome.Timesheet, error) {
	s.called, s.from, s.to, s.offset, s.userID = true, from, to, offset, userID
	return &thunderdome.Timesheet{
		From:    from.Format(time.DateOnly),
		To:      to.Format(time.DateOnly),
		Members: []*thunderdome.TimesheetMember{{ID: scopeProjectID, Name: "Sam", TotalMinutes: 90}},
		Rows:    []*thunderdome.TimesheetRow{{UserID: scopeProjectID, ItemKey: "APP-1", Date: "2026-12-01", Minutes: 90}},
	}, s.err
}

func timesheetHandler(member bool, stub *timesheetStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: member},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestProjectTimesheet(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/timesheet"
	tests := []struct {
		name   string
		query  string
		member bool
		err    error
		status int
		called bool
		offset int
		userID string
	}{
		{"a member reads a week", "?from=2026-11-30&to=2026-12-06", true, nil, http.StatusOK, true, 0, ""},
		{"in their time zone", "?from=2026-11-30&to=2026-12-06&offset=-300", true, nil, http.StatusOK, true, -300, ""},
		{"of one member", "?from=2026-11-30&to=2026-12-06&userId=" + scopeProjectID, true, nil, http.StatusOK, true, 0, scopeProjectID},
		{"an outsider can't read it", "?from=2026-11-30&to=2026-12-06", false, nil, http.StatusForbidden, false, 0, ""},
		{"no dates", "", true, nil, http.StatusBadRequest, false, 0, ""},
		{"ends before it begins", "?from=2026-12-06&to=2026-11-30", true, nil, http.StatusBadRequest, false, 0, ""},
		{"too many days", "?from=2025-01-01&to=2026-12-06", true, nil, http.StatusBadRequest, false, 0, ""},
		{"a time zone that doesn't exist", "?from=2026-11-30&to=2026-12-06&offset=2000", true, nil, http.StatusBadRequest, false, 0, ""},
		{"an offset that isn't a number", "?from=2026-11-30&to=2026-12-06&offset=west", true, nil, http.StatusBadRequest, false, 0, ""},
		{"a member that isn't an ID", "?from=2026-11-30&to=2026-12-06&userId=sam", true, nil, http.StatusBadRequest, false, 0, ""},
		{"the project is gone", "?from=2026-11-30&to=2026-12-06", true, thunderdome.ErrProjectNotFound, http.StatusNotFound, true, 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &timesheetStub{err: tt.err}
			req := httptest.NewRequest(http.MethodGet, path+tt.query, nil)
			rec := httptest.NewRecorder()

			timesheetHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
			if tt.called {
				assert.Equal(t, tt.offset, stub.offset)
				assert.Equal(t, tt.userID, stub.userID)
				assert.Equal(t, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), stub.from)
				assert.Equal(t, time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), stub.to)
			}
		})
	}
}
