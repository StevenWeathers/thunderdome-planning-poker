// Package strategy holds the REST handlers of what people and groups aim for: personal goals, the objectives and key
// results of organizations, departments and teams, and their initiatives.
package strategy

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
)

var validate = validator.New()

// Organizations tells what an organization is subscribed to
type Organizations interface {
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)
}

// Teams tells what a team is subscribed to
type Teams interface {
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request, needed to register routes
	Guard                *access.Guard
	Logger               *otelzap.Logger
	SubscriptionsEnabled bool
	GoalDataSvc          GoalDataSvc
	ObjectiveDataSvc     ObjectiveDataSvc
	InitiativeDataSvc    InitiativeDataSvc
	OrganizationDataSvc  Organizations
	TeamDataSvc          Teams
	// Risks is whether the instance has risk registers
	Risks bool
}

func (s *Service) failures() failure.Reporter { return failure.Reporter{Logger: s.Logger} }
