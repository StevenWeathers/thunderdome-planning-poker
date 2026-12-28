package testapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// IsAttachmentUpload matches the route that takes a file as its body, which applies its own limit after confirming
// who is asking
func IsAttachmentUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 4 && parts[0] != "" && parts[1] == "test-cases" && parts[2] != "" && parts[3] == "attachments"
}

// handleGetAttachments gets a test case's files
//
//	@Summary		Get Test Case Attachments
//	@Description	get the files attached to a test case, oldest first, with how much of the project's room is used
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemAttachmentList}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/attachments [get]
func (s *Service) handleGetAttachments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		attachments, used, err := s.Data.ListTestCaseAttachments(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "list test case attachments", err)
			return
		}
		// new files need a subscribed project where subscriptions are on, global admins always may attach
		canUpload := true
		if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType != thunderdome.AdminUserType {
			if canUpload, err = s.Guard.ProjectIsPaid(r.Context(), ids[0]); err != nil {
				s.failed(w, r, "list test case attachments", err)
				return
			}
		}

		web.Success(w, http.StatusOK, thunderdome.ItemAttachmentList{
			Attachments:  attachments,
			UsedBytes:    used,
			LimitBytes:   s.ProjectAttachmentsMaxBytes,
			MaxFileBytes: s.AttachmentMaxBytes,
			CanUpload:    canUpload,
		}, nil)
	}
}

// handleAttachmentUpload attaches a file to a test case
//
//	@Summary		Attach File To Test Case
//	@Description	attaches the file sent as the request body, with its name in the name query parameter. The same files,
//	@Description	sizes and project limit apply as to work item attachments, and when subscriptions are on, only for
//	@Description	subscribed projects.
//	@Tags			test
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Param			name		query		string	true	"the file name"
//	@Param			file		body		string	true	"the file"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemAttachment}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/attachments [post]
func (s *Service) handleAttachmentUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		// before reading the body, which can be large
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		file, err := web.ReadAttachmentUpload(w, r, s.AttachmentMaxBytes)
		if err != nil {
			s.failed(w, r, "attach file", err)
			return
		}
		attachment, err := s.Data.CreateTestCaseAttachment(r.Context(), ids[0], ids[1], sessionUser(r), file,
			s.ProjectAttachmentsMaxBytes)
		if err != nil {
			s.failed(w, r, "attach file", err)
			return
		}

		web.Success(w, http.StatusOK, attachment, nil)
	}
}

// handleGetAttachment sends a test case's file as a download
//
//	@Summary		Download Test Case Attachment
//	@Description	downloads a file attached to a test case
//	@Tags			test
//	@Produce		octet-stream
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			caseId			path		string	true	"the test case ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{file}		file
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/attachments/{attachmentId} [get]
func (s *Service) handleGetAttachment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId", "attachmentId")
		if !ok {
			return
		}
		attachment, data, err := s.Data.GetTestCaseAttachment(r.Context(), ids[0], ids[1], ids[2])
		if err != nil {
			s.failed(w, r, "download test case attachment", err)
			return
		}

		web.ServeDownload(w, attachment.Name, attachment.ContentType, data)
	}
}

// handleAttachmentDelete removes a file from a test case
//
//	@Summary		Remove Test Case Attachment
//	@Description	removes a file from a test case, only for who attached it and project admins
//	@Tags			test
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			caseId			path		string	true	"the test case ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/attachments/{attachmentId} [delete]
func (s *Service) handleAttachmentDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId", "attachmentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType

		if err := s.Data.DeleteTestCaseAttachment(ctx, ids[0], ids[1], ids[2], sessionUser(r), isAdmin); err != nil {
			s.failed(w, r, "remove test case attachment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
