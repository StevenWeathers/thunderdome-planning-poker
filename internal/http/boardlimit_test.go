package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type boardLimitStub struct {
	WorkItemDataSvc
	err    error
	limits thunderdome.BoardLimits
	called bool
}

func (s *boardLimitStub) GetBoardLimits(context.Context, string) (thunderdome.BoardLimits, error) {
	s.called = true
	return thunderdome.BoardLimits{"in_progress": 3}, s.err
}

func (s *boardLimitStub) SetBoardLimits(_ context.Context, _ string, limits thunderdome.BoardLimits) error {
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
		{"unknown column", (*Service).handleSetBoardLimits, `{"blocked":3}`, nil, http.StatusBadRequest, false},
		{"zero", (*Service).handleSetBoardLimits, `{"todo":0}`, nil, http.StatusBadRequest, false},
		{"too large", (*Service).handleSetBoardLimits, `{"todo":1000}`, nil, http.StatusBadRequest, false},
		{"not a number", (*Service).handleSetBoardLimits, `{"todo":"x"}`, nil, http.StatusBadRequest, false},
		{"store fails", (*Service).handleSetBoardLimits, `{"todo":2}`, thunderdome.ErrProjectNotFound, http.StatusNotFound, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &boardLimitStub{err: tt.err}
			s := &Service{Config: &Config{}, Logger: otelzap.New(zap.NewNop()), WorkItemDataSvc: stub}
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
