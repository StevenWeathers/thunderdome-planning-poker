package cmd

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/natsbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/redisbus"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wshub/wsbus"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	dbwikilive "github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wikilive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wsclaim"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikilive"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"go.uber.org/zap"
)

// signInSettings are the ways people may sign in, as they apply together
type signInSettings struct {
	ldapEnabled               bool
	headerAuthEnabled         bool
	oidcAuthEnabled           bool
	magicLinkEnabled          bool
	magicLinkRequired         bool
	passkeyEnabled            bool
	passkeyAuth               *webauthn.WebAuthn
	emailVerificationRequired bool
	googleAuthEnabled         bool
}

// fileSettings are where files are kept and what may be attached
type fileSettings struct {
	blobs                        *storage.Store
	attachmentsEnabled           bool
	storyboardAttachmentsEnabled bool
	riskAttachmentsEnabled       bool
	attachmentMaxBytes           int64
	projectAttachmentsMaxBytes   int64
}

// signInMethods reads which ways of signing in are on
func signInMethods(c config.Config, logger *otelzap.Logger) signInSettings {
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

	return signInSettings{
		ldapEnabled:               ldapEnabled,
		headerAuthEnabled:         headerAuthEnabled,
		oidcAuthEnabled:           oidcAuthEnabled,
		magicLinkEnabled:          magicLinkEnabled,
		magicLinkRequired:         magicLinkRequired,
		passkeyEnabled:            passkeyEnabled,
		passkeyAuth:               passkeyAuth,
		emailVerificationRequired: emailVerificationRequired,
		googleAuthEnabled:         googleAuthEnabled,
	}
}

// openStorage checks that files can be kept where they are configured to be
func openStorage(c config.Config, logger *otelzap.Logger) fileSettings {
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
	riskAttachmentsEnabled := c.Feature.Risks && c.Feature.RiskAttachments && blobs.ActiveBackend() != nil
	if c.Feature.Risks && c.Feature.RiskAttachments && !riskAttachmentsEnabled {
		logger.Warn("feature.risk_attachments needs storage.backend to be filesystem or s3, risk attachments are off")
	}
	attachmentMaxBytes, projectAttachmentsMaxBytes := c.AttachmentLimits()

	return fileSettings{
		blobs:                        blobs,
		attachmentsEnabled:           attachmentsEnabled,
		storyboardAttachmentsEnabled: storyboardAttachmentsEnabled,
		riskAttachmentsEnabled:       riskAttachmentsEnabled,
		attachmentMaxBytes:           attachmentMaxBytes,
		projectAttachmentsMaxBytes:   projectAttachmentsMaxBytes,
	}
}

// openWebsocketBus sets how this instance shares websocket rooms with the others, none when it is the only one
func openWebsocketBus(c config.Config, d *db.Service, logger *otelzap.Logger) (*wshub.Cluster, wikilive.Store) {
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

	return wsCluster, wikiLiveStore
}
