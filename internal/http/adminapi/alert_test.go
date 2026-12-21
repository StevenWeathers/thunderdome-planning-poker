package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type alertStoreStub struct {
	AlertDataSvc
	active   []*thunderdome.Alert
	readErr  error
	writeErr error
	written  []thunderdome.Alert
}

func (s *alertStoreStub) GetActiveAlerts(context.Context) ([]*thunderdome.Alert, error) {
	return s.active, s.readErr
}

func (s *alertStoreStub) AlertsCreate(_ context.Context, a thunderdome.Alert) error {
	s.written = append(s.written, a)
	return s.writeErr
}

func (s *alertStoreStub) AlertsUpdate(_ context.Context, a thunderdome.Alert) error {
	s.written = append(s.written, a)
	return s.writeErr
}

func alertNamed(id string, start time.Time, end time.Time) *thunderdome.Alert {
	a := &thunderdome.Alert{ID: id, Active: true}
	if !start.IsZero() {
		a.StartsAt = &start
	}
	if !end.IsZero() {
		a.EndsAt = &end
	}
	return a
}

func alertIDs(alerts []*thunderdome.Alert) []string {
	ids := make([]string, 0)
	for _, a := range alerts {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestAlertCacheAppliesTimesWhenServing(t *testing.T) {
	now := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	store := &alertStoreStub{active: []*thunderdome.Alert{
		alertNamed("always", time.Time{}, time.Time{}),
		alertNamed("later", now.Add(time.Hour), time.Time{}),
		alertNamed("ending", time.Time{}, now.Add(time.Hour)),
	}}
	cache := &AlertCache{}

	assert.NotNil(t, cache.Live(now), "an empty list rather than null")

	require.NoError(t, cache.Refresh(context.Background(), store))

	assert.Equal(t, []string{"always", "ending"}, alertIDs(cache.Live(now)))
	assert.Equal(t, []string{"always", "later"}, alertIDs(cache.Live(now.Add(time.Hour))),
		"without another read of the database")
}

func TestAlertCacheKeepsAlertsWhenTheReadFails(t *testing.T) {
	store := &alertStoreStub{active: []*thunderdome.Alert{{ID: "kept", Active: true}}}
	cache := &AlertCache{}
	require.NoError(t, cache.Refresh(context.Background(), store))

	store.active, store.readErr = nil, errors.New("database down")

	assert.Error(t, cache.Refresh(context.Background(), store))
	assert.Equal(t, []string{"kept"}, alertIDs(cache.Live(time.Now())))
}

func TestAlertCacheRefreshesPeriodically(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &alertStoreStub{}
		cache := &AlertCache{}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			cache.Run(ctx, store, otelzap.New(zap.NewNop()))
		}()
		synctest.Wait()

		// as if another instance made an alert
		store.active = []*thunderdome.Alert{{ID: "elsewhere", Active: true}}
		time.Sleep(AlertRefreshInterval - time.Second)
		synctest.Wait()
		assert.Empty(t, cache.Live(time.Now()))

		time.Sleep(time.Second)
		synctest.Wait()
		assert.Equal(t, []string{"elsewhere"}, alertIDs(cache.Live(time.Now())))

		cancel()
		<-done
	})
}

func TestAlertWrites(t *testing.T) {
	const alertID = "9b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"
	start := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	body := func(extra string) string {
		return `{"name":"maintenance","type":"INFO","content":"soon","active":true` + extra + `}`
	}
	handlers := []struct {
		name   string
		id     string
		handle func(*Service) http.HandlerFunc
	}{
		{"create", "", (*Service).handleAlertCreate},
		{"update", alertID, (*Service).handleAlertUpdate},
	}
	tests := []struct {
		name     string
		body     string
		writeErr error
		status   int
		starts   *time.Time
		ends     *time.Time
	}{
		{"without times", body(""), nil, http.StatusOK, nil, nil},
		{"with null times", body(`,"startsAt":null,"endsAt":null`), nil, http.StatusOK, nil, nil},
		{
			"with times in another zone", body(`,"startsAt":"2027-01-10T07:00:00-05:00","endsAt":"2027-01-10T13:00:00Z"`),
			nil, http.StatusOK, &start, &end,
		},
		{"with a time that is not one", body(`,"startsAt":"tomorrow"`), nil, http.StatusBadRequest, nil, nil},
		{
			"ending before it starts", body(`,"startsAt":"2027-01-10T13:00:00Z","endsAt":"2027-01-10T12:00:00Z"`),
			thunderdome.ErrAlertEndNotAfterStart, http.StatusBadRequest, &end, &start,
		},
	}

	for _, h := range handlers {
		for _, tt := range tests {
			t.Run(h.name+" "+tt.name, func(t *testing.T) {
				ActiveAlerts = &AlertCache{}
				store := &alertStoreStub{
					writeErr: tt.writeErr,
					active: []*thunderdome.Alert{
						{ID: "live", Active: true},
						alertNamed("scheduled", time.Now().Add(time.Hour), time.Time{}),
					},
				}
				s := &Service{AlertDataSvc: store, Logger: otelzap.New(zap.NewNop())}
				r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
				r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "admin-id"))
				r.SetPathValue("alertId", h.id)
				w := httptest.NewRecorder()

				h.handle(s)(w, r)

				assert.Equal(t, tt.status, w.Code, w.Body.String())
				if tt.writeErr != nil {
					assert.Contains(t, w.Body.String(), "ALERT_END_NOT_AFTER_START")
				}
				if tt.status != http.StatusOK {
					return
				}
				require.Len(t, store.written, 1)
				written := store.written[0]
				assert.Equal(t, h.id, written.ID)
				for _, pair := range [][2]*time.Time{{tt.starts, written.StartsAt}, {tt.ends, written.EndsAt}} {
					if pair[0] == nil {
						assert.Nil(t, pair[1])
					} else if assert.NotNil(t, pair[1]) {
						assert.True(t, pair[0].Equal(*pair[1]), "%s is not %s", pair[1], pair[0])
					}
				}
				var res struct {
					Data []thunderdome.Alert `json:"data"`
				}
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
				require.Len(t, res.Data, 1, "only the alerts that are live")
				assert.Equal(t, "live", res.Data[0].ID)
			})
		}
	}
}
