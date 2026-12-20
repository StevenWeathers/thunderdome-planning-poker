package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/pokerapi"

// pokerAPI serves Poker Planning games, estimation scales, settings and sending estimates
func (s *Service) pokerAPI() *pokerapi.Service {
	return &pokerapi.Service{
		Guard:          s.guard(),
		Config:         &pokerapi.Config{RequireTeams: s.Config.RequireTeams},
		Logger:         s.Logger,
		PokerDataSvc:   s.PokerDataSvc,
		ProjectDataSvc: s.ProjectDataSvc,
		IntegrationSvc: s.IntegrationSvc,
	}
}
