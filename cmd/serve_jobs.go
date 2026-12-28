package cmd

import (
	"context"
	_ "embed"
	gonet "net"
	"slices"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/jobs"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/agreementreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/checkinreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/dailystats"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/emailretry"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/invitesender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemautomation"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itememailsender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/memberprofilereminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/projectwebhooksender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/reviewreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/riskreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/teamdigest"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikireview"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/adminapi"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/feedbacksender"
)

// secretsOf are the configured secrets, which are kept out of the errors recorded for background jobs
func secretsOf(c config.Config) []string {
	secrets := []string{
		c.Db.Pass, c.Smtp.Pass, c.Config.AesHashkey, c.Http.CookieHashkey, c.Auth.Google.ClientSecret,
		c.Auth.OIDC.ClientSecret, c.Auth.Ldap.Bindpass, c.Subscription.AccountSecret, c.Subscription.WebhookSecret,
		c.Storage.S3.SecretKey,
		c.Ws.Bus.Postgres.Dsn, c.Ws.Bus.Nats.Token, c.Ws.Bus.Nats.Password, c.Ws.Bus.Redis.Password,
		c.Ws.Bus.Redis.SentinelPassword,
	}

	// the default database password is the name of the schema, which errors need to say and nobody needs hidden
	return slices.DeleteFunc(secrets, func(secret string) bool { return secret == "thunderdome" })
}

// offWhen is why a job is off, when it is
func offWhen(off bool, reason string) string {
	if off {
		return reason
	}

	return ""
}

