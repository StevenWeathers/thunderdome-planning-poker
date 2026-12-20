package orgapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type saveCheckinTimezoneStub struct {
	TeamDataSvc
	saved *string
}

func (s *saveCheckinTimezoneStub) TeamUpdateCheckinTimezone(_ context.Context, _ string, timezone string) error {
	s.saved = &timezone

	return nil
}

func TestHandleTeamCheckinTimezoneUpdate(t *testing.T) {
	validate = validator.New()

	strPtr := func(v string) *string { return &v }

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantSaved  *string
	}{
		{
			name:       "saves a time zone",
			body:       `{"timeZone":" Europe/London "}`,
			wantStatus: http.StatusOK,
			wantSaved:  strPtr("Europe/London"),
		},
		{name: "empty value removes it", body: `{"timeZone":""}`, wantStatus: http.StatusOK, wantSaved: strPtr("")},
		{name: "unknown time zone", body: `{"timeZone":"Mars/Olympus_Mons"}`, wantStatus: http.StatusBadRequest},
		{name: "server local time zone", body: `{"timeZone":"Local"}`, wantStatus: http.StatusBadRequest},
		{name: "invalid body", body: `nope`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &saveCheckinTimezoneStub{}
			s := &Service{TeamDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			req.SetPathValue("teamId", "6f1b0c2e-2d6a-4f0b-9a55-6c2f1a7d9b10")
			req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "session-user"))
			w := httptest.NewRecorder()

			s.handleTeamCheckinTimezoneUpdate()(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantSaved, stub.saved)
		})
	}
}
