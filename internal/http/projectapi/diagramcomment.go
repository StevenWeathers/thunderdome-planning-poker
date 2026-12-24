package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramCommentRequestBody struct {
	// Comment is HTML, it is sanitized and must have text or an image
	Comment string `json:"comment" validate:"required"`
	// ParentID is the comment replied to, only used when creating
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	// TargetID is the shape or connector commented on, left out for the diagram, only used when creating
	TargetID string `json:"targetId" validate:"max=40"`
} //	@name	http.diagramCommentRequestBody

type diagramCommentResolveRequestBody struct {
	Resolved bool `json:"resolved"`
} //	@name	http.diagramCommentResolveRequestBody

type diagramCommentReactionRequestBody struct {
	// Reaction is an emoji
	Reaction string `json:"reaction" validate:"required"`
} //	@name	http.diagramCommentReactionRequestBody

func (s *Service) diagramCommentBody(w http.ResponseWriter, r *http.Request) (diagramCommentRequestBody, bool) {
	var body diagramCommentRequestBody
	if !web.DecodeBody(w, r, &body) {
		return body, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return body, false
	}

	return body, true
}

// commented tells those with the diagram open to read its comments again, and answers
func (s *Service) commented(w http.ResponseWriter, diagramID string) {
	if s.DiagramLive != nil {
		s.DiagramLive.Commented(diagramID)
	}
	web.Success(w, http.StatusOK, nil, nil)
}

// handleGetProjectDiagramComments gets a diagram's comments
//
//	@Summary		Get Project Diagram Comments
//	@Description	get the comments on a diagram and its shapes and connectors, replies among them, oldest first
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DiagramComment}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments [get]
func (s *Service) handleGetProjectDiagramComments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		comments, err := s.DiagramDataSvc.ListDiagramComments(r.Context(), ids[0], ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram comments", err)
			return
		}

		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleProjectDiagramCommentCreate comments on a diagram
//
//	@Summary		Create Project Diagram Comment
//	@Description	comments on a diagram, a shape or a connector, or replies to a top level comment. Viewers can't.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			comment		body		diagramCommentRequestBody	true	"the comment"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments [post]
func (s *Service) handleProjectDiagramCommentCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId")
		if !ok {
			return
		}
		body, ok := s.diagramCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.AddDiagramComment(r.Context(), ids[0], ids[1], userID, body.Comment, body.ParentID,
			body.TargetID); err != nil {
			s.diagramFailure(w, r, "create diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleProjectDiagramCommentUpdate changes a comment
//
//	@Summary		Update Project Diagram Comment
//	@Description	changes a comment or reply, only its author may
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			commentId	path		string						true	"the comment ID"
//	@Param			comment		body		diagramCommentRequestBody	true	"the comment"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId} [put]
func (s *Service) handleProjectDiagramCommentUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "commentId")
		if !ok {
			return
		}
		body, ok := s.diagramCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.UpdateDiagramComment(r.Context(), ids[0], ids[1], userID, ids[2],
			body.Comment); err != nil {
			s.diagramFailure(w, r, "update diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleProjectDiagramCommentDelete deletes a comment
//
//	@Summary		Delete Project Diagram Comment
//	@Description	deletes a comment and its replies, only for its author and project admins
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId} [delete]
func (s *Service) handleProjectDiagramCommentDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "commentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)
		role, _ := ctx.Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
		if err := s.DiagramDataSvc.DeleteDiagramComment(ctx, ids[0], ids[1], userID, ids[2], isAdmin); err != nil {
			s.diagramFailure(w, r, "delete diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleProjectDiagramCommentResolve resolves or reopens a comment thread
//
//	@Summary		Resolve Project Diagram Comment
//	@Description	marks the thread a comment starts as done, or open again
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			diagramId	path		string								true	"the diagram ID"
//	@Param			commentId	path		string								true	"the comment ID"
//	@Param			resolved	body		diagramCommentResolveRequestBody	true	"whether it is done"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
func (s *Service) handleProjectDiagramCommentResolve() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "commentId")
		if !ok {
			return
		}
		var body diagramCommentResolveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.ResolveDiagramComment(r.Context(), ids[0], ids[1], userID, ids[2],
			body.Resolved); err != nil {
			s.diagramFailure(w, r, "resolve diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleProjectDiagramCommentReactionAdd adds the user's reaction to a comment
//
//	@Summary		Add Project Diagram Comment Reaction
//	@Description	adds the user's emoji reaction to a comment or reply, ignoring one they already made. Viewers can't.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			diagramId	path		string								true	"the diagram ID"
//	@Param			commentId	path		string								true	"the comment ID"
//	@Param			reaction	body		diagramCommentReactionRequestBody	true	"the reaction"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
func (s *Service) handleProjectDiagramCommentReactionAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "commentId")
		if !ok {
			return
		}
		var body diagramCommentReactionRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.AddDiagramCommentReaction(r.Context(), ids[0], ids[1], userID, ids[2],
			body.Reaction); err != nil {
			s.diagramFailure(w, r, "react to diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleProjectDiagramCommentReactionDelete takes back the user's own reaction
//
//	@Summary		Delete Project Diagram Comment Reaction
//	@Description	removes the user's own emoji reaction from a comment or reply
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Param			reactionId	path		string	true	"the reaction ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleProjectDiagramCommentReactionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "diagramId", "commentId", "reactionId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RemoveDiagramCommentReaction(r.Context(), ids[0], ids[1], userID,
			ids[3]); err != nil {
			s.diagramFailure(w, r, "remove diagram comment reaction", err)
			return
		}

		s.commented(w, ids[1])
	}
}
