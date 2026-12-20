package wikiapi

import (
	"net/http"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiRunbookRequestBody struct {
	// Severity is the worst incident it is for, sev1 to sev4, empty for any
	Severity string `json:"severity" validate:"omitempty,max=4"`
	// LastTestedOn is the day it was last followed through, as YYYY-MM-DD, empty for never
	LastTestedOn string `json:"lastTestedOn" validate:"omitempty,max=10"`
	// ServiceIDs are the services of the catalog it is for, which replace those it is for when sent
	ServiceIDs *[]string `json:"serviceIds" validate:"omitempty,max=20,dive,uuid"`
} //	@name	http.wikiRunbookRequestBody

// handleGetWikiRunbooks lists the runbooks of a wiki
//
//	@Summary		Get Wiki Runbooks
//	@Description	lists the wiki's runbooks, those not tested the longest first, each with its severity, the day it was last
//	@Description	tested, whether its page is verified, its owner, labels and the services of the catalog it is for. Only the
//	@Description	pages the reader can open are listed. Asking for those not tested in a number of days is the report of
//	@Description	untested runbooks, which includes those never tested.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			service			query		string	false	"only runbooks for this service ID, or none for those that are for no service"
//	@Param			label			query		string	false	"only the pages with the label of this name"
//	@Param			severity		query		string	false	"only runbooks of this severity: sev1, sev2, sev3 or sev4"
//	@Param			untestedDays	query		int		false	"only runbooks not tested in this many days, or never, up to 3650"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiRunbookRow}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/runbooks [get]
//	@Router			/teams/{teamId}/wiki/runbooks [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/runbooks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/runbooks [get]
//	@Router			/organizations/{orgId}/wiki/runbooks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/runbooks [get]
func (s *Service) handleGetWikiRunbooks(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		values := r.URL.Query()
		days := 0
		if value := values.Get("untestedDays"); value != "" {
			var err error
			if days, err = strconv.Atoi(value); err != nil {
				s.wikiFailure(w, r, "get wiki runbooks", thunderdome.ErrWikiRunbookInvalid)
				return
			}
		}
		rows, err := s.WikiDataSvc.RunbookList(r.Context(), wikiID, thunderdome.WikiRunbookQuery{
			ServiceID: values.Get("service"), Label: values.Get("label"), Severity: values.Get("severity"),
			UntestedDays: days,
		})
		if err != nil {
			s.wikiFailure(w, r, "get wiki runbooks", err)
			return
		}

		web.Success(w, http.StatusOK, rows, nil)
	}
}

// handleGetWikiRunbookServices lists the services a runbook of a wiki can be for
//
//	@Summary		Get Wiki Runbook Services
//	@Description	lists the services of the catalog that runbooks of the wiki can be for, which the reader can see: those of
//	@Description	the wiki's team, department or organization, or for a project's wiki those the project is linked to.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.WikiRunbookService}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/runbooks/services [get]
//	@Router			/teams/{teamId}/wiki/runbooks/services [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/runbooks/services [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/runbooks/services [get]
//	@Router			/organizations/{orgId}/wiki/runbooks/services [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/runbooks/services [get]
func (s *Service) handleGetWikiRunbookServices(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		services, err := s.WikiDataSvc.RunbookServices(r.Context(), wikiID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki runbook services", err)
			return
		}

		web.Success(w, http.StatusOK, services, nil)
	}
}

// handleWikiRunbookSet makes a wiki page a runbook, or changes the runbook it is
//
//	@Summary		Set Wiki Runbook
//	@Description	makes a page a runbook, or changes the runbook it is: the worst severity of incident it is for, the day
//	@Description	it was last tested and the services of the catalog it is for, which are those the wiki's owner has, or for
//	@Description	a project's wiki those the project is linked to. The services show the runbook on their side. When the
//	@Description	service IDs are left out the services stay as they are. Viewers can't.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string					true	"the page ID"
//	@Param			runbook			body		wikiRunbookRequestBody	true	"the runbook"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiRunbook}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/runbook [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/runbook [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/runbook [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/runbook [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/runbook [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/runbook [put]
func (s *Service) handleWikiRunbookSet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}
		var body wikiRunbookRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		ctx := r.Context()
		if err := s.WikiDataSvc.SetRunbook(ctx, target.wikiID, target.id, target.userID, thunderdome.WikiRunbookInput{
			Severity: body.Severity, LastTestedOn: body.LastTestedOn, ServiceIDs: body.ServiceIDs,
		}); err != nil {
			s.wikiFailure(w, r, "set wiki runbook", err)
			return
		}
		runbook, err := s.WikiDataSvc.GetRunbook(ctx, target.wikiID, target.id)
		if err != nil {
			s.wikiFailure(w, r, "get wiki runbook", err)
			return
		}

		web.Success(w, http.StatusOK, runbook, nil)
	}
}

// handleWikiRunbookRemove makes a runbook a plain page again
//
//	@Summary		Remove Wiki Runbook
//	@Description	makes a runbook a plain page again. The services it was linked to stay linked, as any page's are. Viewers
//	@Description	can't.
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
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/runbook [delete]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/runbook [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/pages/{pageId}/runbook [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/pages/{pageId}/runbook [delete]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/runbook [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/runbook [delete]
func (s *Service) handleWikiRunbookRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target, ok := s.wikiCommentRequest(w, r, pathName, "pageId")
		if !ok {
			return
		}

		s.wikiCommentDone(w, r, "remove wiki runbook", s.WikiDataSvc.RemoveRunbook(r.Context(), target.wikiID, target.id))
	}
}
