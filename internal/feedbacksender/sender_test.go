package feedbacksender

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type queueStub struct {
	synced int
	emails []thunderdome.QueuedFeedbackEmail
	sent   []string
	failed []string
}

func (q *queueStub) SyncFeedbackStatuses(context.Context) error { q.synced++; return nil }

func (q *queueStub) ClaimFeedbackEmails(context.Context, int, time.Duration, int) ([]thunderdome.QueuedFeedbackEmail, error) {
	return q.emails, nil
}

func (q *queueStub) FeedbackEmailSent(_ context.Context, id string) error {
	q.sent = append(q.sent, id)
	return nil
}

func (q *queueStub) FeedbackEmailFailed(_ context.Context, id string, _ string) error {
	q.failed = append(q.failed, id)
	return nil
}

type emailStub struct{ fail string }

func (e emailStub) SendFeedbackStatus(n thunderdome.QueuedFeedbackEmail) error {
	if n.ID == e.fail {
		return errors.New("smtp down")
	}

	return nil
}

func TestRunOnce(t *testing.T) {
	logger := otelzap.New(zap.NewNop())
	emails := []thunderdome.QueuedFeedbackEmail{{ID: "a"}, {ID: "b"}}

	t.Run("syncs, then records what was sent and what failed", func(t *testing.T) {
		q := &queueStub{emails: emails}
		(&Sender{Queue: q, Email: emailStub{fail: "b"}, Logger: logger}).RunOnce(context.Background())
		assert.Equal(t, 1, q.synced)
		assert.Equal(t, []string{"a"}, q.sent)
		assert.Equal(t, []string{"b"}, q.failed)
	})

	t.Run("where mail isn't sent, statuses are still kept in step", func(t *testing.T) {
		q := &queueStub{emails: emails}
		(&Sender{Queue: q, Logger: logger}).RunOnce(context.Background())
		assert.Equal(t, 1, q.synced)
		assert.Empty(t, q.sent)
		assert.Empty(t, q.failed)
	})
}
