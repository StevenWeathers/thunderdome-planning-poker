package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"

func (s *Service) wikiConfig() *wikiapi.Config {
	return &wikiapi.Config{
		AttachmentMaxBytes:         s.Config.AttachmentMaxBytes,
		FeaturePoker:               s.Config.FeaturePoker,
		FeatureProject:             s.Config.FeatureProject,
		FeatureProjectAttachments:  s.Config.FeatureProjectAttachments,
		FeatureProjectImageUploads: s.Config.FeatureProjectImageUploads,
		FeatureProjectWebhooks:     s.Config.FeatureProjectWebhooks,
		FeatureRetro:               s.Config.FeatureRetro,
		FeatureStoryboard:          s.Config.FeatureStoryboard,
		FeatureWiki:                s.Config.FeatureWiki,
		FeatureWikiPublicLinks:     s.Config.FeatureWikiPublicLinks,
		PathPrefix:                 s.Config.PathPrefix,
		ProjectAttachmentsMaxBytes: s.Config.ProjectAttachmentsMaxBytes,
		SubscriptionsEnabled:       s.Config.SubscriptionsEnabled,
		WikiEmbeds:                 s.Config.WikiEmbeds,
	}
}

// wikiAPI serves wikis. Build it once New has set up live editing.
func (s *Service) wikiAPI() *wikiapi.Service {
	return &wikiapi.Service{
		Links:               s.SessionLinkDataSvc,
		SessionLinkKinds:    s.linkAPI().Kinds,
		Guard:               s.guard(),
		Config:              s.wikiConfig(),
		Logger:              s.Logger,
		WikiDataSvc:         s.WikiDataSvc,
		IntegrationSvc:      s.IntegrationSvc,
		OrganizationDataSvc: s.OrganizationDataSvc,
		TeamDataSvc:         s.TeamDataSvc,
		ProjectDataSvc:      s.ProjectDataSvc,
		RetroDataSvc:        s.RetroDataSvc,
		SprintReviewDataSvc: s.SprintReviewDataSvc,
		WorkItemDataSvc:     s.WorkItemDataSvc,
		SubscriptionDataSvc: s.SubscriptionDataSvc,
		Live:                s.wikiLive,
		ExportLimiter:       s.wikiSiteExportLimiter,
		ProjectImagesLimit:  s.projectAPI().ProjectImagesLimit,
	}
}
