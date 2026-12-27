package riskapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type riskCommentBody struct {
	// Comment is HTML, it is sanitized and must have text or an image
	Comment string `json:"comment" validate:"required"`
	// ParentID is the comment replied to, only used when creating
	ParentID string `json:"parentId" validate:"omitempty,uuid"`
} //	@name	riskapi.riskCommentBody

type riskCommentReactionBody struct {
	// Reaction is an emoji
	Reaction string `json:"reaction" validate:"required"`
} //	@name	riskapi.riskCommentReactionBody

func (b *riskCommentBody) trim() {
	b.Comment, b.ParentID = strings.TrimSpace(b.Comment), strings.TrimSpace(b.ParentID)
}

func (b *riskCommentReactionBody) trim() { b.Reaction = strings.TrimSpace(b.Reaction) }

// body reads a request body and checks it
func body[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var b T
	if !web.DecodeBody(w, r, &b) {
		return b, false
	}
	if t, ok := any(&b).(interface{ trim() }); ok {
		t.trim()
	}
	if err := validate.Struct(b); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return b, false
	}

	return b, true
}

// commentPath reads the risk, and the IDs named after it, from the route
func commentPath(w http.ResponseWriter, r *http.Request, pathName string, names ...string) (thunderdome.RiskScope,
	string, []string, bool) {
	owner, id, ok := riskPath(w, r, pathName)
	if !ok {
		return owner, "", nil, false
	}
	ids, ok := web.PathIDs(w, r, names...)

	return owner, id, ids, ok
}

// handleComments gets the discussion of a risk
//
//	@Summary		Get Risk Comments
//	@Description	get the comments on a risk, replies among them, oldest first
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskComments}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments [get]
//	@Router			/teams/{teamId}/risks/{riskId}/comments [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments [get]
//	@Router			/projects/{projectId}/risks/{riskId}/comments [get]
func (s *Service) handleComments(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		comments, err := s.RiskDataSvc.ListRiskComments(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "list risk comments", err)
			return
		}

		web.Success(w, http.StatusOK, comments, nil)
	}
}

// handleCommentCreate comments on a risk
//
//	@Summary		Create Risk Comment
//	@Description	comments on a risk, or replies to a top level comment. Viewers can't.
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string			true	"the risk ID"
//	@Param			comment	body		riskCommentBody	true	"the comment"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments [post]
//	@Router			/teams/{teamId}/risks/{riskId}/comments [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments [post]
//	@Router			/projects/{projectId}/risks/{riskId}/comments [post]
func (s *Service) handleCommentCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		b, ok := body[riskCommentBody](w, r)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.AddRiskComment(r.Context(), owner, actor(r, pathName), id, b.Comment, b.ParentID); err != nil {
			s.failure(w, r, "create risk comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCommentUpdate changes a comment
//
//	@Summary		Update Risk Comment
//	@Description	changes a comment or reply, only its author may
//	@Tags			risk
//	@Produce		json
//	@Param			riskId		path		string			true	"the risk ID"
//	@Param			commentId	path		string			true	"the comment ID"
//	@Param			comment		body		riskCommentBody	true	"the comment"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments/{commentId} [put]
//	@Router			/teams/{teamId}/risks/{riskId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments/{commentId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments/{commentId} [put]
//	@Router			/projects/{projectId}/risks/{riskId}/comments/{commentId} [put]
func (s *Service) handleCommentUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ids, ok := commentPath(w, r, pathName, "commentId")
		if !ok {
			return
		}
		b, ok := body[riskCommentBody](w, r)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.UpdateRiskComment(r.Context(), owner, actor(r, pathName), id, ids[0], b.Comment); err != nil {
			s.failure(w, r, "update risk comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCommentDelete deletes a comment
//
//	@Summary		Delete Risk Comment
//	@Description	deletes a comment and its replies, only for its author and the scope's admins
//	@Tags			risk
//	@Produce		json
//	@Param			riskId		path		string	true	"the risk ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments/{commentId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments/{commentId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments/{commentId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/comments/{commentId} [delete]
func (s *Service) handleCommentDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ids, ok := commentPath(w, r, pathName, "commentId")
		if !ok {
			return
		}
		if err := s.RiskDataSvc.DeleteRiskComment(r.Context(), owner, actor(r, pathName), id, ids[0]); err != nil {
			s.failure(w, r, "delete risk comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleReactionAdd adds a reaction to a comment
//
//	@Summary		Add Risk Comment Reaction
//	@Description	adds the user's emoji reaction to a comment or reply, ignoring one they already made. Viewers can't.
//	@Tags			risk
//	@Produce		json
//	@Param			riskId		path		string					true	"the risk ID"
//	@Param			commentId	path		string					true	"the comment ID"
//	@Param			reaction	body		riskCommentReactionBody	true	"the reaction"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments/{commentId}/reactions [post]
//	@Router			/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions [post]
//	@Router			/projects/{projectId}/risks/{riskId}/comments/{commentId}/reactions [post]
func (s *Service) handleReactionAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ids, ok := commentPath(w, r, pathName, "commentId")
		if !ok {
			return
		}
		b, ok := body[riskCommentReactionBody](w, r)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.AddRiskCommentReaction(r.Context(), owner, actor(r, pathName), id, ids[0], b.Reaction); err != nil {
			s.failure(w, r, "react to risk comment", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleReactionDelete takes back the user's own reaction
//
//	@Summary		Delete Risk Comment Reaction
//	@Description	removes the user's own emoji reaction from a comment or reply
//	@Tags			risk
//	@Produce		json
//	@Param			riskId		path		string	true	"the risk ID"
//	@Param			commentId	path		string	true	"the comment ID"
//	@Param			reactionId	path		string	true	"the reaction ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/comments/{commentId}/reactions/{reactionId} [delete]
func (s *Service) handleReactionDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ids, ok := commentPath(w, r, pathName, "commentId", "reactionId")
		if !ok {
			return
		}
		if err := s.RiskDataSvc.RemoveRiskCommentReaction(r.Context(), owner, actor(r, pathName), id, ids[1]); err != nil {
			s.failure(w, r, "remove risk comment reaction", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