// startBackgroundJobs starts what runs for as long as the app does. Each job is given to the scheduler, those that are
// turned off too, so that all of them are listed on the admin System page.
func startBackgroundJobs(c config.Config, d *db.Service, files fileSettings, data *dataServices, h *http.Service,
	emailSvc *email.Service, scheduler *jobs.Scheduler, logger *otelzap.Logger,
) {
	ctx := context.Background()

	// sends what games and others queue for other tools. It starts once the server can be told of what it changes.
	scheduler.Start(ctx, jobs.Job{
		Name: "integration_jobs", Every: integration.JobPoll, Run: data.integration.RunDue, Wake: data.integration.Wake,
	})

	// sends again the invites whose email failed, and those pending when links became codes, and keeps trying those that
	// fail. It only runs where mail is sent, as nothing could be told otherwise.
	inviteResendAttempts, inviteResendDelay, inviteResendBatch := c.InviteResendLimits()
	inviteSender := &invitesender.Sender{
		Queue: data.invites, Codes: data.invites, Teams: data.teams,
		Organizations: data.organizations, Projects: data.projects, Email: emailSvc, Logger: logger,
		OrganizationsEnabled: c.Config.OrganizationsEnabled, ProjectsEnabled: c.Feature.Project,
		MaxAttempts: inviteResendAttempts, RetryDelay: inviteResendDelay, BatchSize: inviteResendBatch,
	}
	scheduler.Start(ctx, jobs.Job{
		Name: "invite_emails", Every: invitesender.Interval, Run: inviteSender.RunOnce,
		Off: offWhen(!c.Smtp.Enabled, thunderdome.JobOffSMTP),
	})

	// sends again the emails that failed to send. It isn't turned off without SMTP, so that the addresses queued aren't
	// kept past their time. A batch is small enough to be sent, however slow the mail server,
	// before the retry delay lets another instance take it.
	emailRetrySender := &emailretry.Sender{
		Queue: data.emailRetries, Logger: logger,
		Subjects: data.emailRetries, Checkins: data.checkins, Digests: data.teams, Retros: data.retros,
		SprintReviews: data.sprintReviews,
		Templates:     data.retroTemplate, Off: emailTypesOff(c), WithProjects: c.Feature.Project,
		MaxAttempts: thunderdome.EmailRetryMaxAttempts, RetryDelay: 5 * time.Minute, BatchSize: 10,
	}
	if c.Smtp.Enabled {
		emailRetrySender.Email = emailSvc
	}
	scheduler.Start(ctx, jobs.Job{Name: "email_retries", Every: emailretry.Interval, Run: emailRetrySender.RunOnce})

	// emails the work item notifications that people chose to get, and keeps trying those that fail
	itemEmailSender := &itememailsender.Sender{
		Queue: data.notifications, Email: emailSvc, Logger: logger,
		MaxAttempts: thunderdome.ItemEmailMaxAttempts, RetryDelay: 5 * time.Minute, BatchSize: 20,
	}
	itemEmailOff := offWhen(!c.Config.ItemEmailNotifications, thunderdome.JobOffItemEmail)
	if !c.Smtp.Enabled {
		itemEmailOff = thunderdome.JobOffSMTP
	}
	scheduler.Start(ctx, jobs.Job{
		Name: "item_emails", Every: itememailsender.Interval, Run: itemEmailSender.RunOnce, Off: itemEmailOff,
	})

	// keeps the posts of feedback portals in step with the work they are tied to, and emails those who follow a post
	// when its status changes
	feedbackSender := &feedbacksender.Sender{
		Queue: data.feedback, Logger: logger, MaxAttempts: thunderdome.FeedbackEmailMaxAttempts,
		RetryDelay: 5 * time.Minute, BatchSize: 20,
	}
	if c.Smtp.Enabled {
		feedbackSender.Email = emailSvc
	}
	scheduler.Start(ctx, jobs.Job{
		Name: "feedback_portal", Every: feedbacksender.Interval, Run: feedbackSender.RunOnce,
		Off: offWhen(!c.Feature.Project || !c.Feature.ProjectFeedbackPortal, thunderdome.JobOffFeedbackPortal),
	})

	// emails the members of teams that turned on digests a summary of what happened, on the team's schedule
	digests := &teamdigest.Runner{Store: data.teams, Email: data.mailer, Logger: logger, WithProjects: c.Feature.Project}
	scheduler.Start(ctx, jobs.Job{
		Name: "team_digests", Every: teamdigest.Interval, Run: digests.RunOnce,
		Off: offWhen(!c.Smtp.Enabled, thunderdome.JobOffSMTP),
	})

	// reminds the members of teams that turned it on to check in, in the app and, with SMTP on, by email
	reminders := &checkinreminder.Runner{Store: data.checkins, Logger: logger}
	if c.Smtp.Enabled {
		reminders.Email = data.mailer
	}
	scheduler.Start(ctx, jobs.Job{Name: "checkin_reminders", Every: checkinreminder.Interval, Run: reminders.RunOnce})

	// tells the addresses projects set up of what happens in them, and keeps trying those that fail
	webhooks := jobs.Job{
		Name: "project_webhooks", Every: projectwebhooksender.Interval,
		Off: offWhen(!c.Feature.ProjectOutboundWebhooks, thunderdome.JobOffProjectWebhooks),
	}
	if webhooks.Off == "" {
		webhooks.Run = (&projectwebhooksender.Sender{
			Queue: data.workItems, Collect: data.orgWebhooks.Collect, Logger: logger,
			Client:      projectwebhooksender.NewClient(c.Config.IntegrationsBlockPrivateAddresses),
			MaxAttempts: 8, RetryDelay: time.Minute, BatchSize: 50, Keep: 30 * 24 * time.Hour,
		}).RunOnce
	}
	scheduler.Start(ctx, webhooks)

	// rechecks organizations' verified domains, and ends the SSO of those whose subscription lapsed
	sso := jobs.Job{Name: "org_sso_domains", Every: orgsso.RunInterval, Off: thunderdome.JobOffOrgSSO}
	if data.orgSSO != nil {
		sso.Off = ""
		sso.Run = (&orgsso.Runner{
			Store: data.orgSSO, Resolver: gonet.DefaultResolver, Logger: logger,
			SubscriptionsEnabled: c.Config.SubscriptionsEnabled,
			Disconnect:           h.DisconnectUsers, Forget: h.OrgSSOProviders.Forget,
		}).RunOnce
	}
	scheduler.Start(ctx, sso)

	// brings organizations with SCIM up to date with what waits on nothing their identity provider sends
	provisioning := jobs.Job{Name: "scim_provisioning", Every: scim.RunInterval, Off: thunderdome.JobOffSCIM}
	if data.scim != nil {
		provisioning.Off = ""
		provisioning.Run = (&scim.Runner{Reconciler: h.SCIM, Organizations: data.scim.Organizations}).RunOnce
	}
	scheduler.Start(ctx, provisioning)

	// tells the owners of wiki pages that a page is due for review
	wikiReviews := &wikireview.Runner{Store: data.wiki, Logger: logger}
	scheduler.Start(ctx, jobs.Job{
		Name: "wiki_reviews", Every: wikireview.Interval, Run: wikiReviews.RunOnce,
		Off: offWhen(!c.Feature.Wiki, thunderdome.JobOffWiki),
	})

	// tells the owners of risks that one is due for review
	riskReviews := &riskreview.Runner{Store: data.risks, Logger: logger}
	scheduler.Start(ctx, jobs.Job{
		Name: "risk_reviews", Every: riskreview.Interval, Run: riskReviews.RunOnce,
		Off: offWhen(!c.Feature.Risks, thunderdome.JobOffRisks),
	})

	// asks team members to acknowledge their working agreement, and tells them when it is due for review
	agreements := &agreementreminder.Runner{Store: data.teams, Logger: logger}
	scheduler.Start(ctx, jobs.Job{Name: "agreement_reminders", Every: agreementreminder.Interval, Run: agreements.RunOnce})
	profiles := &memberprofilereminder.Runner{Store: data.teams, Logger: logger}
	scheduler.Start(ctx, jobs.Job{Name: "profile_reminders", Every: memberprofilereminder.Interval, Run: profiles.RunOnce})
	// reminds people of reviews due soon or overdue
	reviews := &reviewreminder.Runner{Store: data.reviewCycles, Logger: logger}
	scheduler.Start(ctx, jobs.Job{Name: "review_reminders", Every: reviewreminder.Interval, Run: reviews.RunOnce})

	// archives the work of projects that asked for it once it has been done for a while
	archive := &itemautomation.Runner{Store: data.workItems, Logger: logger}
	scheduler.Start(ctx, jobs.Job{Name: "item_archiving", Every: itemautomation.Interval, Run: archive.RunOnce})

	// records the counts of each day, so usage can be seen over time
	stats := &dailystats.Runner{Store: data.admin, Logger: logger}
	scheduler.Start(ctx, jobs.Job{
		Name: "daily_stats", Every: dailystats.Interval, Run: stats.RunOnce,
		Next: dailystats.UntilNext,
	})

	// catches up with the alerts changed on other instances
	go adminapi.ActiveAlerts.Run(context.Background(), data.AlertDataSvc, logger)

	// removes the files of images that are gone, from where files are kept outside the database
	sweeper := &storage.Sweeper{DB: d.DB, Store: files.blobs, Logger: logger}
	scheduler.Start(ctx, jobs.Job{
		Name: "file_sweep", Every: storage.SweepInterval, Run: sweeper.RunOnce, Delay: time.Minute,
		Off: offWhen(len(files.blobs.Backends()) == 0, thunderdome.JobOffExternalStorage),
		// a sweep can be long, so the next is counted from its end
		Next: func(time.Time) time.Duration { return storage.SweepInterval },
	})
}
