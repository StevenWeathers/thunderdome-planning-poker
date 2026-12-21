// Package jobs runs the app's background jobs, and records each run so that admins can see how they are doing
package jobs

import (
	"context"
	"sync"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// recordTimeout bounds how long recording a run can hold up the job
	recordTimeout = 5 * time.Second
	// lateIntervals is how many of its intervals a job can go without running before it is late, and lateAtLeast the
	// least time given, so that frequent jobs aren't flagged for one slow run
	lateIntervals = 3
	lateAtLeast   = 5 * time.Minute
)

// Store is where runs are recorded
type Store interface {
	JobStarted(ctx context.Context, name string) error
	// JobFinished records the end of a run, errText being empty when it worked
	JobFinished(ctx context.Context, name string, errText string) error
	JobRuns(ctx context.Context) ([]*thunderdome.JobRun, error)
}

// Job is something run now and then for as long as the app is
type Job struct {
	Name string
	// Every is how long from the start of one run to the next, a run that takes longer being followed at once
	Every time.Duration
	// Off is why the job isn't run here, one of the thunderdome.JobOff codes, and empty for one that is
	Off string
	// Run does one run, returning what went wrong
	Run func(ctx context.Context) error
	// Delay is how long to wait before the first run
	Delay time.Duration
	// Next is how long to wait after a run ending at now, when that isn't simply Every
	Next func(now time.Time) time.Duration
	// Wake runs the job early, and may be nil
	Wake <-chan struct{}
}

// Scheduler runs jobs and knows which there are
type Scheduler struct {
	store     Store
	logger    *otelzap.Logger
	secrets   []string
	now       func() time.Time
	startedAt time.Time

	mu   sync.Mutex
	jobs []Job
}

// New makes a scheduler, which keeps the secrets out of the errors it records
func New(store Store, logger *otelzap.Logger, secrets ...string) *Scheduler {
	return &Scheduler{store: store, logger: logger, secrets: secrets, now: time.Now, startedAt: time.Now()}
}

// Start lists the job and, unless it is off, runs it until the context ends
func (s *Scheduler) Start(ctx context.Context, job Job) {
	s.add(job)
	if job.Off == "" {
		go s.loop(ctx, job)
	}
}

func (s *Scheduler) add(job Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = append(s.jobs, job)
}

func (s *Scheduler) loop(ctx context.Context, job Job) {
	if job.Delay > 0 {
		select {
		case <-ctx.Done():
			return
		case <-time.After(job.Delay):
		}
	}

	// the ticker is started before the first run, so that how long runs take doesn't push the later ones back
	ticker := time.NewTicker(job.Every)
	defer ticker.Stop()

	for {
		s.run(ctx, job)

		next := ticker.C
		if job.Next != nil {
			next = time.After(job.Next(s.now()))
		}
		select {
		case <-ctx.Done():
			return
		case <-job.Wake:
		case <-next:
		}
	}
}

func (s *Scheduler) run(ctx context.Context, job Job) {
	s.record(ctx, job.Name, func(ctx context.Context) error { return s.store.JobStarted(ctx, job.Name) })

	errText := ""
	if err := job.Run(ctx); err != nil {
		errText = Redact(err.Error(), s.secrets...)
	}

	s.record(ctx, job.Name, func(ctx context.Context) error { return s.store.JobFinished(ctx, job.Name, errText) })
}

// record writes what it can of a run. The job carries on whether or not it could.
func (s *Scheduler) record(ctx context.Context, name string, write func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if err := write(ctx); err != nil {
		s.logger.Ctx(ctx).Error("record background job run error", zap.Error(err), zap.String("job", name))
	}
}

// Status lists the jobs in the order they were started, with their latest runs. The jobs are listed even when their
// runs can't be read, along with the error.
func (s *Scheduler) Status(ctx context.Context) ([]*thunderdome.JobStatus, error) {
	runs, err := s.store.JobRuns(ctx)
	latest := make(map[string]*thunderdome.JobRun, len(runs))
	for _, run := range runs {
		latest[run.Name] = run
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	statuses := make([]*thunderdome.JobStatus, 0, len(s.jobs))
	for _, job := range s.jobs {
		status := &thunderdome.JobStatus{Name: job.Name, Enabled: job.Off == "", DisabledReason: job.Off}
		// one that hasn't run since the app started is given as long from then as one that has from its run
		since := s.startedAt
		if run := latest[job.Name]; run != nil {
			status.LastStartedAt = run.LastStartedAt
			status.LastFinishedAt = run.LastFinishedAt
			status.LastError = run.LastError
			status.LastErrorAt = run.LastErrorAt
			if run.LastStartedAt != nil && run.LastStartedAt.After(since) {
				since = *run.LastStartedAt
			}
		}
		allowed := max(lateIntervals*job.Every, lateAtLeast)
		status.Late = err == nil && status.Enabled && s.now().Sub(since) > allowed
		statuses = append(statuses, status)
	}

	return statuses, err
}
