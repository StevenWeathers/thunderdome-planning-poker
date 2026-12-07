package retro

import (
	"context"
	"testing"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type extendPhaseStub struct {
	RetroDataSvc
	minutes   int
	timeStart time.Time
	err       error
}

func (s *extendPhaseStub) RetroExtendPhaseTime(_ context.Context, _ string, minutes int) (time.Time, error) {
	s.minutes = minutes
	return s.timeStart, s.err
}

func TestPhaseTimeExtend(t *testing.T) {
	timeStart := time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		value   string
		svcErr  error
		minutes int
		wantErr error
	}{
		{name: "adds time", value: `{"minutes":5}`, minutes: 5},
		{name: "no minutes", value: `{}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{name: "negative minutes", value: `{"minutes":-1}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{name: "too many minutes", value: `{"minutes":60}`, wantErr: thunderdome.ErrRetroInvalidPhaseExtension},
		{
			name: "untimed phase", value: `{"minutes":1}`, minutes: 1,
			svcErr: thunderdome.ErrRetroPhaseNotTimed, wantErr: thunderdome.ErrRetroPhaseNotTimed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &extendPhaseStub{timeStart: timeStart, err: tt.svcErr}
			s := &Service{RetroService: stub}

			_, msg, err, _ := s.PhaseTimeExtend(context.Background(), "retro", "user", tt.value)

			assert.Equal(t, tt.minutes, stub.minutes)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, msg)
				return
			}
			require.NoError(t, err)
			assert.JSONEq(t, `{"type":"phase_time_updated","value":"\"2026-05-09T12:00:00Z\"","userId":""}`, string(msg))
		})
	}
}

type editRetroStub struct {
	RetroDataSvc
	facilitatorCode string
	limits          thunderdome.RetroPhaseLimits
}

func (s *editRetroStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	return &thunderdome.Retro{AnonymousItems: true, Items: make([]*thunderdome.RetroItem, 0)}, nil
}

func (s *editRetroStub) EditRetro(_ string, _ string, _ string, facilitatorCode string, _ int, _ string, _ bool, _ bool, flow thunderdome.RetroFlowSettings) error {
	s.facilitatorCode = facilitatorCode
	s.limits = flow.PhaseLimits
	return nil
}

func TestEditRetroDoesNotBroadcastFacilitatorCode(t *testing.T) {
	stub := &editRetroStub{}
	s := &Service{RetroService: stub}

	_, msg, err, _ := s.EditRetro(context.Background(), "retro", "user",
		`{"retroName":"Retro","joinCode":"join","facilitatorCode":"top-secret"}`)

	require.NoError(t, err)
	assert.Equal(t, "top-secret", stub.facilitatorCode, "the code is still saved")
	assert.NotContains(t, string(msg), "top-secret")
	assert.Contains(t, string(msg), "join", "participants still receive the join code")
}

type completedEmailStub struct {
	RetroDataSvc
	users []*thunderdome.RetroUser
}

func (s *completedEmailStub) RetroGetCompletedEmailUsers(context.Context, string) ([]*thunderdome.RetroUser, error) {
	return s.users, nil
}

type templateStub struct{}

func (templateStub) GetTemplateByID(context.Context, string) (*thunderdome.RetroTemplate, error) {
	return &thunderdome.RetroTemplate{}, nil
}

type overviewMailer struct {
	sent []string
}

func (m *overviewMailer) SendRetroOverview(_ *thunderdome.Retro, _ *thunderdome.RetroTemplate, _ string, email string) error {
	m.sent = append(m.sent, email)
	return nil
}

func TestSendCompletedEmails(t *testing.T) {
	tests := []struct {
		name  string
		users []*thunderdome.RetroUser
		want  []string
	}{
		{
			name:  "emails the attendees it is given",
			users: []*thunderdome.RetroUser{{Name: "A", Email: "a@example.com"}, {Name: "B", Email: "b@example.com"}},
			want:  []string{"a@example.com", "b@example.com"},
		},
		{name: "emails no one when everyone opted out", users: []*thunderdome.RetroUser{}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mailer := &overviewMailer{}
			s := &Service{
				RetroService:    &completedEmailStub{users: tt.users},
				TemplateService: templateStub{},
				EmailService:    mailer,
				logger:          otelzap.New(zap.NewNop()),
			}

			s.SendCompletedEmails(&thunderdome.Retro{ID: "retro"})

			assert.Equal(t, tt.want, mailer.sent)
		})
	}
}

