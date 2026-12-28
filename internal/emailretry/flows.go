package emailretry

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Subjects reads what a queued email is about. Nothing is returned where the recipient is no longer to be told of it.
type Subjects interface {
	// EmailRetryHealthCheck is nil once the health check is closed or the person has left its team
	EmailRetryHealthCheck(ctx context.Context, healthCheckID string, email string) (*thunderdome.HealthCheckEmail, error)
	EmailRetryTeam(ctx context.Context, teamID string) (string, error)
	// EmailRetryProject is the project's name, empty once the person is removed from it
	EmailRetryProject(ctx context.Context, projectID string, email string) (string, error)
	// EmailRetrySubmitter is false once the ticket is deleted or its submitter is no longer emailed at the address
	EmailRetrySubmitter(ctx context.Context, ticketID string, email string) (bool, error)
	// EmailRetryAdmin is nil once the ticket is deleted or the person is no longer an admin
	EmailRetryAdmin(ctx context.Context, ticketID string, email string) (*thunderdome.User, error)
	// EmailRetrySubscriber is the person's name, empty once their subscription is no longer active or inactive as told
	EmailRetrySubscriber(ctx context.Context, email string, subscriptionID string, active bool) (string, error)
}

// Checkins is who is still to be reminded to check in
type Checkins interface {
	CheckinReminderGet(ctx context.Context, teamID string) (*thunderdome.CheckinReminderSetting, error)
	CheckinReminderRecipients(ctx context.Context, teamID string, date string) ([]*thunderdome.CheckinReminderRecipient, error)
}

// Digests builds team digests again
type Digests interface {
	DigestStillLatest(ctx context.Context, teamID string, at time.Time) (bool, error)
	DigestRecipients(ctx context.Context, teamID string, now time.Time) ([]*thunderdome.DigestRecipient, error)
	DigestBuild(
		ctx context.Context, teamID string, userID string, since time.Time, until time.Time, withProjects bool,
	) (*thunderdome.TeamDigest, error)
	DigestMarkSent(ctx context.Context, teamID string, userID string, at time.Time) error
}

// Retros reads a completed retro and who is emailed its overview, nobody once it is deleted
type Retros interface {
	RetroGetCompletedEmailUsers(ctx context.Context, retroID string) ([]*thunderdome.RetroUser, error)
	RetroGetByID(retroID string, userID string) (*thunderdome.Retro, error)
}

// SprintReviews reads a completed Sprint Review and who is emailed its summary, nobody once it is deleted
type SprintReviews interface {
	CompletedEmailUsers(ctx context.Context, reviewID string) ([]*thunderdome.SprintReviewUser, error)
	Get(ctx context.Context, reviewID string, userID string) (*thunderdome.SprintReview, error)
}

// Templates reads the templates of retros
type Templates interface {
	GetTemplateByID(ctx context.Context, templateID string) (*thunderdome.RetroTemplate, error)
}

// SendHealthCheckInvite sends a team member the link to fill out a health check
func (m *Mailer) SendHealthCheckInvite(
	userName string, userEmail string, teamName string, healthCheckName string, deadline time.Time, teamID string,
	healthCheckID string,
) error {
	err := m.Email.SendHealthCheckInvite(userName, userEmail, teamName, healthCheckName, deadline, teamID,
		healthCheckID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeHealthCheckInvite, Recipient: userEmail,
		Data: thunderdome.EmailData{TeamID: teamID, HealthCheckID: healthCheckID},
	})
}

// SendCheckinReminder emails a member that their team is waiting on their check-in
func (m *Mailer) SendCheckinReminder(teamID string, teamName string, userName string, userEmail string) error {
	now := time.Now()
	err := m.Email.SendCheckinReminder(teamID, teamName, userName, userEmail)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeCheckinReminder, Recipient: userEmail,
		Data: thunderdome.EmailData{TeamID: teamID, When: &now},
	})
}

// SendTeamDigest emails a member what happened in their team
func (m *Mailer) SendTeamDigest(d *thunderdome.TeamDigest, userName string, userEmail string) error {
	now := time.Now()
	err := m.Email.SendTeamDigest(d, userName, userEmail)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeTeamDigest, Recipient: userEmail,
		Data: thunderdome.EmailData{TeamID: d.TeamID, Since: d.Since, Until: d.Until, When: &now},
	})
}

