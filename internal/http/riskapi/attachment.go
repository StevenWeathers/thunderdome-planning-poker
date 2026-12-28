package riskapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsAttachmentUpload matches the routes that take a file as their body, which apply their own limit after confirming
// who is asking
func IsAttachmentUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")
	n := len(parts)

	return n >= 5 && parts[n-3] == "risks" && parts[n-2] != "" && parts[n-1] == "attachments"
}

// subscribedProjectOnly rejects a project without a subscription, where subscriptions are on
func (s *Service) subscribedProjectOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		h(w, r)
	}
}

// subscribed is whether the owner of the path may take new files: subscribed, or the instance doesn't use
// subscriptions. Global admins always may.
func (s *Service) subscribed(ctx context.Context, r *http.Request, pathName string) (bool, error) {
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	if userType == thunderdome.AdminUserType || !s.Guard.Options.SubscriptionsEnabled {
		return true, nil
	}
	switch pathName {
	case "projectId":
		return s.Guard.ProjectIsPaid(ctx, r.PathValue("projectId"))
	case "teamId":
		return s.Guard.Teams.TeamIsSubscribed(ctx, r.PathValue("teamId"))
	}

	return s.Guard.Organizations.OrganizationIsSubscribed(ctx, r.PathValue("orgId"))
}

// handleAttachments lists the files attached to a risk
//
//	@Summary		Get Risk Attachments
//	@Description	get the files attached to a risk, oldest first, with how much room is used
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemAttachmentList}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/attachments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/attachments [get]
//	@Router			/teams/{teamId}/risks/{riskId}/attachments [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/attachments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/attachments [get]
//	@Router			/projects/{projectId}/risks/{riskId}/attachments [get]
func (s *Service) handleAttachments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		list, err := s.RiskDataSvc.ListRiskAttachments(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "list risk attachments", err)
			return
		}
		list.LimitBytes, list.MaxFileBytes = s.ProjectAttachmentsMaxBytes, s.AttachmentMaxBytes
		if list.CanUpload {
			if list.CanUpload, err = s.subscribed(r.Context(), r, pathName); err != nil {
				s.failure(w, r, "list risk attachments", err)
				return
			}
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleAttachmentUpload attaches a file to a risk
//
//	@Summary		Attach File To Risk
//	@Description	attaches the file sent as the request body, with its name in the name query parameter. Allowed are the same files as for work items. Only available when files are kept in a directory or a bucket, and when subscriptions are on, only for a subscribed owner.
//	@Tags			risk
//	@Accept			octet-stream
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Param			name	query		string	true	"the file name"
//	@Param			file	body		string	true	"the file"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemAttachment}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/attachments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/attachments [post]
//	@Router			/teams/{teamId}/risks/{riskId}/attachments [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/attachments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/attachments [post]
//	@Router			/projects/{projectId}/risks/{riskId}/attachments [post]
func (s *Service) handleAttachmentUpload(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		file, err := web.ReadAttachmentUpload(w, r, s.AttachmentMaxBytes)
		if err != nil {
			s.failure(w, r, "attach file to risk", err)
			return
		}

		attachment, err := s.RiskDataSvc.CreateRiskAttachment(r.Context(), owner, actor(r, pathName), id, file,
			s.ProjectAttachmentsMaxBytes)
		if err != nil {
			s.failure(w, r, "attach file to risk", err)
			return
		}

		web.Success(w, http.StatusOK, attachment, nil)
	}
}

// handleAttachment sends a file of a risk as a download
//
//	@Summary		Download Risk Attachment
//	@Description	downloads a file attached to a risk. It is always sent as a download, never to be shown in a page.
//	@Tags			risk
//	@Produce		octet-stream
//	@Param			riskId			path		string	true	"the risk ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{file}		file
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/attachments/{attachmentId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/attachments/{attachmentId} [get]
//	@Router			/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [get]
//	@Router			/projects/{projectId}/risks/{riskId}/attachments/{attachmentId} [get]
func (s *Service) handleAttachment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "attachmentId")
		if !ok {
			return
		}

		attachment, data, err := s.RiskDataSvc.GetRiskAttachment(r.Context(), owner, actor(r, pathName), id, ids[0])
		if err != nil {
			s.failure(w, r, "download risk attachment", err)
			return
		}

		web.ServeDownload(w, attachment.Name, attachment.ContentType, data)
	}
}

// handleAttachmentDelete removes a file from a risk
//
//	@Summary		Remove Risk Attachment
//	@Description	removes a file from a risk, only for who attached it and those who manage the register
//	@Tags			risk
//	@Produce		json
//	@Param			riskId			path		string	true	"the risk ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/attachments/{attachmentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/attachments/{attachmentId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/attachments/{attachmentId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/attachments/{attachmentId} [delete]
func (s *Service) handleAttachmentDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "attachmentId")
		if !ok {
			return
		}

		if err := s.RiskDataSvc.DeleteRiskAttachment(r.Context(), owner, actor(r, pathName), id, ids[0]); err != nil {
			s.failure(w, r, "remove risk attachment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
