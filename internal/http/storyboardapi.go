package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"

// storyboardCreateRequestBody is declared beside the storyboard handlers, projects create storyboards with it too
type storyboardCreateRequestBody = storyboardapi.StoryboardCreateRequestBody

// storyboardAPI serves storyboards, their templates and color legends
func (s *Service) storyboardAPI() *storyboardapi.Service {
	return &storyboardapi.Service{
		Guard: s.guard(),
		Config: &storyboardapi.Config{
			AttachmentMaxBytes:           s.Config.AttachmentMaxBytes,
			FeaturePoker:                 s.Config.FeaturePoker,
			FeatureStoryboardAttachments: s.Config.FeatureStoryboardAttachments,
			FeatureStoryboardPublicLinks: s.Config.FeatureStoryboardPublicLinks,
			ProjectAttachmentsMaxBytes:   s.Config.ProjectAttachmentsMaxBytes,
			RequireTeams:                 s.Config.RequireTeams,
			SubscriptionsEnabled:         s.Config.SubscriptionsEnabled,
			TrustedProxies:               s.Config.TrustedProxies,
		},
		Logger:                     s.Logger,
		BaseURL:                    s.baseURL(),
		ShareLimiter:               s.storyboardShareLimiter,
		StoryboardDataSvc:          s.StoryboardDataSvc,
		StoryboardTemplateDataSvc:  s.StoryboardTemplateDataSvc,
		ColorLegendTemplateDataSvc: s.ColorLegendTemplateDataSvc,
		PokerDataSvc:               s.PokerDataSvc,
		TeamDataSvc:                s.TeamDataSvc,
		ProjectDataSvc:             s.ProjectDataSvc,
		SubscriptionDataSvc:        s.SubscriptionDataSvc,
	}
}
