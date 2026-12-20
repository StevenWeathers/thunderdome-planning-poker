package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiDecisionRequestBody struct {
	// Status is proposed, accepted, rejected, deprecated or superseded, proposed when empty
	Status string `json:"status" validate:"omitempty,max=20"`
	// DecidedOn is the day it was decided, as YYYY-MM-DD
	DecidedOn string `json:"decidedOn" validate:"omitempty,max=10"`
	// SupersedesId is the page of the decision record this one replaces
	SupersedesID string `json:"supersedesId" validate:"omitempty,uuid"`
} //	@name	http.wikiDecisionRequestBody

// handleGetWikiDecisions gets the decision log of a wiki
//
//	@Summary		Get Wiki Decision Log
//	@Description	lists the wiki's decision records by number, each with its title, status, date, owner and labels. Only
//	@Description	the pages the reader can open are listed.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			status			query		string	false	"only records of this status: proposed, accepted, rejected, deprecated or superseded"
//	@Param			label			query		string	false	"only the pages with the label of this name"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiDecisionRow}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/decisions [get]
//	@Router			/teams/{teamId}/wiki/decisions [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/decisions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/decisions [get]
//	@Router			/organizations/{orgId}/wiki/decisions [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/decisions [get]
func (s *Service) handleGetWikiDecisions(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		query := r.URL.Query()
		rows, err := s.WikiDataSvc.DecisionLog(r.Context(), wikiID,
			thunderdome.WikiDecisionQuery{Status: query.Get("status"), Label: query.Get("label")})
		if err != nil {
			s.wikiFailure(w, r, "get wiki decision log", err)
			return
		}

		web.Success(w, http.StatusOK, rows, nil)
	}
}

// handleWikiDecisionSet makes a wiki page a decision record, or changes the record it is
//
//	@Summary		Set Wiki Decision Record
//	@Description	makes a page a decision record, which gives it the next number of the wiki, or changes the record it
//	@Description	is: its status, the day it was decided and the record it supersedes, which becomes superseded. Accepting
//	@Description	a record that has reviewers needs them to have approved it. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string					true	"the page ID"
//	@Param			decision		body		wikiDecisionRequestBody	true	"the record"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiDecision}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/decision [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/decision [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/decision [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/decision [put]
func (s *Service) handleWikiDecisionSet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiDecisionRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		ctx := r.Context()
		if err := s.WikiDataSvc.SetDecision(ctx, target.wikiID, target.id, thunderdome.WikiDecisionInput{
			Status: body.Status, DecidedOn: body.DecidedOn, SupersedesID: body.SupersedesID,
		}); err != nil {
			s.wikiFailure(w, r, "set wiki decision", err)
			return
		}
		decision, err := s.WikiDataSvc.GetDecision(ctx, target.wikiID, target.id)
		if err != nil {
			s.wikiFailure(w, r, "get wiki decision", err)
			return
		}

		web.Success(w, http.StatusOK, decision, nil)
	}
}

// handleWikiDecisionRemove makes a decision record a plain page again
//
//	@Summary		Remove Wiki Decision Record
//	@Description	makes a decision record a plain page again. Its number isn't given to another. Viewers can't.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/decision [delete]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/decision [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/decision [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/decision [delete]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/decision [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/decision [delete]
func (s *Service) handleWikiDecisionRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "remove wiki decision", s.WikiDataSvc.RemoveDecision(r.Context(), target.wikiID, target.id))
	}
}
