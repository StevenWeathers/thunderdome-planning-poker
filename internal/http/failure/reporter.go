// Package failure writes the responses matching domain errors that more than one feature's REST handlers meet.
package failure

import "github.com/uptrace/opentelemetry-go-extra/otelzap"

// Reporter responds to domain errors, logging the unexpected ones
type Reporter struct {
	Logger *otelzap.Logger
}
