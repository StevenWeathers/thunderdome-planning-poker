package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type worklogStub struct {
	WorkItemDataSvc
	err     error
	created thunderdome.ItemWorklogInput
	updated string
	deleted string
}

func (s *worklogStub) ListItemWorklog(context.Context, string, string) (*thunderdome.ItemWorklog, error) {
	return &thunderdome.ItemWorklog{Entries: []*thunderdome.ItemWorklogEntry{{ID: "w1", TimeSpentMinutes: 30}}}, s.err
}

func (s *worklogStub) CreateItemWorklog(_ context.Context, _ string, _ string, _ string,
	input thunderdome.ItemWorklogInput,
) (*thunderdome.ItemWorklogEntry, error) {
	s.created = input
	return &thunderdome.ItemWorklogEntry{ID: "w1", TimeSpentMinutes: input.TimeSpentMinutes}, s.err
}

func (s *worklogStub) UpdateItemWorklog(_ context.Context, _ string, _ string, id string, _ string,
	input thunderdome.ItemWorklogInput,
) (*thunderdome.ItemWorklogEntry, error) {
	s.updated = id
	s.created = input
	return &thunderdome.ItemWorklogEntry{ID: id, TimeSpentMinutes: input.TimeSpentMinutes}, s.err
}

func (s *worklogStub) DeleteItemWorklog(_ context.Context, _ string, _ string, id string, _ string, _ bool) error {
	s.deleted = id
	return s.err
}

func worklogHandler(member bool, stub *worklogStub) http.Handler {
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

func worklogPath(rest string) string {
	return "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/worklog" + rest
}

func TestItemWorklog(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		member  bool
		err     error
		status  int
		created thunderdome.ItemWorklogInput
	}{
		{"a member lists", http.MethodGet, worklogPath(""), "", true, nil, http.StatusOK, thunderdome.ItemWorklogInput{}},
		{"an outsider can't list", http.MethodGet, worklogPath(""), "", false, nil, http.StatusForbidden, thunderdome.ItemWorklogInput{}},
		{"a member logs work", http.MethodPost, worklogPath(""),
			`{"timeSpentMinutes":90,"remainingMinutes":30,"startedAt":" 2026-12-01T09:30:00Z ","description":" paired\non it "}`,
			true, nil, http.StatusOK,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 90, RemainingMinutes: intPtr(30), StartedAt: worklogMoment("2026-12-01T09:30:00Z"), Description: "paired\non it"}},
		{"an outsider can't log work", http.MethodPost, worklogPath(""), `{"timeSpentMinutes":90}`, false, nil, http.StatusForbidden, thunderdome.ItemWorklogInput{}},
		{"no time", http.MethodPost, worklogPath(""), `{"startedAt":"2026-12-01T09:30:00Z"}`, true, nil, http.StatusBadRequest, thunderdome.ItemWorklogInput{}},
		{"a date is not a moment", http.MethodPost, worklogPath(""), `{"timeSpentMinutes":5,"startedAt":"2026-12-02"}`, true, nil, http.StatusBadRequest, thunderdome.ItemWorklogInput{}},
		{"not json", http.MethodPost, worklogPath(""), `time`, true, nil, http.StatusBadRequest, thunderdome.ItemWorklogInput{}},
		{"too many entries", http.MethodPost, worklogPath(""), `{"timeSpentMinutes":5,"startedAt":"2026-12-01T09:30:00Z"}`, true, thunderdome.ErrWorklogLimitReached, http.StatusConflict,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 5, StartedAt: worklogMoment("2026-12-01T09:30:00Z")}},
		{"item archived", http.MethodPost, worklogPath(""), `{"timeSpentMinutes":5,"startedAt":"2026-12-01T09:30:00Z"}`, true, thunderdome.ErrItemArchived, http.StatusConflict,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 5, StartedAt: worklogMoment("2026-12-01T09:30:00Z")}},
		{"a member changes an entry", http.MethodPut, worklogPath("/" + scopeProjectID), `{"timeSpentMinutes":15,"startedAt":"2026-12-01T09:30:00Z"}`, true, nil, http.StatusOK,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 15, StartedAt: worklogMoment("2026-12-01T09:30:00Z")}},
		{"someone else's entry", http.MethodPut, worklogPath("/" + scopeProjectID), `{"timeSpentMinutes":15,"startedAt":"2026-12-01T09:30:00Z"}`, true, thunderdome.ErrWorklogForbidden, http.StatusForbidden,
			thunderdome.ItemWorklogInput{TimeSpentMinutes: 15, StartedAt: worklogMoment("2026-12-01T09:30:00Z")}},
		{"a member removes", http.MethodDelete, worklogPath("/" + scopeProjectID), "", true, nil, http.StatusOK, thunderdome.ItemWorklogInput{}},
		{"an outsider can't remove", http.MethodDelete, worklogPath("/" + scopeProjectID), "", false, nil, http.StatusForbidden, thunderdome.ItemWorklogInput{}},
		{"gone", http.MethodDelete, worklogPath("/" + scopeProjectID), "", true, thunderdome.ErrWorklogNotFound, http.StatusNotFound, thunderdome.ItemWorklogInput{}},
		{"not an ID", http.MethodDelete, worklogPath("/nope"), "", true, nil, http.StatusBadRequest, thunderdome.ItemWorklogInput{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &worklogStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			worklogHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.created, stub.created)
			if tt.method == http.MethodDelete && tt.status == http.StatusOK {
				assert.Equal(t, scopeProjectID, stub.deleted)
			}
		})
	}

	t.Run("without a start the work began now", func(t *testing.T) {
		stub := &worklogStub{}
		req := httptest.NewRequest(http.MethodPost, worklogPath(""), strings.NewReader(`{"timeSpentMinutes":10}`))
		rec := httptest.NewRecorder()

		worklogHandler(true, stub).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.WithinDuration(t, time.Now(), stub.created.StartedAt, time.Minute)
	})
}

func intPtr(n int) *int { return &n }

func worklogMoment(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}

	return parsed.UTC()
}
