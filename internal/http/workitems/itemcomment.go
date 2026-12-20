package workitems

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemCommentRequestBody struct {
	// Content is HTML, it is sanitized and must have text or an image
	Content string `json:"content" validate:"required"`
	// ParentID is the comment replied to, only used when creating
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
} //	@name	http.itemCommentRequestBody

func (s *Service) itemCommentBody(w http.ResponseWriter, r *http.Request) (itemCommentRequestBody, bool) {
	var body itemCommentRequestBody
	if !web.DecodeBody(w, r, &body) {
		return body, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}

	return body, true
}

// handleGetItemComments gets a work item's comments
//
//	@Summary		Get Item Comments
//	@Description	get a work item's comments, oldest first, each with its replies
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemComment}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments [get]
func (s *Service) handleGetItemComments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		comments, err := s.WorkItemDataSvc.ListItemComments(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "list item comments", err)
			return
		}

		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleItemCommentCreate comments on a work item, or replies to a comment
//
//	@Summary		Create Item Comment
//	@Description	comments on a work item, or replies to a top level comment
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			comment		body		itemCommentRequestBody	true	"the comment"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemComment}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments [post]
func (s *Service) handleItemCommentCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		body, ok := s.itemCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		comment, err := s.WorkItemDataSvc.CreateItemComment(r.Context(), ids[0], ids[1], userID, body.ParentID,
			body.Content)
		if err != nil {
			s.failures().WorkItem(w, r, "create item comment", err)
			return
		}

		web.Success(w, http.StatusOK, comment, nil)
	}
}

// handleItemCommentUpdate changes a comment
//
//	@Summary		Update Item Comment
//	@Description	changes a comment or reply, only its author may
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			commentId	path		string					true	"the comment ID"
//	@Param			comment		body		itemCommentRequestBody	true	"the comment"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemComment}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments/{commentId} [put]
func (s *Service) handleItemCommentUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "commentId")
		if !ok {
			return
		}
		body, ok := s.itemCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		comment, err := s.WorkItemDataSvc.UpdateItemComment(r.Context(), ids[0], ids[1], ids[2], userID, body.Content)
		if err != nil {
			s.failures().WorkItem(w, r, "update item comment", err)
			return
		}

		web.Success(w, http.StatusOK, comment, nil)
	}
}

// handleItemCommentDelete deletes a comment
//
//	@Summary		Delete Item Comment
//	@Description	deletes a comment or reply, only for its author and project admins. A comment with replies is emptied.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments/{commentId} [delete]
func (s *Service) handleItemCommentDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "commentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType

		if err := s.WorkItemDataSvc.DeleteItemComment(ctx, ids[0], ids[1], ids[2], userID, isAdmin); err != nil {
			s.failures().WorkItem(w, r, "delete item comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type itemCommentReactionRequestBody struct {
	// Reaction is an emoji of at most thunderdome.CommentReactionMaxLength characters
	Reaction string `json:"reaction" validate:"required"`
} //	@name	http.itemCommentReactionRequestBody

// handleItemCommentReactionAdd adds the user's reaction to a comment
//
//	@Summary		Add Item Comment Reaction
//	@Description	adds the user's emoji reaction to a comment or reply, ignoring one they already made. Viewers can't.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			commentId	path		string							true	"the comment ID"
//	@Param			reaction	body		itemCommentReactionRequestBody	true	"the reaction"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions [post]
func (s *Service) handleItemCommentReactionAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "commentId")
		if !ok {
			return
		}
		var body itemCommentReactionRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.Reaction = strings.TrimSpace(body.Reaction)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.ReactToItemComment(r.Context(), ids[0], ids[1], ids[2], userID,
			body.Reaction); err != nil {
			s.failures().WorkItem(w, r, "react to item comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemCommentReactionDelete takes back the user's own reaction to a comment
//
//	@Summary		Delete Item Comment Reaction
//	@Description	removes the user's own emoji reaction from a comment or reply
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Param			reactionId	path		string	true	"the reaction ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleItemCommentReactionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "commentId", "reactionId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.RemoveItemCommentReaction(r.Context(), ids[0], ids[1], ids[2], userID,
			ids[3]); err != nil {
			s.failures().WorkItem(w, r, "remove item comment reaction", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
