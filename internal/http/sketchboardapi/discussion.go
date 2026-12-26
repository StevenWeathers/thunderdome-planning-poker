package sketchboardapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type sketchboardCommentRequestBody struct {
	// Comment is HTML, it is sanitized and must have text or an image
	Comment string `json:"comment" validate:"required"`
	// ParentID is the comment replied to, only used when creating
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
	// TargetID is the element commented on, left out for the board, only used when creating
	TargetID string `json:"targetId" validate:"max=32"`
} //	@name	http.sketchboardCommentRequestBody

type sketchboardCommentResolveRequestBody struct {
	Resolved bool `json:"resolved"`
} //	@name	http.sketchboardCommentResolveRequestBody

type sketchboardCommentReactionRequestBody struct {
	// Reaction is an emoji
	Reaction string `json:"reaction" validate:"required"`
} //	@name	http.sketchboardCommentReactionRequestBody

type sketchboardWatch struct {
	Watching bool `json:"watching"`
} //	@name	http.sketchboardWatch

// registerDiscussion adds a board's comments and who watches it. Viewers may read the comments and watch.
func (s *Service) registerDiscussion(router *http.ServeMux, path string, pathName string, read guard, write guard) {
	board := path + "/{sketchboardId}"
	router.Handle("GET "+board+"/watch", read(s.handleGetWatch(pathName)))
	router.Handle("PUT "+board+"/watch", read(s.handleSetWatch(pathName)))
	comments := board + "/comments"
	router.Handle("GET "+comments, read(s.handleComments(pathName)))
	router.Handle("POST "+comments, write(s.handleComment(pathName)))
	router.Handle("PUT "+comments+"/{commentId}", write(s.handleEditComment(pathName)))
	router.Handle("DELETE "+comments+"/{commentId}", write(s.handleDeleteComment(pathName)))
	router.Handle("PUT "+comments+"/{commentId}/resolved", write(s.handleResolveComment(pathName)))
	router.Handle("POST "+comments+"/{commentId}/reactions", write(s.handleReact(pathName)))
	router.Handle("DELETE "+comments+"/{commentId}/reactions/{reactionId}", write(s.handleUnreact(pathName)))
	if s.Owners != nil {
		router.Handle("GET "+board+"/mentionable", write(s.handleMentionable(pathName)))
	}
}

// commented tells those with the board open to read its comments again
func (s *Service) commented(w http.ResponseWriter, id string) {
	if s.Live != nil {
		s.Live.Commented(id)
	}
	web.Success(w, http.StatusOK, nil, nil)
}

// handleGetWatch gets whether the person watches a board
//
//	@Summary		Get Sketchboard Watch
//	@Description	get whether the person is told of new versions of and comments on a sketchboard
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=sketchboardWatch}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/watch [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/watch [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/watch [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/watch [get]
func (s *Service) handleGetWatch(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		watching, err := s.SketchboardDataSvc.IsSketchboardWatched(r.Context(), owner, id, userID(r))
		if err != nil {
			s.failure(w, r, "get sketchboard watch", err)
			return
		}
		web.Success(w, http.StatusOK, sketchboardWatch{Watching: watching}, nil)
	}
}

// handleSetWatch starts or stops watching a board
//
//	@Summary		Set Sketchboard Watch
//	@Description	starts or stops telling the person of new versions of and comments on a sketchboard
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string				true	"the sketchboard ID"
//	@Param			body			body		sketchboardWatch	true	"what to send"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/watch [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/watch [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/watch [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/watch [put]
func (s *Service) handleSetWatch(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardWatch
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.SetSketchboardWatch(r.Context(), owner, id, userID(r), body.Watching); err != nil {
			s.failure(w, r, "set sketchboard watch", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleComments gets a board's comments
//
//	@Summary		Get Sketchboard Comments
//	@Description	get the comments of a sketchboard, replies among them, oldest first
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardComment}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments [get]
func (s *Service) handleComments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		comments, err := s.SketchboardDataSvc.ListSketchboardComments(r.Context(), owner, id)
		if err != nil {
			s.failure(w, r, "list sketchboard comments", err)
			return
		}
		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleComment comments on a board
//
//	@Summary		Create Sketchboard Comment
//	@Description	comments on a sketchboard or one of its elements, or replies to a comment
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			body			body		sketchboardCommentRequestBody	true	"what to send"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments [post]
func (s *Service) handleComment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardCommentRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.AddSketchboardComment(r.Context(), owner, id, userID(r), body.Comment, body.ParentID,
			body.TargetID); err != nil {
			s.failure(w, r, "create sketchboard comment", err)
			return
		}
		s.commented(w, id)
	}
}

// handleEditComment changes a comment
//
//	@Summary		Update Sketchboard Comment
//	@Description	changes what a comment says, only its writer may
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			commentId		path		string							true	"the commentId"
//	@Param			body			body		sketchboardCommentRequestBody	true	"what to send"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments/{commentId} [put]
func (s *Service) handleEditComment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "commentId")
		if !ok {
			return
		}
		var body sketchboardCommentRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.UpdateSketchboardComment(r.Context(), owner, id, userID(r), ids[0], body.Comment); err != nil {
			s.failure(w, r, "update sketchboard comment", err)
			return
		}
		s.commented(w, id)
	}
}

