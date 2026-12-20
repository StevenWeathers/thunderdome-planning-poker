package cmd

import (
	"context"
	_ "embed"
	"fmt"
	gonet "net"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/securecookie"
	"github.com/microcosm-cc/bluemonday"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/competency"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/growth"
	integrationData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"
	jiraData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/jira"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/privatefeedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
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
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/natsbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/redisbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/wsbus"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/webhook/subscription"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/cookie"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/agreementreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/admin"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/alert"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/apikey"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/auth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/availability"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/catalog"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/entitylogo"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/feedback"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/healthcheck"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/invitecode"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/objective"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/oneonone"
	orgSSOData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/orgwebhook"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retro"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/retrotemplate"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewcycle"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/reviewtemplate"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/roadmap"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/scopefeature"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/shoutout"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	subscriptionData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/subscription"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/team"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/user"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	dbwikilive "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wsclaim"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/invitesender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemautomation"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itememailsender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/memberprofilereminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/projectwebhooksender"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/reviewreminder"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/teamdigest"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikireview"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/ui"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc/credentials"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/email"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/feedbacksender"
	"go.uber.org/zap"

	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Launches the Thunderdome webapp on http://localhost:8080",
	Run: func(cmd *cobra.Command, args []string) {
		// Check for --live flag
		liveFlag, _ := cmd.Flags().GetBool("live")
		// Check for 'live' as first argument
		liveArg := len(args) > 0 && args[0] == "live"

		embedUseOS := liveFlag || liveArg

		serve(embedUseOS)
	},
}

const repoURL = "https://github.com/StevenWeathers/thunderdome-planning-poker"

func init() {
	RootCmd.AddCommand(serveCmd)
	// Add --live flag to serve command
	serveCmd.Flags().Bool("live", false, "Enable live reload mode")
	// Deprecated: live subcommand for backwards compatibility
	liveCmd := &cobra.Command{
		Use:   "live",
		Short: "[DEPRECATED] Use 'serve --live' instead. Launches the Thunderdome webapp.",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println("[DEPRECATED] The 'live' subcommand is deprecated. Use 'serve --live' instead.")
			serve(true)
		},
		Hidden: true, // Hide from help output
	}
	RootCmd.AddCommand(liveCmd)
}

// stored tokens are only as private as the key they are encrypted with, and the default one is public
func warnIfConnectionsUseDefaultKey(c config.Config, store *integrationData.Service, logger *otelzap.Logger) {
	if !c.UsesDefaultAESHashKey() {
		return
	}
	used, err := store.HasConnections(context.Background())
	if err != nil {
		logger.Error("unable to check for connections", zap.Error(err))
		return
	}
	if used {
		logger.Warn("people's tokens for other tools are encrypted with the default config.aes_hashkey, which is public. " +
			"Set your own and ask people to enter their tokens again.")
	}
}

// says why organizations can't set up SSO when it was asked for but something it needs is missing
func warnOrgSSOUnavailable(c config.Config, logger *otelzap.Logger) {
	if !c.Auth.OrgSSO.Enabled || c.Auth.Method != "normal" || !c.Config.OrganizationsEnabled {
		return
	}
	logger.Warn("organization SSO is off because config.aes_hashkey is the public default. " +
		"Set your own key to let organizations use their identity provider.")
}

