package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type timeProjectStub struct {
	routeProjectStub
	role string
}

func (s timeProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.member, s.role, nil
}

type timeEntryStub struct {
	WorkItemDataSvc
	err      error
	category thunderdome.TimeCategoryInput
	archived bool
	entry    thunderdome.TimeEntryInput
	filter   thunderdome.TimeEntryFilter
	touched  string
	isAdmin  bool
}

func (s *timeEntryStub) ListTimeCategories(_ context.Context, _ string, archived bool) ([]*thunderdome.TimeCategory, error) {
	s.archived = archived
	return []*thunderdome.TimeCategory{{ID: "c1", Name: "Standup"}}, s.err
}

func (s *timeEntryStub) CreateTimeCategory(_ context.Context, _ string, input thunderdome.TimeCategoryInput) (*thunderdome.TimeCategory, error) {
	s.category = input
	return &thunderdome.TimeCategory{ID: "c1", Name: input.Name}, s.err
}

func (s *timeEntryStub) UpdateTimeCategory(_ context.Context, _ string, id string, input thunderdome.TimeCategoryInput) (*thunderdome.TimeCategory, error) {
	s.category, s.touched = input, id
	return &thunderdome.TimeCategory{ID: id, Name: input.Name}, s.err
}

func (s *timeEntryStub) DeleteTimeCategory(_ context.Context, _ string, id string) error {
	s.touched = id
	return s.err
}

func (s *timeEntryStub) ListTimeEntries(_ context.Context, _ string, filter thunderdome.TimeEntryFilter) ([]*thunderdome.TimeEntry, error) {
	s.filter = filter
	return []*thunderdome.TimeEntry{{ID: "e1", Minutes: 15}}, s.err
}

func (s *timeEntryStub) CreateTimeEntry(_ context.Context, _ string, _ string, input thunderdome.TimeEntryInput) (*thunderdome.TimeEntry, error) {
	s.entry = input
	return &thunderdome.TimeEntry{ID: "e1", Minutes: input.Minutes}, s.err
}

func (s *timeEntryStub) UpdateTimeEntry(_ context.Context, _ string, id string, _ string, input thunderdome.TimeEntryInput) (*thunderdome.TimeEntry, error) {
	s.entry, s.touched = input, id
	return &thunderdome.TimeEntry{ID: id, Minutes: input.Minutes}, s.err
}

func (s *timeEntryStub) DeleteTimeEntry(_ context.Context, _ string, id string, _ string, isAdmin bool) error {
	s.touched, s.isAdmin = id, isAdmin
	return s.err
}

func timeEntryHandler(member bool, role string, stub *timeEntryStub) http.Handler {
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
			ProjectDataSvc:  timeProjectStub{routeProjectStub: routeProjectStub{member: member}, role: role},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestProjectTimeCategoryRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/time-categories"
	one := base + "/" + scopeItemID

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		role   string
		err    error
		status int
	}{
		{"a member lists", http.MethodGet, base, "", true, "MEMBER", nil, http.StatusOK},
		{"an outsider can't list", http.MethodGet, base, "", false, "", nil, http.StatusForbidden},
		{"an admin adds", http.MethodPost, base, `{"name":" Support ","color":"red"}`, true, "ADMIN", nil, http.StatusOK},
		{"a member can't add", http.MethodPost, base, `{"name":"Support"}`, true, "MEMBER", nil, http.StatusForbidden},
		{"no name", http.MethodPost, base, `{"name":" "}`, true, "ADMIN", nil, http.StatusBadRequest},
		{"not a color", http.MethodPost, base, `{"name":"a","color":"chartreuse"}`, true, "ADMIN", nil, http.StatusBadRequest},
		{"not json", http.MethodPost, base, `name`, true, "ADMIN", nil, http.StatusBadRequest},
		{"a name taken", http.MethodPost, base, `{"name":"Standup"}`, true, "ADMIN", thunderdome.ErrTimeCategoryDuplicate, http.StatusConflict},
		{"too many", http.MethodPost, base, `{"name":"a"}`, true, "ADMIN", thunderdome.ErrTimeCategoryLimitReached, http.StatusConflict},
		{"an admin archives", http.MethodPut, one, `{"name":"Standup","archived":true}`, true, "ADMIN", nil, http.StatusOK},
		{"a member can't change", http.MethodPut, one, `{"name":"Standup"}`, true, "MEMBER", nil, http.StatusForbidden},
		{"no such category", http.MethodPut, one, `{"name":"Standup"}`, true, "ADMIN", thunderdome.ErrTimeCategoryNotFound, http.StatusNotFound},
		{"an admin deletes", http.MethodDelete, one, "", true, "ADMIN", nil, http.StatusOK},
		{"a member can't delete", http.MethodDelete, one, "", true, "MEMBER", nil, http.StatusForbidden},
		{"one with time is kept", http.MethodDelete, one, "", true, "ADMIN", thunderdome.ErrTimeCategoryInUse, http.StatusConflict},
		{"not an ID", http.MethodDelete, base + "/nope", "", true, "ADMIN", nil, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &timeEntryStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			timeEntryHandler(tt.member, tt.role, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}

	t.Run("the name is trimmed and the color defaults", func(t *testing.T) {
		stub := &timeEntryStub{}
		req := httptest.NewRequest(http.MethodPost, base, strings.NewReader(`{"name":"  Support rota "}`))
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "ADMIN", stub).ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, thunderdome.TimeCategoryInput{Name: "Support rota", Color: "gray"}, stub.category)
	})

	t.Run("archived categories are listed on request", func(t *testing.T) {
		stub := &timeEntryStub{}
		req := httptest.NewRequest(http.MethodGet, base+"?archived=true", nil)
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "MEMBER", stub).ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.True(t, stub.archived)
	})
}

func TestProjectTimeEntryRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/time-entries"
	one := base + "/" + scopeItemID
	valid := `{"categoryId":"` + scopeLookupID + `","minutes":15,"startedAt":" 2026-12-01T09:30:00Z ","description":" daily "}`
	want := thunderdome.TimeEntryInput{
		CategoryID: scopeLookupID, Minutes: 15, StartedAt: worklogMoment("2026-12-01T09:30:00Z"), Description: "daily",
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		err    error
		status int
		entry  thunderdome.TimeEntryInput
	}{
		{"a member lists", http.MethodGet, base, "", true, nil, http.StatusOK, thunderdome.TimeEntryInput{}},
		{"an outsider can't list", http.MethodGet, base, "", false, nil, http.StatusForbidden, thunderdome.TimeEntryInput{}},
		{"a member logs time", http.MethodPost, base, valid, true, nil, http.StatusOK, want},
		{"an outsider can't log", http.MethodPost, base, valid, false, nil, http.StatusForbidden, thunderdome.TimeEntryInput{}},
		{"no category", http.MethodPost, base, `{"minutes":15}`, true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
		{"a category that is not an ID", http.MethodPost, base, `{"categoryId":"x","minutes":15}`, true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
		{"a sprint that is not an ID", http.MethodPost, base, `{"categoryId":"` + scopeLookupID + `","sprintId":"x","minutes":15}`, true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
		{"no time", http.MethodPost, base, `{"categoryId":"` + scopeLookupID + `"}`, true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
		{"over a day", http.MethodPost, base, `{"categoryId":"` + scopeLookupID + `","minutes":1441}`, true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
		{"a category archived", http.MethodPost, base, valid, true, thunderdome.ErrTimeCategoryArchived, http.StatusConflict, want},
		{"a member changes an entry", http.MethodPut, one, valid, true, nil, http.StatusOK, want},
		{"someone else's entry", http.MethodPut, one, valid, true, thunderdome.ErrTimeEntryForbidden, http.StatusForbidden, want},
		{"a member removes", http.MethodDelete, one, "", true, nil, http.StatusOK, thunderdome.TimeEntryInput{}},
		{"an outsider can't remove", http.MethodDelete, one, "", false, nil, http.StatusForbidden, thunderdome.TimeEntryInput{}},
		{"gone", http.MethodDelete, one, "", true, thunderdome.ErrTimeEntryNotFound, http.StatusNotFound, thunderdome.TimeEntryInput{}},
		{"not an ID", http.MethodDelete, base + "/nope", "", true, nil, http.StatusBadRequest, thunderdome.TimeEntryInput{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &timeEntryStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			timeEntryHandler(tt.member, "MEMBER", stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.entry, stub.entry)
		})
	}

	t.Run("a project admin deletes as an admin", func(t *testing.T) {
		stub := &timeEntryStub{}
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "ADMIN", stub).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, one, nil))

		require.Equal(t, http.StatusOK, rec.Code)
		assert.True(t, stub.isAdmin)
		assert.Equal(t, scopeItemID, stub.touched)
	})

	t.Run("without a start the time began now", func(t *testing.T) {
		stub := &timeEntryStub{}
		rec := httptest.NewRecorder()
		body := `{"categoryId":"` + scopeLookupID + `","minutes":10}`

		timeEntryHandler(true, "MEMBER", stub).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, base, strings.NewReader(body)))

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.WithinDuration(t, time.Now(), stub.entry.StartedAt, time.Minute)
	})

	t.Run("the list can be limited", func(t *testing.T) {
		stub := &timeEntryStub{}
		rec := httptest.NewRecorder()
		query := "?from=2026-12-01&to=2026-12-07&offset=-300&userId=" + testUserID + "&categoryId=" + scopeLookupID

		timeEntryHandler(true, "MEMBER", stub).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+query, nil))

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, thunderdome.TimeEntryFilter{
			UserID: testUserID, CategoryID: scopeLookupID, OffsetMinutes: -300,
			From: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
		}, stub.filter)
	})

	for _, query := range []string{"?from=2026-12-01", "?from=2026-12-07&to=2026-12-01", "?userId=x", "?categoryId=x", "?offset=9999", "?offset=x"} {
		t.Run("a list with "+query+" is refused", func(t *testing.T) {
			rec := httptest.NewRecorder()

			timeEntryHandler(true, "MEMBER", &timeEntryStub{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+query, nil))

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}

type ceremonyStub struct {
	WorkItemDataSvc
	err     error
	input   thunderdome.CeremonyInput
	touched string
}

func (s *ceremonyStub) ListCeremonies(context.Context, string) ([]*thunderdome.ProjectCeremony, error) {
	return []*thunderdome.ProjectCeremony{{ID: "r1", Title: "Standup"}}, s.err
}

func (s *ceremonyStub) CreateCeremony(_ context.Context, _ string, _ string, input thunderdome.CeremonyInput) (*thunderdome.ProjectCeremony, error) {
	s.input = input
	return &thunderdome.ProjectCeremony{ID: "r1", Title: input.Title}, s.err
}

func (s *ceremonyStub) UpdateCeremony(_ context.Context, _ string, id string, input thunderdome.CeremonyInput) (*thunderdome.ProjectCeremony, error) {
	s.input, s.touched = input, id
	return &thunderdome.ProjectCeremony{ID: id, Title: input.Title}, s.err
}

func (s *ceremonyStub) DeleteCeremony(_ context.Context, _ string, id string) error {
	s.touched = id
	return s.err
}

func ceremonyHandler(member bool, role string, stub *ceremonyStub) http.Handler {
	return timeEntryHandler(member, role, &timeEntryStub{WorkItemDataSvc: stub})
}

func TestProjectCeremonyRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/ceremonies"
	one := base + "/" + scopeItemID
	valid := `{"categoryId":"` + scopeLookupID + `","title":" Standup ","durationMinutes":15,"startTime":"09:00",` +
		`"timeZone":"America/New_York","weekdays":[5,1,3],"startDate":"2026-12-01","active":true,"allMembers":true}`
	replace := func(old string, with string) string { return strings.Replace(valid, old, with, 1) }

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		role   string
		err    error
		status int
	}{
		{"a member lists", http.MethodGet, base, "", true, "MEMBER", nil, http.StatusOK},
		{"an outsider can't list", http.MethodGet, base, "", false, "", nil, http.StatusForbidden},
		{"an admin adds", http.MethodPost, base, valid, true, "ADMIN", nil, http.StatusOK},
		{"a member can't add", http.MethodPost, base, valid, true, "MEMBER", nil, http.StatusForbidden},
		{"not json", http.MethodPost, base, "standup", true, "ADMIN", nil, http.StatusBadRequest},
		{"no title", http.MethodPost, base, replace(`" Standup "`, `" "`), true, "ADMIN", nil, http.StatusBadRequest},
		{"a zone that doesn't exist", http.MethodPost, base, replace("America/New_York", "Mars/Olympus"), true, "ADMIN", nil, http.StatusBadRequest},
		{"a weekday that doesn't exist", http.MethodPost, base, replace("[5,1,3]", "[8]"), true, "ADMIN", nil, http.StatusBadRequest},
		{"a category that is not an ID", http.MethodPost, base, replace(scopeLookupID, "x"), true, "ADMIN", nil, http.StatusBadRequest},
		{"an attendee that is not an ID", http.MethodPost, base, replace(`"allMembers":true`, `"allMembers":false,"attendeeIds":["x"]`), true, "ADMIN", nil, http.StatusBadRequest},
		{"too many", http.MethodPost, base, valid, true, "ADMIN", thunderdome.ErrCeremonyLimitReached, http.StatusConflict},
		{"a category of another project", http.MethodPost, base, valid, true, "ADMIN", thunderdome.ErrTimeCategoryNotFound, http.StatusNotFound},
		{"an admin changes", http.MethodPut, one, valid, true, "ADMIN", nil, http.StatusOK},
		{"a member can't change", http.MethodPut, one, valid, true, "MEMBER", nil, http.StatusForbidden},
		{"no such ceremony", http.MethodPut, one, valid, true, "ADMIN", thunderdome.ErrCeremonyNotFound, http.StatusNotFound},
		{"an admin deletes", http.MethodDelete, one, "", true, "ADMIN", nil, http.StatusOK},
		{"a member can't delete", http.MethodDelete, one, "", true, "MEMBER", nil, http.StatusForbidden},
		{"not an ID", http.MethodDelete, base + "/nope", "", true, "ADMIN", nil, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &ceremonyStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			ceremonyHandler(tt.member, tt.role, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}

	t.Run("the ceremony is trimmed, its weekdays sorted and its weeks default to every one", func(t *testing.T) {
		stub := &ceremonyStub{}
		req := httptest.NewRequest(http.MethodPost, base, strings.NewReader(valid))
		rec := httptest.NewRecorder()

		ceremonyHandler(true, "ADMIN", stub).ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, thunderdome.CeremonyInput{
			CategoryID: scopeLookupID, Title: "Standup", DurationMinutes: 15, StartTime: "09:00",
			TimeZone: "America/New_York", Weekdays: []int{1, 3, 5}, IntervalWeeks: 1, StartDate: "2026-12-01",
			Active: true, AllMembers: true,
		}, stub.input)
	})
}

type occurrenceStub struct {
	WorkItemDataSvc
	err       error
	day       time.Time
	cancelled bool
}

func (s *occurrenceStub) GetCeremony(context.Context, string, string) (*thunderdome.ProjectCeremony, error) {
	return &thunderdome.ProjectCeremony{
		ID: "r1", DurationMinutes: 15, StartTime: "09:00", TimeZone: "America/New_York",
		Weekdays: []int{1, 2, 3, 4, 5}, IntervalWeeks: 1, StartDate: "2026-12-01", Active: true,
	}, s.err
}

func (s *occurrenceStub) CancelCeremonyOccurrence(_ context.Context, _ string, _ string, day time.Time, _ string, cancelled bool,
) (*thunderdome.ProjectCeremony, error) {
	s.day, s.cancelled = day, cancelled
	return &thunderdome.ProjectCeremony{ID: "r1"}, s.err
}

func TestProjectCeremonyOccurrenceRoutes(t *testing.T) {
	one := "/api/projects/" + scopeProjectID + "/ceremonies/" + scopeItemID

	tests := []struct {
		name      string
		method    string
		path      string
		member    bool
		role      string
		err       error
		status    int
		cancelled bool
	}{
		{"a member lists", http.MethodGet, one + "/occurrences?from=2026-12-01&to=2026-12-07", true, "MEMBER", nil, http.StatusOK, false},
		{"an outsider can't list", http.MethodGet, one + "/occurrences?from=2026-12-01&to=2026-12-07", false, "", nil, http.StatusForbidden, false},
		{"no days", http.MethodGet, one + "/occurrences", true, "MEMBER", nil, http.StatusBadRequest, false},
		{"too many days", http.MethodGet, one + "/occurrences?from=2026-01-01&to=2027-12-31", true, "MEMBER", nil, http.StatusBadRequest, false},
		{"no such ceremony", http.MethodGet, one + "/occurrences?from=2026-12-01&to=2026-12-07", true, "MEMBER", thunderdome.ErrCeremonyNotFound, http.StatusNotFound, false},
		{"an admin calls a day off", http.MethodPut, one + "/cancellations/2026-12-25", true, "ADMIN", nil, http.StatusOK, true},
		{"a member can't", http.MethodPut, one + "/cancellations/2026-12-25", true, "MEMBER", nil, http.StatusForbidden, false},
		{"not a day", http.MethodPut, one + "/cancellations/christmas", true, "ADMIN", nil, http.StatusBadRequest, false},
		{"a day it isn't held on", http.MethodPut, one + "/cancellations/2026-12-26", true, "ADMIN", thunderdome.ErrCeremonyOccurrenceInvalid, http.StatusBadRequest, true},
		{"an admin brings a day back", http.MethodDelete, one + "/cancellations/2026-12-25", true, "ADMIN", nil, http.StatusOK, false},
		{"a member can't bring it back", http.MethodDelete, one + "/cancellations/2026-12-25", true, "MEMBER", nil, http.StatusForbidden, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &occurrenceStub{err: tt.err}
			rec := httptest.NewRecorder()

			timeEntryHandler(tt.member, tt.role, &timeEntryStub{WorkItemDataSvc: stub}).
				ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.cancelled, stub.cancelled)
		})
	}

	t.Run("the occurrences come with when they start", func(t *testing.T) {
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "MEMBER", &timeEntryStub{WorkItemDataSvc: &occurrenceStub{}}).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, one+"/occurrences?from=2026-12-04&to=2026-12-07", nil))

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"date":"2026-12-04"`)
		assert.Contains(t, rec.Body.String(), `"startsAt":"2026-12-04T14:00:00Z"`)
		assert.NotContains(t, rec.Body.String(), `"date":"2026-12-05"`, "a Saturday")
	})
}

type pendingStub struct {
	WorkItemDataSvc
	err     error
	minutes int
	user    string
	skipped bool
}

func (s *pendingStub) ListPendingCeremonies(_ context.Context, _ string, userID string, _ time.Time,
) ([]*thunderdome.PendingCeremonyOccurrence, error) {
	s.user = userID
	return []*thunderdome.PendingCeremonyOccurrence{{CeremonyID: "r1", Title: "Daily standup", Date: "2026-12-17"}}, s.err
}

func (s *pendingStub) ConfirmCeremonyOccurrence(_ context.Context, _ string, _ string, userID string, _ time.Time,
	minutes int, _ time.Time,
) (*thunderdome.TimeEntry, error) {
	s.user, s.minutes = userID, minutes
	return &thunderdome.TimeEntry{ID: "e1", Minutes: 15}, s.err
}

func (s *pendingStub) SkipCeremonyOccurrence(_ context.Context, _ string, _ string, _ string, _ time.Time, _ time.Time,
) error {
	s.skipped = true
	return s.err
}

func TestProjectPendingCeremonyRoutes(t *testing.T) {
	one := "/api/projects/" + scopeProjectID + "/ceremonies/" + scopeItemID + "/occurrences/2026-12-17"

	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		member  bool
		err     error
		status  int
		minutes int
		skipped bool
	}{
		{"a member lists theirs", http.MethodGet, "/api/projects/" + scopeProjectID + "/ceremony-occurrences/pending", "", true, nil, http.StatusOK, 0, false},
		{"an outsider can't list", http.MethodGet, "/api/projects/" + scopeProjectID + "/ceremony-occurrences/pending", "", false, nil, http.StatusForbidden, 0, false},
		{"confirm without minutes", http.MethodPost, one + "/confirm", "", true, nil, http.StatusCreated, 0, false},
		{"confirm with minutes", http.MethodPost, one + "/confirm", `{"minutes":25}`, true, nil, http.StatusCreated, 25, false},
		{"too long", http.MethodPost, one + "/confirm", `{"minutes":25}`, true, thunderdome.ErrTimeEntryInvalid, http.StatusBadRequest, 25, false},
		{"already answered", http.MethodPost, one + "/confirm", "", true, thunderdome.ErrCeremonyOccurrenceNotPending, http.StatusConflict, 0, false},
		{"no such ceremony", http.MethodPost, one + "/confirm", "", true, thunderdome.ErrCeremonyNotFound, http.StatusNotFound, 0, false},
		{"not a day", http.MethodPost, "/api/projects/" + scopeProjectID + "/ceremonies/" + scopeItemID + "/occurrences/soon/confirm", "", true, nil, http.StatusBadRequest, 0, false},
		{"an outsider can't confirm", http.MethodPost, one + "/confirm", "", false, nil, http.StatusForbidden, 0, false},
		{"skip", http.MethodPost, one + "/skip", "", true, nil, http.StatusOK, 0, true},
		{"skip twice", http.MethodPost, one + "/skip", "", true, thunderdome.ErrCeremonyOccurrenceNotPending, http.StatusConflict, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &pendingStub{err: tt.err}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}

			timeEntryHandler(tt.member, "MEMBER", &timeEntryStub{WorkItemDataSvc: stub}).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.minutes, stub.minutes)
			assert.Equal(t, tt.skipped, stub.skipped)
		})
	}

	t.Run("the list is the signed in person's own", func(t *testing.T) {
		stub := &pendingStub{}
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "MEMBER", &timeEntryStub{WorkItemDataSvc: stub}).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects/"+scopeProjectID+"/ceremony-occurrences/pending", nil))

		assert.NotEmpty(t, stub.user)
		assert.Contains(t, rec.Body.String(), `"title":"Daily standup"`)
	})
}

type suggestionStub struct {
	WorkItemDataSvc
	err         error
	confirmed   thunderdome.TimeSuggestionConfirmation
	sourceType  string
	sourceID    string
	dismissed   bool
	confirmedBy string
}

func (s *suggestionStub) ListTimeSuggestions(_ context.Context, _ string, userID string, _ time.Time,
) ([]*thunderdome.TimeSuggestion, error) {
	s.confirmedBy = userID
	minutes := 30
	return []*thunderdome.TimeSuggestion{{SourceType: "POKER", SourceID: scopeItemID, Name: "Voted game", Minutes: &minutes}}, s.err
}

func (s *suggestionStub) ConfirmTimeSuggestion(_ context.Context, _ string, _ string, sourceType string, sourceID string,
	confirmation thunderdome.TimeSuggestionConfirmation, _ time.Time,
) (*thunderdome.TimeEntry, error) {
	s.sourceType, s.sourceID, s.confirmed = sourceType, sourceID, confirmation
	return &thunderdome.TimeEntry{ID: "e1", Minutes: confirmation.Minutes}, s.err
}

func (s *suggestionStub) DismissTimeSuggestion(_ context.Context, _ string, _ string, sourceType string, sourceID string,
	_ time.Time,
) error {
	s.sourceType, s.sourceID, s.dismissed = sourceType, sourceID, true
	return s.err
}

func TestProjectTimeSuggestionRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/time-suggestions"
	one := base + "/poker/" + scopeItemID
	category := "11111111-1111-4111-8111-111111111111"
	body := func(minutes int) string {
		return `{"categoryId":"` + category + `","minutes":` + strconv.Itoa(minutes) + `,"description":"  planning  "}`
	}

	tests := []struct {
		name      string
		method    string
		path      string
		body      string
		member    bool
		err       error
		status    int
		confirmed int
		dismissed bool
	}{
		{"a member lists theirs", http.MethodGet, base, "", true, nil, http.StatusOK, 0, false},
		{"an outsider can't list", http.MethodGet, base, "", false, nil, http.StatusForbidden, 0, false},
		{"confirm", http.MethodPost, one + "/confirm", body(45), true, nil, http.StatusCreated, 45, false},
		{"confirm a day long", http.MethodPost, one + "/confirm", body(1440), true, nil, http.StatusCreated, 1440, false},
		{"more than a day", http.MethodPost, one + "/confirm", body(1441), true, nil, http.StatusBadRequest, 0, false},
		{"no minutes", http.MethodPost, one + "/confirm", body(0), true, nil, http.StatusBadRequest, 0, false},
		{"no category", http.MethodPost, one + "/confirm", `{"minutes":5}`, true, nil, http.StatusBadRequest, 0, false},
		{"not a category ID", http.MethodPost, one + "/confirm", `{"categoryId":"x","minutes":5}`, true, nil, http.StatusBadRequest, 0, false},
		{"archived category", http.MethodPost, one + "/confirm", body(5), true, thunderdome.ErrTimeCategoryArchived, http.StatusConflict, 5, false},
		{"already answered", http.MethodPost, one + "/confirm", body(5), true, thunderdome.ErrTimeSuggestionNotFound, http.StatusNotFound, 5, false},
		{"not a source", http.MethodPost, base + "/wiki/" + scopeItemID + "/confirm", body(5), true, nil, http.StatusNotFound, 0, false},
		{"not an ID", http.MethodPost, base + "/poker/x/confirm", body(5), true, nil, http.StatusBadRequest, 0, false},
		{"an outsider can't confirm", http.MethodPost, one + "/confirm", body(5), false, nil, http.StatusForbidden, 0, false},
		{"dismiss", http.MethodPost, one + "/dismiss", "", true, nil, http.StatusOK, 0, true},
		{"dismiss twice", http.MethodPost, one + "/dismiss", "", true, thunderdome.ErrTimeSuggestionNotFound, http.StatusNotFound, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &suggestionStub{err: tt.err}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}

			timeEntryHandler(tt.member, "MEMBER", &timeEntryStub{WorkItemDataSvc: stub}).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.confirmed, stub.confirmed.Minutes)
			assert.Equal(t, tt.dismissed, stub.dismissed)
		})
	}

	t.Run("the source and the trimmed description reach the service", func(t *testing.T) {
		stub := &suggestionStub{}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, one+"/confirm", strings.NewReader(body(45)))
		req.Header.Set("Content-Type", "application/json")

		timeEntryHandler(true, "MEMBER", &timeEntryStub{WorkItemDataSvc: stub}).ServeHTTP(rec, req)

		assert.Equal(t, "POKER", stub.sourceType)
		assert.Equal(t, scopeItemID, stub.sourceID)
		assert.Equal(t, category, stub.confirmed.CategoryID)
		assert.Equal(t, "planning", stub.confirmed.Description)
	})

	t.Run("the list says what was suggested", func(t *testing.T) {
		rec := httptest.NewRecorder()

		timeEntryHandler(true, "MEMBER", &timeEntryStub{WorkItemDataSvc: &suggestionStub{}}).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base, nil))

		assert.Contains(t, rec.Body.String(), `"sourceType":"POKER"`)
		assert.Contains(t, rec.Body.String(), `"minutes":30`)
	})
}

type ceremonySettingsStub struct {
	WorkItemDataSvc
	err   error
	saved thunderdome.CeremonySettings
	set   bool
}

func (s *ceremonySettingsStub) GetCeremonySettings(context.Context, string) (thunderdome.CeremonySettings, error) {
	return thunderdome.CeremonySettings{SubtractFromCapacity: true}, s.err
}

func (s *ceremonySettingsStub) SetCeremonySettings(_ context.Context, _ string, settings thunderdome.CeremonySettings) error {
	s.saved, s.set = settings, true
	return s.err
}

func TestProjectCeremonySettingsRoutes(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/ceremony-settings"

	tests := []struct {
		name   string
		method string
		body   string
		member bool
		role   string
		status int
		saved  bool
	}{
		{"a member reads", http.MethodGet, "", true, "MEMBER", http.StatusOK, false},
		{"an outsider can't read", http.MethodGet, "", false, "", http.StatusForbidden, false},
		{"an admin turns it on", http.MethodPut, `{"subtractFromCapacity":true}`, true, "ADMIN", http.StatusOK, true},
		{"a member can't", http.MethodPut, `{"subtractFromCapacity":true}`, true, "MEMBER", http.StatusForbidden, false},
		{"not JSON", http.MethodPut, `{`, true, "ADMIN", http.StatusBadRequest, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &ceremonySettingsStub{}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}

			timeEntryHandler(tt.member, tt.role, &timeEntryStub{WorkItemDataSvc: stub}).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.saved, stub.set)
		})
	}

	t.Run("reads and saves the choice", func(t *testing.T) {
		stub := &ceremonySettingsStub{}
		handler := timeEntryHandler(true, "ADMIN", &timeEntryStub{WorkItemDataSvc: stub})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Contains(t, rec.Body.String(), `"subtractFromCapacity":true`)

		req := httptest.NewRequest(http.MethodPut, path, strings.NewReader(`{"subtractFromCapacity":true}`))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(httptest.NewRecorder(), req)
		assert.True(t, stub.saved.SubtractFromCapacity)
	})
}
