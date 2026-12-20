package http

import (
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/strategy"
)

// strategy serves goals, objectives and initiatives
func (s *Service) strategy() *strategy.Service {
	service := &strategy.Service{
		Guard:                s.guard(),
		Logger:               s.Logger,
		SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		OrganizationDataSvc:  s.OrganizationDataSvc,
		TeamDataSvc:          s.TeamDataSvc,
	}
	service.Use(s.GoalDataSvc, s.ObjectiveDataSvc, s.InitiativeDataSvc)
	return service
}
