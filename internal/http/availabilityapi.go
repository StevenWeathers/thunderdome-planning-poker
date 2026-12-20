package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/availabilityapi"

func (s *Service) availabilityConfig() *availabilityapi.Config {
	return &availabilityapi.Config{}
}

func (s *Service) availabilityAPI() *availabilityapi.Service {
	return &availabilityapi.Service{
		Guard:               s.guard(),
		Config:              s.availabilityConfig(),
		Logger:              s.Logger,
		AvailabilityDataSvc: s.AvailabilityDataSvc,
		WorkItemDataSvc:     s.WorkItemDataSvc,
	}
}
