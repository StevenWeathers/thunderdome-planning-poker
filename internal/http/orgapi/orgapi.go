// Package orgapi holds the REST handlers of organizations, departments, teams and their members.
package orgapi

import (
	"context"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	LdapEnabled          bool
	HeaderAuthEnabled    bool
	FeatureLogoUploads   bool
	OrganizationsEnabled bool
	SubscriptionsEnabled bool
	OIDCAuthEnabled      bool
	// SMTPEnabled is whether email is sent at all
	SMTPEnabled bool
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	CredentialDataSvc CredentialDataSvc
	SkillDataSvc      SkillDataSvc
	// SCIMGuard keeps what identity providers keep read only, nil when SCIM is off
	SCIMGuard SCIMGuard
	// SCIMReconcile puts back what an identity provider keeps after an import, nil when SCIM is off
	SCIMReconcile func(ctx context.Context, orgID string)

	OrganizationDataSvc        OrganizationDataSvc
	TeamDataSvc                TeamDataSvc
	Email                      EmailSvc
	AuthDataSvc                AuthDataSvc
	NotificationDataSvc        NotificationDataSvc
	DirectoryDataSvc           DirectoryDataSvc
	EntityLogoDataSvc          EntityLogoDataSvc
	InviteCodeDataSvc          InviteCodeDataSvc
	OrganizationRoleDataSvc    OrganizationRoleDataSvc
	OnboardingDataSvc          OnboardingDataSvc
	ProjectDataSvc             ProjectDataSvc
	WorkItemDataSvc            WorkItemDataSvc
	UserDataSvc                UserDataSvc
	OrgSSODataSvc              OrgSSODataSvc
	OrganizationWebhookDataSvc OrganizationWebhookDataSvc
	RetroDataSvc               RetroDataSvc
	UserTitleDataSvc           UserTitleDataSvc

	// DisconnectUser ends a user's live connections
	DisconnectUser func(userID string)
	// DisconnectFormerTeamMembers ends the live connections of those no longer in a team
	DisconnectFormerTeamMembers func(ctx context.Context)

	// exportingPeople holds the organizations whose people are being exported
	exportingPeople sync.Map
}
