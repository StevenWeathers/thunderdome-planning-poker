package cmd

import (
	"context"
	_ "embed"

	"github.com/microcosm-cc/bluemonday"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/growth"
	integrationData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	jiraData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/jira"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/privatefeedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/publiclink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	asanaProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/asana"
	azureDevOpsProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/azuredevops"
	confluenceProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/confluence"
	forgejoProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/forgejo"
	githubProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/github"
	gitlabProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/gitlab"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	jiraProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/jira"
	linearProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/linear"
	notionProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/notion"
	trelloProvider "github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/trello"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/webhook/subscription"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/alert"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/apikey"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/delivery"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/diagram"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/emailretry"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/entitylogo"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/healthcheck"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/invitecode"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/oneonone"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgscim"
	orgSSOData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgwebhook"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retrotemplate"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewcycle"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewtemplate"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/risk"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/scopefeature"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sessionlink"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/shoutout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sketchboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/sprintreview"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	subscriptionData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/subscription"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	emailRetry "github.com/StevenWeathers/thunderdome-planning-poker/internal/emailretry"
	"go.uber.org/zap"
)

// dataServices are what the server and the background jobs read and write through
type dataServices struct {
	http.AccountServices
	http.TeamServices
	http.SessionServices
	http.ProjectServices
	http.ReviewServices

	// the services background jobs need more of than the server does
	integration  *integration.Service
	admin        *admin.Service
	orgSSO       *orgSSOData.Service
	scim         *orgscim.Service
	invites      *invitecode.Service
	emailRetries *emailretry.Service
	// mailer sends mail, queueing what is retried when it fails to send
	mailer        *emailRetry.Mailer
	retros        *retro.Service
	retroTemplate *retrotemplate.Service
	sprintReviews *sprintreview.Service
	teams         *team.Service
	checkins      *team.CheckinService
	organizations *team.OrganizationService
	projects      *project.Service
	notifications *notification.Service
	feedback      *feedback.Service
	workItems     *workitem.Service
	orgWebhooks   *orgwebhook.Service
	wiki          *wiki.Service
	reviewCycles  *reviewcycle.Service
	risks         *risk.Service
}

// emailTypesOff are the types of queued email of the features turned off
func emailTypesOff(c config.Config) []string {
	return thunderdome.EmailTypesOff(c.Feature.Retro, c.Feature.SprintReview, c.Feature.HealthCheck, c.Feature.Project,
		c.Config.SubscriptionsEnabled)
}

