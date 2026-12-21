package adminapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type statsStub struct {
	AdminDataSvc
	err error
}

func (s *statsStub) StatsOverview(context.Context) (*thunderdome.AdminStatsOverview, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.AdminStatsOverview{TeamCount: 7}, nil
}

func (s *statsStub) StatsArea(_ context.Context, name string) (*thunderdome.AdminStatsArea, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.AdminStatsArea{Counts: map[string]int64{name + "Count": 3}}, nil
}

func TestHandleStats(t *testing.T) {
	tests := []struct {
		name    string
		handler func(*Service) http.HandlerFunc
		area    string
		err     error
		status  int
		body    string
	}{
		{name: "overview", handler: (*Service).handleStatsOverview, status: http.StatusOK, body: `"teamCount":7`},
		{name: "overview failure", handler: (*Service).handleStatsOverview, err: errors.New("boom"),
			status: http.StatusInternalServerError, body: "Internal error."},
		{name: "area", handler: (*Service).handleStatsArea, area: "poker", status: http.StatusOK,
			body: `"pokerCount":3`},
		{name: "unknown area", handler: (*Service).handleStatsArea, area: "nope",
			err: thunderdome.ErrAdminStatsAreaNotFound, status: http.StatusNotFound, body: "ADMIN_STATS_AREA_NOT_FOUND"},
		{name: "area failure", handler: (*Service).handleStatsArea, area: "poker", err: errors.New("boom"),
			status: http.StatusInternalServerError, body: "Internal error."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{Logger: otelzap.New(zap.NewNop()), Config: &Config{}, AdminDataSvc: &statsStub{err: tt.err}}
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
			req.SetPathValue("area", tt.area)
			rec := httptest.NewRecorder()

			tt.handler(s)(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.body)
		})
	}
}
