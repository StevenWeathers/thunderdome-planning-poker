// Package integrationapi holds the REST handlers of connections to other tools.
package integrationapi

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	IntegrationsBlockPrivateAddresses bool
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	IntegrationSvc IntegrationSvc
	JiraDataSvc    JiraDataSvc
	// Outbound calls other tools
	Outbound *http.Client
}
