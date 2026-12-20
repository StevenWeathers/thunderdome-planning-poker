package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ritualapi"

// ritualAPI serves check-ins, kudos, parking lots, health checks, working agreements, shoutouts and company values
func (s *Service) ritualAPI() *ritualapi.Service {
	return &ritualapi.Service{
		Guard:              s.guard(),
		Config:             &ritualapi.Config{FeatureProject: s.Config.FeatureProject},
		Logger:             s.Logger,
		CheckinDataSvc:     s.CheckinDataSvc,
		HealthCheckDataSvc: s.HealthCheckDataSvc,
		ShoutoutDataSvc:    s.ShoutoutDataSvc,
		AgreementDataSvc:   s.AgreementDataSvc,
		TeamDataSvc:        s.TeamDataSvc,
		WorkItemDataSvc:    s.WorkItemDataSvc,
		Email:              s.Email,
	}
}
