package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/strategy"
)

// strategy serves goals, objectives and initiatives
func (s *Service) strategy() *strategy.Service {
	return &strategy.Service{
		Guard:                s.guard(),
		Logger:               s.Logger,
		SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
		GoalDataSvc:          s.GoalDataSvc,
		ObjectiveDataSvc:     s.ObjectiveDataSvc,
		InitiativeDataSvc:    s.InitiativeDataSvc,
		OrganizationDataSvc:  s.OrganizationDataSvc,
		TeamDataSvc:          s.TeamDataSvc,
	}
}

func sessionUser(r *http.Request) string { return sessionUserID(r) }