// SendRetroOverview sends the retro overview email to an attendee
func (m *Mailer) SendRetroOverview(
	retro *thunderdome.Retro, template *thunderdome.RetroTemplate, userName string, userEmail string,
) error {
	err := m.Email.SendRetroOverview(retro, template, userName, userEmail)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeRetroOverview, Recipient: userEmail,
		Data: thunderdome.EmailData{RetroID: retro.ID},
	})
}

// SendSprintReviewSummary sends the summary of a Sprint Review to an attendee
func (m *Mailer) SendSprintReviewSummary(review *thunderdome.SprintReview, userName string, userEmail string) error {
	err := m.Email.SendSprintReviewSummary(review, userName, userEmail)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSprintReviewSummary, Recipient: userEmail,
		Data: thunderdome.EmailData{SprintReviewID: review.ID},
	})
}

// SendProjectAdded tells a user they were added to a project
func (m *Mailer) SendProjectAdded(projectName string, userEmail string, projectID string) error {
	err := m.Email.SendProjectAdded(projectName, userEmail, projectID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeProjectAdded, Recipient: userEmail,
		Data: thunderdome.EmailData{ProjectID: projectID},
	})
}

// SendSupportTicketUpdate tells the submitter of a support ticket that it was replied to or resolved
func (m *Mailer) SendSupportTicketUpdate(userEmail string, ticketID string, resolved bool) error {
	err := m.Email.SendSupportTicketUpdate(userEmail, ticketID, resolved)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSupportTicketUpdate, Recipient: userEmail,
		Data: thunderdome.EmailData{TicketID: ticketID, Resolved: resolved},
	})
}

// SendNewTicketToAdmins tells an admin of a new support ticket
func (m *Mailer) SendNewTicketToAdmins(adminUser thunderdome.User, ticketID string) error {
	err := m.Email.SendNewTicketToAdmins(adminUser, ticketID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSupportTicketNew, Recipient: adminUser.Email,
		Data: thunderdome.EmailData{TicketID: ticketID},
	})
}

// SendSupportTicketReplyToAdmins tells an admin that the submitter of a support ticket replied to it
func (m *Mailer) SendSupportTicketReplyToAdmins(adminUser thunderdome.User, ticketID string) error {
	err := m.Email.SendSupportTicketReplyToAdmins(adminUser, ticketID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSupportTicketReply, Recipient: adminUser.Email,
		Data: thunderdome.EmailData{TicketID: ticketID},
	})
}

// SendUserSubscriptionActive tells a user that their subscription is now active
func (m *Mailer) SendUserSubscriptionActive(
	userName string, userEmail string, subscriptionType string, subscriptionID string,
) error {
	m.supersede(subscriptionID)
	err := m.Email.SendUserSubscriptionActive(userName, userEmail, subscriptionType, subscriptionID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSubscriptionActive, Recipient: userEmail,
		Data: thunderdome.EmailData{SubscriptionType: subscriptionType, SubscriptionID: subscriptionID},
	})
}

// SendUserSubscriptionDeactivated tells a user that their subscription is now deactivated
func (m *Mailer) SendUserSubscriptionDeactivated(
	userName string, userEmail string, subscriptionType string, subscriptionID string,
) error {
	m.supersede(subscriptionID)
	err := m.Email.SendUserSubscriptionDeactivated(userName, userEmail, subscriptionType, subscriptionID)

	return m.queueIfFailed(err, thunderdome.QueuedEmail{
		Type: thunderdome.EmailTypeSubscriptionDeactivated, Recipient: userEmail,
		Data: thunderdome.EmailData{SubscriptionType: subscriptionType, SubscriptionID: subscriptionID},
	})
}

// supersede drops what is still queued of a subscription whose state changed again, as it is out of date
func (m *Mailer) supersede(subscriptionID string) {
	ctx, cancel := context.WithTimeout(context.Background(), queueTimeout)
	defer cancel()
	if err := m.Queue.EmailRetrySupersede(ctx, subscriptionID); err != nil {
		m.Logger.Ctx(ctx).Error("email retry supersede error", zap.Error(err),
			zap.String("subscription_id", subscriptionID))
	}
}

