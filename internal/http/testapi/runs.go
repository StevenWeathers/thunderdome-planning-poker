package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// done responds to a change that has nothing to send back
func (s *Service) done(w http.ResponseWriter, r *http.Request, action string, err error) {
	if err != nil {
		s.failed(w, r, action, err)
		return
	}
	web.Success(w, http.StatusOK, nil, nil)
}

// handleTestRunCreate starts a run of a plan
//
//	@Summary		Create Test Run
//	@Description	starts a run of a plan with the cases the plan lists now
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			planId		path		string						true	"the test plan ID"
//	@Param			run			body		thunderdome.TestRunInput	true	"what it is run against"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestRunDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans/{planId}/runs [post]
func (s *Service) handleTestRunCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "planId")
		if !ok {
			return
		}
		input := thunderdome.TestRunInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		run, err := s.Data.CreateTestRun(r.Context(), ids[0], ids[1], sessionUser(r), input)
		if err != nil {
			s.failed(w, r, "create test run", err)
			return
		}

		web.Success(w, http.StatusOK, run, nil)
	}
}

// handleGetTestRun gets a run
//
//	@Summary		Get Test Run
//	@Description	get a test run with where each of its cases stands
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestRunDetail}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId} [get]
func (s *Service) handleGetTestRun() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId")
		if !ok {
			return
		}
		run, err := s.Data.GetTestRun(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "get test run", err)
			return
		}

		web.Success(w, http.StatusOK, run, nil)
	}
}

// handleTestRunUpdate changes what a run is run against
//
//	@Summary		Update Test Run
//	@Description	changes the build and environment of an open run
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			runId		path		string						true	"the test run ID"
//	@Param			run			body		thunderdome.TestRunInput	true	"what it is run against"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId} [put]
func (s *Service) handleTestRunUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId")
		if !ok {
			return
		}
		input := thunderdome.TestRunInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		s.done(w, r, "update test run", s.Data.UpdateTestRun(r.Context(), ids[0], ids[1], input))
	}
}

// handleTestRunDelete removes a run
//
//	@Summary		Delete Test Run
//	@Description	removes a test run nothing was recorded in
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId} [delete]
func (s *Service) handleTestRunDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId")
		if !ok {
			return
		}
		s.done(w, r, "delete test run", s.Data.DeleteTestRun(r.Context(), ids[0], ids[1]))
	}
}

// handleTestRunClose locks a run
//
//	@Summary		Close Test Run
//	@Description	closes a test run, which locks its cases and results
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/closed [put]
func (s *Service) handleTestRunClose() http.HandlerFunc {
	return s.setRunClosed(true)
}

// handleTestRunReopen unlocks a run
//
//	@Summary		Reopen Test Run
//	@Description	reopens a closed test run
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/closed [delete]
func (s *Service) handleTestRunReopen() http.HandlerFunc {
	return s.setRunClosed(false)
}

func (s *Service) setRunClosed(closed bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId")
		if !ok {
			return
		}
		s.done(w, r, "close test run", s.Data.SetTestRunClosed(r.Context(), ids[0], ids[1], sessionUser(r), closed))
	}
}

// handleTestRunCasesAdd adds cases to a run
//
//	@Summary		Add Test Run Cases
//	@Description	adds test cases to an open run
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			runId		path		string							true	"the test run ID"
//	@Param			cases		body		thunderdome.TestRunCasesInput	true	"the cases"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/cases [post]
func (s *Service) handleTestRunCasesAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId")
		if !ok {
			return
		}
		input := thunderdome.TestRunCasesInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		s.done(w, r, "add test run cases", s.Data.AddTestRunCases(r.Context(), ids[0], ids[1], input.CaseIDs))
	}
}

// handleTestRunCaseRemove takes a case out of a run
//
//	@Summary		Remove Test Run Case
//	@Description	takes a case not yet run out of an open run
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/cases/{caseId} [delete]
func (s *Service) handleTestRunCaseRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "caseId")
		if !ok {
			return
		}
		s.done(w, r, "remove test run case", s.Data.RemoveTestRunCase(r.Context(), ids[0], ids[1], ids[2]))
	}
}

// handleGetTestRunCase gets a case of a run
//
//	@Summary		Get Test Run Case
//	@Description	get a case of a run as it says now, with its results, newest first
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestRunCaseDetail}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/cases/{caseId} [get]
func (s *Service) handleGetTestRunCase() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "caseId")
		if !ok {
			return
		}
		detail, err := s.Data.GetTestRunCase(r.Context(), ids[0], ids[1], ids[2])
		if err != nil {
			s.failed(w, r, "get test run case", err)
			return
		}

		web.Success(w, http.StatusOK, detail, nil)
	}
}

// handleTestResultRecord records what a tester found
//
//	@Summary		Record Test Result
//	@Description	records a case as passed, failed, blocked or skipped. Refused with TEST_CASE_CHANGED when the case
//	@Description	changed since the revision sent.
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			runId		path		string						true	"the test run ID"
//	@Param			caseId		path		string						true	"the test case ID"
//	@Param			result		body		thunderdome.TestResultInput	true	"the result"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestResult}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/cases/{caseId}/results [post]
func (s *Service) handleTestResultRecord() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "caseId")
		if !ok {
			return
		}
		input := thunderdome.TestResultInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		result, err := s.Data.RecordTestResult(r.Context(), ids[0], ids[1], ids[2], sessionUser(r), input)
		if err != nil {
			s.failed(w, r, "record test result", err)
			return
		}

		web.Success(w, http.StatusOK, result, nil)
	}
}

// handleResultAttachmentUpload attaches a file to a result
//
//	@Summary		Attach File To Test Result
//	@Description	attaches the file sent as the request body to a result of an open run, on the same terms as test case
//	@Description	attachments.
//	@Tags			test
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			runId		path		string	true	"the test run ID"
//	@Param			resultId	path		string	true	"the result ID"
//	@Param			name		query		string	true	"the file name"
//	@Param			file		body		string	true	"the file"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemAttachment}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		413			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/results/{resultId}/attachments [post]
func (s *Service) handleResultAttachmentUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "resultId")
		if !ok {
			return
		}
		// before reading the body, which can be large
		if !s.Guard.ConfirmProjectSubscribed(w, r, ids[0]) {
			return
		}
		file, err := web.ReadAttachmentUpload(w, r, s.AttachmentMaxBytes)
		if err != nil {
			s.failed(w, r, "attach file", err)
			return
		}
		attachment, err := s.Data.CreateTestResultAttachment(r.Context(), ids[0], ids[1], ids[2], sessionUser(r), file,
			s.ProjectAttachmentsMaxBytes)
		if err != nil {
			s.failed(w, r, "attach file", err)
			return
		}

		web.Success(w, http.StatusOK, attachment, nil)
	}
}

// handleTestRunCaseAssign says who is to run a case
//
//	@Summary		Assign Test Run Case
//	@Description	gives a case of an open run to a member of the project, who is notified, or to nobody with an empty userId
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string								true	"the project ID"
//	@Param			runId		path		string								true	"the test run ID"
//	@Param			caseId		path		string								true	"the test case ID"
//	@Param			assignee	body		thunderdome.TestRunCaseAssignInput	true	"the assignee"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-runs/{runId}/cases/{caseId}/assignee [put]
func (s *Service) handleTestRunCaseAssign() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "runId", "caseId")
		if !ok {
			return
		}
		input := thunderdome.TestRunCaseAssignInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		s.done(w, r, "assign test run case",
			s.Data.AssignTestRunCase(r.Context(), ids[0], ids[1], ids[2], input.UserID, sessionUser(r)))
	}
}
