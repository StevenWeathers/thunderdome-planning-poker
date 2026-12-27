package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/feedbackapi"

func (s *Service) feedbackConfig() *feedbackapi.Config {
	return &feedbackapi.Config{
		TrustedProxies:       s.Config.TrustedProxies,
		FeedbackGuard:        s.Config.FeedbackGuard,
		FeedbackRequireLogin: s.Config.FeedbackRequireLogin,
	}
}

func (s *Service) feedbackAPI() *feedbackapi.Service {
	return &feedbackapi.Service{
		Guard:           s.guard(),
		Config:          s.feedbackConfig(),
		Logger:          s.Logger,
		PostLimiter:     s.feedbackPostLimiter,
		VoteLimiter:     s.feedbackVoteLimiter,
		ReadLimiter:     s.feedbackReadLimiter,
		ImageLimiter:    s.feedbackImageLimiter,
		VoterLimiter:    s.feedbackVoterLimiter,
		Duplicates:      s.feedbackDuplicates,
		WorkItems:       s.workItems,
		FeedbackDataSvc: s.FeedbackDataSvc,
		Cookie:          s.Cookie,
		AuthDataSvc:     s.AuthDataSvc,
		WorkItemDataSvc: s.WorkItemDataSvc,
	}
}

// FeedbackGuardConfig is declared beside the feedback handlers
type FeedbackGuardConfig = feedbackapi.FeedbackGuardConfig
