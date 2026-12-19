package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestReviewReminderEmail(t *testing.T) {
	s := New(&Config{AppURL: "https://example.com/"}, otelzap.New(zap.NewNop()))
	for kind, want := range map[string]string{
		thunderdome.NotificationTypeReviewDue:     "You have reviews to write in Q1 that are due soon.",
		thunderdome.NotificationTypeReviewOverdue: "You have overdue reviews to write in Q1.",
	} {
		n := thunderdome.QueuedItemEmail{Type: kind, ReviewCycleName: "Q1", UserName: "Ann", UserEmail: "ann@example.com"}
		assert.Equal(t, want, reviewReminderSummary(n))
		assert.Equal(t, "https://example.com/my-work", s.reviewReminderBody(n).Actions[0].Button.Link)
		assert.NoError(t, s.SendItemNotification(n), "nothing is sent without SMTP")
	}
}
