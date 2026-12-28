package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/testapi"

// testAPI serves the REST API of projects' tests
func (s *Service) testAPI() *testapi.Service {
	return &testapi.Service{
		Logger:                     s.Logger,
		Guard:                      s.guard(),
		Data:                       s.WorkItemDataSvc,
		AttachmentsEnabled:         s.Config.FeatureProjectAttachments,
		ProjectAttachmentsMaxBytes: s.Config.ProjectAttachmentsMaxBytes,
		AttachmentMaxBytes:         s.Config.AttachmentMaxBytes,
	}
}
