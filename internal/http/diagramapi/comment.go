package diagramapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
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

// handleGetDiagramComments gets a diagram's comments
//
//	@Summary		Get Diagram Comments
//	@Description	get the comments on a diagram and its shapes and connectors, replies among them, oldest first
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.DiagramComment}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments [get]
func (s *Service) handleGetDiagramComments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		comments, err := s.DiagramDataSvc.ListDiagramComments(r.Context(), ownerScope(pathName, ids[0]), ids[1])
		if err != nil {
			s.diagramFailure(w, r, "list diagram comments", err)
			return
		}

		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleDiagramCommentCreate comments on a diagram
//
//	@Summary		Create Diagram Comment
//	@Description	comments on a diagram, a shape or a connector, or replies to a top level comment. Viewers can't.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			comment			body		diagramCommentRequestBody	true	"the comment"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments [post]
func (s *Service) handleDiagramCommentCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId")
		if !ok {
			return
		}
		body, ok := s.diagramCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.AddDiagramComment(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, body.Comment, body.ParentID,
			body.TargetID); err != nil {
			s.diagramFailure(w, r, "create diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleDiagramCommentUpdate changes a comment
//
//	@Summary		Update Diagram Comment
//	@Description	changes a comment or reply, only its author may
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			commentId		path		string						true	"the comment ID"
//	@Param			comment			body		diagramCommentRequestBody	true	"the comment"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId} [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments/{commentId} [put]
func (s *Service) handleDiagramCommentUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "commentId")
		if !ok {
			return
		}
		body, ok := s.diagramCommentBody(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.UpdateDiagramComment(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, ids[2],
			body.Comment); err != nil {
			s.diagramFailure(w, r, "update diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleDiagramCommentDelete deletes a comment
//
//	@Summary		Delete Diagram Comment
//	@Description	deletes a comment and its replies, only for its author and the owner's admins
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			commentId		path		string	true	"the comment ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId} [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments/{commentId} [delete]
func (s *Service) handleDiagramCommentDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "commentId")
		if !ok {
			return
		}
		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		isAdmin := ownerAdmin(r, pathName)
		if err := s.DiagramDataSvc.DeleteDiagramComment(ctx, ownerScope(pathName, ids[0]), ids[1], userID, ids[2], isAdmin); err != nil {
			s.diagramFailure(w, r, "delete diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleDiagramCommentResolve resolves or reopens a comment thread
//
//	@Summary		Resolve Diagram Comment
//	@Description	marks the thread a comment starts as done, or open again
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string								false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string								false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string								false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string								false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string								true	"the diagram ID"
//	@Param			commentId		path		string								true	"the comment ID"
//	@Param			resolved		body		diagramCommentResolveRequestBody	true	"whether it is done"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments/{commentId}/resolved [put]
func (s *Service) handleDiagramCommentResolve(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "commentId")
		if !ok {
			return
		}
		var body diagramCommentResolveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.ResolveDiagramComment(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, ids[2],
			body.Resolved); err != nil {
			s.diagramFailure(w, r, "resolve diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleDiagramCommentReactionAdd adds the user's reaction to a comment
//
//	@Summary		Add Diagram Comment Reaction
//	@Description	adds the user's emoji reaction to a comment or reply, ignoring one they already made. Viewers can't.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string								false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string								false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string								false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string								false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string								true	"the diagram ID"
//	@Param			commentId		path		string								true	"the comment ID"
//	@Param			reaction		body		diagramCommentReactionRequestBody	true	"the reaction"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments/{commentId}/reactions [post]
func (s *Service) handleDiagramCommentReactionAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "commentId")
		if !ok {
			return
		}
		var body diagramCommentReactionRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.AddDiagramCommentReaction(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, ids[2],
			body.Reaction); err != nil {
			s.diagramFailure(w, r, "react to diagram comment", err)
			return
		}

		s.commented(w, ids[1])
	}
}

// handleDiagramCommentReactionDelete takes back the user's own reaction
//
//	@Summary		Delete Diagram Comment Reaction
//	@Description	removes the user's own emoji reaction from a comment or reply
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			commentId		path		string	true	"the comment ID"
//	@Param			reactionId		path		string	true	"the reaction ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleDiagramCommentReactionDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, pathName, "diagramId", "commentId", "reactionId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RemoveDiagramCommentReaction(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID,
			ids[3]); err != nil {
			s.diagramFailure(w, r, "remove diagram comment reaction", err)
			return
		}

		s.commented(w, ids[1])
	}
}
