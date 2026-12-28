package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTestCases lists a project's test cases
//
//	@Summary		Get Test Cases
//	@Description	get the project's test cases by title, without their text
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			archived	query		bool	false	"the archived cases instead of those in use"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestCaseSummary}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases [get]
func (s *Service) handleGetTestCases() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		cases, err := s.Data.ListTestCases(r.Context(), ids[0], r.URL.Query().Get("archived") == "true")
		if err != nil {
			s.failed(w, r, "list test cases", err)
			return
		}

		web.Success(w, http.StatusOK, cases, nil)
	}
}

// handleGetTestCase gets one test case
//
//	@Summary		Get Test Case
//	@Description	get a test case with its preconditions and steps
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestCase}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId} [get]
func (s *Service) handleGetTestCase() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		testCase, err := s.Data.GetTestCase(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "get test case", err)
			return
		}

		web.Success(w, http.StatusOK, testCase, nil)
	}
}

// handleTestCaseCreate adds a test case
//
//	@Summary		Create Test Case
//	@Description	adds a test case. The preconditions and steps are HTML, which is sanitized. A label the project
//	@Description	doesn't have yet is added to it.
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			testCase	body		thunderdome.TestCaseInput	true	"the test case"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestCase}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases [post]
func (s *Service) handleTestCaseCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input := thunderdome.TestCaseInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		created, err := s.Data.CreateTestCase(r.Context(), ids[0], sessionUser(r), input)
		if err != nil {
			s.failed(w, r, "create test case", err)
			return
		}

		web.Success(w, http.StatusOK, created, nil)
	}
}

// handleTestCaseUpdate changes a test case
//
//	@Summary		Update Test Case
//	@Description	replaces everything a test case says
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			caseId		path		string						true	"the test case ID"
//	@Param			testCase	body		thunderdome.TestCaseInput	true	"the test case"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestCase}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId} [put]
func (s *Service) handleTestCaseUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		input := thunderdome.TestCaseInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		updated, err := s.Data.UpdateTestCase(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failed(w, r, "update test case", err)
			return
		}

		web.Success(w, http.StatusOK, updated, nil)
	}
}

// handleTestCaseDelete removes a test case
//
//	@Summary		Delete Test Case
//	@Description	removes a test case for good
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId} [delete]
func (s *Service) handleTestCaseDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		if err := s.Data.DeleteTestCase(r.Context(), ids[0], ids[1]); err != nil {
			s.failed(w, r, "delete test case", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleTestCaseArchive takes a test case out of use
//
//	@Summary		Archive Test Case
//	@Description	takes a test case out of use, keeping it
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/archive [put]
func (s *Service) handleTestCaseArchive(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		if err := s.Data.SetTestCaseArchived(r.Context(), ids[0], ids[1], archived); err != nil {
			s.failed(w, r, "archive test case", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleTestCaseRestore puts an archived test case back in use
//
//	@Summary		Restore Test Case
//	@Description	puts an archived test case back in use
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/archive [delete]
func (s *Service) handleTestCaseRestore() http.HandlerFunc {
	return s.handleTestCaseArchive(false)
}
