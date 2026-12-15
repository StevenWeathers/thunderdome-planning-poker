package teamdigest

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

type fakeStore struct {
	teams      []string
	recipients []*thunderdome.DigestRecipient
	digests    map[string]*thunderdome.TeamDigest
	since      map[string]time.Time
	marked     []string
	claimErr   error
}

func (f *fakeStore) DigestClaimDue(context.Context, time.Time) ([]string, error) {
	return f.teams, f.claimErr
}

func (f *fakeStore) DigestRecipients(context.Context, string, time.Time) ([]*thunderdome.DigestRecipient, error) {
	return f.recipients, nil
}

func (f *fakeStore) DigestBuild(
	_ context.Context, _ string, userID string, since time.Time, _ time.Time, _ bool,
) (*thunderdome.TeamDigest, error) {
	f.since[userID] = since
	return f.digests[userID], nil
}

func (f *fakeStore) DigestMarkSent(_ context.Context, _ string, userID string, _ time.Time) error {
	f.marked = append(f.marked, userID)
	return nil
}

type fakeEmail struct {
	sent []string
	fail map[string]bool
}

func (f *fakeEmail) SendTeamDigest(_ *thunderdome.TeamDigest, _ string, email string) error {
	if f.fail[email] {
		return errors.New("smtp down")
	}
	f.sent = append(f.sent, email)
	return nil
}

func TestRunOnce(t *testing.T) {
	now := time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	full := &thunderdome.TeamDigest{CheckinTotal: 1}
	store := &fakeStore{
		teams: []string{"team"},
		recipients: []*thunderdome.DigestRecipient{
			{UserID: "new", Email: "new@example.com"},
			{UserID: "empty", Email: "empty@example.com"},
			{UserID: "failing", Email: "failing@example.com"},
			{UserID: "old", Email: "old@example.com", Since: now.AddDate(0, 0, -30)},
			{UserID: "recent", Email: "recent@example.com", Since: now.Add(-48 * time.Hour)},
		},
		digests: map[string]*thunderdome.TeamDigest{
			"new": full, "empty": {}, "failing": full, "old": full, "recent": full,
		},
		since: map[string]time.Time{},
	}
	mail := &fakeEmail{fail: map[string]bool{"failing@example.com": true}}

	(&Runner{Store: store, Email: mail, Logger: otelzap.New(zap.NewNop()), Now: func() time.Time { return now }}).
		RunOnce(context.Background())

	assert.Equal(t, []string{"new@example.com", "old@example.com", "recent@example.com"}, mail.sent,
		"an empty digest isn't sent and a failure doesn't stop the rest")
	assert.Equal(t, []string{"new", "old", "recent"}, store.marked, "only what was sent is marked sent")
	assert.Equal(t, now.Add(-24*time.Hour), store.since["new"], "a first digest looks back a day")
	assert.Equal(t, now.AddDate(0, 0, -thunderdome.DigestMaxDays), store.since["old"], "and never more than a week")
	assert.Equal(t, now.Add(-48*time.Hour), store.since["recent"], "otherwise since the last one")
}

func TestRunOnceClaimError(t *testing.T) {
	store := &fakeStore{claimErr: errors.New("db down")}
	mail := &fakeEmail{}

	(&Runner{Store: store, Email: mail, Logger: otelzap.New(zap.NewNop())}).RunOnce(context.Background())

	assert.Empty(t, mail.sent)
}