// newDataServices makes the data services, and applies what has to be in place before anything is served
func newDataServices(c config.Config, d *db.Service, signIn signInSettings, files fileSettings, emailSvc *email.Service,
	logger *otelzap.Logger,
) *dataServices {
	// where links in what webhooks are told of begin
	appURL := "https://" + c.Http.Domain + c.Http.PathPrefix
	if !c.Http.SecureProtocol {
		appURL = "http://" + c.Http.Domain + c.Http.PathPrefix
	}
	riskService := &risk.Service{DB: d.DB, Logger: logger, ProjectsOff: !c.Feature.Project, Storage: files.blobs}
	userService := &user.Service{DB: d.DB, Logger: logger, Storage: files.blobs}
	orgSSOEnabled := c.OrgSSOEnabled()
	apkService := &apikey.Service{DB: d.DB, Logger: logger, OrgSSOEnabled: orgSSOEnabled}
	alertService := &alert.Service{DB: d.DB, Logger: logger}
	authService := &auth.Service{
		DB: d.DB, Logger: logger, AESHashkey: d.Config.AESHashkey, RequireVerifiedEmail: signIn.emailVerificationRequired,
		OrgSSOEnabled: orgSSOEnabled,
	}
	// left nil when off, so no route or check reaches it
	var orgSSODataSvc *orgSSOData.Service
	var orgSSOStore http.OrgSSODataSvc
	if orgSSOEnabled {
		orgSSODataSvc = &orgSSOData.Service{DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey}
		orgSSOStore = orgSSODataSvc
	} else {
		warnOrgSSOUnavailable(c, logger)
	}
	// when it was first turned on is what lets accounts that already existed keep signing in. Not knowing it would
	// lock them out, so the server doesn't start without it.
	if err := authService.ReconcileEmailVerificationPolicy(context.Background()); err != nil {
		logger.Fatal("unable to apply auth.email_verification.required", zap.Error(err))
	}
	richTextPolicy := sanitize.RichTextPolicy()
	battleService := &poker.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey,
		HTMLSanitizerPolicy: richTextPolicy, Storage: files.blobs,
	}
	checkinService := &team.CheckinService{DB: d.DB, Logger: logger, HTMLSanitizerPolicy: d.HTMLSanitizerPolicy}
	retroService := &retro.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey, HTMLSanitizerPolicy: richTextPolicy,
	}
	sprintReviewService := &sprintreview.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey, HTMLSanitizerPolicy: richTextPolicy,
	}
	storyboardService := &storyboard.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey,
		HTMLSanitizerPolicy: richTextPolicy, Storage: files.blobs,
	}
	reviewCycleService := &reviewcycle.Service{DB: d.DB, Logger: logger}
	teamService := &team.Service{DB: d.DB, Logger: logger}
	organizationService := &team.OrganizationService{DB: d.DB, Logger: logger}
	adminService := &admin.Service{DB: d.DB, Logger: logger}
	subscriptionDataSvc := &subscriptionData.Service{DB: d.DB, Logger: logger}
	jiraDataSvc := &jiraData.Service{DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey}
	retroTemplateDataSvc := &retrotemplate.Service{DB: d.DB, Logger: logger}
	connectionDataSvc := &integrationData.Service{DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey}
	warnIfConnectionsUseDefaultKey(c, connectionDataSvc, logger)
	integrationSvc := &integration.Service{
		Registry:                   integration.NewRegistry(jiraProvider.Cloud{}, jiraProvider.DataCenter{}, githubProvider.Provider{}, gitlabProvider.Provider{}, forgejoProvider.Provider{}, linearProvider.Provider{}, trelloProvider.Provider{}, asanaProvider.Provider{}, azureDevOpsProvider.Provider{}, notionProvider.Provider{}, confluenceProvider.Cloud{}, confluenceProvider.DataCenter{}),
		Store:                      connectionDataSvc,
		Subscriptions:              subscriptionDataSvc,
		SubscriptionsEnabled:       c.Config.SubscriptionsEnabled,
		HTTPClient:                 httpx.New(httpx.Options{BlockPrivateAddresses: c.Config.IntegrationsBlockPrivateAddresses}),
		Logger:                     logger,
		Estimates:                  connectionDataSvc,
		Links:                      connectionDataSvc,
		Images:                     battleService,
		Imports:                    connectionDataSvc,
		PathPrefix:                 c.Http.PathPrefix,
		Wake:                       make(chan struct{}, 1),
		AttachmentsEnabled:         files.attachmentsEnabled,
		AttachmentMaxBytes:         files.attachmentMaxBytes,
		ProjectAttachmentsMaxBytes: files.projectAttachmentsMaxBytes,
	}
	projectDataSvc := &project.Service{DB: d.DB, Logger: logger}
	healthCheckDataSvc := &healthcheck.Service{DB: d.DB}
	notificationDataSvc := &notification.Service{DB: d.DB, Logger: logger}
	inviteCodeDataSvc := &invitecode.Service{DB: d.DB, Logger: logger}
	workItemDataSvc := &workitem.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: richTextPolicy,
		SubscriptionsEnabled: c.Config.SubscriptionsEnabled, Storage: files.blobs, AESHashKey: d.Config.AESHashkey,
	}
	roadmapDataSvc := &roadmap.Service{DB: d.DB, Logger: logger, ProjectsOff: !c.Feature.Project,
		RisksOff: !c.Feature.Risks}
	catalogDataSvc := &catalog.Service{DB: d.DB, Logger: logger}
	objectiveDataSvc := &objective.Service{DB: d.DB, Logger: logger, ProjectsOff: !c.Feature.Project,
		RisksOff: !c.Feature.Risks}
	inviteMaxAttempts, _, _ := c.InviteResendLimits()
	emailRetryDataSvc := &emailretry.Service{DB: d.DB, Logger: logger}
	mailer := &emailRetry.Mailer{Service: emailSvc, Email: emailSvc, Queue: emailRetryDataSvc, Logger: logger}
	deliveryDataSvc := &delivery.Service{
		DB: d.DB, Logger: logger, InviteMaxAttempts: inviteMaxAttempts, EmailTypesOff: emailTypesOff(c),
		InviteKinds: thunderdome.InviteKinds(c.Config.OrganizationsEnabled, c.Feature.Project),
	}
	feedbackDataSvc := &feedback.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: c.Smtp.Enabled,
		SubscriptionsEnabled: c.Config.SubscriptionsEnabled,
	}
	storyboardService.ProjectLookups = workItemDataSvc
	integrationSvc.ImportProjects = workItemDataSvc
	integrationSvc.Writer = workItemDataSvc

	subscriptionService := subscription.New(subscription.Config{
		AccountSecret: c.Subscription.AccountSecret,
		WebhookSecret: c.Subscription.WebhookSecret,
	}, logger, subscriptionDataSvc, mailer, userService,
	)

	// SCIM provisions the members of organizations with their own SSO, so is off where that is
	var scimReconciler *scim.Reconciler
	var scimStore *orgscim.Service
	var scimDataSvc http.SCIMDataSvc
	if orgSSOEnabled && c.Config.OrganizationsEnabled {
		scimStore = &orgscim.Service{
			DB: d.DB, Logger: logger, Teams: organizationService, SSO: orgSSODataSvc,
			SubscriptionsEnabled: c.Config.SubscriptionsEnabled,
		}
		scimDataSvc = scimStore
		scimReconciler = &scim.Reconciler{Store: scimStore, Logger: logger}
	}

	orgWebhookService := &orgwebhook.Service{DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey}
	wikiService := &wiki.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: richTextPolicy, Storage: files.blobs, AppURL: appURL,
		AESHashKey: d.Config.AESHashkey,
	}

	return &dataServices{
		admin: adminService,
		AccountServices: http.AccountServices{
			UserDataSvc:         userService,
			ApiKeyDataSvc:       apkService,
			MCPOAuthDataSvc:     &mcpoauth.Service{DB: d.DB, Logger: logger, OrgSSOEnabled: orgSSOEnabled},
			OrgSSODataSvc:       orgSSOStore,
			AlertDataSvc:        alertService,
			AuthDataSvc:         authService,
			AdminDataSvc:        adminService,
			SubscriptionDataSvc: subscriptionDataSvc,
			SubscriptionSvc:     subscriptionService,
			NotificationDataSvc: notificationDataSvc,
			PublicLinkDataSvc:   &publiclink.Service{DB: d.DB},
			InviteCodeDataSvc:   inviteCodeDataSvc,
			DeliveryDataSvc:     deliveryDataSvc,
		},
		TeamServices: http.TeamServices{
			SCIM:                       scimReconciler,
			SCIMDataSvc:                scimDataSvc,
			TeamDataSvc:                teamService,
			OrganizationDataSvc:        organizationService,
			UserTitleDataSvc:           organizationService,
			OrganizationRoleDataSvc:    organizationService,
			DirectoryDataSvc:           teamService,
			SkillDataSvc:               teamService,
			CredentialDataSvc:          teamService,
			DigestDataSvc:              teamService,
			AgreementDataSvc:           teamService,
			OnboardingDataSvc:          teamService,
			EntityLogoDataSvc:          &entitylogo.Service{DB: d.DB, Logger: logger, Storage: files.blobs},
			ScopeFeatureDataSvc:        &scopefeature.Service{DB: d.DB, Logger: logger},
			ShoutoutDataSvc:            &shoutout.Service{DB: d.DB, Logger: logger},
			OrganizationWebhookDataSvc: orgWebhookService,
			AvailabilityDataSvc:        &availability.Service{DB: d.DB},
		},
		SessionServices: http.SessionServices{
			PokerDataSvc:               battleService,
			CheckinDataSvc:             checkinService,
			RetroDataSvc:               retroService,
			SprintReviewDataSvc:        sprintReviewService,
			StoryboardDataSvc:          storyboardService,
			RetroTemplateDataSvc:       retroTemplateDataSvc,
			ColorLegendTemplateDataSvc: storyboardService,
			PersonaTemplateDataSvc:     storyboardService,
			StoryboardTemplateDataSvc:  storyboardService,
			SessionLinkDataSvc:         &sessionlink.Service{DB: d.DB, Logger: logger},
			RetroTagDataSvc:            retroService,
			HealthCheckDataSvc:         healthCheckDataSvc,
		},
		ProjectServices: http.ProjectServices{
			JiraDataSvc:        jiraDataSvc,
			IntegrationSvc:     integrationSvc,
			ProjectDataSvc:     projectDataSvc,
			WikiDataSvc:        wikiService,
			WorkItemDataSvc:    workItemDataSvc,
			RoadmapDataSvc:     roadmapDataSvc,
			DiagramDataSvc:     &diagram.Service{DB: d.DB, Logger: logger},
			SketchboardDataSvc: &sketchboard.Service{DB: d.DB, Logger: logger},
			RiskDataSvc:        riskService,
			CatalogDataSvc:     catalogDataSvc,
			ObjectiveDataSvc:   objectiveDataSvc,
			GoalDataSvc:        objectiveDataSvc,
			InitiativeDataSvc:  objectiveDataSvc,
			FeedbackDataSvc:    feedbackDataSvc,
		},
		ReviewServices: http.ReviewServices{
			PrivateFeedbackDataSvc: &privatefeedback.Service{DB: d.DB, Logger: logger},
			ReviewTemplateDataSvc:  &reviewtemplate.Service{DB: d.DB, Logger: logger},
			ReviewCycleDataSvc:     reviewCycleService,
			GrowthDataSvc:          &growth.Service{DB: d.DB, Logger: logger},
			CompetencyDataSvc:      &competency.Service{DB: d.DB, Logger: logger},
			OneOnOneDataSvc:        &oneonone.Service{DB: d.DB, Logger: logger},
		},
		integration:   integrationSvc,
		orgSSO:        orgSSODataSvc,
		scim:          scimStore,
		invites:       inviteCodeDataSvc,
		emailRetries:  emailRetryDataSvc,
		mailer:        mailer,
		retros:        retroService,
		retroTemplate: retroTemplateDataSvc,
		sprintReviews: sprintReviewService,
		teams:         teamService,
		checkins:      checkinService,
		organizations: organizationService,
		projects:      projectDataSvc,
		notifications: notificationDataSvc,
		feedback:      feedbackDataSvc,
		workItems:     workItemDataSvc,
		orgWebhooks:   orgWebhookService,
		wiki:          wikiService,
		reviewCycles:  reviewCycleService,
		risks:         riskService,
	}
}

// openDatabase connects to the database and migrates it
func openDatabase(c config.Config, logger *otelzap.Logger) *db.Service {
	return db.New(c.Admin.Email, &db.Config{
		Host:                   c.Db.Host,
		Port:                   c.Db.Port,
		User:                   c.Db.User,
		Password:               c.Db.Pass,
		Name:                   c.Db.Name,
		SSLMode:                c.Db.Sslmode,
		AESHashkey:             c.Config.AesHashkey,
		MaxIdleConns:           c.Db.MaxIdleConns,
		MaxOpenConns:           c.Db.MaxOpenConns,
		ConnMaxLifetime:        c.Db.ConnMaxLifetime,
		SharedInstances:        c.WsBusShared(),
		DefaultEstimationScale: c.Config.AllowedPointValues,
	}, logger, true)
}
