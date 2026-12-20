package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiCommentRequestBody struct {
	Comment string `json:"comment" validate:"required"`
	// ParentID is the comment this replies to, left out for one that starts a thread and ignored when editing
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	// Anchor is the text of the page the comment is about, left out for one about the page as a whole
	Anchor *wikiCommentAnchorRequestBody `json:"anchor" validate:"omitempty"`
} //	@name	http.wikiCommentRequestBody

type wikiCommentAnchorRequestBody struct {
	Quote  string `json:"quote" validate:"max=500"`
	Prefix string `json:"prefix" validate:"max=64"`
	Suffix string `json:"suffix" validate:"max=64"`
} //	@name	http.wikiCommentAnchorRequestBody

type wikiCommentResolveRequestBody struct {
	Resolved bool `json:"resolved"`
} //	@name	http.wikiCommentResolveRequestBody

type wikiCommentReactionRequestBody struct {
	Reaction string `json:"reaction" validate:"required,max=32"`
} //	@name	http.wikiCommentReactionRequestBody

// wikiCommentTarget is which wiki a request about comments is for, who is asking, and the page, comment or reaction
// its route names
type wikiCommentTarget struct {
	access wikiAccess
	wikiID string
	userID string
	id     string
}

// wikiCommentRequest reads what a request about comments is for, answering for itself when it can't
func (s *Service) wikiCommentRequest(w http.ResponseWriter, r *http.Request, pathName string, name string) (
	target wikiCommentTarget, ok bool,
) {
	target.access, ok = s.wikiRequest(w, r, pathName)
	if !ok {
		return target, false
	}
	ids, ok := web.PathIDs(w, r, name)
	if !ok {
		return target, false
	}
	wikiID, err := s.WikiDataSvc.EnsureWiki(r.Context(), target.access.scope)
	if err != nil {
		s.wikiFailure(w, r, "get wiki", err)
		return target, false
	}
	target.wikiID, target.id = wikiID, ids[0]
	target.userID, _ = r.Context().Value(web.ContextKeyUserID).(string)

	return target, true
}

// wikiBody reads and validates a request body, answering for itself when it can't
func (s *Service) wikiBody(w http.ResponseWriter, r *http.Request, body any) bool {
	if !web.DecodeBody(w, r, body) {
		return false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// wikiCommentDone answers a change to the comments of a wiki
func (s *Service) wikiCommentDone(w http.ResponseWriter, r *http.Request, action string, err error) {
	if err != nil {
		s.wikiFailure(w, r, action, err)
		return
	}

	web.Success(w, http.StatusOK, nil, nil)
}

// handleGetWikiComments gets the comments on a wiki page
//
//	@Summary		Get Wiki Page Comments
//	@Description	gets what has been said about a page, oldest first, each with its reactions
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiComment}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/comments [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/comments [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/comments [get]
func (s *Service) handleGetWikiComments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		comments, err := s.WikiDataSvc.ListComments(r.Context(), target.wikiID, target.id)
		if err != nil {
			s.wikiFailure(w, r, "list wiki comments", err)
			return
		}

		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleWikiCommentCreate comments on a wiki page
//
//	@Summary		Create Wiki Page Comment
//	@Description	comments on a page, or replies to a comment that started a thread. Those mentioned are told.
//	@Description	Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string					true	"the page ID"
//	@Param			comment			body		wikiCommentRequestBody	true	"the comment"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/comments [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/comments [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/comments [post]
func (s *Service) handleWikiCommentCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiCommentRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "create wiki comment",
			s.WikiDataSvc.AddAnchoredComment(r.Context(), target.wikiID, target.id, target.userID, body.Comment, body.ParentID,
				body.anchor()))
	}
}

// handleWikiCommentUpdate edits a comment on a wiki page
//
//	@Summary		Update Wiki Page Comment
//	@Description	changes a comment, for its writer or an admin of the wiki's owner
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			commentId		path		string					true	"the comment ID"
//	@Param			comment			body		wikiCommentRequestBody	true	"the comment"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/comments/{commentId} [put]
//	@Router			/teams/{teamId}/wiki/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/wiki/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/comments/{commentId} [put]
func (s *Service) handleWikiCommentUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "commentId")
		if !ok {
			return
		}
		var body wikiCommentRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "update wiki comment",
			s.WikiDataSvc.EditComment(r.Context(), target.wikiID, target.userID, target.id, body.Comment,
				target.access.admin))
	}
}

// handleWikiCommentDelete deletes a comment on a wiki page
//
//	@Summary		Delete Wiki Page Comment
//	@Description	removes a comment and its replies, for its writer or an admin of the wiki's owner
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			commentId		path		string	true	"the comment ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/comments/{commentId} [delete]
//	@Router			/teams/{teamId}/wiki/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/wiki/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/comments/{commentId} [delete]
func (s *Service) handleWikiCommentDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "commentId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "delete wiki comment",
			s.WikiDataSvc.DeleteComment(r.Context(), target.wikiID, target.userID, target.id, target.access.admin))
	}
}

// handleWikiCommentReactionAdd reacts to a comment on a wiki page
//
//	@Summary		Add Wiki Page Comment Reaction
//	@Description	adds the user's emoji reaction to a comment, ignoring one they already made
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			commentId		path		string							true	"the comment ID"
//	@Param			reaction		body		wikiCommentReactionRequestBody	true	"the reaction"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/comments/{commentId}/reactions [post]
//	@Router			/teams/{teamId}/wiki/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/wiki/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/comments/{commentId}/reactions [post]
func (s *Service) handleWikiCommentReactionAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "commentId")
		if !ok {
			return
		}
		var body wikiCommentReactionRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "react to wiki comment",
			s.WikiDataSvc.AddCommentReaction(r.Context(), target.wikiID, target.userID, target.id, body.Reaction))
	}
}

// handleWikiCommentReactionDelete removes a reaction from a comment on a wiki page
//
//	@Summary		Delete Wiki Page Comment Reaction
//	@Description	removes the user's own reaction from a comment
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			commentId		path		string	true	"the comment ID"
//	@Param			reactionId		path		string	true	"the reaction ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/teams/{teamId}/wiki/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/wiki/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleWikiCommentReactionDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "reactionId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "delete wiki comment reaction",
			s.WikiDataSvc.DeleteCommentReaction(r.Context(), target.wikiID, target.userID, target.id))
	}
}

// anchor is the text the comment is about, nil when it is about the page
func (b *wikiCommentRequestBody) anchor() *thunderdome.WikiCommentAnchor {
	if b.Anchor == nil {
		return nil
	}

	return &thunderdome.WikiCommentAnchor{Quote: b.Anchor.Quote, Prefix: b.Anchor.Prefix, Suffix: b.Anchor.Suffix}
}

// handleWikiCommentResolve marks the thread a comment starts as done, or open again
//
//	@Summary		Resolve Wiki Page Comment Thread
//	@Description	marks the thread that starts with a comment as resolved, or reopens it, showing who and when. Anyone who
//	@Description	can write the wiki may. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			commentId		path		string							true	"the ID of the comment that starts the thread"
//	@Param			resolved		body		wikiCommentResolveRequestBody	true	"whether the thread is resolved"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/comments/{commentId}/resolved [put]
//	@Router			/teams/{teamId}/wiki/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/wiki/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/comments/{commentId}/resolved [put]
func (s *Service) handleWikiCommentResolve(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "commentId")
		if !ok {
			return
		}
		var body wikiCommentResolveRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "resolve wiki comment",
			s.WikiDataSvc.ResolveComment(r.Context(), target.wikiID, target.userID, target.id, body.Resolved))
	}
}
