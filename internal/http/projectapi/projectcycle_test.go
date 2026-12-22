package projectapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type cycleSettingsStub struct {
	ProjectDataSvc
	err   error
	saved int
}

func (s *cycleSettingsStub) SetCycleSettings(_ context.Context, _ string, settings thunderdome.CycleSettings) error {
	s.saved = settings.CycleWeeks
	return s.err
}

func TestHandleSetCycleSettings(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
		saved  int
	}{
		{name: "saves the length", body: `{"cycleWeeks":4}`, status: http.StatusOK, saved: 4},
		{name: "too long", body: `{"cycleWeeks":27}`, status: http.StatusBadRequest},
		{name: "nothing said", body: `{}`, status: http.StatusBadRequest},
		{name: "failure", body: `{"cycleWeeks":4}`, err: errors.New("boom"), status: http.StatusInternalServerError,
			saved: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &cycleSettingsStub{err: tt.err}
			s := &Service{Guard: &access.Guard{}, ProjectDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			rec := httptest.NewRecorder()

			s.handleSetCycleSettings()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.saved)
		})
	}
}

type sprintSettingsStub struct {
	ProjectDataSvc
	saved int
}

func (s *sprintSettingsStub) SetSprintSettings(_ context.Context, _ string, settings thunderdome.SprintSettings) error {
	s.saved = settings.SprintWeeks
	return nil
}

func TestHandleSetSprintSettings(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		saved  int
	}{
		{name: "saves the length", body: `{"sprintWeeks":3}`, status: http.StatusOK, saved: 3},
		{name: "too long", body: `{"sprintWeeks":27}`, status: http.StatusBadRequest},
		{name: "nothing said", body: `{}`, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &sprintSettingsStub{}
			s := &Service{Guard: &access.Guard{}, ProjectDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			rec := httptest.NewRecorder()

			s.handleSetSprintSettings()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.saved)
		})
	}
}

type cooldownSettingsStub struct {
	ProjectDataSvc
	saved int
}

func (s *cooldownSettingsStub) SetCooldownSettings(_ context.Context, _ string, settings thunderdome.CooldownSettings) error {
	s.saved = settings.CooldownWeeks
	return nil
}

func TestHandleSetCooldownSettings(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		saved  int
	}{
		{name: "saves the length", body: `{"cooldownWeeks":1}`, status: http.StatusOK, saved: 1},
		{name: "too long", body: `{"cooldownWeeks":27}`, status: http.StatusBadRequest},
		{name: "nothing said", body: `{}`, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &cooldownSettingsStub{}
			s := &Service{Guard: &access.Guard{}, ProjectDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			rec := httptest.NewRecorder()

			s.handleSetCooldownSettings()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.saved)
		})
	}
}

type appetiteSettingsStub struct {
	ProjectDataSvc
	saved thunderdome.AppetiteSettings
}

func (s *appetiteSettingsStub) SetAppetiteSettings(_ context.Context, _ string, settings thunderdome.AppetiteSettings,
) (thunderdome.AppetiteSettings, error) {
	s.saved = settings
	return settings, nil
}

func TestHandleSetAppetiteSettings(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		saved  thunderdome.AppetiteSettings
	}{
		{name: "saves one length", body: `{"smallAppetiteWeeks":3}`, status: http.StatusOK,
			saved: thunderdome.AppetiteSettings{SmallAppetiteWeeks: 3}},
		{name: "too long", body: `{"bigAppetiteWeeks":27}`, status: http.StatusBadRequest},
		{name: "nothing said", body: `{}`, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &appetiteSettingsStub{}
			s := &Service{Guard: &access.Guard{}, ProjectDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", testProjectID)
			rec := httptest.NewRecorder()

			s.handleSetAppetiteSettings()(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.saved, stub.saved)
		})
	}
}
