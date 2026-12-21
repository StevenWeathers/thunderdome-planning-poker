package jobs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type storeStub struct {
	mu       sync.Mutex
	started  []string
	finished []string
	errors   []string
	runs     []*thunderdome.JobRun
	err      error
}

func (s *storeStub) JobStarted(_ context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started = append(s.started, name)
	return s.err
}

func (s *storeStub) JobFinished(_ context.Context, name string, errText string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finished = append(s.finished, name)
	s.errors = append(s.errors, errText)
	return s.err
}

func (s *storeStub) JobRuns(context.Context) ([]*thunderdome.JobRun, error) {
	return s.runs, s.err
}

func scheduler(store Store, secrets ...string) *Scheduler {
	return New(store, otelzap.New(zap.NewNop()), secrets...)
}

// runOnce runs a job until its first run is over, as the context has ended by then
func runOnce(s *Scheduler, job Job) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.add(job)
	s.loop(ctx, job)
}

func TestLoopRecordsEachRun(t *testing.T) {
	tests := []struct {
		name     string
		runErr   error
		storeErr error
		want     string
	}{
		{name: "a run that works"},
		{name: "a run that fails", runErr: errors.New("mail server is down"), want: "mail server is down"},
		{name: "a failure to record doesn't stop the job", storeErr: errors.New("database is down")},
		{name: "secrets are kept out", runErr: errors.New("login with hunter2 failed"), want: "login with [redacted] failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &storeStub{err: tt.storeErr}
			ran := 0

			runOnce(scheduler(store, "hunter2"), Job{Name: "digest", Every: time.Hour, Run: func(context.Context) error {
				ran++
				return tt.runErr
			}})

			assert.Equal(t, 1, ran)
			assert.Equal(t, []string{"digest"}, store.started)
			assert.Equal(t, []string{"digest"}, store.finished)
			assert.Equal(t, []string{tt.want}, store.errors)
		})
	}
}

func TestLoopRunsAgainWhenWoken(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	wake := make(chan struct{}, 1)
	wake <- struct{}{}
	ran := 0

	scheduler(&storeStub{}).loop(ctx, Job{Name: "a", Every: time.Hour, Wake: wake, Run: func(context.Context) error {
		ran++
		if ran == 2 {
			cancel()
		}
		return nil
	}})

	assert.Equal(t, 2, ran)
}

func TestLoopRunsAtAFixedRate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ran := 0
	started := time.Now()

	scheduler(&storeStub{}).loop(ctx, Job{Name: "a", Every: 100 * time.Millisecond, Run: func(context.Context) error {
		ran++
		if ran == 6 {
			cancel()
			return nil
		}
		time.Sleep(80 * time.Millisecond)
		return nil
	}})

	// about 500ms at a fixed rate, and 900ms were the wait to start after each run
	assert.Less(t, time.Since(started), 750*time.Millisecond)
}

func TestStartLeavesAJobThatIsOff(t *testing.T) {
	store := &storeStub{}
	s := scheduler(store)

	s.Start(context.Background(), Job{Name: "a", Every: time.Hour, Off: thunderdome.JobOffSMTP})

	statuses, err := s.Status(context.Background())
	require.NoError(t, err)
	require.Len(t, statuses, 1)
	assert.False(t, statuses[0].Enabled)
	assert.Equal(t, thunderdome.JobOffSMTP, statuses[0].DisabledReason)
	assert.False(t, statuses[0].Late)
	assert.Empty(t, store.started)
}

func TestStatus(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time { at := now.Add(-d); return &at }
	tests := []struct {
		name  string
		every time.Duration
		up    time.Duration
		off   string
		run   *thunderdome.JobRun
		late  bool
	}{
		{name: "ran within a few intervals", every: time.Hour, up: 24 * time.Hour,
			run: &thunderdome.JobRun{LastStartedAt: ago(2 * time.Hour)}},
		{name: "hasn't run in a few intervals", every: time.Hour, up: 24 * time.Hour,
			run: &thunderdome.JobRun{LastStartedAt: ago(4 * time.Hour)}, late: true},
		{name: "frequent jobs are given some minutes", every: 10 * time.Second, up: time.Hour,
			run: &thunderdome.JobRun{LastStartedAt: ago(4 * time.Minute)}},
		{name: "never ran but the app just started", every: time.Hour, up: time.Minute},
		{name: "never ran long after the app started", every: time.Hour, up: 4 * time.Hour, late: true},
		{name: "an old run just after a restart", every: time.Hour, up: time.Minute,
			run: &thunderdome.JobRun{LastStartedAt: ago(48 * time.Hour)}},
		{name: "off is never late", every: time.Hour, up: 24 * time.Hour, off: thunderdome.JobOffSMTP,
			run: &thunderdome.JobRun{LastStartedAt: ago(48 * time.Hour)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &storeStub{}
			if tt.run != nil {
				tt.run.Name = "a"
				tt.run.LastError = "boom"
				store.runs = []*thunderdome.JobRun{tt.run}
			}
			s := scheduler(store)
			s.now = func() time.Time { return now }
			s.startedAt = now.Add(-tt.up)
			s.add(Job{Name: "a", Every: tt.every, Off: tt.off})

			statuses, err := s.Status(context.Background())

			require.NoError(t, err)
			require.Len(t, statuses, 1)
			assert.Equal(t, tt.late, statuses[0].Late)
			if tt.run != nil {
				assert.Equal(t, tt.run.LastStartedAt, statuses[0].LastStartedAt)
				assert.Equal(t, "boom", statuses[0].LastError)
			}
		})
	}
}

func TestStatusStillListsJobsWhenRunsCantBeRead(t *testing.T) {
	s := scheduler(&storeStub{err: errors.New("down")})
	s.add(Job{Name: "a", Every: time.Hour})

	statuses, err := s.Status(context.Background())

	assert.Error(t, err)
	require.Len(t, statuses, 1)
	assert.Equal(t, "a", statuses[0].Name)
	assert.False(t, statuses[0].Late, "nothing is known of when it ran")
}

func TestRedact(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain text is kept", "535 authentication failed", "535 authentication failed"},
		{"addresses of web hooks", `Post "https://hooks.example.com/T00/secretpart": timeout`, `Post "[url]": timeout`},
		{"email addresses", "no such user jane.doe+x@example.co.uk here", "no such user [email] here"},
		{"named secrets", "bad password=abc123 token: xyz", "bad password=[redacted] token: [redacted]"},
		{"secrets in JSON", `{"token":"abc123"}`, `{"token":"[redacted]"}`},
		{"bearer tokens", "header Bearer eyJhbGciOi.abc rejected", "header Bearer [redacted] rejected"},
		{"known secrets", "key s3cr3tvalue refused", "key [redacted] refused"},
		{"lines are joined", "one\n\ttwo", "one two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Redact(tt.in, "s3cr3tvalue", ""))
		})
	}

	long := Redact(strings.Repeat("é", thunderdome.JobErrorMaxLength*2))
	assert.Equal(t, thunderdome.JobErrorMaxLength, len([]rune(long)))
}
