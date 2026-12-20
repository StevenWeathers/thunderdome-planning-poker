package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiApprovalSettingsRequestBody struct {
	// ReviewerIDs are all who sign the page off, which replace those it has. None ends the sign off.
	ReviewerIDs []string `json:"reviewerIds" validate:"max=20,dive,uuid"`
	// Rule is all, for every reviewer, or min, for at least Min of them
	Rule string `json:"rule" validate:"omitempty,oneof=all min"`
	Min  int    `json:"min" validate:"min=0,max=20"`
	// Tolerance is how many characters a save may change the text by and leave decisions as they are, 0 for any
	Tolerance int `json:"tolerance" validate:"min=0,max=10000"`
} //	@name	http.wikiApprovalSettingsRequestBody

type wikiApprovalDecisionRequestBody struct {
	// Version is the one of the page the reviewer read, which must still be the page's
	Version  int    `json:"version" validate:"required,min=1"`
	Decision string `json:"decision" validate:"required,oneof=approved changes_requested"`
	// Comment is needed to ask for changes
	Comment string `json:"comment" validate:"max=2000"`
} //	@name	http.wikiApprovalDecisionRequestBody

// wikiApprovalPaid answers for itself when the owner of the wiki has no subscription, which sign off needs where the
// instance requires one
func (s *Service) wikiApprovalPaid(w http.ResponseWriter, r *http.Request, access wikiAccess) bool {
	paid, err := s.hasPaidWikiFeatures(r, access.scope)
	if err != nil {
		s.wikiFailure(w, r, "check wiki subscription", err)
		return false
	}
	if !paid {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
		return false
	}

	return true
}

// handleGetWikiApproval gets the sign off of a wiki page
//
//	@Summary		Get Wiki Page Approval
//	@Description	gets who signs a page off, the rule, where the page is in it (draft, in_review, approved or
//	@Description	changes_requested, empty without reviewers), what each reviewer decided and every decision made, newest
//	@Description	first, with the version it was made on. A decision no longer stands when the page was changed since by
//	@Description	more than the tolerance, and the page shows as changed since it was approved.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiApproval}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/approval [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/approval [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/approval [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/approval [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/approval [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/approval [get]
func (s *Service) handleGetWikiApproval(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}

		approval, err := s.WikiDataSvc.GetApproval(r.Context(), target.wikiID, target.id)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page approval", err)
			return
		}

		web.Success(w, http.StatusOK, approval, nil)
	}
}

// handleWikiApprovalSet chooses who signs a wiki page off
//
//	@Summary		Set Wiki Page Approval
//	@Description	chooses who signs a page off, and the rule: every reviewer, or at least min of them. Reviewers must be
//	@Description	able to read the page. The tolerance is how many characters a save may change the text by without taking
//	@Description	decisions back, where 0 is any save. Without reviewers the sign off ends. Needs a subscription where the
//	@Description	instance requires one. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string							true	"the page ID"
//	@Param			approval		body		wikiApprovalSettingsRequestBody	true	"the reviewers and rule"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/approval [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/approval [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/approval [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/approval [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/approval [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/approval [put]
func (s *Service) handleWikiApprovalSet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok || !s.wikiApprovalPaid(w, r, target.access) {
			return
		}
		var body wikiApprovalSettingsRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "set wiki page approval", s.WikiDataSvc.SetApproval(r.Context(), target.wikiID,
			target.id, target.userID, thunderdome.WikiApprovalSettings{
				ReviewerIDs: body.ReviewerIDs, Rule: body.Rule, Min: body.Min, Tolerance: body.Tolerance,
			}))
	}
}

// handleWikiApprovalRequest asks a wiki page's reviewers to sign it off
//
//	@Summary		Request Wiki Page Approval
//	@Description	asks the reviewers to sign the page off, moving it from draft to in review. Reviewers who haven't
//	@Description	decided on it as it is are notified, and project webhooks that chose wiki.approval_requested are told.
//	@Description	It can be done again to ask again. Needs a subscription where the instance requires one. Viewers can't.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/approval/request [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/approval/request [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/approval/request [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/approval/request [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/approval/request [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/approval/request [post]
func (s *Service) handleWikiApprovalRequest(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok || !s.wikiApprovalPaid(w, r, target.access) {
			return
		}

		s.wikiCommentDone(w, r, "request wiki page approval",
			s.WikiDataSvc.RequestApproval(r.Context(), target.wikiID, target.id, target.userID))
	}
}

// handleWikiApprovalDecide is a reviewer's decision on a wiki page
//
//	@Summary		Decide Wiki Page Approval
//	@Description	a reviewer approves the page or asks for changes, with a comment which asking for changes needs, on the
//	@Description	version they read. A page that has been saved since is refused with a conflict, for the reviewer to read
//	@Description	again. The page's owner and watchers are notified, and project webhooks that chose wiki.approval_decided
//	@Description	are told. Only reviewers can, once it was requested. Needs a subscription where the instance requires one.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string							true	"the page ID"
//	@Param			decision		body		wikiApprovalDecisionRequestBody	true	"the decision"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/approval/decision [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/approval/decision [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/approval/decision [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/approval/decision [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/approval/decision [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/approval/decision [post]
func (s *Service) handleWikiApprovalDecide(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok || !s.wikiApprovalPaid(w, r, target.access) {
			return
		}
		var body wikiApprovalDecisionRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "decide wiki page approval", s.WikiDataSvc.DecideApproval(r.Context(), target.wikiID,
			target.id, target.userID, thunderdome.WikiApprovalDecisionInput{
				Version: body.Version, Decision: body.Decision, Comment: body.Comment,
			}))
	}
}
