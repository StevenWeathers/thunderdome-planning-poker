package http

import (
	"context"
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/integrationapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/pokerapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *Service) integrationConfig() *integrationapi.Config {
	return &integrationapi.Config{IntegrationsBlockPrivateAddresses: s.Config.IntegrationsBlockPrivateAddresses}
}

func (s *Service) integrationAPI() *integrationapi.Service {
	return &integrationapi.Service{
		Guard:          s.guard(),
		Config:         s.integrationConfig(),
		Logger:         s.Logger,
		Outbound:       s.outbound,
		IntegrationSvc: s.IntegrationSvc,
		JiraDataSvc:    s.JiraDataSvc,
	}
}

func newOutboundClient(config *Config) *http.Client {
	return httpx.New(httpx.Options{
		BlockPrivateAddresses: config != nil && config.IntegrationsBlockPrivateAddresses,
	})
}

// IntegrationSvc manages connections to other tools, applying who may use them
type IntegrationSvc interface {
	integrationapi.IntegrationSvc
	wikiapi.IntegrationSvc
	pokerapi.IntegrationSvc
	workitems.IntegrationSvc
	StartImport(ctx context.Context, actor integration.Actor, projectID string, connectionID string, containerKey string) (thunderdome.ProjectImport, error)
	StartFileImport(ctx context.Context, actor integration.Actor, projectID string, source thunderdome.ProjectImport, items []thunderdome.ImportItem) (thunderdome.ProjectImport, error)
	GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error)
	CancelImport(ctx context.Context, projectID string, importID string) error
	StartImportRun(ctx context.Context, projectID string, importID string, canCreate bool) error
	CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error)
	ImportMappingOptions(ctx context.Context, projectID string, importID string, canCreate bool) (thunderdome.ImportMappingOptions, error)
	SaveImportMapping(ctx context.Context, projectID string, importID string, canCreate bool, mapping thunderdome.ImportMapping) (thunderdome.ImportPreview, error)
	SetStoriesNotifier(notify func(pokerID string))
}
