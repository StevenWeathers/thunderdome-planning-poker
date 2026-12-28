// Package retroapi holds the REST handlers of retros, their templates, settings, tags and team trends. The websocket
// service of a running retro is in internal/http/retro.
package retroapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard        *access.Guard
	Logger       *otelzap.Logger
	RequireTeams bool
	// ProjectsEnabled is whether the instance has projects, whose sprints retros can be of
	ProjectsEnabled      bool
	RetroDataSvc         RetroDataSvc
	RetroTemplateDataSvc RetroTemplateDataSvc
	RetroTagDataSvc      RetroTagDataSvc
	ProjectDataSvc       ProjectDataSvc
	TeamDataSvc          TeamDataSvc
}
