package integrationapi

import (
	"context"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// JiraDataSvc is what these handlers need of it
type JiraDataSvc interface {
	FindInstancesByUserID(ctx context.Context, userId string) ([]thunderdome.JiraInstance, error)
	GetInstanceByID(ctx context.Context, instanceId string) (thunderdome.JiraInstance, error)
	CreateInstance(ctx context.Context, userId string, host string, clientMail string, accessToken string, jiraDataCenter bool) (thunderdome.JiraInstance, error)
	UpdateInstance(ctx context.Context, userID string, instanceId string, host string, clientMail string, accessToken string) (thunderdome.JiraInstance, error)
	DeleteInstance(ctx context.Context, userID string, instanceId string) error
}

// IntegrationSvc is what these handlers need of it
type IntegrationSvc interface {
	Providers() []integration.Descriptor
	List(ctx context.Context, actor integration.Actor, ownerID string) ([]thunderdome.Connection, error)
	Create(ctx context.Context, actor integration.Actor, ownerID string, input integration.NewConnection) (thunderdome.Connection, error)
	ReplaceToken(ctx context.Context, actor integration.Actor, connectionID string, token string, expiresAt *time.Time) (thunderdome.Connection, error)
	Test(ctx context.Context, actor integration.Actor, connectionID string) (thunderdome.ExternalAccount, error)
	Delete(ctx context.Context, actor integration.Actor, ownerID string, connectionID string) error
	// Used and Rejected record the outcome of a call made with a connection
	Used(ctx context.Context, connectionID string, usedFor string)
	Rejected(ctx context.Context, connectionID string)
}