// prepare reads what a queued email is about as it is now, and returns how to write and send it, or nil when it is no
// longer wanted
func (s *Sender) prepare(ctx context.Context, q thunderdome.QueuedEmail) (func() error, error) {
	d := q.Data

	switch q.Type {
	case thunderdome.EmailTypeHealthCheckInvite:
		hc, err := s.Subjects.EmailRetryHealthCheck(ctx, d.HealthCheckID, q.Recipient)
		if err != nil || hc == nil {
			return nil, err
		}

		return func() error {
			return s.Email.SendHealthCheckInvite(hc.UserName, q.Recipient, hc.TeamName, hc.Name, hc.Deadline,
				d.TeamID, d.HealthCheckID)
		}, nil
	case thunderdome.EmailTypeCheckinReminder:
		return s.prepareCheckinReminder(ctx, q)
	case thunderdome.EmailTypeTeamDigest:
		return s.prepareTeamDigest(ctx, q)
	case thunderdome.EmailTypeRetroOverview:
		return s.prepareRetroOverview(ctx, q)
	case thunderdome.EmailTypeSprintReviewSummary:
		return s.prepareSprintReviewSummary(ctx, q)
	case thunderdome.EmailTypeProjectAdded:
		name, err := s.Subjects.EmailRetryProject(ctx, d.ProjectID, q.Recipient)
		if err != nil || name == "" {
			return nil, err
		}

		return func() error { return s.Email.SendProjectAdded(name, q.Recipient, d.ProjectID) }, nil
	case thunderdome.EmailTypeSupportTicketUpdate:
		exists, err := s.Subjects.EmailRetrySubmitter(ctx, d.TicketID, q.Recipient)
		if err != nil || !exists {
			return nil, err
		}

		return func() error { return s.Email.SendSupportTicketUpdate(q.Recipient, d.TicketID, d.Resolved) }, nil
	case thunderdome.EmailTypeSupportTicketNew, thunderdome.EmailTypeSupportTicketReply:
		admin, err := s.Subjects.EmailRetryAdmin(ctx, d.TicketID, q.Recipient)
		if err != nil || admin == nil {
			return nil, err
		}
		tell := s.Email.SendNewTicketToAdmins
		if q.Type == thunderdome.EmailTypeSupportTicketReply {
			tell = s.Email.SendSupportTicketReplyToAdmins
		}

		return func() error { return tell(*admin, d.TicketID) }, nil
	case thunderdome.EmailTypeSubscriptionActive, thunderdome.EmailTypeSubscriptionDeactivated:
		active := q.Type == thunderdome.EmailTypeSubscriptionActive
		name, err := s.Subjects.EmailRetrySubscriber(ctx, q.Recipient, d.SubscriptionID, active)
		if err != nil || name == "" {
			return nil, err
		}
		tell := s.Email.SendUserSubscriptionDeactivated
		if active {
			tell = s.Email.SendUserSubscriptionActive
		}

		return func() error { return tell(name, q.Recipient, d.SubscriptionType, d.SubscriptionID) }, nil
	default:
		// the others say all they need to
		return func() error { return send(s.Email, q) }, nil
	}
}

func (s *Sender) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}

	return time.Now()
}

// prepareCheckinReminder reminds on the day the reminder was for, in the team's zone, those still to check in
func (s *Sender) prepareCheckinReminder(ctx context.Context, q thunderdome.QueuedEmail) (func() error, error) {
	teamID := q.Data.TeamID
	setting, err := s.Checkins.CheckinReminderGet(ctx, teamID)
	if err != nil || !setting.Enabled || q.Data.When == nil {
		return nil, err
	}
	zone, err := time.LoadLocation(setting.TimeZone)
	if err != nil {
		zone = time.UTC
	}
	date := q.Data.When.In(zone).Format(time.DateOnly)
	if s.now().In(zone).Format(time.DateOnly) != date {
		return nil, nil
	}

	recipients, err := s.Checkins.CheckinReminderRecipients(ctx, teamID, date)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(recipients, func(r *thunderdome.CheckinReminderRecipient) bool {
		return strings.EqualFold(r.Email, q.Recipient)
	})
	if i < 0 {
		return nil, nil
	}
	teamName, err := s.Subjects.EmailRetryTeam(ctx, teamID)
	if err != nil {
		return nil, err
	}

	return func() error {
		return s.Email.SendCheckinReminder(teamID, teamName, recipients[i].Name, q.Recipient)
	}, nil
}

