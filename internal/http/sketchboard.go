package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sketchboardapi"

// sketchboardAPI serves the sketchboards of projects, teams, departments and organizations
func (s *Service) sketchboardAPI() *sketchboardapi.Service {
	return &sketchboardapi.Service{
		Guard:              s.guard(),
		Logger:             s.Logger,
		SketchboardDataSvc: s.SketchboardDataSvc,
		Live:               s.sketchboardLive,
	}
}
