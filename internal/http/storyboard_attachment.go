package http

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// isStoryboardAttachmentUpload matches the API route that takes a file for a storyboard story as its body, which
// applies its own limit
func isStoryboardAttachmentUpload(r *http.Request, prefix string) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/storyboards/")
	if !ok || r.Method != http.MethodPost {
		return false
	}
	parts := strings.Split(rest, "/")

	return len(parts) == 4 && parts[0] != "" && parts[1] == "stories" && parts[2] != "" && parts[3] == "attachments"
}

// storyboardAttachmentFailure writes the response matching an error of a storyboard story attachment
func (s *Service) storyboardAttachmentFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	if errors.Is(err, thunderdome.ErrStoryboardStoryNotFound) {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, err.Error()))
		return
	}

	s.workItemFailure(w, r, action, err)
}

// canAttachToStoryboard reports whether new files may be attached to the stories of a storyboard, which is when the
// feature is on and, where subscriptions are on, the person attaching is subscribed or so is the owner of the
// storyboard, or the team it belongs to, which an organization's subscription covers. Global admins always may.
func (s *Service) canAttachToStoryboard(r *http.Request, storyboardID string) (bool, error) {
	if !s.Config.FeatureStoryboardAttachments {
		return false, nil
	}
	if !s.Config.SubscriptionsEnabled {
		return true, nil
	}

	ctx := r.Context()
	if userType, _ := ctx.Value(contextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true, nil
	}
	userID, _ := ctx.Value(contextKeyUserID).(string)
	if s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, userID) == nil {
		return true, nil
	}

	ownerID, teamID, err := s.StoryboardDataSvc.GetStoryboardOwnership(ctx, storyboardID)
	if err != nil {
		return false, err
	}
	if ownerID != userID && s.SubscriptionDataSvc.CheckActiveSubscriber(ctx, ownerID) == nil {
		return true, nil
	}
	if teamID != "" {
		return s.TeamDataSvc.TeamIsSubscribed(ctx, teamID)
	}

	return false, nil
}

// handleGetStoryboardStoryAttachments gets a storyboard story's attachments
//
//	@Summary		Get Storyboard Story Attachments
//	@Description	get the files attached to a storyboard story, oldest first, with how much of the storyboard's room is used
//	@Labels			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"the storyboard ID"
//	@Param			storyId			path		string	true	"the story ID"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemAttachmentList}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/attachments [get]
func (s *Service) handleGetStoryboardStoryAttachments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.storyboardStoryPathIDs(w, r, "storyboardId", "storyId")
		if !ok {
			return
		}

		attachments, used, err := s.StoryboardDataSvc.ListStoryAttachments(r.Context(), ids[0], ids[1])
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "list storyboard story attachments", err)
			return
		}
		canUpload, err := s.canAttachToStoryboard(r, ids[0])
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "list storyboard story attachments", err)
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

// handleStoryboardStoryAttachmentUpload attaches a file to a storyboard story
//
//	@Summary		Attach File To Storyboard Story
//	@Description	attaches the file sent as the request body, with its name in the name query parameter. Allowed are
//	@Description	png, jpg, jpeg, gif, webp, txt, md, json, pdf, doc and docx files, whose content has to be of the type
//	@Description	the name says. The body is sent as application/octet-stream. Files are not scanned for viruses.
//	@Description	Only available when feature.storyboard_attachments is on and files are kept in a directory or a bucket,
//	@Description	and when subscriptions are on, only for subscribed users, owners and teams.
//	@Labels			storyboard
//	@Accept			octet-stream
//	@Produce		json
//	@Param			storyboardId	path		string	true	"the storyboard ID"
//	@Param			storyId			path		string	true	"the story ID"
//	@Param			name			query		string	true	"the file name"
//	@Param			file			body		string	true	"the file"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.ItemAttachment}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		413				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/attachments [post]
func (s *Service) handleStoryboardStoryAttachmentUpload(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.storyboardStoryPathIDs(w, r, "storyboardId", "storyId")
		if !ok {
			return
		}
		ctx := r.Context()

		// before reading the body, which can be large
		allowed, err := s.canAttachToStoryboard(r, ids[0])
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "attach file to storyboard story", err)
			return
		}
		if !allowed {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}

		// other sites can't send this content type without the browser asking first, as they can plain text
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/octet-stream" {
			s.storyboardAttachmentFailure(w, r, "attach file to storyboard story", thunderdome.ErrAttachmentInvalid)
			return
		}

		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(imageTransferTimeout))
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.Config.AttachmentMaxBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				err = thunderdome.ErrAttachmentTooLarge
			} else {
				err = thunderdome.ErrAttachmentInvalid
			}
			s.storyboardAttachmentFailure(w, r, "attach file to storyboard story", err)
			return
		}

		// the bytes have to be the kind of file the name says
		file, err := thunderdome.NewItemAttachmentFile(r.URL.Query().Get("name"), data, s.Config.AttachmentMaxBytes)
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "attach file to storyboard story", err)
			return
		}

		userID, _ := ctx.Value(contextKeyUserID).(string)
		attachment, err := s.StoryboardDataSvc.CreateStoryAttachment(ctx, ids[0], ids[1], userID, file,
			s.Config.ProjectAttachmentsMaxBytes)
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "attach file to storyboard story", err)
			return
		}
		s.refreshStoryboardStories(r, sb, ids[0], userID)

		s.Success(w, r, http.StatusOK, attachment, nil)
	}
}

