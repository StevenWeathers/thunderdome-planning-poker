package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/riskapi"

// riskAPI serves the risk registers of projects, teams, departments and organizations
func (s *Service) riskAPI() *riskapi.Service {
	return &riskapi.Service{
		Guard: s.guard(), Logger: s.Logger, RiskDataSvc: s.RiskDataSvc,
		AttachmentsEnabled:         s.Config.FeatureRiskAttachments,
		AttachmentMaxBytes:         s.Config.AttachmentMaxBytes,
		ProjectAttachmentsMaxBytes: s.Config.ProjectAttachmentsMaxBytes,
	}
}
