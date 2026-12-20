package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/reviews"

// reviews serves review cycles, growth, one on ones and private feedback
func (s *Service) reviews() *reviews.Service {
	return &reviews.Service{
		Guard:                  s.guard(),
		Logger:                 s.Logger,
		SubscriptionsEnabled:   s.Config.SubscriptionsEnabled,
		ProjectsEnabled:        s.Config.FeatureProject,
		OrgStructureEnabled:    s.orgAPI().OrgStructureEnabled,
		ReviewCycleDataSvc:     s.ReviewCycleDataSvc,
		ReviewTemplateDataSvc:  s.ReviewTemplateDataSvc,
		CompetencyDataSvc:      s.CompetencyDataSvc,
		GrowthDataSvc:          s.GrowthDataSvc,
		OneOnOneDataSvc:        s.OneOnOneDataSvc,
		PrivateFeedbackDataSvc: s.PrivateFeedbackDataSvc,
		ProjectDataSvc:         s.ProjectDataSvc,
		TeamDataSvc:            s.TeamDataSvc,
		OrganizationDataSvc:    s.OrganizationDataSvc,
	}
}