// refreshStoryboardStories shows everyone on the storyboard what a request changed, which the request failing to
// do doesn't fail
func (s *Service) refreshStoryboardStories(r *http.Request, sb *storyboard.Service, storyboardID string, userID string) {
	if _, err := sb.APIEvent(r.Context(), storyboardID, userID, "refresh_stories", ""); err != nil {
		s.Logger.Ctx(r.Context()).Warn("refresh storyboard stories error", zap.Error(err),
			zap.String("storyboard_id", storyboardID))
	}
}

// handleGetStoryboardStoryAttachment sends an attachment as a download
//
//	@Summary		Download Storyboard Story Attachment
//	@Description	downloads a file attached to a storyboard story. It is always sent as a download, never to be shown in a page.
//	@Labels			storyboard
//	@Produce		octet-stream
//	@Param			storyboardId	path		string	true	"the storyboard ID"
//	@Param			storyId			path		string	true	"the story ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{file}		file
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId} [get]
func (s *Service) handleGetStoryboardStoryAttachment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.storyboardStoryPathIDs(w, r, "storyboardId", "storyId", "attachmentId")
		if !ok {
			return
		}

		attachment, data, err := s.StoryboardDataSvc.GetStoryAttachment(r.Context(), ids[0], ids[1], ids[2])
		if err != nil {
			s.storyboardAttachmentFailure(w, r, "download storyboard story attachment", err)
			return
		}

		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(imageTransferTimeout))
		h := w.Header()
		h.Set("Content-Type", attachment.ContentType)
		// a download whatever it is, with a name that can't end the header or be taken for a path
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": attachment.Name}))
		h.Set("Content-Length", strconv.Itoa(len(data)))
		h.Set("X-Content-Type-Options", "nosniff")
		// should it be opened anyway it can't run anything or load anything
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		h.Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

// handleStoryboardStoryAttachmentDelete removes an attachment from a storyboard story
//
//	@Summary		Remove Storyboard Story Attachment
//	@Description	removes a file from a storyboard story, only for who attached it and facilitators
//	@Labels			storyboard
//	@Produce		json
//	@Param			storyboardId	path		string	true	"the storyboard ID"
//	@Param			storyId			path		string	true	"the story ID"
//	@Param			attachmentId	path		string	true	"the attachment ID"
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/attachments/{attachmentId} [delete]
func (s *Service) handleStoryboardStoryAttachmentDelete(sb *storyboard.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.storyboardStoryPathIDs(w, r, "storyboardId", "storyId", "attachmentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(contextKeyUserID).(string)
		userType, _ := ctx.Value(contextKeyUserType).(string)
		isFacilitator := userType == thunderdome.AdminUserType ||
			s.StoryboardDataSvc.ConfirmStoryboardFacilitator(ids[0], userID) == nil

		if err := s.StoryboardDataSvc.DeleteStoryAttachment(ctx, ids[0], ids[1], ids[2], userID, isFacilitator); err != nil {
			s.storyboardAttachmentFailure(w, r, "remove storyboard story attachment", err)
			return
		}
		s.refreshStoryboardStories(r, sb, ids[0], userID)

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// storyboardStoryPathIDs reads the IDs of a storyboard's story from the path, and refuses the request for a story
// that a brainstorm is hiding from the user
func (s *Service) storyboardStoryPathIDs(w http.ResponseWriter, r *http.Request, names ...string) ([]string, bool) {
	ids, ok := s.pathIDs(w, r, names...)
	if !ok {
		return nil, false
	}

	userID, _ := r.Context().Value(contextKeyUserID).(string)
	hidden, err := s.StoryboardDataSvc.StoryHiddenFrom(r.Context(), ids[0], ids[1], userID)
	if err != nil {
		s.storyboardAttachmentFailure(w, r, "check storyboard story is visible", err)
		return nil, false
	}
	if hidden {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrStoryboardStoryNotFound.Error()))
		return nil, false
	}

	return ids, true
}
