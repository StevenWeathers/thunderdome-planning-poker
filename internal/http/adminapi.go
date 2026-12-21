package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/adminapi"

func (s *Service) adminConfig() *adminapi.Config {
	return &adminapi.Config{
		MagicLinkRequired:          s.Config.MagicLinkRequired,
		OrganizationsEnabled:       s.Config.OrganizationsEnabled,
		CleanupBattlesDaysOld:      s.Config.CleanupBattlesDaysOld,
		CleanupRetrosDaysOld:       s.Config.CleanupRetrosDaysOld,
		CleanupStoryboardsDaysOld:  s.Config.CleanupStoryboardsDaysOld,
		CleanupGuestsDaysOld:       s.Config.CleanupGuestsDaysOld,
		SubscriptionsEnabled:       s.Config.SubscriptionsEnabled,
		ProjectAttachmentsMaxBytes: s.Config.ProjectAttachmentsMaxBytes,
		SMTPEnabled:                s.Config.SMTPEnabled,
		FeedbackRequireLogin:       s.Config.FeedbackRequireLogin,

		ItemEmailNotifications:       s.Config.ItemEmailNotifications,
		FeatureProjectFeedbackPortal: s.Config.FeatureProjectFeedbackPortal,
		FeatureProjectWebhooks:       s.Config.FeatureProjectWebhooks,
		FeaturePoker:                 s.Config.FeaturePoker,
		FeatureRetro:                 s.Config.FeatureRetro,
		FeatureStoryboard:            s.Config.FeatureStoryboard,

		Version:        s.UIConfig.AppConfig.AppVersion,
		WebsocketBus:   s.Config.WebsocketBus,
		StorageBackend: s.Config.StorageBackend,
		Settings:       s.Config.InstanceConfig,
	}
}

func (s *Service) adminAPI() *adminapi.Service {
	return &adminapi.Service{
		Guard:               s.guard(),
		Config:              s.adminConfig(),
		Logger:              s.Logger,
		AuthDataSvc:         s.AuthDataSvc,
		NotificationDataSvc: s.NotificationDataSvc,
		PublicLinkDataSvc:   s.PublicLinkDataSvc,
		DeliveryDataSvc:     s.DeliveryDataSvc,
		Database:            s.Database,
		Jobs:                s.Jobs,
		DisconnectUser:      s.disconnectUser,
		AdminDataSvc:        s.AdminDataSvc,
		UserDataSvc:         s.UserDataSvc,
		Email:               s.Email,
		OrganizationDataSvc: s.OrganizationDataSvc,
		TeamDataSvc:         s.TeamDataSvc,
		ApiKeyDataSvc:       s.ApiKeyDataSvc,
		AlertDataSvc:        s.AlertDataSvc,
		PokerDataSvc:        s.PokerDataSvc,
		RetroDataSvc:        s.RetroDataSvc,
		StoryboardDataSvc:   s.StoryboardDataSvc,
		SubscriptionDataSvc: s.SubscriptionDataSvc,
	}
}
