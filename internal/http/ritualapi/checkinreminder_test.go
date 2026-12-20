package ritualapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type reminderStub struct {
	CheckinDataSvc
	saved string
}

func (s *reminderStub) CheckinReminderSave(_ context.Context, _ string, enabled bool, sendTime string, _ time.Time,
) (*thunderdome.CheckinReminderSetting, error) {
	s.saved = sendTime
	return &thunderdome.CheckinReminderSetting{Enabled: enabled, SendTime: sendTime}, nil
}

func TestHandleCheckinReminderSave(t *testing.T) {
	validate = validator.New()
	tests := []struct {
		name string
		body string
		code int
	}{
		{"saves a time of day", `{"enabled":true,"sendTime":"09:30"}`, http.StatusOK},
		{"refuses no time", `{"enabled":true}`, http.StatusBadRequest},
		{"refuses a time that isn't one", `{"enabled":true,"sendTime":"24:00"}`, http.StatusBadRequest},
		{"refuses a time without its zero", `{"enabled":true,"sendTime":"9:30"}`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &reminderStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), CheckinDataSvc: stub}
			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", "4bb5a6b4-6a1a-4a1a-9a0a-0a8b1f6f7a10")
			w := httptest.NewRecorder()

			s.handleCheckinReminderSave()(w, req)

			assert.Equal(t, tt.code, w.Code, w.Body.String())
			assert.Equal(t, tt.code == http.StatusOK, stub.saved != "")
		})
	}
}
