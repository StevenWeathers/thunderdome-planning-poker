package sprintreviewapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ActionRequestBody is a new action item made from feedback
type ActionRequestBody struct {
	Content string `json:"content" example:"Speed up the export" validate:"required,max=2000"`
	// DueDate is a YYYY-MM-DD date, empty for none
	DueDate     string   `json:"dueDate" example:"2027-01-15"`
	AssigneeIDs []string `json:"assigneeIds" validate:"dive,uuid"`
} //	@name	http.sprintReviewActionRequestBody

// ActionUpdateRequestBody changes an action item
type ActionUpdateRequestBody struct {
	Content   string `json:"content" validate:"required,max=2000"`
	Completed bool   `json:"completed"`
	// DueDate is left as it is when not given, and cleared when empty
	DueDate *string `json:"dueDate"`
} //	@name	http.sprintReviewActionUpdateRequestBody

// ActionAssigneeRequestBody names who an action item is given to or taken from
type ActionAssigneeRequestBody struct {
	UserID string `json:"userId" validate:"required,uuid"`
} //	@name	http.sprintReviewActionAssigneeRequestBody

// allowed rejects those who aren't an admin, a facilitator of the review or, unless only facilitators may, a member of
// its team
func (s *Service) allowed(w http.ResponseWriter, r *http.Request, reviewID string, facilitatorOnly bool) bool {
	ctx := r.Context()
	if ctx.Value(web.ContextKeyUserType).(string) == thunderdome.AdminUserType {
		return true
	}
	facilitator, member, err := s.Data.ActionRights(ctx, reviewID, ctx.Value(web.ContextKeyUserID).(string))
	if err == nil && !facilitator && (facilitatorOnly || !member) {
		err = thunderdome.ErrSprintReviewNotAllowed
	}
	if err != nil {
		s.fail(w, r, "allowed", err)
		return false
	}

	return true
}

// FollowUpGuard guards the issues and work items made from feedback: those who can open the review see them, and its
// facilitators make them
func (s *Service) FollowUpGuard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reviewID, ok := s.readable(w, r)
		if !ok {
			return
		}
		if r.Method != http.MethodGet && !s.allowed(w, r, reviewID, true) {
			return
		}
		h(w, r)
	}
}

// changeAction checks the review and action IDs of a request and who makes it, then tells the review of the change
func (s *Service) changeAction(w http.ResponseWriter, r *http.Request, idName string, facilitatorOnly bool,
	change func(reviewID string, id string) error,
) {
	reviewID, ok := pathID(w, r, "reviewId")
	if !ok {
		return
	}
	id, ok := pathID(w, r, idName)
	if !ok || !s.allowed(w, r, reviewID, facilitatorOnly) {
		return
	}
	if err := change(reviewID, id); err != nil {
		s.fail(w, r, "changeAction", err)
		return
	}
	s.Live.Refresh(r.Context(), reviewID)

	web.Success(w, http.StatusOK, nil, nil)
}

// handleActionCreate makes an action item from feedback
//
//	@Summary		Create Sprint Review Action Item
//	@Description	Make an action item from feedback of a Sprint Review the user facilitates. It joins the team's action items.
//	@Tags			sprint-review
//	@Accept			json
//	@Produce		json
//	@Param			reviewId	path	string								true	"the Sprint Review ID"
//	@Param			feedbackId	path	string								true	"the feedback ID"
//	@Param			action		body	sprintreviewapi.ActionRequestBody	true	"the action item"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/feedback/{feedbackId}/actions [post]
func (s *Service) handleActionCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body ActionRequestBody
		if !readBody(w, r, &body) {
			return
		}
		s.changeAction(w, r, "feedbackId", true, func(reviewID string, feedbackID string) error {
			return s.Data.CreateAction(r.Context(), reviewID, feedbackID, body.Content, body.DueDate, body.AssigneeIDs)
		})
	}
}

// handleActionUpdate changes an action item made in a Sprint Review
//
//	@Summary		Update Sprint Review Action Item
//	@Description	Change an action item made in a Sprint Review, for its facilitators and its team's members
//	@Tags			sprint-review
//	@Accept			json
//	@Produce		json
//	@Param			reviewId	path	string									true	"the Sprint Review ID"
//	@Param			actionId	path	string									true	"the action item ID"
//	@Param			action		body	sprintreviewapi.ActionUpdateRequestBody	true	"the action item"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/actions/{actionId} [put]
func (s *Service) handleActionUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body ActionUpdateRequestBody
		if !readBody(w, r, &body) {
			return
		}
		s.changeAction(w, r, "actionId", false, func(reviewID string, actionID string) error {
			return s.Data.UpdateAction(r.Context(), reviewID, actionID, body.Content, body.Completed, body.DueDate)
		})
	}
}

// handleActionDelete removes an action item made in a Sprint Review
//
//	@Summary		Delete Sprint Review Action Item
//	@Description	Delete an action item made in a Sprint Review, for its facilitators and its team's members
//	@Tags			sprint-review
//	@Produce		json
//	@Param			reviewId	path	string	true	"the Sprint Review ID"
//	@Param			actionId	path	string	true	"the action item ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/actions/{actionId} [delete]
func (s *Service) handleActionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.changeAction(w, r, "actionId", false, func(reviewID string, actionID string) error {
			return s.Data.DeleteAction(r.Context(), reviewID, actionID)
		})
	}
}

// handleActionAssignee gives an action item to someone, or takes it from them
//
//	@Summary		Change Sprint Review Action Item Assignees
//	@Description	Give an action item made in a Sprint Review to someone who could take part in it, or take it from them
//	@Tags			sprint-review
//	@Accept			json
//	@Produce		json
//	@Param			reviewId	path	string										true	"the Sprint Review ID"
//	@Param			actionId	path	string										true	"the action item ID"
//	@Param			assignee	body	sprintreviewapi.ActionAssigneeRequestBody	true	"the person"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sprint-reviews/{reviewId}/actions/{actionId}/assignees [post]
//	@Router			/sprint-reviews/{reviewId}/actions/{actionId}/assignees [delete]
func (s *Service) handleActionAssignee(add bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body ActionAssigneeRequestBody
		if !readBody(w, r, &body) {
			return
		}
		s.changeAction(w, r, "actionId", false, func(reviewID string, actionID string) error {
			if add {
				return s.Data.AddActionAssignee(r.Context(), reviewID, actionID, body.UserID)
			}

			return s.Data.RemoveActionAssignee(r.Context(), reviewID, actionID, body.UserID)
		})
	}
}

// followUpRoutes adds the routes of the action items made from feedback
func (s *Service) followUpRoutes(router *http.ServeMux, prefix string) {
	review := prefix + "/api/sprint-reviews/{reviewId}"
	router.Handle("POST "+review+"/feedback/{feedbackId}/actions", s.Guard.UserOnly(s.handleActionCreate()))
	router.Handle("PUT "+review+"/actions/{actionId}", s.Guard.UserOnly(s.handleActionUpdate()))
	router.Handle("DELETE "+review+"/actions/{actionId}", s.Guard.UserOnly(s.handleActionDelete()))
	router.Handle("POST "+review+"/actions/{actionId}/assignees", s.Guard.UserOnly(s.handleActionAssignee(true)))
	router.Handle("DELETE "+review+"/actions/{actionId}/assignees", s.Guard.UserOnly(s.handleActionAssignee(false)))
}