func serve(embedUseOS bool) {
	version := RootCmd.Version
	zlog, _ := zap.NewProduction(
		zap.Fields(
			zap.String("version", version),
		),
	)
	defer func() {
		_ = zlog.Sync()
	}()
	logger := otelzap.New(zlog)

	c := config.InitConfig(logger)
	// fail before anything is started or migrated
	if err := c.CheckStartup(); err != nil {
		logger.Fatal("invalid configuration", zap.Error(err))
	}

	if c.Otel.Enabled {
		cleanup := initTracer(
			logger,
			c.Otel.ServiceName,
			c.Otel.CollectorUrl,
			c.Otel.InsecureMode,
		)
		defer func() {
			_ = cleanup(context.Background())
		}()
	}

	ldapEnabled := c.Auth.Method == "ldap"
	headerAuthEnabled := c.Auth.Method == "header"
	oidcAuthEnabled := c.Auth.Method == "oidc"
	magicLinkEnabled := c.MagicLinkEnabled()
	magicLinkRequired := magicLinkEnabled && c.Auth.MagicLink.Required
	passkeyEnabled := c.PasskeyEnabled()
	var passkeyAuth *webauthn.WebAuthn
	if passkeyEnabled {
		var passkeyErr error
		passkeyAuth, passkeyErr = webauthn.New(&webauthn.Config{
			RPID:          c.PasskeyRPID(),
			RPDisplayName: c.Auth.Passkey.RPName,
			RPOrigins:     c.PasskeyOrigins(),
		})
		if passkeyErr != nil {
			// a domain that can't hold passkeys, such as an IP address, only costs the feature and not the app
			logger.Warn("passkeys are disabled, set auth.passkey.rp_id and auth.passkey.origins", zap.Error(passkeyErr))
			passkeyEnabled = false
			passkeyAuth = nil
		}
	}
	emailVerificationRequired := c.EmailVerificationRequired()
	if c.Auth.EmailVerification.Required && !emailVerificationRequired {
		logger.Warn("auth.email_verification.required is ignored because auth.magic_link.required is true, " +
			"opening the emailed link already verifies the email")
	}
	googleAuthEnabled := c.Auth.Google.Enabled
	if magicLinkRequired && googleAuthEnabled {
		logger.Warn("auth.google.enabled is ignored because auth.magic_link.required is true, Google sign in is disabled")
		googleAuthEnabled = false
	}

	// where the bytes of images are kept, which is checked by keeping a file there now rather than at the first upload
	blobs, blobErr := storage.New(context.Background(), c.Storage, nil)
	if blobErr != nil {
		logger.Fatal("invalid storage", zap.Error(blobErr))
	}
	logger.Info("storing files", zap.String("backend", blobs.Active()))
	// files can only be attached when turned on, and where they are kept outside the database
	attachmentsEnabled := c.Feature.ProjectAttachments && blobs.ActiveBackend() != nil
	if c.Feature.ProjectAttachments && !attachmentsEnabled {
		logger.Warn("feature.project_attachments needs storage.backend to be filesystem or s3, attachments are off")
	}
	storyboardAttachmentsEnabled := c.Feature.StoryboardAttachments && blobs.ActiveBackend() != nil
	if c.Feature.StoryboardAttachments && !storyboardAttachmentsEnabled {
		logger.Warn("feature.storyboard_attachments needs storage.backend to be filesystem or s3, storyboard attachments are off")
	}
	attachmentMaxBytes, projectAttachmentsMaxBytes := c.AttachmentLimits()

	d := db.New(c.Admin.Email, &db.Config{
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

	// how this instance shares websocket rooms with the others, started before anything can connect to one
	wsCluster, wsBusErr := wsbus.New(context.Background(), wsbus.Config{
		Driver:      c.Ws.Bus.Driver,
		PostgresDSN: c.Ws.Bus.Postgres.Dsn,
		NATS: natsbus.Config{
			URLs: c.Ws.Bus.Nats.Urls, Prefix: c.Ws.Bus.Nats.Prefix, Name: c.Ws.Bus.Nats.Name, Token: c.Ws.Bus.Nats.Token,
			User: c.Ws.Bus.Nats.User, Password: c.Ws.Bus.Nats.Password, CredsFile: c.Ws.Bus.Nats.CredsFile,
			NKeySeedFile: c.Ws.Bus.Nats.NkeySeedFile, TLS: c.Ws.Bus.Nats.Tls, CAFile: c.Ws.Bus.Nats.CaFile,
			CertFile: c.Ws.Bus.Nats.CertFile, KeyFile: c.Ws.Bus.Nats.KeyFile,
		},
		Redis: redisbus.Config{
			URL: c.Ws.Bus.Redis.Url,
			Sentinel: redisbus.Sentinel{
				MasterName: c.Ws.Bus.Redis.SentinelMasterName, Addrs: c.Ws.Bus.Redis.SentinelAddrs,
				Password: c.Ws.Bus.Redis.SentinelPassword,
			},
			ClusterAddrs: c.Ws.Bus.Redis.ClusterAddrs, Prefix: c.Ws.Bus.Redis.Prefix, Username: c.Ws.Bus.Redis.Username,
			Password: c.Ws.Bus.Redis.Password, DB: c.Ws.Bus.Redis.Db, TLS: c.Ws.Bus.Redis.Tls, CAFile: c.Ws.Bus.Redis.CaFile,
			CertFile: c.Ws.Bus.Redis.CertFile, KeyFile: c.Ws.Bus.Redis.KeyFile,
		},
		// claims have to be seen by every node, whichever the bus, so they are kept in the database they share
		Claims: func(namespace string) wshub.ClaimStore {
			return &wsclaim.Service{DB: d.DB, Logger: logger, Namespace: namespace}
		},
	}, d.DB, fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Db.Host, c.Db.Port, c.Db.User, c.Db.Pass, c.Db.Name, c.Db.Sslmode), logger)
	if wsBusErr != nil {
		logger.Fatal("invalid websocket bus", zap.Error(wsBusErr))
	}
	logger.Info("websocket bus", zap.String("driver", c.Ws.Bus.Driver), zap.Bool("shared", wsCluster != nil))

	var wikiLiveStore wikilive.Store
	if wsCluster != nil {
		wikiLiveStore = dbwikilive.New(context.Background(), d.DB, logger)
	}

	userService := &user.Service{DB: d.DB, Logger: logger, Storage: blobs}
	orgSSOEnabled := c.OrgSSOEnabled()
	apkService := &apikey.Service{DB: d.DB, Logger: logger, OrgSSOEnabled: orgSSOEnabled}
	alertService := &alert.Service{DB: d.DB, Logger: logger}
	authService := &auth.Service{
		DB: d.DB, Logger: logger, AESHashkey: d.Config.AESHashkey, RequireVerifiedEmail: emailVerificationRequired,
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
	wikiEmbeds, embedErr := c.WikiEmbedPolicy()
	if embedErr != nil {
		logger.Fatal("invalid feature.wiki_embed_services", zap.Error(embedErr))
	}
	orgSSOAllowedPrefixes, prefixErr := c.OrgSSOAllowedPrefixes()
	if prefixErr != nil {
		logger.Fatal("invalid auth.org_sso.allowed_private_networks", zap.Error(prefixErr))
	}
	// when it was first turned on is what lets accounts that already existed keep signing in. Not knowing it would
	// lock them out, so the server doesn't start without it.
	if err := authService.ReconcileEmailVerificationPolicy(context.Background()); err != nil {
		logger.Fatal("unable to apply auth.email_verification.required", zap.Error(err))
	}
	richTextPolicy := sanitize.RichTextPolicy()
	battleService := &poker.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey,
		HTMLSanitizerPolicy: richTextPolicy, Storage: blobs,
	}
	checkinService := &team.CheckinService{DB: d.DB, Logger: logger, HTMLSanitizerPolicy: d.HTMLSanitizerPolicy}
	retroService := &retro.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey, HTMLSanitizerPolicy: richTextPolicy,
	}
	storyboardService := &storyboard.Service{
		DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey,
		HTMLSanitizerPolicy: richTextPolicy, Storage: blobs,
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
		AttachmentsEnabled:         attachmentsEnabled,
		AttachmentMaxBytes:         attachmentMaxBytes,
		ProjectAttachmentsMaxBytes: projectAttachmentsMaxBytes,
	}
	projectDataSvc := &project.Service{DB: d.DB, Logger: logger}
	healthCheckDataSvc := &healthcheck.Service{DB: d.DB}
	notificationDataSvc := &notification.Service{DB: d.DB, Logger: logger}
	inviteCodeDataSvc := &invitecode.Service{DB: d.DB, Logger: logger}
	workItemDataSvc := &workitem.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: richTextPolicy,
		SubscriptionsEnabled: c.Config.SubscriptionsEnabled, Storage: blobs, AESHashKey: d.Config.AESHashkey,
	}
	roadmapDataSvc := &roadmap.Service{DB: d.DB, Logger: logger}
	catalogDataSvc := &catalog.Service{DB: d.DB, Logger: logger}
	objectiveDataSvc := &objective.Service{DB: d.DB, Logger: logger}
	feedbackDataSvc := &feedback.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: bluemonday.StrictPolicy(), NotifyByEmail: c.Smtp.Enabled,
	}
	storyboardService.ProjectLookups = workItemDataSvc
	integrationSvc.ImportProjects = workItemDataSvc
	integrationSvc.Writer = workItemDataSvc

	cook := cookie.New(cookie.Config{
		AppDomain:           c.Http.Domain,
		PathPrefix:          c.Http.PathPrefix,
		CookieHashKey:       c.Http.CookieHashkey,
		FrontendCookieName:  c.Http.FrontendCookieName,
		SecureCookieName:    c.Http.BackendCookieName,
		SecureCookieFlag:    c.Http.SecureCookie,
		SessionCookieName:   c.Http.SessionCookieName,
		AuthStateCookieName: c.Http.AuthStateCookieName,
	})
	// where links in what webhooks are told of begin
	appURL := "https://" + c.Http.Domain + c.Http.PathPrefix
	if !c.Http.SecureProtocol {
		appURL = "http://" + c.Http.Domain + c.Http.PathPrefix
	}
	emailSvc := email.New(&email.Config{
		AppURL:            "https://" + c.Http.Domain + c.Http.PathPrefix + "/",
		RepoURL:           repoURL,
		SenderName:        "Thunderdome",
		SmtpEnabled:       c.Smtp.Enabled,
		SmtpHost:          c.Smtp.Host,
		SmtpPort:          c.Smtp.Port,
		SmtpSecure:        c.Smtp.Secure,
		SmtpUser:          c.Smtp.User,
		SmtpPass:          c.Smtp.Pass,
		SmtpSender:        c.Smtp.Sender,
		SmtpSkipTLSVerify: c.Smtp.SkipTLSVerify,
		SmtpAuth:          c.Smtp.Auth,
	}, logger)
	subscriptionService := subscription.New(subscription.Config{
		AccountSecret: c.Subscription.AccountSecret,
		WebhookSecret: c.Subscription.WebhookSecret,
	}, logger, subscriptionDataSvc, emailSvc, userService,
	)

	trustedProxies, proxiesErr := c.TrustedProxyPrefixes()
	if proxiesErr != nil {
		logger.Warn("http.trusted_proxies entries are ignored", zap.Error(proxiesErr))
	}
	// a passkey login's state is signed into the token the browser holds, and lasts as long as a challenge does
	var passkeyLoginSealer http.PasskeyLoginSealer
	if passkeyAuth != nil {
		passkeyLoginSealer = securecookie.New([]byte(c.Http.CookieHashkey), nil).
			MaxAge(int(thunderdome.PasskeyChallengeTTL.Seconds()))
	}

	uiHTTPFilesystem, uiFilesystem := ui.New(embedUseOS)
	orgWebhookService := &orgwebhook.Service{DB: d.DB, Logger: logger, AESHashKey: d.Config.AESHashkey}
	wikiService := &wiki.Service{
		DB: d.DB, Logger: logger, HTMLSanitizerPolicy: richTextPolicy, Storage: blobs, AppURL: appURL,
		AESHashKey: d.Config.AESHashkey,
	}
	h := http.New(http.Service{
		WsCluster:          wsCluster,
		WikiLiveStore:      wikiLiveStore,
		WebAuthn:           passkeyAuth,
		PasskeyLoginSealer: passkeyLoginSealer,
		Config: &http.Config{
			IntegrationsBlockPrivateAddresses: c.Config.IntegrationsBlockPrivateAddresses,

			Port:                         c.Http.Port,
			HttpWriteTimeout:             c.Http.WriteTimeout,
			HttpReadTimeout:              c.Http.ReadTimeout,
			HttpIdleTimeout:              c.Http.IdleTimeout,
			HttpReadHeaderTimeout:        c.Http.ReadHeaderTimeout,
			AppDomain:                    c.Http.Domain,
			SecureProtocol:               c.Http.SecureProtocol,
			PathPrefix:                   c.Http.PathPrefix,
			ExternalAPIEnabled:           c.Config.AllowExternalApi,
			ExternalAPIVerifyRequired:    c.Config.ExternalApiVerifyRequired,
			OIDCRequireVerifiedEmail:     c.Auth.OIDC.RequireVerifiedEmail,
			UserAPIKeyLimit:              c.Config.UserApikeyLimit,
			LdapEnabled:                  ldapEnabled,
			HeaderAuthEnabled:            headerAuthEnabled,
			MagicLinkEnabled:             magicLinkEnabled,
			MagicLinkRequired:            magicLinkRequired,
			PasskeyEnabled:               passkeyEnabled,
			RequireVerifiedEmail:         emailVerificationRequired,
			OrgSSOEnabled:                orgSSOEnabled,
			OrgSSOAllowedPrefixes:        orgSSOAllowedPrefixes,
			OrgSSOUnavailable:            c.OrgSSOUnavailableReasons(),
			SMTPEnabled:                  c.Smtp.Enabled,
			TrustedProxies:               trustedProxies,
			FeaturePoker:                 c.Feature.Poker,
			FeatureRetro:                 c.Feature.Retro,
			FeatureStoryboard:            c.Feature.Storyboard,
			FeatureProject:               c.Feature.Project,
			FeatureHealthCheck:           c.Feature.HealthCheck,
			FeatureMCP:                   c.Feature.MCP,
			FeatureMCPOAuth:              c.Feature.MCPOAuth,
			MCPOAuthSecret:               c.Config.AesHashkey,
			FeatureProjectImageUploads:   c.Feature.ProjectImageUploads,
			FeatureUserAvatarUploads:     c.Feature.UserAvatarUploads,
			FeatureLogoUploads:           c.Feature.LogoUploads,
			FeatureStoryImageImport:      c.Feature.StoryImageImport,
			FeatureProjectAttachments:    attachmentsEnabled,
			FeatureStoryboardAttachments: storyboardAttachmentsEnabled,
			FeatureProjectWebhooks:       c.Feature.ProjectOutboundWebhooks,
			FeatureWiki:                  c.Feature.Wiki,
			FeatureStoryboardPublicLinks: c.Feature.Storyboard && c.Feature.StoryboardPublicLinks,
			FeatureWikiPublicLinks:       c.Feature.Wiki && c.Feature.WikiPublicLinks,
			WikiEmbeds:                   wikiEmbeds,
			FeatureProjectFeedbackPortal: c.Feature.Project && c.Feature.ProjectFeedbackPortal,
			FeedbackPostLimit:            c.Config.FeedbackPostLimit,
			FeedbackVoteLimit:            c.Config.FeedbackVoteLimit,
			FeedbackGuard: http.FeedbackGuardConfig{
				Key:                    c.Config.AesHashkey,
				Honeypot:               c.Config.FeedbackHoneypot,
				Token:                  c.Config.FeedbackFormToken,
				MinSeconds:             c.Config.FeedbackMinSeconds,
				TokenMaxHours:          max(c.Config.FeedbackTokenMaxHours, 1),
				MaxLinks:               c.Config.FeedbackMaxLinks,
				BlockedTerms:           c.Config.FeedbackBlockedTerms,
				ContentAction:          c.Config.FeedbackContentAction,
				DuplicateWindowMinutes: c.Config.FeedbackDuplicateWindowMinutes,
			},
			FeedbackRequireLogin:       c.Config.FeedbackRequireLogin,
			AllowCsvImport:             c.Config.AllowCsvImport,
			AllowJiraImport:            c.Config.AllowJiraImport,
			AttachmentMaxBytes:         attachmentMaxBytes,
			ProjectAttachmentsMaxBytes: projectAttachmentsMaxBytes,
			OrganizationsEnabled:       c.Config.OrganizationsEnabled,
			AvatarService:              c.Config.AvatarService,
			EmbedUseOS:                 embedUseOS,
			CleanupBattlesDaysOld:      c.Config.CleanupBattlesDaysOld,
			CleanupRetrosDaysOld:       c.Config.CleanupRetrosDaysOld,
			CleanupStoryboardsDaysOld:  c.Config.CleanupStoryboardsDaysOld,
			StoryboardHistoryDays:      c.Config.StoryboardHistoryDays,
			CleanupGuestsDaysOld:       c.Config.CleanupGuestsDaysOld,
			RequireTeams:               c.Config.RequireTeams,
			RetroDefaultTemplateID:     c.Config.RetroDefaultTemplateID,
			AuthLdapUrl:                c.Auth.Ldap.Url,
			AuthLdapUseTls:             c.Auth.Ldap.UseTls,
			AuthLdapBindname:           c.Auth.Ldap.Bindname,
			AuthLdapBindpass:           c.Auth.Ldap.Bindpass,
			AuthLdapBasedn:             c.Auth.Ldap.Basedn,
			AuthLdapFilter:             c.Auth.Ldap.Filter,
			AuthLdapMailAttr:           c.Auth.Ldap.MailAttr,
			AuthLdapCnAttr:             c.Auth.Ldap.CnAttr,
			AuthHeaderUsernameHeader:   c.Auth.Header.UsernameHeader,
			AuthHeaderEmailHeader:      c.Auth.Header.EmailHeader,
			AllowGuests:                c.Config.AllowGuests,
			AllowRegistration:          c.Config.AllowRegistration,
			ShowActiveCountries:        c.Config.ShowActiveCountries,
			SubscriptionsEnabled:       c.Config.SubscriptionsEnabled,
			GoogleAuth: http.AuthProvider{
				Enabled: googleAuthEnabled,
				AuthProviderConfig: thunderdome.AuthProviderConfig{
					ProviderName:           "google",
					ProviderURL:            "https://accounts.google.com",
					ClientID:               c.Auth.Google.ClientID,
					ClientSecret:           c.Auth.Google.ClientSecret,
					RequestedScopes:        c.Auth.OIDC.RequestedScopes,
					RequestedIDTokenClaims: c.Auth.OIDC.RequestedIDTokenClaims,
				},
			},
			OIDCAuth: http.AuthProvider{
				Enabled: oidcAuthEnabled,
				AuthProviderConfig: thunderdome.AuthProviderConfig{
					ProviderName:           c.Auth.OIDC.ProviderName,
					ProviderURL:            c.Auth.OIDC.ProviderURL,
					ClientID:               c.Auth.OIDC.ClientID,
					ClientSecret:           c.Auth.OIDC.ClientSecret,
					RequestedScopes:        c.Auth.OIDC.RequestedScopes,
					RequestedIDTokenClaims: c.Auth.OIDC.RequestedIDTokenClaims,
				},
			},
			WebsocketConfig: http.WebsocketConfig{
				WriteWaitSec:       c.Http.WebsocketWriteWaitSec,
				PingPeriodSec:      c.Http.WebsocketPingPeriodSec,
				PongWaitSec:        c.Http.WebsocketPongWaitSec,
				WebsocketSubdomain: c.Http.WebsocketSubdomain,
			},
		},
		Email:                      emailSvc,
		Cookie:                     cook,
		Logger:                     logger,
		UserDataSvc:                userService,
		ApiKeyDataSvc:              apkService,
		MCPOAuthDataSvc:            &mcpoauth.Service{DB: d.DB, Logger: logger, OrgSSOEnabled: orgSSOEnabled},
		OrgSSODataSvc:              orgSSOStore,
		AlertDataSvc:               alertService,
		AuthDataSvc:                authService,
		PokerDataSvc:               battleService,
		CheckinDataSvc:             checkinService,
		RetroDataSvc:               retroService,
		StoryboardDataSvc:          storyboardService,
		TeamDataSvc:                teamService,
		OrganizationDataSvc:        organizationService,
		AdminDataSvc:               adminService,
		SubscriptionDataSvc:        subscriptionDataSvc,
		JiraDataSvc:                jiraDataSvc,
		IntegrationSvc:             integrationSvc,
		RetroTemplateDataSvc:       retroTemplateDataSvc,
		ColorLegendTemplateDataSvc: storyboardService,
		PersonaTemplateDataSvc:     storyboardService,
		StoryboardTemplateDataSvc:  storyboardService,
		RetroTagDataSvc:            retroService,
		UserTitleDataSvc:           organizationService,
		OrganizationRoleDataSvc:    organizationService,
		DirectoryDataSvc:           teamService,
		SkillDataSvc:               teamService,
		CredentialDataSvc:          teamService,
		DigestDataSvc:              teamService,
		AgreementDataSvc:           teamService,
		OnboardingDataSvc:          teamService,
		SubscriptionSvc:            subscriptionService,
		ProjectDataSvc:             projectDataSvc,
		EntityLogoDataSvc:          &entitylogo.Service{DB: d.DB, Logger: logger, Storage: blobs},
		ScopeFeatureDataSvc:        &scopefeature.Service{DB: d.DB, Logger: logger},
		ShoutoutDataSvc:            &shoutout.Service{DB: d.DB, Logger: logger},
		PrivateFeedbackDataSvc:     &privatefeedback.Service{DB: d.DB, Logger: logger},
		ReviewTemplateDataSvc:      &reviewtemplate.Service{DB: d.DB, Logger: logger},
		ReviewCycleDataSvc:         reviewCycleService,
		WikiDataSvc:                wikiService,
		OrganizationWebhookDataSvc: orgWebhookService,
		HealthCheckDataSvc:         healthCheckDataSvc,
		NotificationDataSvc:        notificationDataSvc,
		InviteCodeDataSvc:          inviteCodeDataSvc,
		WorkItemDataSvc:            workItemDataSvc,
		AvailabilityDataSvc:        &availability.Service{DB: d.DB},
		RoadmapDataSvc:             roadmapDataSvc,
		CatalogDataSvc:             catalogDataSvc,
		ObjectiveDataSvc:           objectiveDataSvc,
		GoalDataSvc:                objectiveDataSvc,
		GrowthDataSvc:              &growth.Service{DB: d.DB, Logger: logger},
		CompetencyDataSvc:          &competency.Service{DB: d.DB, Logger: logger},
		OneOnOneDataSvc:            &oneonone.Service{DB: d.DB, Logger: logger},
		InitiativeDataSvc:          objectiveDataSvc,
		FeedbackDataSvc:            feedbackDataSvc,
		UIConfig: thunderdome.UIConfig{
			AppConfig: thunderdome.AppConfig{
				AllowedPointValues:           c.Config.AllowedPointValues,
				DefaultPointValues:           c.Config.DefaultPointValues,
				ShowWarriorRank:              c.Config.ShowWarriorRank,
				AvatarService:                c.Config.AvatarService,
				ToastTimeout:                 c.Config.ToastTimeout,
				AllowGuests:                  c.Config.AllowGuests,
				AllowRegistration:            c.Config.AllowRegistration && c.Auth.Method == "normal",
				AllowJiraImport:              c.Config.AllowJiraImport,
				AllowCsvImport:               c.Config.AllowCsvImport,
				DefaultLocale:                c.Config.DefaultLocale,
				OrganizationsEnabled:         c.Config.OrganizationsEnabled,
				ExternalAPIEnabled:           c.Config.AllowExternalApi,
				UserAPIKeyLimit:              c.Config.UserApikeyLimit,
				AppVersion:                   version,
				CookieName:                   c.Http.FrontendCookieName,
				PathPrefix:                   c.Http.PathPrefix,
				CleanupGuestsDaysOld:         c.Config.CleanupGuestsDaysOld,
				CleanupBattlesDaysOld:        c.Config.CleanupBattlesDaysOld,
				CleanupRetrosDaysOld:         c.Config.CleanupRetrosDaysOld,
				CleanupStoryboardsDaysOld:    c.Config.CleanupStoryboardsDaysOld,
				ShowActiveCountries:          c.Config.ShowActiveCountries,
				LdapEnabled:                  ldapEnabled,
				HeaderAuthEnabled:            headerAuthEnabled,
				MagicLinkEnabled:             magicLinkEnabled,
				MagicLinkRequired:            magicLinkRequired,
				PasskeyEnabled:               passkeyEnabled,
				RequireVerifiedEmail:         emailVerificationRequired,
				OrgSSOEnabled:                orgSSOEnabled,
				GoogleAuthEnabled:            googleAuthEnabled,
				OIDCAuthEnabled:              oidcAuthEnabled,
				OIDCProviderName:             c.Auth.OIDC.ProviderName,
				FeaturePoker:                 c.Feature.Poker,
				FeatureRetro:                 c.Feature.Retro,
				FeatureStoryboard:            c.Feature.Storyboard,
				FeatureProject:               c.Feature.Project,
				FeatureHealthCheck:           c.Feature.HealthCheck,
				FeatureMCP:                   c.Feature.MCP && c.Config.AllowExternalApi,
				FeatureMCPOAuth:              c.Feature.MCPOAuth && c.Feature.MCP && c.Config.AllowExternalApi,
				FeatureProjectImageUploads:   c.Feature.ProjectImageUploads,
				FeatureUserAvatarUploads:     c.Feature.UserAvatarUploads,
				FeatureLogoUploads:           c.Feature.LogoUploads,
				FeatureStoryImageImport:      c.Feature.StoryImageImport,
				FeatureProjectAttachments:    attachmentsEnabled,
				FeatureStoryboardAttachments: storyboardAttachmentsEnabled,
				FeatureProjectWebhooks:       c.Feature.ProjectOutboundWebhooks,
				FeatureWiki:                  c.Feature.Wiki,
				FeatureStoryboardPublicLinks: c.Feature.Storyboard && c.Feature.StoryboardPublicLinks,
				FeatureWikiPublicLinks:       c.Feature.Wiki && c.Feature.WikiPublicLinks,
				FeatureWikiEmbeds:            wikiEmbeds.Enabled(),
				WikiEmbedServices:            wikiEmbeds.Catalog(),
				FeatureFeedbackPortal:        c.Feature.Project && c.Feature.ProjectFeedbackPortal,
				AttachmentMaxBytes:           attachmentMaxBytes,
				RequireTeams:                 c.Config.RequireTeams,
				SubscriptionsEnabled:         c.Config.SubscriptionsEnabled,
				Subscription:                 c.Subscription,
				RepoURL:                      repoURL,
				RetroDefaultTemplateID:       c.Config.RetroDefaultTemplateID,
				WebsocketSubdomain:           c.Http.WebsocketSubdomain,
				DefaultPointAverageRounding:  c.Config.DefaultPointAverageRounding,
				ItemEmailNotifications:       c.Config.ItemEmailNotifications && c.Smtp.Enabled,
				TeamDigests:                  c.Smtp.Enabled,
			},
		},
	}, uiFilesystem, uiHTTPFilesystem)

	// sends what games and others queue for other tools, for as long as the app runs. It starts once the server can
	// be told of what it changes.
	go integrationSvc.RunJobs(context.Background())

	// sends again the invites that were pending when links became codes, and keeps trying those that fail. It only
	// runs where mail is sent, as nothing could be told otherwise.
	if c.Smtp.Enabled {
		inviteResendAttempts, inviteResendDelay, inviteResendBatch := c.InviteResendLimits()
		inviteSender := &invitesender.Sender{
			Queue: inviteCodeDataSvc, Codes: inviteCodeDataSvc, Teams: teamService,
			Organizations: organizationService, Projects: projectDataSvc, Email: emailSvc, Logger: logger,
			OrganizationsEnabled: c.Config.OrganizationsEnabled, ProjectsEnabled: c.Feature.Project,
			MaxAttempts: inviteResendAttempts, RetryDelay: inviteResendDelay, BatchSize: inviteResendBatch,
		}
		go inviteSender.Run(context.Background())
	}

	// emails the work item notifications that people chose to get, and keeps trying those that fail
	if c.Smtp.Enabled && c.Config.ItemEmailNotifications {
		itemEmailSender := &itememailsender.Sender{
			Queue: notificationDataSvc, Email: emailSvc, Logger: logger,
			MaxAttempts: 5, RetryDelay: 5 * time.Minute, BatchSize: 20,
		}
		go itemEmailSender.Run(context.Background())
	}

	// keeps the posts of feedback portals in step with the work they are tied to, and emails those who follow a post
	// when its status changes
	if c.Feature.Project && c.Feature.ProjectFeedbackPortal {
		feedbackSender := &feedbacksender.Sender{
			Queue: feedbackDataSvc, Logger: logger, MaxAttempts: 5, RetryDelay: 5 * time.Minute, BatchSize: 20,
		}
		if c.Smtp.Enabled {
			feedbackSender.Email = emailSvc
		}
		go feedbackSender.Run(context.Background())
	}

	// emails the members of teams that turned on digests a summary of what happened, on the team's schedule
	if c.Smtp.Enabled {
		go (&teamdigest.Runner{Store: teamService, Email: emailSvc, Logger: logger, WithProjects: c.Feature.Project}).Run(context.Background())
	}

	// tells the addresses projects set up of what happens in them, and keeps trying those that fail
	if c.Feature.ProjectOutboundWebhooks {
		webhookSender := &projectwebhooksender.Sender{
			Queue: workItemDataSvc, Collect: orgWebhookService.Collect, Logger: logger,
			Client:      projectwebhooksender.NewClient(c.Config.IntegrationsBlockPrivateAddresses),
			MaxAttempts: 8, RetryDelay: time.Minute, BatchSize: 50, Keep: 30 * 24 * time.Hour,
		}
		go webhookSender.Run(context.Background())
	}

	// rechecks organizations' verified domains, and ends the SSO of those whose subscription lapsed
	if orgSSODataSvc != nil {
		ssoRunner := &orgsso.Runner{
			Store: orgSSODataSvc, Resolver: gonet.DefaultResolver, Logger: logger,
			SubscriptionsEnabled: c.Config.SubscriptionsEnabled,
			Disconnect:           h.DisconnectUsers, Forget: h.OrgSSOProviders.Forget,
		}
		go ssoRunner.Run(context.Background())
	}

	// tells the owners of wiki pages that a page is due for review
	if c.Feature.Wiki {
		go (&wikireview.Runner{Store: wikiService, Logger: logger}).Run(context.Background())
	}

	// asks team members to acknowledge their working agreement, and tells them when it is due for review
	go (&agreementreminder.Runner{Store: teamService, Logger: logger}).Run(context.Background())
	go (&memberprofilereminder.Runner{Store: teamService, Logger: logger}).Run(context.Background())
	// reminds people of reviews due soon or overdue
	go (&reviewreminder.Runner{Store: reviewCycleService, Logger: logger}).Run(context.Background())

	// archives the work of projects that asked for it once it has been done for a while
	go (&itemautomation.Runner{Store: workItemDataSvc, Logger: logger}).Run(context.Background())

	// removes the files of images that are gone, from where files are kept outside the database
	if len(blobs.Backends()) > 0 {
		sweeper := &storage.Sweeper{DB: d.DB, Store: blobs, Logger: logger}
		go sweeper.Run(context.Background())
	}

	err := h.ListenAndServe()
	if err != nil {
		logger.Fatal(err.Error())
	}
}

func initTracer(logger *otelzap.Logger, serviceName string, collectorURL string, insecure bool) func(context.Context) error {
	ctx := context.Background()
	logger.Ctx(ctx).Info("initializing open telemetry")
	secureOption := otlptracegrpc.WithTLSCredentials(credentials.NewClientTLSFromCert(nil, ""))
	if insecure {
		secureOption = otlptracegrpc.WithInsecure()
	}

	exporter, err := otlptrace.New(
		ctx,
		otlptracegrpc.NewClient(
			secureOption,
			otlptracegrpc.WithEndpoint(collectorURL),
		),
	)

	if err != nil {
		logger.Ctx(ctx).Fatal("error initializing tracer", zap.Error(err))
	}
	resources, err := resource.New(
		ctx,
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
			attribute.String("library.language", "go"),
		),
	)
	if err != nil {
		logger.Ctx(ctx).Error("Could not set resources: ", zap.Error(err))
	}

	otel.SetTracerProvider(
		sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(resources),
		),
	)
	return exporter.Shutdown
}
