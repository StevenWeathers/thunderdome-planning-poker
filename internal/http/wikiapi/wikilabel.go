package wikiapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiLabelRequestBody struct {
	Name string `json:"name" validate:"required,max=200"`
} //	@name	http.wikiLabelRequestBody

type wikiPageLabelsRequestBody struct {
	// LabelIDs are all the labels the page is to have, which replace those it has
	LabelIDs []string `json:"labelIds" validate:"max=10,dive,uuid"`
} //	@name	http.wikiPageLabelsRequestBody

type wikiPageOwnerRequestBody struct {
	OwnerID string `json:"ownerId" validate:"required,uuid"`
} //	@name	http.wikiPageOwnerRequestBody

type wikiPageReviewRequestBody struct {
	// ReviewBy is the day the page is to be reviewed by, such as 2027-03-31, and empty for none
	ReviewBy string `json:"reviewBy" validate:"omitempty,datetime=2006-01-02"`
} //	@name	http.wikiPageReviewRequestBody

// wikiLabelsRequest reads whose wiki a request about its labels is for, making the wiki when asked to, and answering
// for itself when it can't. The wiki's ID is empty when there is none and it wasn't asked to.
func (s *Service) wikiLabelsRequest(w http.ResponseWriter, r *http.Request, pathName string, make bool) (
	access wikiAccess, wikiID string, ok bool,
) {
	access, ok = s.wikiRequest(w, r, pathName)
	if !ok {
		return access, "", false
	}
	var err error
	if make {
		wikiID, err = s.WikiDataSvc.EnsureWiki(r.Context(), access.scope)
	} else {
		wikiID, err = s.WikiDataSvc.WikiID(r.Context(), access.scope)
	}
	if err != nil {
		s.wikiFailure(w, r, "get wiki", err)
		return access, "", false
	}

	return access, wikiID, true
}

// handleGetWikiLabels gets the labels of a wiki
//
//	@Summary		Get Wiki Labels
//	@Description	gets the labels pages of the wiki can have, by name, each with how many pages have it
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiLabel}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/labels [get]
//	@Router			/teams/{teamId}/wiki/labels [get]
//	@Router			/organizations/{orgId}/wiki/labels [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/labels [get]
func (s *Service) handleGetWikiLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		labels := make([]*thunderdome.WikiLabel, 0)
		if wikiID != "" {
			var err error
			if labels, err = s.WikiDataSvc.ListLabels(r.Context(), wikiID); err != nil {
				s.wikiFailure(w, r, "list wiki labels", err)
				return
			}
		}

		web.Success(w, http.StatusOK, labels, nil)
	}
}

// handleWikiLabelCreate adds a label to a wiki
//
//	@Summary		Create Wiki Label
//	@Description	adds a label to the wiki, which is named as no other of its labels is, whatever the case. A wiki has up
//	@Description	to 100, each up to 30 characters. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			label			body		wikiLabelRequestBody	true	"the label"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiLabel}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/labels [post]
//	@Router			/teams/{teamId}/wiki/labels [post]
//	@Router			/organizations/{orgId}/wiki/labels [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/labels [post]
func (s *Service) handleWikiLabelCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, true)
		if !ok {
			return
		}
		var body wikiLabelRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		label, err := s.WikiDataSvc.CreateLabel(r.Context(), wikiID, strings.TrimSpace(body.Name))
		if err != nil {
			s.wikiFailure(w, r, "create wiki label", err)
			return
		}

		web.Success(w, http.StatusOK, label, nil)
	}
}

// handleWikiLabelUpdate renames a label of a wiki
//
//	@Summary		Update Wiki Label
//	@Description	renames a label, for every page that has it. Admins of the owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			labelId			path		string					true	"the label ID"
//	@Param			label			body		wikiLabelRequestBody	true	"the new name"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/labels/{labelId} [put]
//	@Router			/teams/{teamId}/wiki/labels/{labelId} [put]
//	@Router			/organizations/{orgId}/wiki/labels/{labelId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/labels/{labelId} [put]
func (s *Service) handleWikiLabelUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "labelId")
		if !ok {
			return
		}
		var body wikiLabelRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "update wiki label",
			s.WikiDataSvc.RenameLabel(r.Context(), target.wikiID, target.id, strings.TrimSpace(body.Name)))
	}
}

// handleWikiLabelDelete removes a label from a wiki
//
//	@Summary		Delete Wiki Label
//	@Description	removes a label, from every page that has it. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			labelId			path		string	true	"the label ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/labels/{labelId} [delete]
//	@Router			/teams/{teamId}/wiki/labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/wiki/labels/{labelId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/labels/{labelId} [delete]
func (s *Service) handleWikiLabelDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "labelId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "delete wiki label", s.WikiDataSvc.DeleteLabel(r.Context(), target.wikiID, target.id))
	}
}

// handleWikiPageLabels sets the labels of a wiki page
//
//	@Summary		Set Wiki Page Labels
//	@Description	gives a page exactly the labels, of those the wiki has, up to 10. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			labels			body		wikiPageLabelsRequestBody	true	"the labels"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/labels [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/labels [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/labels [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/labels [put]
func (s *Service) handleWikiPageLabels(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiPageLabelsRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "set wiki page labels",
			s.WikiDataSvc.SetPageLabels(r.Context(), target.wikiID, target.id, body.LabelIDs))
	}
}

// handleWikiPageOwner gives a wiki page to someone
//
//	@Summary		Set Wiki Page Owner
//	@Description	gives a page to someone who can read it. A page belongs to its creator until it is given to someone else.
//	@Description	Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			owner			body		wikiPageOwnerRequestBody	true	"the new owner"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/owner [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/owner [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/owner [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/owner [put]
func (s *Service) handleWikiPageOwner(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiPageOwnerRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "set wiki page owner",
			s.WikiDataSvc.SetPageOwner(r.Context(), target.wikiID, target.id, body.OwnerID))
	}
}

// handleWikiPageReview sets the day a wiki page is to be reviewed by
//
//	@Summary		Set Wiki Page Review Date
//	@Description	sets the day the page is to be reviewed by, or takes it away when empty. The page shows when it is
//	@Description	overdue, and its owner is told when the day comes. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			review			body		wikiPageReviewRequestBody	true	"the review date"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/review [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/review [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/review [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/review [put]
func (s *Service) handleWikiPageReview(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiPageReviewRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "set wiki page review date",
			s.WikiDataSvc.SetPageReviewDate(r.Context(), target.wikiID, target.id, body.ReviewBy))
	}
}
