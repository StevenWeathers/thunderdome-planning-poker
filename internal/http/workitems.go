package http

import "github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"

// the bodies MCP and feedback build work items with
type (
	itemRequestBody                 = workitems.ItemRequestBody
	itemPatchRequestBody            = workitems.ItemPatchRequestBody
	itemAcceptanceAddRequestBody    = workitems.ItemAcceptanceAddRequestBody
	itemAcceptanceUpdateRequestBody = workitems.ItemAcceptanceUpdateRequestBody
)

var (
	isCodeWebhook      = workitems.IsCodeWebhook
	isAttachmentUpload = workitems.IsAttachmentUpload
)

// workItems serves work items and what hangs off them
func (s *Service) workItems() *workitems.Service {
	items := &workitems.Service{
		Guard:                      s.guard(),
		Logger:                     s.Logger,
		PathPrefix:                 s.Config.PathPrefix,
		SubscriptionsEnabled:       s.Config.SubscriptionsEnabled,
		StoryImageImportEnabled:    s.Config.FeatureStoryImageImport,
		AttachmentsEnabled:         s.Config.FeatureProjectAttachments,
		ProjectAttachmentsMaxBytes: s.Config.ProjectAttachmentsMaxBytes,
		AttachmentMaxBytes:         s.Config.AttachmentMaxBytes,
		WorkItemDataSvc:            s.WorkItemDataSvc,
		IntegrationSvc:             s.IntegrationSvc,
		OrganizationDataSvc:        s.OrganizationDataSvc,
		ProjectDataSvc:             s.ProjectDataSvc,
		TeamDataSvc:                s.TeamDataSvc,
	}
	// a nil broadcaster must stay a nil interface
	if s.projectLive != nil {
		items.ProjectLive = s.projectLive
	}

	return items
}
