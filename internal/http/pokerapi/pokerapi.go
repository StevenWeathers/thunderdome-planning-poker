// Package pokerapi holds the REST handlers of Poker Planning: games and their stories, estimation scales, default
// settings and sending estimates to other tools. The websocket service of a game is internal/http/poker.
package pokerapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	RequireTeams bool
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	PokerDataSvc   PokerDataSvc
	ProjectDataSvc ProjectDataSvc
	IntegrationSvc IntegrationSvc
}
