package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"

// MCP's wiki tools build requests with the bodies of the wiki handlers
type (
	wikiPageCreateRequestBody = wikiapi.WikiPageCreateRequestBody
	wikiPageUpdateRequestBody = wikiapi.WikiPageUpdateRequestBody
	wikiPreviewRequestBody    = wikiapi.WikiPreviewRequestBody
	wikiPreview               = wikiapi.WikiPreview
	wikiConvertRequestBody    = wikiapi.WikiConvertRequestBody
	wikiConversion            = wikiapi.WikiConversion
)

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
		Guard:               s.guard(),
		Config:              s.wikiConfig(),
		Logger:              s.Logger,
		WikiDataSvc:         s.WikiDataSvc,
		IntegrationSvc:      s.IntegrationSvc,
		OrganizationDataSvc: s.OrganizationDataSvc,
		TeamDataSvc:         s.TeamDataSvc,
		ProjectDataSvc:      s.ProjectDataSvc,
		RetroDataSvc:        s.RetroDataSvc,
		WorkItemDataSvc:     s.WorkItemDataSvc,
		SubscriptionDataSvc: s.SubscriptionDataSvc,
		Live:                s.wikiLive,
		ExportLimiter:       s.wikiSiteExportLimiter,
		ProjectImagesLimit:  s.projectAPI().ProjectImagesLimit,
	}
}
