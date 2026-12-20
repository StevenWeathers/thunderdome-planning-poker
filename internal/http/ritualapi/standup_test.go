package ritualapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestStandupRequestsRefused(t *testing.T) {
	validate = validator.New()
	s := &Service{Logger: otelzap.New(zap.NewNop())}
	const id = "4bb5a6b4-6a1a-4a1a-9a0a-0a8b1f6f7a10"
	start, step := s.handleStandupStart(nil), s.handleStandupStep(nil)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		body    string
	}{
		{"no one", start, `{"date":"2026-03-02","userIds":[]}`},
		{"someone twice", start, `{"date":"2026-03-02","userIds":["` + id + `","` + id + `"]}`},
		{"not a day", start, `{"date":"monday","userIds":["` + id + `"]}`},
		{"turns over an hour", start, `{"date":"2026-03-02","userIds":["` + id + `"],"timerSeconds":3601}`},
		{"a turn before the first", step, `{"position":-1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			tt.handler(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
