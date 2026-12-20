// Package userapi holds the REST handlers of a user's own account: their profile, avatar, email, API keys,
// notifications, invites, support tickets and team digests.
package userapi

import (
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	AvatarService     string
	FeatureProject    bool
	HeaderAuthEnabled bool
	LdapEnabled       bool
	OIDCAuthEnabled   bool
	SMTPEnabled       bool
	UserAPIKeyLimit   int
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	Cookie                 CookieManager
	Email                  EmailService
	UserDataSvc            UserDataSvc
	AuthDataSvc            AuthDataSvc
	AdminDataSvc           AdminDataSvc
	ApiKeyDataSvc          APIKeyDataSvc
	DigestDataSvc          DigestDataSvc
	NotificationDataSvc    NotificationDataSvc
	CheckinReminderDataSvc CheckinReminderDataSvc
	OrganizationDataSvc    OrganizationDataSvc
	TeamDataSvc            TeamDataSvc
	ProjectDataSvc         ProjectDataSvc

	// DisconnectUser ends a user's live connections
	DisconnectUser func(userID string)
	// InviteByCode lets only those holding a valid invite of the kind through
	InviteByCode func(kind string, strict bool, h http.HandlerFunc) http.HandlerFunc
	// OwnInvites lets users at their own pending invites
	OwnInvites func(h http.HandlerFunc) http.HandlerFunc
	// VerifyInvitedUser verifies the email of a user accepting an invite they opened by its code
	VerifyInvitedUser func(ctx context.Context, user *thunderdome.User)
}
