// Package invitesender emails again the invites queued by the migration that moved invite links from the invite's ID to
// a code, as the old links no longer open anything
package invitesender

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// interval is how often the queue is looked at
const interval = time.Minute

// Queue is where the invites to send are kept
type Queue interface {
	InviteSendClaim(
		ctx context.Context, kinds []string, maxAttempts int, retryDelay time.Duration, limit int,
	) ([]thunderdome.QueuedInvite, error)
	InviteSendSent(ctx context.Context, kind string, inviteID string) error
	InviteSendFailed(ctx context.Context, kind string, inviteID string, reason string) error
	InviteSendGone(ctx context.Context, kind string, inviteID string) error
}

// Codes issues the codes in invite links
type Codes interface {
	InviteCodeIssue(ctx context.Context, kind string, inviteID string) (string, error)
}

// Teams looks up team invites
type Teams interface {
	TeamUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.TeamUserInvite, error)
	TeamGetByID(ctx context.Context, teamID string) (*thunderdome.Team, error)
}

// Organizations looks up organization and department invites
type Organizations interface {
	OrganizationUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.OrganizationUserInvite, error)
	OrganizationGetByID(ctx context.Context, orgID string) (*thunderdome.Organization, error)
	DepartmentUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.DepartmentUserInvite, error)
	DepartmentGetByID(ctx context.Context, departmentID string) (*thunderdome.Department, error)
}

// Projects looks up project invites
type Projects interface {
	ProjectUserGetInviteByID(ctx context.Context, inviteID string) (thunderdome.ProjectUserInvite, error)
}

// Email sends the invite emails
type Email interface {
	SendTeamInvite(teamName string, userEmail string, code string) error
	SendOrganizationInvite(organizationName string, userEmail string, code string) error
	SendDepartmentInvite(organizationName string, departmentName string, userEmail string, code string) error
	SendProjectInvite(projectName string, userEmail string, code string) error
}

// Sender sends the queued invites. Nothing is sent without Email being set up to, as the queue is kept until it is.
type Sender struct {
	Queue         Queue
	Codes         Codes
	Teams         Teams
	Organizations Organizations
	Projects      Projects
	Email         Email
	Logger        *otelzap.Logger
	// OrganizationsEnabled and ProjectsEnabled keep the invites of what is turned off queued until it is turned on
	OrganizationsEnabled bool
	ProjectsEnabled      bool
	// MaxAttempts is how many times sending an invite is tried, RetryDelay how long a failed try waits per try made
	// before the next, and BatchSize how many invites are sent a minute, so that a long queue doesn't flood the mail server
	MaxAttempts int
	RetryDelay  time.Duration
	BatchSize   int
}

func (s *Sender) kinds() []string {
	kinds := []string{thunderdome.InviteKindTeam}
	if s.OrganizationsEnabled {
		kinds = append(kinds, thunderdome.InviteKindOrganization, thunderdome.InviteKindDepartment)
	}
	if s.ProjectsEnabled {
		kinds = append(kinds, thunderdome.InviteKindProject)
	}

	return kinds
}

// Run sends what is queued, now and then, until the context ends
func (s *Sender) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		s.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce sends a batch of what is queued
func (s *Sender) RunOnce(ctx context.Context) {
	queued, err := s.Queue.InviteSendClaim(ctx, s.kinds(), s.MaxAttempts, s.RetryDelay, s.BatchSize)
	if err != nil {
		s.Logger.Ctx(ctx).Error("invite sender claim error", zap.Error(err))
		return
	}

	for _, q := range queued {
		err := s.send(ctx, q)
		switch {
		case err == nil:
			err = s.Queue.InviteSendSent(ctx, q.Kind, q.InviteID)
		case errors.Is(err, sql.ErrNoRows) || errors.Is(err, thunderdome.ErrInviteNotFound) ||
			errors.Is(err, thunderdome.ErrProjectInviteNotFound):
			// accepted, rejected, withdrawn or expired since it was queued
			err = s.Queue.InviteSendGone(ctx, q.Kind, q.InviteID)
		default:
			s.Logger.Ctx(ctx).Error("invite sender send error", zap.Error(err),
				zap.String("kind", q.Kind), zap.String("invite_id", q.InviteID))
			err = s.Queue.InviteSendFailed(ctx, q.Kind, q.InviteID, err.Error())
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("invite sender queue error", zap.Error(err),
				zap.String("kind", q.Kind), zap.String("invite_id", q.InviteID))
		}
	}
}

// send emails the invite a new code
func (s *Sender) send(ctx context.Context, q thunderdome.QueuedInvite) error {
	var email func(code string) error

	switch q.Kind {
	case thunderdome.InviteKindTeam:
		invite, err := s.Teams.TeamUserGetInviteByID(ctx, q.InviteID)
		if err != nil {
			return err
		}
		team, err := s.Teams.TeamGetByID(ctx, invite.TeamID)
		if err != nil {
			return err
		}
		email = func(code string) error { return s.Email.SendTeamInvite(team.Name, invite.Email, code) }
	case thunderdome.InviteKindOrganization:
		invite, err := s.Organizations.OrganizationUserGetInviteByID(ctx, q.InviteID)
		if err != nil {
			return err
		}
		org, err := s.Organizations.OrganizationGetByID(ctx, invite.OrganizationID)
		if err != nil {
			return err
		}
		email = func(code string) error { return s.Email.SendOrganizationInvite(org.Name, invite.Email, code) }
	case thunderdome.InviteKindDepartment:
		invite, err := s.Organizations.DepartmentUserGetInviteByID(ctx, q.InviteID)
		if err != nil {
			return err
		}
		dept, err := s.Organizations.DepartmentGetByID(ctx, invite.DepartmentID)
		if err != nil {
			return err
		}
		org, err := s.Organizations.OrganizationGetByID(ctx, dept.OrganizationID)
		if err != nil {
			return err
		}
		email = func(code string) error { return s.Email.SendDepartmentInvite(org.Name, dept.Name, invite.Email, code) }
	case thunderdome.InviteKindProject:
		invite, err := s.Projects.ProjectUserGetInviteByID(ctx, q.InviteID)
		if err != nil {
			return err
		}
		email = func(code string) error { return s.Email.SendProjectInvite(invite.ProjectName, invite.Email, code) }
	default:
		return thunderdome.ErrInviteNotFound
	}

	code, err := s.Codes.InviteCodeIssue(ctx, q.Kind, q.InviteID)
	if err != nil {
		return err
	}

	return email(code)
}
