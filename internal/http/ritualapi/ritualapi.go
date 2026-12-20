// Package ritualapi holds the REST handlers of what teams do together: check-ins and their kudos, parking lots, health
// checks, working agreements, shoutouts and company values. The websocket service of a team's check-in page is
// internal/http/checkin.
package ritualapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	FeatureProject bool
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	CheckinDataSvc     CheckinDataSvc
	HealthCheckDataSvc HealthCheckDataSvc
	ShoutoutDataSvc    ShoutoutDataSvc
	AgreementDataSvc   AgreementDataSvc
	TeamDataSvc        TeamDataSvc
	WorkItemDataSvc    WorkItemDataSvc
	Email              EmailService
}
