package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type boardLimitStub struct {
	WorkItemDataSvc
	err      error
	limits   thunderdome.BoardLimits
	settings thunderdome.BoardSettings
	called   bool
}

func (s *boardLimitStub) GetBoardLimits(context.Context, string, string) (thunderdome.BoardLimits, error) {
	s.called = true
	return thunderdome.BoardLimits{"in_progress": 3}, s.err
}

func (s *boardLimitStub) GetBoardSettings(context.Context, string, string) (thunderdome.BoardSettings, error) {
	s.called = true
	return thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}, s.err
}

func (s *boardLimitStub) SetBoardSettings(_ context.Context, _ string, _ string, settings thunderdome.BoardSettings) error {
	s.called, s.settings = true, settings
	return s.err
}

func (s *boardLimitStub) SetBoardLimits(_ context.Context, _ string, _ string, limits thunderdome.BoardLimits) error {
	s.called, s.limits = true, limits
	return s.err
}

func TestBoardLimitHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		body    string
		err     error
		status  int
		called  bool
	}{
		{"get", (*Service).handleGetBoardLimits, "", nil, http.StatusOK, true},
		{"set", (*Service).handleSetBoardLimits, `{"in_progress":3,"done":10}`, nil, http.StatusOK, true},
		{"clear all", (*Service).handleSetBoardLimits, `{}`, nil, http.StatusOK, true},
		{"a status column", (*Service).handleSetBoardLimits, `{"todo":2,"6f1c7e0a-0000-4000-8000-000000000001":4}`, nil, http.StatusOK, true},
		{"a status the project does not offer", (*Service).handleSetBoardLimits, `{"6f1c7e0a-0000-4000-8000-000000000001":4}`, thunderdome.ErrBoardLimitInvalid, http.StatusBadRequest, true},
		{"get settings", (*Service).handleGetBoardSettings, "", nil, http.StatusOK, true},
		{"set settings by status", (*Service).handleSetBoardSettings, `{"columnMode":"status"}`, nil, http.StatusOK, true},
		{"set settings by category", (*Service).handleSetBoardSettings, `{"columnMode":"category"}`, nil, http.StatusOK, true},
		{"settings default to category", (*Service).handleSetBoardSettings, `{}`, nil, http.StatusOK, true},
		{"set how long done cards stay", (*Service).handleSetBoardSettings, `{"columnMode":"category","hideDoneAfterDays":30}`, nil, http.StatusOK, true},
		{"done cards always stay", (*Service).handleSetBoardSettings, `{"hideDoneAfterDays":0}`, nil, http.StatusOK, true},
		{"negative days", (*Service).handleSetBoardSettings, `{"hideDoneAfterDays":-1}`, nil, http.StatusBadRequest, false},
		{"more than a year", (*Service).handleSetBoardSettings, `{"hideDoneAfterDays":366}`, nil, http.StatusBadRequest, false},
		{"set backlog statuses", (*Service).handleSetBoardSettings, `{"backlogStatusIds":["6f1c7e0a-0000-4000-8000-000000000001"]}`, nil, http.StatusOK, true},
		{"a backlog status that is not an id", (*Service).handleSetBoardSettings, `{"backlogStatusIds":["backlog"]}`, nil, http.StatusBadRequest, false},
		{"a backlog status the project does not offer", (*Service).handleSetBoardSettings, `{"backlogStatusIds":["6f1c7e0a-0000-4000-8000-000000000001"]}`, thunderdome.ErrBoardBacklogStatusInvalid, http.StatusBadRequest, true},
		{"unknown column mode", (*Service).handleSetBoardSettings, `{"columnMode":"swimlane"}`, nil, http.StatusBadRequest, false},
		{"settings store fails", (*Service).handleSetBoardSettings, `{"columnMode":"status"}`, thunderdome.ErrProjectNotFound, http.StatusNotFound, true},
		{"unknown column", (*Service).handleSetBoardLimits, `{"blocked":3}`, nil, http.StatusBadRequest, false},
		{"zero", (*Service).handleSetBoardLimits, `{"todo":0}`, nil, http.StatusBadRequest, false},
		{"too large", (*Service).handleSetBoardLimits, `{"todo":1000}`, nil, http.StatusBadRequest, false},
		{"not a number", (*Service).handleSetBoardLimits, `{"todo":"x"}`, nil, http.StatusBadRequest, false},
		{"store fails", (*Service).handleSetBoardLimits, `{"todo":2}`, thunderdome.ErrProjectNotFound, http.StatusNotFound, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &boardLimitStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", scopeProjectID)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.called, stub.called)
		})
	}
}

func TestBoardLimitsNormalize(t *testing.T) {
	assert.NoError(t, thunderdome.BoardLimits{"todo": 1, "in_progress": 999}.Normalize())
	assert.ErrorIs(t, thunderdome.BoardLimits{"later": 1}.Normalize(), thunderdome.ErrBoardLimitInvalid)
	assert.ErrorIs(t, thunderdome.BoardLimits{"todo": -1}.Normalize(), thunderdome.ErrBoardLimitInvalid)
}

func TestBoardLimitsNormalizeStatusColumns(t *testing.T) {
	status := "6f1c7e0a-0000-4000-8000-000000000001"
	assert.NoError(t, thunderdome.BoardLimits{"todo": 2, status: 5}.Normalize())
	assert.ErrorIs(t, thunderdome.BoardLimits{status: 0}.Normalize(), thunderdome.ErrBoardLimitInvalid)
	assert.ErrorIs(t, thunderdome.BoardLimits{status: 1000}.Normalize(), thunderdome.ErrBoardLimitInvalid)
	assert.ErrorIs(t, thunderdome.BoardLimits{"6f1c7e0a": 1}.Normalize(), thunderdome.ErrBoardLimitInvalid)
}

func TestBoardSettingsNormalize(t *testing.T) {
	settings := thunderdome.BoardSettings{}
	require.NoError(t, settings.Normalize())
	assert.Equal(t, thunderdome.BoardColumnModeCategory, settings.ColumnMode)

	settings = thunderdome.BoardSettings{ColumnMode: thunderdome.BoardColumnModeStatus}
	require.NoError(t, settings.Normalize())
	assert.Equal(t, thunderdome.BoardColumnModeStatus, settings.ColumnMode)

	settings = thunderdome.BoardSettings{ColumnMode: "Status"}
	assert.ErrorIs(t, settings.Normalize(), thunderdome.ErrBoardColumnModeInvalid)

	days := thunderdome.BoardHideDoneMaxDays
	settings = thunderdome.BoardSettings{HideDoneAfterDays: &days}
	require.NoError(t, settings.Normalize())
	days++
	assert.ErrorIs(t, settings.Normalize(), thunderdome.ErrBoardHideDoneInvalid)
}

func TestMoveToFullColumn(t *testing.T) {
	s := &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop())}
	rec := httptest.NewRecorder()

	failure.Reporter{Logger: s.Logger}.WorkItem(rec, httptest.NewRequest(http.MethodPut, "/", nil), "move item",
		&thunderdome.BoardColumnFullError{Board: "Red: ours", Limit: 3})

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Contains(t, rec.Body.String(), "BOARD_COLUMN_FULL:3:Red: ours")
}
