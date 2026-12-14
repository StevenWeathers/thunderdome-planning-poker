package http

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// isAttachmentUpload matches the API route that takes a file as its body, which applies its own limit after
// confirming who is asking
func isAttachmentUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/projects/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 4 && parts[0] != "" && parts[1] == "items" && parts[2] != "" && parts[3] == "attachments"
}

// canAttachFiles reports whether the project may take new attachments, which needs a subscription when subscriptions
// are on. Global admins always may, as confirmProjectSubscribed lets them.
func (s *Service) canAttachFiles(r *http.Request, projectID string) (bool, error) {
	if userType, _ := r.Context().Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true, nil
	}

	return s.projectIsPaid(r.Context(), projectID)
}

// handleGetItemAttachments gets a work item's attachments
//
//	@Summary		Get Item Attachments
//	@Description	get the files attached to a work item, oldest first, with how much of the project's room is used
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemAttachmentList}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/attachments [get]
func (s *Service) handleGetItemAttachments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		attachments, used, err := s.WorkItemDataSvc.ListItemAttachments(r.Context(), ids[0], ids[1])
		if err != nil {
			s.workItemFailure(w, r, "list item attachments", err)
			return
		}

		canUpload, err := s.canAttachFiles(r, ids[0])
		if err != nil {
			s.workItemFailure(w, r, "list item attachments", err)
			return
		}

		s.Success(w, r, http.StatusOK, thunderdome.ItemAttachmentList{
			Attachments:  attachments,
			UsedBytes:    used,
			LimitBytes:   s.Config.ProjectAttachmentsMaxBytes,
			MaxFileBytes: s.Config.AttachmentMaxBytes,
			CanUpload:    canUpload,
		}, nil)
	}
}

// handleItemAttachmentUpload attaches a file to a work item
//
//	@Summary		Attach File To Item
//	@Description	attaches the file sent as the request body, with its name in the name query parameter. Allowed are
//	@Description	png, jpg, jpeg, gif, webp, txt, md, json, pdf, doc and docx files, whose content has to be of the type
//	@Description	the name says. The body is sent as application/octet-stream. Files are not scanned for viruses.
//	@Description	Only available when files are kept in a directory or a bucket, and when subscriptions are on, only
//	@Description	for subscribed projects.
//	@Tags			workItem
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			name		query		string	true	"the file name"
//	@Param			file		body		string	true	"the file"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemAttachment}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		403			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		413			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/attachments [post]
func (s *Service) handleItemAttachmentUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		// before reading the body, which can be large
		if !s.confirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		file, err := s.readAttachmentUpload(w, r)
		if err != nil {
			s.workItemFailure(w, r, "attach file", err)
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		attachment, err := s.WorkItemDataSvc.CreateItemAttachment(r.Context(), ids[0], ids[1], userID, file,
			s.Config.ProjectAttachmentsMaxBytes)
		if err != nil {
			s.workItemFailure(w, r, "attach file", err)
			return
		}

		s.Success(w, r, http.StatusOK, attachment, nil)
	}
}

// handleGetItemAttachment sends an attachment as a download
//
//	@Summary		Download Item Attachment
//	@Description	downloads a file attached to a work item. It is always sent as a download, never to be shown in a page.
//	@Tags			workItem
//	@Produce		octet-stream
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the item ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{file}		file
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/attachments/{attachmentId} [get]
func (s *Service) handleGetItemAttachment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId", "attachmentId")
		if !ok {
			return
		}

		attachment, data, err := s.WorkItemDataSvc.GetItemAttachment(r.Context(), ids[0], ids[1], ids[2])
		if err != nil {
			s.workItemFailure(w, r, "download item attachment", err)
			return
		}

		serveDownload(w, attachment.Name, attachment.ContentType, data)
	}
}

// serveDownload sends a file someone uploaded, only ever to be saved
func serveDownload(w http.ResponseWriter, name string, contentType string, data []byte) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(imageTransferTimeout))
	h := w.Header()
	h.Set("Content-Type", contentType)
	// a download whatever it is, with a name that can't end the header or be taken for a path
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("X-Content-Type-Options", "nosniff")
	// should it be opened anyway it can't run anything or load anything
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// readAttachmentUpload reads and checks the file a request attaches, whose name is in the name query parameter
func (s *Service) readAttachmentUpload(w http.ResponseWriter, r *http.Request) (thunderdome.ItemAttachmentFile, error) {
	var file thunderdome.ItemAttachmentFile
	// other sites can't send this content type without the browser asking first, as they can plain text
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" {
		return file, thunderdome.ErrAttachmentInvalid
	}

	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(imageTransferTimeout))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.Config.AttachmentMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return file, thunderdome.ErrAttachmentTooLarge
		}
		return file, thunderdome.ErrAttachmentInvalid
	}

	// the bytes have to be the kind of file the name says
	return thunderdome.NewItemAttachmentFile(r.URL.Query().Get("name"), data, s.Config.AttachmentMaxBytes)
}

// handleItemAttachmentDelete removes an attachment from a work item
//
//	@Summary		Remove Item Attachment
//	@Description	removes a file from a work item, only for who attached it and project admins
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the item ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/attachments/{attachmentId} [delete]
func (s *Service) handleItemAttachmentDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "itemId", "attachmentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)
		userType, _ := ctx.Value(contextKeyUserType).(string)
		role, _ := ctx.Value(contextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType

		if err := s.WorkItemDataSvc.DeleteItemAttachment(ctx, ids[0], ids[1], ids[2], userID, isAdmin); err != nil {
			s.workItemFailure(w, r, "remove item attachment", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}
