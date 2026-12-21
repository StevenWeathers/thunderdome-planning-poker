// Package scimapi serves SCIM 2.0 to organizations' identity providers, and lets their admins manage it
package scimapi

import (
	"context"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/scim"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// DataSvc keeps organizations' SCIM provisioning
type DataSvc interface {
	Ready(ctx context.Context, orgID string) (bool, error)
	Config(ctx context.Context, orgID string) (*thunderdome.OrgSCIMConfig, error)
	CreateToken(ctx context.Context, orgID string, actorID string) (string, error)
	Authenticate(ctx context.Context, token string) (string, error)
	TurnOff(ctx context.Context, orgID string, actorID string) error
	MarkApplied(ctx context.Context, orgID string) error
	SetReportingRole(ctx context.Context, orgID string, actorID string, roleID string) error
	UserList(ctx context.Context, orgID string, attribute string, value string, offset int, limit int) ([]*thunderdome.OrgSCIMUser, int, error)
	UserGet(ctx context.Context, orgID string, id string) (*thunderdome.OrgSCIMUser, error)
	UserCreate(ctx context.Context, orgID string, user *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error)
	UserUpdate(ctx context.Context, orgID string, user *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error)
	UserDelete(ctx context.Context, orgID string, id string) error
	Waiting(ctx context.Context, orgID string) ([]*thunderdome.OrgSCIMUser, error)
	SyncedFields(ctx context.Context, orgID string, userID string) ([]*thunderdome.SCIMSyncedFields, error)
	AuditList(ctx context.Context, orgID string, limit int, offset int) ([]*thunderdome.OrgSCIMAuditEvent, error)
}

// Reconciler applies what the identity provider sent to the organization
type Reconciler interface {
	Preview(ctx context.Context, orgID string) (*scim.Preview, error)
	Reconcile(ctx context.Context, orgID string, ids ...string) error
	Apply(ctx context.Context, orgID string, actorID string, previewed string,
		apply func(context.Context) error) error
	Approve(ctx context.Context, orgID string, actorID string, ids []string) error
}

// Config is what of the server's configuration the handlers need
type Config struct {
	// BaseURL is the address people reach the app at
	BaseURL              string
	SubscriptionsEnabled bool
}

// Service serves SCIM and its administration
type Service struct {
	Guard      *access.Guard
	Config     Config
	Logger     *otelzap.Logger
	DataSvc    DataSvc
	Reconciler Reconciler
	// IsSubscribed reports whether the organization has a subscription
	IsSubscribed func(ctx context.Context, orgID string) (bool, error)
}
