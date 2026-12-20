package checkinreminder

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type store struct {
	notified map[string][]string
}

func (s *store) CheckinReminderClaimDue(context.Context, time.Time) ([]*thunderdome.CheckinReminderTeam, error) {
	return []*thunderdome.CheckinReminderTeam{{ID: "broken"}, {ID: "t1", Name: "Squad", Date: "2026-03-02"}}, nil
}

func (s *store) CheckinReminderRecipients(_ context.Context, teamID string, _ string,
) ([]*thunderdome.CheckinReminderRecipient, error) {
	if teamID == "broken" {
		return nil, assert.AnError
	}

	return []*thunderdome.CheckinReminderRecipient{
		{UserID: "u1", Name: "Thor", Email: "thor@example.com"}, {UserID: "u2", Name: "Loki"},
	}, nil
}

func (s *store) CheckinReminderNotify(_ context.Context, teamID string, userIDs []string) error {
	s.notified[teamID] = userIDs
	return nil
}

type emails []string

func (e *emails) SendCheckinReminder(_ string, teamName string, _ string, userEmail string) error {
	*e = append(*e, teamName+" "+userEmail)
	return nil
}

func TestRunOnce(t *testing.T) {
	run := func(email Email) *store {
		s := &store{notified: map[string][]string{}}
		(&Runner{Store: s, Email: email, Logger: otelzap.New(zap.NewNop())}).RunOnce(context.Background())
		return s
	}

	t.Run("reminds in the app, and by email those who verified one", func(t *testing.T) {
		sent := &emails{}
		s := run(sent)

		assert.Equal(t, map[string][]string{"t1": {"u1", "u2"}}, s.notified, "one team failing doesn't stop the next")
		assert.Equal(t, emails{"Squad thor@example.com"}, *sent)
	})

	t.Run("without email, only in the app", func(t *testing.T) {
		assert.Len(t, run(nil).notified["t1"], 2)
	})
}
