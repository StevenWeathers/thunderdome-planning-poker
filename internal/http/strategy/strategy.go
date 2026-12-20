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
	OrganizationDataSvc  Organizations
	TeamDataSvc          Teams

	// what Use sets, by what the handlers do with it
	goals            GoalReader
	goalWrites       GoalWriter
	goalKeyResults   GoalKeyResultWriter
	objectives       ObjectiveReader
	objectiveWrites  ObjectiveWriter
	keyResults       KeyResultWriter
	keyResultLinks   KeyResultLinker
	initiatives      InitiativeReader
	initiativeWrites InitiativeWriter
	initiativeItems  InitiativeGrouper
	initiativeTeams  InitiativePlacer
}

func (s *Service) failures() failure.Reporter { return failure.Reporter{Logger: s.Logger} }

// Use sets where goals, objectives and initiatives are kept, needed before serving requests
func (s *Service) Use(goals GoalDataSvc, objectives ObjectiveDataSvc, initiatives InitiativeDataSvc) {
	s.goals, s.goalWrites, s.goalKeyResults = goals, goals, goals
	s.objectives, s.objectiveWrites, s.keyResults, s.keyResultLinks = objectives, objectives, objectives, objectives
	s.initiatives, s.initiativeWrites, s.initiativeItems, s.initiativeTeams = initiatives, initiatives, initiatives, initiatives
}
