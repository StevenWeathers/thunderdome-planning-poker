package cmd

import (
	"context"
	_ "embed"

	integrationData "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/integration"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/jobs"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/logging"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc/credentials"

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

// a signed cookie is trusted to say who someone is, so a known signing key lets anyone forge one
func warnIfCookiesUseDefaultKey(c config.Config, logger *otelzap.Logger) {
	if !c.UsesDefaultCookieHashKey() {
		return
	}
	logger.Warn("cookies are signed with the default http.cookie_hashkey, which is public, so sign-in cookies can be " +
		"forged. Set your own, which signs everyone out.")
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
	zlog, level := newLogger(version, zap.WrapCore(logging.DemoteCanceled))
	defer func() {
		_ = zlog.Sync()
	}()
	logger := otelzap.New(zlog)

	c := loadConfig(logger, level)
	// fail before anything is started or migrated
	if err := c.CheckStartup(); err != nil {
		logger.Fatal("invalid configuration", zap.Error(err))
	}
	warnIfCookiesUseDefaultKey(c, logger)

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

	signIn := signInMethods(c, logger)
	files := openStorage(c, logger)
	d := openDatabase(c, logger)
	// started before anything can connect to a websocket
	wsCluster, wikiLiveStore := openWebsocketBus(c, d, logger)
	// read before anything is written, so a value that can't be used stops the start
	wikiEmbeds, orgSSOAllowedPrefixes := parseAllowances(c, logger)
	emailSvc := newEmail(c, logger)
	data := newDataServices(c, d, signIn, files, emailSvc, logger)
	scheduler := jobs.New(data.admin, logger, secretsOf(c)...)
	// what the server sends is queued to be tried again when it can't be sent
	h := newServer(c, version, embedUseOS, signIn, files, wikiEmbeds, orgSSOAllowedPrefixes, wsCluster, wikiLiveStore, data, data.mailer,
		d, scheduler, logger)
	startBackgroundJobs(c, d, files, data, h, emailSvc, scheduler, logger)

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
