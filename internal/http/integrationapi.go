package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/integrationapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/pokerapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/httpx"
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
	projectapi.IntegrationSvc
	integrationapi.IntegrationSvc
	wikiapi.IntegrationSvc
	pokerapi.IntegrationSvc
	workitems.IntegrationSvc
	SetStoriesNotifier(notify func(pokerID string))
}
