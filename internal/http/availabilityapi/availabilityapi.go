// Package availabilityapi holds the REST handlers of availability, time off, holidays and workload.
package availabilityapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	AvailabilityDataSvc AvailabilityDataSvc
	WorkItemDataSvc     WorkItemDataSvc
}