// prepareTeamDigest builds the digest again for the stretch it covered, until the next one is due
func (s *Sender) prepareTeamDigest(ctx context.Context, q thunderdome.QueuedEmail) (func() error, error) {
	teamID := q.Data.TeamID
	if q.Data.When == nil {
		return nil, nil
	}
	latest, err := s.Digests.DigestStillLatest(ctx, teamID, *q.Data.When)
	if err != nil || !latest {
		return nil, err
	}
	since, err := time.Parse(time.RFC3339, q.Data.Since)
	if err != nil {
		return nil, err
	}
	until, err := time.Parse(time.RFC3339, q.Data.Until)
	if err != nil {
		return nil, err
	}

	recipients, err := s.Digests.DigestRecipients(ctx, teamID, s.now())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(recipients, func(r *thunderdome.DigestRecipient) bool {
		return strings.EqualFold(r.Email, q.Recipient)
	})
	if i < 0 {
		return nil, nil
	}
	recipient := recipients[i]
	digest, err := s.Digests.DigestBuild(ctx, teamID, recipient.UserID, since, until, s.WithProjects)
	if err != nil || digest.IsEmpty() {
		return nil, err
	}

	return func() error {
		if err := s.Email.SendTeamDigest(digest, recipient.Name, q.Recipient); err != nil {
			return err
		}
		// it was sent, so failing to record that doesn't send it again
		if err := s.Digests.DigestMarkSent(ctx, teamID, recipient.UserID, until); err != nil {
			s.Logger.Ctx(ctx).Error("email retry mark digest sent error", zap.Error(err),
				zap.String("team_id", teamID), zap.String("user_id", recipient.UserID))
		}

		return nil
	}, nil
}

// prepareSprintReviewSummary writes the summary of a review that is still completed, for whoever is still emailed it.
// Reopening it drops the email, as completing it again sends another.
func (s *Sender) prepareSprintReviewSummary(ctx context.Context, q thunderdome.QueuedEmail) (func() error, error) {
	users, err := s.SprintReviews.CompletedEmailUsers(ctx, q.Data.SprintReviewID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(users, func(u *thunderdome.SprintReviewUser) bool {
		return strings.EqualFold(u.Email, q.Recipient)
	})
	if i < 0 {
		return nil, nil
	}
	review, err := s.SprintReviews.Get(ctx, q.Data.SprintReviewID, users[i].ID)
	if err != nil || review.CompletedAt == nil {
		return nil, err
	}

	return func() error {
		return s.Email.SendSprintReviewSummary(review, users[i].Name, q.Recipient)
	}, nil
}

// prepareRetroOverview writes the overview of a retro that is still completed, for whoever is still emailed it.
// Reopening it drops the email, as completing it again sends another.
func (s *Sender) prepareRetroOverview(ctx context.Context, q thunderdome.QueuedEmail) (func() error, error) {
	users, err := s.Retros.RetroGetCompletedEmailUsers(ctx, q.Data.RetroID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(users, func(u *thunderdome.RetroUser) bool {
		return strings.EqualFold(u.Email, q.Recipient)
	})
	if i < 0 {
		return nil, nil
	}
	retro, err := s.Retros.RetroGetByID(q.Data.RetroID, users[i].ID)
	if err != nil || retro.Phase != "completed" {
		return nil, err
	}
	template, err := s.Templates.GetTemplateByID(ctx, retro.TemplateID)
	if err != nil {
		return nil, err
	}

	return func() error {
		return s.Email.SendRetroOverview(retro, template, users[i].Name, q.Recipient)
	}, nil
}