type advancePhaseStub struct {
	RetroDataSvc
	users []*thunderdome.RetroUser
	err   error
}

func (s *advancePhaseStub) RetroAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &thunderdome.Retro{ID: retroID, Phase: phase}, nil
}

func (s *advancePhaseStub) RetroAutoAdvancePhase(retroID string, phase string) (*thunderdome.Retro, error) {
	return s.RetroAdvancePhase(retroID, phase)
}

func (s *advancePhaseStub) RetroGetCompletedEmailUsers(context.Context, string) ([]*thunderdome.RetroUser, error) {
	return s.users, nil
}

type notifyingMailer struct {
	sent chan string
}

func (m *notifyingMailer) SendRetroOverview(_ *thunderdome.Retro, _ *thunderdome.RetroTemplate, _ string, email string) error {
	m.sent <- email
	return nil
}

func TestAdvancePhaseEvents(t *testing.T) {
	events := map[string]func(*Service) func(context.Context, string, string, string) (any, []byte, error, bool){
		"advance_phase": func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
			return s.AdvancePhase
		},
		"phase_time_ran_out": func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
			return s.PhaseTimeout
		},
		"phase_all_ready": func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
			return s.PhaseAllReady
		},
	}

	for name, handler := range events {
		t.Run(name+" tells everyone the new phase", func(t *testing.T) {
			s := &Service{RetroService: &advancePhaseStub{}}

			_, msg, err, _ := handler(s)(context.Background(), "retro", "user", `{"phase":"vote"}`)

			require.NoError(t, err)
			assert.Contains(t, string(msg), "phase_updated")
			assert.Contains(t, string(msg), `\"phase\":\"vote\"`)
		})

		t.Run(name+" refuses an unknown phase", func(t *testing.T) {
			s := &Service{RetroService: &advancePhaseStub{err: thunderdome.ErrRetroInvalidPhase}}

			_, msg, err, _ := handler(s)(context.Background(), "retro", "user", `{"phase":"nope"}`)

			assert.ErrorIs(t, err, thunderdome.ErrRetroInvalidPhase)
			assert.Nil(t, msg)
		})

		t.Run(name+" emails attendees when the retro completes", func(t *testing.T) {
			mailer := &notifyingMailer{sent: make(chan string, 1)}
			s := &Service{
				RetroService:    &advancePhaseStub{users: []*thunderdome.RetroUser{{Name: "A", Email: "a@example.com"}}},
				TemplateService: templateStub{},
				EmailService:    mailer,
				logger:          otelzap.New(zap.NewNop()),
			}

			_, _, err, _ := handler(s)(context.Background(), "retro", "user", `{"phase":"completed"}`)

			require.NoError(t, err)
			select {
			case email := <-mailer.sent:
				assert.Equal(t, "a@example.com", email)
			case <-time.After(2 * time.Second):
				t.Fatal("completion email was not sent")
			}
		})
	}
}

func TestAutoAdvanceBeatenToIsRefusedWithoutAnEvent(t *testing.T) {
	for name, handler := range map[string]func(*Service) func(context.Context, string, string, string) (any, []byte, error, bool){
		"phase_time_ran_out": func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
			return s.PhaseTimeout
		},
		"phase_all_ready": func(s *Service) func(context.Context, string, string, string) (any, []byte, error, bool) {
			return s.PhaseAllReady
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := &Service{RetroService: &advancePhaseStub{err: thunderdome.ErrRetroPhaseAlreadyChanged}}

			_, msg, err, _ := handler(s)(context.Background(), "retro", "user", `{"phase":"group"}`)

			// an error keeps the hub from broadcasting the phase again
			assert.ErrorIs(t, err, thunderdome.ErrRetroPhaseAlreadyChanged)
			assert.Nil(t, msg)
		})
	}
}
