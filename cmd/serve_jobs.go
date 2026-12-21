package cmd

import (
	"context"
	_ "embed"
	gonet "net"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/agreementreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/checkinreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/dailystats"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/emailretry"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/invitesender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemautomation"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itememailsender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/memberprofilereminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/projectwebhooksender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/reviewreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/teamdigest"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikireview"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/feedbacksender"
)

// startBackgroundJobs starts what runs for as long as the app does
func startBackgroundJobs(c config.Config, d *db.Service, files fileSettings, data *dataServices, h *http.Service,
	emailSvc *email.Service, logger *otelzap.Logger,
) {
	// sends what games and others queue for other tools, for as long as the app runs. It starts once the server can
	// be told of what it changes.
	go data.integration.RunJobs(context.Background())

	// sends again the invites whose email failed, and those pending when links became codes, and keeps trying those that
	// fail. It only runs where mail is sent, as nothing could be told otherwise.
	if c.Smtp.Enabled {
		inviteResendAttempts, inviteResendDelay, inviteResendBatch := c.InviteResendLimits()
		inviteSender := &invitesender.Sender{
			Queue: data.invites, Codes: data.invites, Teams: data.teams,
			Organizations: data.organizations, Projects: data.projects, Email: emailSvc, Logger: logger,
			OrganizationsEnabled: c.Config.OrganizationsEnabled, ProjectsEnabled: c.Feature.Project,
			MaxAttempts: inviteResendAttempts, RetryDelay: inviteResendDelay, BatchSize: inviteResendBatch,
		}
		go inviteSender.Run(context.Background())
	}

	// sends again the security and account emails that failed to send. It runs without SMTP too, so that the
	// addresses queued aren't kept past their time. A batch is small enough to be sent, however slow the mail server,
	// before the retry delay lets another instance take it.
	emailRetrySender := &emailretry.Sender{
		Queue: data.emailRetries, Logger: logger,
		MaxAttempts: thunderdome.EmailRetryMaxAttempts, RetryDelay: 5 * time.Minute, BatchSize: 10,
	}
	if c.Smtp.Enabled {
		emailRetrySender.Email = emailSvc
	}
	go emailRetrySender.Run(context.Background())

	// emails the work item notifications that people chose to get, and keeps trying those that fail
	if c.Smtp.Enabled && c.Config.ItemEmailNotifications {
		itemEmailSender := &itememailsender.Sender{
			Queue: data.notifications, Email: emailSvc, Logger: logger,
			MaxAttempts: thunderdome.ItemEmailMaxAttempts, RetryDelay: 5 * time.Minute, BatchSize: 20,
		}
		go itemEmailSender.Run(context.Background())
	}

	// keeps the posts of feedback portals in step with the work they are tied to, and emails those who follow a post
	// when its status changes
	if c.Feature.Project && c.Feature.ProjectFeedbackPortal {
		feedbackSender := &feedbacksender.Sender{
			Queue: data.feedback, Logger: logger, MaxAttempts: thunderdome.FeedbackEmailMaxAttempts,
			RetryDelay: 5 * time.Minute, BatchSize: 20,
		}
		if c.Smtp.Enabled {
			feedbackSender.Email = emailSvc
		}
		go feedbackSender.Run(context.Background())
	}

	// emails the members of teams that turned on digests a summary of what happened, on the team's schedule
	if c.Smtp.Enabled {
		go (&teamdigest.Runner{Store: data.teams, Email: emailSvc, Logger: logger, WithProjects: c.Feature.Project}).Run(context.Background())
	}

	// reminds the members of teams that turned it on to check in, in the app and, with SMTP on, by email
	reminders := &checkinreminder.Runner{Store: data.checkins, Logger: logger}
	if c.Smtp.Enabled {
		reminders.Email = emailSvc
	}
	go reminders.Run(context.Background())

	// tells the addresses projects set up of what happens in them, and keeps trying those that fail
	if c.Feature.ProjectOutboundWebhooks {
		webhookSender := &projectwebhooksender.Sender{
			Queue: data.workItems, Collect: data.orgWebhooks.Collect, Logger: logger,
			Client:      projectwebhooksender.NewClient(c.Config.IntegrationsBlockPrivateAddresses),
			MaxAttempts: 8, RetryDelay: time.Minute, BatchSize: 50, Keep: 30 * 24 * time.Hour,
		}
		go webhookSender.Run(context.Background())
	}

	// rechecks organizations' verified domains, and ends the SSO of those whose subscription lapsed
	if data.orgSSO != nil {
		ssoRunner := &orgsso.Runner{
			Store: data.orgSSO, Resolver: gonet.DefaultResolver, Logger: logger,
			SubscriptionsEnabled: c.Config.SubscriptionsEnabled,
			Disconnect:           h.DisconnectUsers, Forget: h.OrgSSOProviders.Forget,
		}
		go ssoRunner.Run(context.Background())
	}

	// brings organizations with SCIM up to date with what waits on nothing their identity provider sends
	if data.scim != nil {
		go (&scim.Runner{Reconciler: h.SCIM, Organizations: data.scim.Organizations}).Run(context.Background())
	}

	// tells the owners of wiki pages that a page is due for review
	if c.Feature.Wiki {
		go (&wikireview.Runner{Store: data.wiki, Logger: logger}).Run(context.Background())
	}

	// asks team members to acknowledge their working agreement, and tells them when it is due for review
	go (&agreementreminder.Runner{Store: data.teams, Logger: logger}).Run(context.Background())
	go (&memberprofilereminder.Runner{Store: data.teams, Logger: logger}).Run(context.Background())
	// reminds people of reviews due soon or overdue
	go (&reviewreminder.Runner{Store: data.reviewCycles, Logger: logger}).Run(context.Background())

	// archives the work of projects that asked for it once it has been done for a while
	go (&itemautomation.Runner{Store: data.workItems, Logger: logger}).Run(context.Background())

	// records the counts of each day, so usage can be seen over time
	go (&dailystats.Runner{Store: data.admin, Logger: logger}).Run(context.Background())

	// removes the files of images that are gone, from where files are kept outside the database
	if len(files.blobs.Backends()) > 0 {
		sweeper := &storage.Sweeper{DB: d.DB, Store: files.blobs, Logger: logger}
		go sweeper.Run(context.Background())
	}
}
