package projectapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type projectFeatureStub struct {
	ProjectDataSvc
	err      error
	disabled []string
}

func (s *projectFeatureStub) SetProjectFeatures(_ context.Context, _ string, disabled []string) error {
	s.disabled = disabled
	return s.err
}

func TestHandleSetProjectFeatures(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		saved  []string
	}{
		{name: "saves what is turned off", body: `{"disabled":["backlog"]}`, status: http.StatusOK,
			saved: []string{"backlog", "sprints", "cycles", "cooldown", "pitches", "hillCharts"}},
		{name: "turns everything back on", body: `{"disabled":[]}`, status: http.StatusOK, saved: []string{}},
		{name: "unknown feature", body: `{"disabled":["users"]}`, status: http.StatusBadRequest},
		{name: "no list", body: `{}`, status: http.StatusBadRequest},
		{name: "failure", body: `{"disabled":[]}`, err: errors.New("boom"), status: http.StatusInternalServerError,
			saved: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &projectFeatureStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, ProjectDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			rec := httptest.NewRecorder()

			s.handleSetProjectFeatures()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.disabled)
		})
	}
}
