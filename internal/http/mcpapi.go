package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/mcpapi"

func (s *Service) mcpConfig() *mcpapi.Config {
	return &mcpapi.Config{
		PathPrefix:           s.Config.PathPrefix,
		FeatureProject:       s.Config.FeatureProject,
		FeatureDiagram:       s.Config.FeatureDiagram,
		FeatureSketchboard:   s.Config.FeatureSketchboard,
		FeatureWiki:          s.Config.FeatureWiki,
		FeatureRisks:         s.Config.FeatureRisks,
		FeaturePoker:         s.Config.FeaturePoker,
		FeatureRetro:         s.Config.FeatureRetro,
		FeatureSprintReview:  s.Config.FeatureSprintReview,
		FeatureStoryboard:    s.Config.FeatureStoryboard,
		FeatureHealthCheck:   s.Config.FeatureHealthCheck,
		OrganizationsEnabled: s.Config.OrganizationsEnabled,
	}
}

func (s *Service) mcpAPI() *mcpapi.Service {
	return &mcpapi.Service{Config: s.mcpConfig(), Logger: s.Logger, UserDataSvc: s.UserDataSvc}
}
