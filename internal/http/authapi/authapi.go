// Package authapi holds the REST handlers of signing in and proving who one is: passwords, magic links, passkeys, two
// factor codes, account verification, organizations' single sign-on and the OAuth of MCP apps.
package authapi

import (
	"net/http"
	"net/netip"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/mcpoauth"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/orgsso"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	// BaseURL is the address of the app, path prefix included
	BaseURL    string
	PathPrefix string

	AllowGuests               bool
	AllowRegistration         bool
	AuthHeaderEmailHeader     string
	AuthHeaderUsernameHeader  string
	AuthLdapBasedn            string
	AuthLdapBindname          string
	AuthLdapBindpass          string
	AuthLdapCnAttr            string
	AuthLdapFilter            string
	AuthLdapMailAttr          string
	AuthLdapUrl               string
	AuthLdapUseTls            bool
	ExternalAPIEnabled        bool
	ExternalAPIVerifyRequired bool
	FeatureMCP                bool
	FeatureMCPOAuth           bool
	MCPOAuthSecret            string
	MagicLinkEnabled          bool
	MagicLinkRequired         bool
	OrgSSOAllowedPrefixes     []netip.Prefix
	OrgSSOEnabled             bool
	OrgSSOUnavailable         []string
	PasskeyEnabled            bool
	RequireVerifiedEmail      bool
	SMTPEnabled               bool
	SubscriptionsEnabled      bool
	TrustedProxies            []netip.Prefix
}

// Service serves the handlers. It holds the limits on guessing, so one serves all the requests of the app.
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	Cookie              CookieManager
	Email               EmailService
	AuthDataSvc         AuthDataSvc
	UserDataSvc         UserDataSvc
	OrgSSODataSvc       OrgSSODataSvc
	OrganizationDataSvc OrganizationDataSvc
	TeamDataSvc         TeamDataSvc
	SubscriptionDataSvc SubscriptionDataSvc
	MCPOAuthDataSvc     thunderdome.MCPOAuthDataSvc
	// OrgSSOProviders discovers organizations' identity providers
	OrgSSOProviders *orgsso.Providers
	// OrgSSOResolver looks up domains' verification records
	OrgSSOResolver orgsso.TXTResolver
	// WebAuthn is nil where there are no passkeys
	WebAuthn           *webauthn.WebAuthn
	PasskeyLoginSealer PasskeyLoginSealer
	// MCPOAuthHTTPClient fetches the details of apps signing in, nil outside tests
	MCPOAuthHTTPClient *http.Client

	// DisconnectUser ends a user's live connections
	DisconnectUser func(userID string)
	// InviteByCode lets only those holding a valid invite of the kind through
	InviteByCode func(kind string, strict bool, h http.HandlerFunc) http.HandlerFunc

	// passkeyLoginLimiter bounds the public requests that start a passkey login
	passkeyLoginLimiter *ratelimit.Limiter
	// reauthLimiter bounds password guesses made with a session to add a passkey or remove 2FA, by user
	reauthLimiter *ratelimit.Limiter
	// passwordChangeLimiter bounds guesses of the current password made with a session, by user
	passwordChangeLimiter *ratelimit.Limiter
	// verifyResendLimiter bounds the public requests for a verification email, by client address
	verifyResendLimiter *ratelimit.Limiter
	// orgSSOPublicLimiter bounds the public requests of organization SSO sign ins, by client address
	orgSSOPublicLimiter *ratelimit.Limiter
	// orgSSOAdminLimiter bounds the requests an organization admin makes the server send to an identity provider or
	// resolver
	orgSSOAdminLimiter *ratelimit.Limiter
	mcpOAuth           *mcpoauth.Server
}

// NewService readies s to serve
func NewService(s Service) *Service {
	s.passkeyLoginLimiter = ratelimit.New(30, time.Minute)
	s.reauthLimiter = ratelimit.New(5, 15*time.Minute)
	s.passwordChangeLimiter = ratelimit.New(5, 15*time.Minute)
	s.verifyResendLimiter = ratelimit.New(10, 15*time.Minute)
	s.orgSSOPublicLimiter = ratelimit.New(30, time.Minute)
	s.orgSSOAdminLimiter = ratelimit.New(20, 15*time.Minute)

	return &s
}

// passkeysEnabled reports whether people may sign in with passkeys
func (s *Service) passkeysEnabled() bool { return s.Config.PasskeyEnabled && s.WebAuthn != nil }

func (s *Service) baseURL() string { return s.Config.BaseURL }
