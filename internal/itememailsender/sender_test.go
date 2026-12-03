package itememailsender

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

type fakeQueue struct {
	queued []thunderdome.QueuedItemEmail
	sent   []string
	failed []string
}

func (q *fakeQueue) ItemEmailClaim(
	_ context.Context, _ int, _ time.Duration, _ int,
) ([]thunderdome.QueuedItemEmail, error) {
	return q.queued, nil
}

func (q *fakeQueue) ItemEmailSent(_ context.Context, id string) error {
	q.sent = append(q.sent, id)
	return nil
}

func (q *fakeQueue) ItemEmailFailed(_ context.Context, id string, reason string) error {
	q.failed = append(q.failed, id+":"+reason)
	return nil
}

type fakeEmail struct{ fail map[string]error }

func (e fakeEmail) SendItemNotification(n thunderdome.QueuedItemEmail) error { return e.fail[n.ID] }

func TestRunOnce(t *testing.T) {
	queue := &fakeQueue{queued: []thunderdome.QueuedItemEmail{{ID: "a"}, {ID: "b"}}}
	sender := &Sender{
		Queue: queue, Email: fakeEmail{fail: map[string]error{"b": errors.New("smtp down")}},
		Logger: otelzap.New(zap.NewNop()),
	}

	sender.RunOnce(context.Background())

	assert.Equal(t, []string{"a"}, queue.sent)
	assert.Equal(t, []string{"b:smtp down"}, queue.failed)
}
