package invitesender

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type fakeQueue struct {
	queued  []thunderdome.QueuedInvite
	kinds   []string
	sent    []string
	failed  []string
	dropped []string
	claimed []string
}

func (q *fakeQueue) InviteSendClaim(
	_ context.Context, kinds []string, maxAttempts int, retryDelay time.Duration, limit int,
) ([]thunderdome.QueuedInvite, error) {
	q.kinds = kinds
	q.claimed = []string{fmt.Sprint(maxAttempts), retryDelay.String(), fmt.Sprint(limit)}
	return q.queued, nil
}

func (q *fakeQueue) InviteSendSent(_ context.Context, kind string, id string) error {
	q.sent = append(q.sent, kind+":"+id)
	return nil
}

func (q *fakeQueue) InviteSendFailed(_ context.Context, kind string, id string, reason string) error {
	q.failed = append(q.failed, kind+":"+id+":"+reason)
	return nil
}

func (q *fakeQueue) InviteSendGone(_ context.Context, kind string, id string) error {
	q.dropped = append(q.dropped, kind+":"+id)
	return nil
}

type fakeCodes struct{}

func (fakeCodes) InviteCodeIssue(_ context.Context, _ string, _ string) (string, error) {
	return "code", nil
}

type fakeTeams struct{ err error }

func (t fakeTeams) TeamUserGetInviteByID(_ context.Context, id string) (thunderdome.TeamUserInvite, error) {
	return thunderdome.TeamUserInvite{InviteID: id, TeamID: "t1", Email: "thor@example.com"}, t.err
}

func (fakeTeams) TeamGetByID(_ context.Context, _ string) (*thunderdome.Team, error) {
	return &thunderdome.Team{Name: "Avengers"}, nil
}

type fakeProjects struct{}

func (fakeProjects) ProjectUserGetInviteByID(_ context.Context, id string) (thunderdome.ProjectUserInvite, error) {
	return thunderdome.ProjectUserInvite{InviteID: id, ProjectName: "Apollo", Email: "loki@example.com"}, nil
}

type fakeEmail struct {
	sent []string
	err  error
}

func (e *fakeEmail) SendTeamInvite(name string, to string, code string) error {
	e.sent = append(e.sent, "team:"+name+":"+to+":"+code)
	return e.err
}

func (e *fakeEmail) SendOrganizationInvite(string, string, string) error { return e.err }

func (e *fakeEmail) SendDepartmentInvite(string, string, string, string) error { return e.err }

func (e *fakeEmail) SendProjectInvite(name string, to string, code string) error {
	e.sent = append(e.sent, "project:"+name+":"+to+":"+code)
	return e.err
}

func TestRunOnce(t *testing.T) {
	team := thunderdome.QueuedInvite{Kind: thunderdome.InviteKindTeam, InviteID: "i1"}
	project := thunderdome.QueuedInvite{Kind: thunderdome.InviteKindProject, InviteID: "i2"}

	tests := []struct {
		name        string
		queued      []thunderdome.QueuedInvite
		teamErr     error
		emailErr    error
		wantEmail   []string
		wantSent    []string
		wantFailed  []string
		wantDropped []string
	}{
		{name: "sends with a new code and marks it sent", queued: []thunderdome.QueuedInvite{team, project},
			wantEmail: []string{"team:Avengers:thor@example.com:code", "project:Apollo:loki@example.com:code"},
			wantSent:  []string{"TEAM:i1", "PROJECT:i2"}},
		{name: "an invite that is gone is dropped", queued: []thunderdome.QueuedInvite{team}, teamErr: sql.ErrNoRows,
			wantDropped: []string{"TEAM:i1"}},
		{name: "a failed send is kept for a retry", queued: []thunderdome.QueuedInvite{team},
			emailErr: errors.New("smtp timeout"), wantEmail: []string{"team:Avengers:thor@example.com:code"},
			wantFailed: []string{"TEAM:i1:smtp timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue := &fakeQueue{queued: tt.queued}
			email := &fakeEmail{err: tt.emailErr}
			s := &Sender{
				Queue: queue, Codes: fakeCodes{}, Teams: fakeTeams{err: tt.teamErr}, Projects: fakeProjects{},
				Email: email, Logger: otelzap.New(zap.NewNop()), ProjectsEnabled: true,
			}

			s.RunOnce(context.Background())

			assert.Equal(t, tt.wantEmail, email.sent)
			assert.Equal(t, tt.wantSent, queue.sent)
			assert.Equal(t, tt.wantFailed, queue.failed)
			assert.Equal(t, tt.wantDropped, queue.dropped)
		})
	}
}

func TestKinds(t *testing.T) {
	assert.Equal(t, []string{"TEAM"}, (&Sender{}).kinds())
	assert.Equal(t, []string{"TEAM", "ORGANIZATION", "DEPARTMENT", "PROJECT"},
		(&Sender{OrganizationsEnabled: true, ProjectsEnabled: true}).kinds())
}

func TestRunOnceClaimsWithTheConfiguredLimits(t *testing.T) {
	queue := &fakeQueue{}
	s := &Sender{
		Queue: queue, Logger: otelzap.New(zap.NewNop()), MaxAttempts: 3, RetryDelay: 20 * time.Minute, BatchSize: 25,
	}

	s.RunOnce(context.Background())

	assert.Equal(t, []string{"3", "20m0s", "25"}, queue.claimed)
}
