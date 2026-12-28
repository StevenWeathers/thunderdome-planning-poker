package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleTestResultBugLink links a bug to a failed result
//
//	@Summary		Link Bug To Test Result
//	@Description	links a work item to a failed result of an open run, and relates it to the work items of the result's case
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			runId		path		string							true	"the test run ID"
//	@Param			resultId	path		string							true	"the result ID"
//	@Param			bug			body		thunderdome.TestResultBugInput	true	"the bug"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/results/{resultId}/bugs [post]
func (s *Service) handleTestResultBugLink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "resultId")
		if !ok {
			return
		}
		input := thunderdome.TestResultBugInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		s.done(w, r, "link test result bug",
			s.Data.LinkTestResultBug(r.Context(), ids[0], ids[1], ids[2], input.ItemID, sessionUser(r)))
	}
}

// handleTestResultBugUnlink takes a bug off a result
//
//	@Summary		Unlink Bug From Test Result
//	@Description	takes a bug off a failed result of an open run
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Param			resultId	path		string	true	"the result ID"
//	@Param			itemId		path		string	true	"the bug's item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/results/{resultId}/bugs/{itemId} [delete]
func (s *Service) handleTestResultBugUnlink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "resultId", "itemId")
		if !ok {
			return
		}
		s.done(w, r, "unlink test result bug", s.Data.UnlinkTestResultBug(r.Context(), ids[0], ids[1], ids[2], ids[3]))
	}
}

// handleGetTestCaseBugs lists the bugs of a test case
//
//	@Summary		Get Test Case Bugs
//	@Description	get the bugs linked to any result of a test case
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestLinkedItem}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/bugs [get]
func (s *Service) handleGetTestCaseBugs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		bugs, err := s.Data.ListTestCaseBugs(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "list test case bugs", err)
			return
		}

		web.Success(w, http.StatusOK, bugs, nil)
	}
}
