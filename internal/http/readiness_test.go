package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
)

// pingedBus is a bus that answers the readiness check as told
type pingedBus struct {
	wshub.MemoryBus
	err error
}

func (b *pingedBus) Ping(context.Context) error { return b.err }

func TestReadyCheck(t *testing.T) {
	tests := []struct {
		name       string
		cluster    *wshub.Cluster
		wantStatus int
		wantBody   string
	}{
		{name: "a node on its own is ready", wantStatus: http.StatusOK, wantBody: `"status": "ok"`},
		{name: "a bus that answers", cluster: &wshub.Cluster{Bus: &pingedBus{}}, wantStatus: http.StatusOK,
			wantBody: `"bus":"ok"`},
		{name: "a bus that can't say is taken as up", cluster: &wshub.Cluster{Bus: wshub.NewMemoryBus()},
			wantStatus: http.StatusOK, wantBody: `"bus":"ok"`},
		{name: "a bus that is down", cluster: &wshub.Cluster{Bus: &pingedBus{err: errors.New("down")}},
			wantStatus: http.StatusServiceUnavailable, wantBody: `"status":"unavailable"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{WsCluster: tt.cluster, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			s.handleReadyCheck()(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.wantBody)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		})
	}

	t.Run("the error of the bus is not given to whoever asks", func(t *testing.T) {
		s := &Service{WsCluster: &wshub.Cluster{Bus: &pingedBus{err: errors.New("dial nats://user:secret@host")}},
			Logger: otelzap.New(zap.NewNop())}
		w := httptest.NewRecorder()

		s.handleReadyCheck()(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))

		assert.NotContains(t, w.Body.String(), "secret")
	})
}
