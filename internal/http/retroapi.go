package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/retroapi"

// retroAPI serves retros, their templates, settings, tags and team trends
func (s *Service) retroAPI() *retroapi.Service {
	return &retroapi.Service{
		Guard:                s.guard(),
		Logger:               s.Logger,
		RequireTeams:         s.Config.RequireTeams,
		ProjectsEnabled:      s.Config.FeatureProject,
		RetroDataSvc:         s.RetroDataSvc,
		RetroTemplateDataSvc: s.RetroTemplateDataSvc,
		RetroTagDataSvc:      s.RetroTagDataSvc,
		ProjectDataSvc:       s.ProjectDataSvc,
		TeamDataSvc:          s.TeamDataSvc,
	}
}
