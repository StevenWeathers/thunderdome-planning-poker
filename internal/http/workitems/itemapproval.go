package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemApprovalSettingsRequestBody struct {
	// ReviewerIDs are all who sign the requirement off, which replace those it has. None ends the sign off.
	ReviewerIDs []string `json:"reviewerIds" validate:"max=20,dive,uuid"`
	// Rule is all, for every reviewer, or min, for at least Min of them
	Rule string `json:"rule" validate:"omitempty,oneof=all min"`
	Min  int    `json:"min" validate:"min=0,max=20"`
	// Tolerance is how many characters a save may change the text by and leave decisions as they are, 0 for any
	Tolerance int `json:"tolerance" validate:"min=0,max=10000"`
} //	@name	http.itemApprovalSettingsRequestBody

type itemApprovalDecisionRequestBody struct {
	// Version is the one of the requirement the reviewer read, which must still be its
	Version  int    `json:"version" validate:"required,min=1"`
	Decision string `json:"decision" validate:"required,oneof=approved changes_requested"`
	// Comment is needed to ask for changes
	Comment string `json:"comment" validate:"max=2000"`
} //	@name	http.itemApprovalDecisionRequestBody

type requirementApprovalRequestBody struct {
	Enabled bool `json:"enabled"`
} //	@name	http.requirementApprovalRequestBody

// handleGetItemApproval gets the sign off of a requirement
//
//	@Summary		Get Item Approval
//	@Description	gets who signs a requirement off, the rule, where it is in the sign off (draft, in_review, approved or
//	@Description	changes_requested, empty without reviewers), what each reviewer decided and every decision made, newest
//	@Description	first, with the version it was made on. A decision no longer stands when the requirement was changed since
//	@Description	by more than the tolerance, and the requirement shows as changed since it was approved. enabled is false
//	@Description	for an item that isn't a requirement, or in a project that doesn't ask for sign off.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemApproval}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/approval [get]
func (s *Service) handleGetItemApproval() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		approval, err := s.WorkItemDataSvc.GetItemApproval(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "get item approval", err)
			return
		}

		web.Success(w, http.StatusOK, approval, nil)
	}
}

// handleItemApprovalSet chooses who signs a requirement off
//
//	@Summary		Set Item Approval
//	@Description	chooses who signs a requirement off, and the rule: every reviewer, or at least min of them. Reviewers must
//	@Description	be able to open the project. The tolerance is how many characters a save may change the title and
//	@Description	description by without taking decisions back, where 0 is any save. Without reviewers the sign off ends.
//	@Description	Only for requirements of a project that asks for sign off. Needs a subscription where the instance
//	@Description	requires one.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			approval	body		itemApprovalSettingsRequestBody	true	"the reviewers and rule"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/approval [put]
func (s *Service) handleItemApprovalSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		var body itemApprovalSettingsRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.SetItemApproval(r.Context(), ids[0], ids[1], userID,
			thunderdome.ItemApprovalSettings{
				ReviewerIDs: body.ReviewerIDs, Rule: body.Rule, Min: body.Min, Tolerance: body.Tolerance,
			}); err != nil {
			s.failures().WorkItem(w, r, "set item approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemApprovalRequest asks a requirement's reviewers to sign it off
//
//	@Summary		Request Item Approval
//	@Description	asks the reviewers to sign the requirement off, moving it from draft to in review. Reviewers who haven't
//	@Description	decided on it as it is are notified, and project webhooks that chose item.approval_requested are told.
//	@Description	It can be done again to ask again. Needs a subscription where the instance requires one.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/approval/request [post]
func (s *Service) handleItemApprovalRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.RequestItemApproval(r.Context(), ids[0], ids[1], userID); err != nil {
			s.failures().WorkItem(w, r, "request item approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemApprovalDecide is a reviewer's decision on a requirement
//
//	@Summary		Decide Item Approval
//	@Description	a reviewer approves the requirement or asks for changes, with a comment which asking for changes needs,
//	@Description	on the version they read. A requirement changed since answers with a conflict. The requirement's reporter
//	@Description	and creator, and those watching it, are notified, and project webhooks that chose item.approval_decided
//	@Description	are told. Needs a subscription where the instance requires one.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			decision	body		itemApprovalDecisionRequestBody	true	"the decision"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/approval/decision [post]
func (s *Service) handleItemApprovalDecide() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok || !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		var body itemApprovalDecisionRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DecideItemApproval(r.Context(), ids[0], ids[1], userID,
			thunderdome.ItemApprovalDecisionInput{
				Version: body.Version, Decision: body.Decision, Comment: body.Comment,
			}); err != nil {
			s.failures().WorkItem(w, r, "decide item approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleSetRequirementApproval turns on or off that a project asks for sign off of its requirements
//
//	@Summary		Set Requirement Approval
//	@Description	turns on or off that the project asks for sign off of its requirements. It is off for a new project.
//	@Description	Turning it off keeps what was decided. Turning it on needs a subscription where the instance requires one.
//	@Description	Project admins only.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			setting		body		requirementApprovalRequestBody	true	"whether it is on"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/requirement-approval [put]
func (s *Service) handleSetRequirementApproval() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body requirementApprovalRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if body.Enabled && !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}

		if err := s.WorkItemDataSvc.SetRequirementApproval(r.Context(), ids[0], body.Enabled); err != nil {
			s.failures().WorkItem(w, r, "set requirement approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
