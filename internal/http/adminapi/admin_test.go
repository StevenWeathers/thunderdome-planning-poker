package adminapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type appStatsStub struct {
	AdminDataSvc
	stats *thunderdome.ApplicationStats
	err   error
}

func (s *appStatsStub) GetAppStats(context.Context) (*thunderdome.ApplicationStats, error) {
	return s.stats, s.err
}

func TestHandleAppStats(t *testing.T) {
	tests := []struct {
		name   string
		stub   *appStatsStub
		status int
	}{
		{"returns feature counts", &appStatsStub{stats: &thunderdome.ApplicationStats{
			WorkItemCount:        5,
			WorkItemCountsByType: map[string]int{"bug": 2},
			WikiPageCount:        3,
		}}, http.StatusOK},
		{"hides a database failure", &appStatsStub{err: assert.AnError}, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{AdminDataSvc: tt.stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodGet, "/api/admin/stats", nil)
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "admin-id"))
			w := httptest.NewRecorder()

			s.handleAppStats()(w, r)

			require.Equal(t, tt.status, w.Code)
			if tt.status != http.StatusOK {
				return
			}
			var body struct {
				Data thunderdome.ApplicationStats `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, 5, body.Data.WorkItemCount)
			assert.Equal(t, 2, body.Data.WorkItemCountsByType["bug"])
			assert.Equal(t, 3, body.Data.WikiPageCount)
		})
	}
}
