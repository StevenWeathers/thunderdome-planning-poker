package userapi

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

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const digestTestTeamID = "0b8e4c7a-91f3-4a6e-8d2b-5e7c3f1a2b44"

type digestStub struct {
	DigestDataSvc
	setting      *thunderdome.DigestSetting
	frequency    string
	built        bool
	since, until time.Time
	withProjects bool
	user         string
}

func (d *digestStub) DigestSettingSave(_ context.Context, _ string, s *thunderdome.DigestSetting) error {
	d.setting = s
	return nil
}

func (d *digestStub) DigestMemberSave(_ context.Context, _ string, _ string, frequency string) error {
	d.frequency = frequency
	return nil
}

func (d *digestStub) DigestBuild(
	_ context.Context, _ string, userID string, since time.Time, until time.Time, withProjects bool,
) (*thunderdome.TeamDigest, error) {
	d.built, d.user, d.since, d.until, d.withProjects = true, userID, since, until, withProjects
	return &thunderdome.TeamDigest{}, nil
}

func digestRequest(method string, target string, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.SetPathValue("teamId", digestTestTeamID)

	return req.WithContext(context.WithValue(req.Context(), web.ContextKeyUserID, "viewer"))
}

func TestHandleDigestSettingSave(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name       string
		smtp       bool
		body       string
		wantStatus int
		want       *thunderdome.DigestSetting
	}{
		{
			name: "saves a schedule", smtp: true, wantStatus: http.StatusOK,
			body: `{"enabled":true,"weekdays":62,"sendHour":9,"timezone":"Europe/Paris"}`,
			want: &thunderdome.DigestSetting{Enabled: true, Weekdays: 62, SendHour: 9, Timezone: "Europe/Paris"},
		},
		{name: "needs email", smtp: false, body: `{"enabled":true,"weekdays":2,"sendHour":9}`, wantStatus: http.StatusBadRequest},
		{name: "needs a weekday", smtp: true, body: `{"enabled":true,"weekdays":0,"sendHour":9}`, wantStatus: http.StatusBadRequest},
		{name: "weekdays are a week", smtp: true, body: `{"weekdays":128,"sendHour":9}`, wantStatus: http.StatusBadRequest},
		{name: "hour is a day's", smtp: true, body: `{"weekdays":2,"sendHour":24}`, wantStatus: http.StatusBadRequest},
		{name: "zone must exist", smtp: true, body: `{"weekdays":2,"sendHour":9,"timezone":"Nowhere/City"}`, wantStatus: http.StatusBadRequest},
		{name: "Local is no zone", smtp: true, body: `{"weekdays":2,"sendHour":9,"timezone":"Local"}`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &digestStub{}
			s := &Service{DigestDataSvc: stub, Logger: otelzap.New(zap.NewNop()), Config: &Config{SMTPEnabled: tt.smtp}}
			w := httptest.NewRecorder()

			s.handleDigestSettingSave()(w, digestRequest(http.MethodPut, "/", tt.body))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.want, stub.setting)
		})
	}
}

func TestHandleDigestMemberSave(t *testing.T) {
	validate = validator.New()

	for frequency, wantStatus := range map[string]int{
		"every": http.StatusOK, "weekly": http.StatusOK, "off": http.StatusOK, "hourly": http.StatusBadRequest, "": http.StatusBadRequest,
	} {
		t.Run("frequency "+frequency, func(t *testing.T) {
			stub := &digestStub{}
			s := &Service{DigestDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
			w := httptest.NewRecorder()

			s.handleDigestMemberSave()(w, digestRequest(http.MethodPut, "/", `{"frequency":"`+frequency+`"}`))

			assert.Equal(t, wantStatus, w.Code)
			if wantStatus == http.StatusOK {
				assert.Equal(t, frequency, stub.frequency)
			} else {
				assert.Empty(t, stub.frequency)
			}
		})
	}
}

func TestHandleDigestGet(t *testing.T) {
	validate = validator.New()

	tests := []struct {
		name         string
		target       string
		projects     bool
		wantStatus   int
		wantDays     int
		wantProjects bool
	}{
		{name: "a day by default", target: "/", wantStatus: http.StatusOK, wantDays: 1},
		{name: "a week", target: "/?period=weekly", projects: true, wantStatus: http.StatusOK, wantDays: 7, wantProjects: true},
		{name: "unknown period", target: "/?period=monthly", wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &digestStub{}
			s := &Service{DigestDataSvc: stub, Logger: otelzap.New(zap.NewNop()), Config: &Config{FeatureProject: tt.projects}}
			w := httptest.NewRecorder()

			s.handleDigestGet()(w, digestRequest(http.MethodGet, tt.target, ""))

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Equal(t, tt.wantStatus == http.StatusOK, stub.built)
			if stub.built {
				assert.Equal(t, "viewer", stub.user, "built for who asks, so it holds what they can open")
				assert.Equal(t, tt.wantProjects, stub.withProjects)
				assert.InDelta(t, float64(tt.wantDays*24), stub.until.Sub(stub.since).Hours(), 1)
				assert.True(t, stub.until.After(time.Now()), "the window ends a little ahead of now")
			}
		})
	}
}
