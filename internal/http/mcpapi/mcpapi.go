// Package mcpapi holds the Model Context Protocol endpoint, whose tools call the REST API of this app for AI agents.
package mcpapi

import (
	"context"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Config is the settings the endpoint follows, see the fields of the same names in internal/http
type Config struct {
	PathPrefix           string
	FeatureProject       bool
	FeatureDiagram       bool
	FeatureSketchboard   bool
	FeatureWiki          bool
	FeatureRisks         bool
	FeaturePoker         bool
	FeatureRetro         bool
	FeatureSprintReview  bool
	FeatureStoryboard    bool
	FeatureHealthCheck   bool
	OrganizationsEnabled bool
}

// UserDataSvc is what the endpoint needs of it
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// Service serves the MCP endpoint
type Service struct {
	Config      *Config
	Logger      *otelzap.Logger
	UserDataSvc UserDataSvc
}

// RegisterRoutes adds the MCP endpoint. Tool calls are made to tools, the app's own routes, and protect checks who is
// asking.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string, tools http.Handler,
	protect func(http.HandlerFunc) http.HandlerFunc,
) {
	router.Handle(prefix+"/api/mcp", protect(s.handleMCP(tools)))
}
