package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectapi"

func (s *Service) projectConfig() *projectapi.Config {
	return &projectapi.Config{
		FeaturePoker:               s.Config.FeaturePoker,
		FeatureRetro:               s.Config.FeatureRetro,
		FeatureProjectWebhooks:     s.Config.FeatureProjectWebhooks,
		FeatureProjectImageUploads: s.Config.FeatureProjectImageUploads,
		FeatureStoryboard:          s.Config.FeatureStoryboard,
		AllowCsvImport:             s.Config.AllowCsvImport,
		AllowJiraImport:            s.Config.AllowJiraImport,
		FeatureProject:             s.Config.FeatureProject,
		SubscriptionsEnabled:       s.Config.SubscriptionsEnabled,
		FeatureDiagramPublicLinks:  s.Config.FeatureDiagramPublicLinks,
		TrustedProxies:             s.Config.TrustedProxies,
	}
}

func (s *Service) projectAPI() *projectapi.Service {
	return &projectapi.Service{
		Guard:                       s.guard(),
		Config:                      s.projectConfig(),
		Logger:                      s.Logger,
		WorkItemURL:                 s.workItemURL,
		DisconnectFormerTeamMembers: s.disconnectFormerTeamMembers,
		OrgAPI:                      s.orgAPI,
		StoryboardAPI:               s.storyboardAPI,
		WorkItems:                   s.workItems,
		Live:                        s.projectLive,
		DiagramLive:                 s.diagramLive,
		ShareLimiters:               s.diagramShareLimiters,
		Drags:                       s.projectDrags,
		InviteByCode:                s.orgAPI().InviteByCode,
		OwnInvites:                  s.orgAPI().OwnInvitesAccess(),
		DiagramDataSvc:              s.DiagramDataSvc,
		WorkItemDataSvc:             s.WorkItemDataSvc,
		CatalogDataSvc:              s.CatalogDataSvc,
		PersonaTemplateDataSvc:      s.PersonaTemplateDataSvc,
		StoryboardDataSvc:           s.StoryboardDataSvc,
		ProjectDataSvc:              s.ProjectDataSvc,
		PokerDataSvc:                s.PokerDataSvc,
		RetroTemplateDataSvc:        s.RetroTemplateDataSvc,
		RetroDataSvc:                s.RetroDataSvc,
		OrganizationDataSvc:         s.OrganizationDataSvc,
		TeamDataSvc:                 s.TeamDataSvc,
		UserDataSvc:                 s.UserDataSvc,
		Email:                       s.Email,
		IntegrationSvc:              s.IntegrationSvc,
		NotificationDataSvc:         s.NotificationDataSvc,
		RoadmapDataSvc:              s.RoadmapDataSvc,
		ScopeFeatureDataSvc:         s.ScopeFeatureDataSvc,
	}
}
