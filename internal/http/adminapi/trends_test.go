package adminapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type dailyStatsStub struct {
	AdminDataSvc
	err      error
	from, to string
	metrics  []string
}

func (s *dailyStatsStub) ListDailyStats(_ context.Context, from, to time.Time, metrics []string) ([]*thunderdome.DailyStat, error) {
	s.from, s.to, s.metrics = from.Format(time.DateOnly), to.Format(time.DateOnly), metrics
	return []*thunderdome.DailyStat{{Day: "2027-03-01", Metric: "games_new", Value: 4, Estimated: true}}, s.err
}

func TestHandleAppStatsTrends(t *testing.T) {
	today := time.Now().UTC()
	daysAgo := func(n int) string { return today.AddDate(0, 0, -n).Format(time.DateOnly) }

	tests := []struct {
		name     string
		query    string
		err      error
		status   int
		from, to string
		metrics  []string
	}{
		{name: "the last 30 days of everything by default", status: http.StatusOK,
			from: daysAgo(29), to: daysAgo(0), metrics: thunderdome.DailyStatMetrics},
		{name: "a range of some metrics", query: "from=2027-01-01&to=2027-03-01&metrics=games_new,%20teams_total",
			status: http.StatusOK, from: "2027-01-01", to: "2027-03-01", metrics: []string{"games_new", "teams_total"}},
		{name: "30 days up to the end", query: "to=2027-03-30", status: http.StatusOK,
			from: "2027-03-01", to: "2027-03-30", metrics: thunderdome.DailyStatMetrics},
		{name: "a single day", query: "from=2027-03-01&to=2027-03-01", status: http.StatusOK,
			from: "2027-03-01", to: "2027-03-01", metrics: thunderdome.DailyStatMetrics},
		{name: "no such day", query: "from=2027-02-30", status: http.StatusBadRequest},
		{name: "not a date", query: "to=yesterday", status: http.StatusBadRequest},
		{name: "ends before it starts", query: "from=2027-03-02&to=2027-03-01", status: http.StatusBadRequest},
		{name: "unknown metric", query: "metrics=games_new,secrets", status: http.StatusBadRequest},
		{name: "hides a database failure", err: assert.AnError, status: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &dailyStatsStub{err: tt.err}
			s := &Service{AdminDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			r := httptest.NewRequest(http.MethodGet, "/api/admin/stats/trends?"+tt.query, nil)
			r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "admin-id"))
			w := httptest.NewRecorder()

			s.handleAppStatsTrends()(w, r)

			require.Equal(t, tt.status, w.Code)
			assert.NotContains(t, w.Body.String(), assert.AnError.Error())
			if tt.status != http.StatusOK {
				return
			}
			assert.Equal(t, tt.from, stub.from)
			assert.Equal(t, tt.to, stub.to)
			assert.Equal(t, tt.metrics, stub.metrics)
			var body struct {
				Data []thunderdome.DailyStat `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, []thunderdome.DailyStat{{Day: "2027-03-01", Metric: "games_new", Value: 4, Estimated: true}}, body.Data)
		})
	}
}
