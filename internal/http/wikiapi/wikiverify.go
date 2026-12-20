package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiPageVerifyRequestBody struct {
	// Days is how long the verification lasts, in days from today, and 0 for one that doesn't end
	Days int `json:"days" validate:"min=0,max=3650"`
} //	@name	http.wikiPageVerifyRequestBody

type wikiVerifySettingsRequestBody struct {
	// ClearChars is how far an edit may change a verified page, in characters, before it is no longer verified, and
	// null for no limit
	ClearChars       *int `json:"clearChars" validate:"omitempty,min=0,max=10000"`
	RequiresApproval bool `json:"requiresApproval"`
} //	@name	http.wikiVerifySettingsRequestBody

// handleWikiPageVerify marks a wiki page as verified
//
//	@Summary		Verify Wiki Page
//	@Description	marks a page as checked by the person making the request and found right, for a number of days or, with
//	@Description	0, until it is cleared. Viewers can't. A wiki that asks for sign off first refuses a page that isn't approved.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string						true	"the page ID"
//	@Param			verification	body		wikiPageVerifyRequestBody	true	"how long it lasts"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/verification [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/verification [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/verification [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/verification [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/verification [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/verification [put]
func (s *Service) handleWikiPageVerify(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiPageVerifyRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "verify wiki page",
			s.WikiDataSvc.SetPageVerification(r.Context(), target.wikiID, target.id, target.userID, body.Days))
	}
}

// handleWikiPageUnverify takes the verification of a wiki page away
//
//	@Summary		Clear Wiki Page Verification
//	@Description	takes a page's verification away. Viewers can't.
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
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/verification [delete]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/verification [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/verification [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/verification [delete]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/verification [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/verification [delete]
func (s *Service) handleWikiPageUnverify(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "clear wiki page verification",
			s.WikiDataSvc.ClearPageVerification(r.Context(), target.wikiID, target.id))
	}
}

// handleGetWikiVerifySettings gets the settings of a wiki's verifications
//
//	@Summary		Get Wiki Verification Settings
//	@Description	gets how far an edit may change a verified page before it is no longer verified, and whether a page
//	@Description	must be approved to be verified
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiVerifySettings}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/verification/settings [get]
//	@Router			/teams/{teamId}/wiki/verification/settings [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/verification/settings [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/verification/settings [get]
//	@Router			/organizations/{orgId}/wiki/verification/settings [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/verification/settings [get]
func (s *Service) handleGetWikiVerifySettings(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		settings, err := s.WikiDataSvc.GetVerifySettings(r.Context(), wikiID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki verification settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleWikiVerifySettingsUpdate changes the settings of a wiki's verifications
//
//	@Summary		Update Wiki Verification Settings
//	@Description	sets how far an edit may change a verified page before it is no longer verified, and whether a page
//	@Description	must be approved to be verified. Admins of the owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			settings		body		wikiVerifySettingsRequestBody	true	"the settings"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/verification/settings [put]
//	@Router			/teams/{teamId}/wiki/verification/settings [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/verification/settings [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/verification/settings [put]
//	@Router			/organizations/{orgId}/wiki/verification/settings [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/verification/settings [put]
func (s *Service) handleWikiVerifySettingsUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, true)
		if !ok {
			return
		}
		var body wikiVerifySettingsRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}

		s.wikiCommentDone(w, r, "update wiki verification settings", s.WikiDataSvc.SetVerifySettings(r.Context(), wikiID,
			thunderdome.WikiVerifySettings{ClearChars: body.ClearChars, RequiresApproval: body.RequiresApproval}))
	}
}

// handleGetWikiVerifyReport gets the stale content report of a wiki
//
//	@Summary		Get Wiki Stale Content Report
//	@Description	lists the pages that are unverified, expired or soon to expire, those expired first, each with its
//	@Description	owner and age. Only the pages the reader can see are listed.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			status			query		string	false	"only this kind of page: unverified, expiring or expired"
//	@Param			label			query		string	false	"only the pages with the label of this name"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiVerifyReportRow}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/verification/report [get]
//	@Router			/teams/{teamId}/wiki/verification/report [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/verification/report [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/verification/report [get]
//	@Router			/organizations/{orgId}/wiki/verification/report [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/verification/report [get]
func (s *Service) handleGetWikiVerifyReport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		query := r.URL.Query()
		rows, err := s.WikiDataSvc.VerifyReport(r.Context(), wikiID, query.Get("status"), query.Get("label"))
		if err != nil {
			s.wikiFailure(w, r, "get wiki verification report", err)
			return
		}

		web.Success(w, http.StatusOK, rows, nil)
	}
}