// handleDeleteComment removes a comment
//
//	@Summary		Delete Sketchboard Comment
//	@Description	removes a comment and its replies, for its writer or an admin of the owner
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			commentId		path		string	true	"the commentId"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments/{commentId} [delete]
func (s *Service) handleDeleteComment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "commentId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.DeleteSketchboardComment(r.Context(), owner, id, userID(r), ids[0],
			ownerAdmin(r, pathName)); err != nil {
			s.failure(w, r, "delete sketchboard comment", err)
			return
		}
		s.commented(w, id)
	}
}

// handleResolveComment marks a thread done
//
//	@Summary		Resolve Sketchboard Comment
//	@Description	marks the thread a comment starts as done, or open again
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string									true	"the sketchboard ID"
//	@Param			commentId		path		string									true	"the commentId"
//	@Param			body			body		sketchboardCommentResolveRequestBody	true	"what to send"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments/{commentId}/resolved [put]
func (s *Service) handleResolveComment(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "commentId")
		if !ok {
			return
		}
		var body sketchboardCommentResolveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.ResolveSketchboardComment(r.Context(), owner, id, userID(r), ids[0], body.Resolved); err != nil {
			s.failure(w, r, "resolve sketchboard comment", err)
			return
		}
		s.commented(w, id)
	}
}

// handleReact reacts to a comment
//
//	@Summary		Add Sketchboard Comment Reaction
//	@Description	adds the person's reaction to a comment
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			sketchboardId	path		string									true	"the sketchboard ID"
//	@Param			commentId		path		string									true	"the commentId"
//	@Param			body			body		sketchboardCommentReactionRequestBody	true	"what to send"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions [post]
func (s *Service) handleReact(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "commentId")
		if !ok {
			return
		}
		var body sketchboardCommentReactionRequestBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.AddSketchboardCommentReaction(r.Context(), owner, id, userID(r), ids[0], body.Reaction); err != nil {
			s.failure(w, r, "react to sketchboard comment", err)
			return
		}
		s.commented(w, id)
	}
}

// handleUnreact takes back a reaction
//
//	@Summary		Delete Sketchboard Comment Reaction
//	@Description	takes back the person's own reaction
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			commentId		path		string	true	"the commentId"
//	@Param			reactionId		path		string	true	"the reactionId"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleUnreact(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "reactionId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.RemoveSketchboardCommentReaction(r.Context(), owner, id, userID(r), ids[0]); err != nil {
			s.failure(w, r, "remove sketchboard comment reaction", err)
			return
		}
		s.commented(w, id)
	}
}

// handleMentionable gets who a comment can mention
//
//	@Summary		Get Sketchboard Mentionable
//	@Description	get the people a comment on the sketchboard can mention, those who can open it
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiMentionable}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/mentionable [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/mentionable [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/mentionable [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/mentionable [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/mentionable [get]
func (s *Service) handleMentionable(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, _, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		people, err := s.Owners.Mentionable(r.Context(), owner)
		if err != nil {
			s.failure(w, r, "list sketchboard mentionable", err)
			return
		}
		web.Success(w, http.StatusOK, people, nil)
	}
}
