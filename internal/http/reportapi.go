package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/reportapi"

func (s *Service) reportConfig() *reportapi.Config {
	return &reportapi.Config{}
}

func (s *Service) reportAPI() *reportapi.Service {
	return &reportapi.Service{
		Guard:           s.guard(),
		Config:          s.reportConfig(),
		Logger:          s.Logger,
		WorkItemDataSvc: s.WorkItemDataSvc,
	}
}
