package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTestPlans lists a project's test plans
//
//	@Summary		Get Test Plans
//	@Description	get the project's test plans, newest first
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestPlan}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans [get]
func (s *Service) handleGetTestPlans() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		plans, err := s.Data.ListTestPlans(r.Context(), ids[0])
		if err != nil {
			s.failed(w, r, "list test plans", err)
			return
		}

		web.Success(w, http.StatusOK, plans, nil)
	}
}

// handleGetTestPlan gets a plan
//
//	@Summary		Get Test Plan
//	@Description	get a test plan with its cases and runs
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			planId		path		string	true	"the test plan ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestPlanDetail}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans/{planId} [get]
func (s *Service) handleGetTestPlan() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "planId")
		if !ok {
			return
		}
		plan, err := s.Data.GetTestPlan(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "get test plan", err)
			return
		}

		web.Success(w, http.StatusOK, plan, nil)
	}
}

// handleTestPlanCreate adds a plan
//
//	@Summary		Create Test Plan
//	@Description	creates a test plan, optionally for one release or one sprint
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			plan		body		thunderdome.TestPlanInput	true	"the plan"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestPlanDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans [post]
func (s *Service) handleTestPlanCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input := thunderdome.TestPlanInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		plan, err := s.Data.CreateTestPlan(r.Context(), ids[0], input)
		if err != nil {
			s.failed(w, r, "create test plan", err)
			return
		}

		web.Success(w, http.StatusOK, plan, nil)
	}
}

// handleTestPlanUpdate changes a plan
//
//	@Summary		Update Test Plan
//	@Description	replaces a test plan's name, release or sprint and cases. Runs already made keep their cases.
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			planId		path		string						true	"the test plan ID"
//	@Param			plan		body		thunderdome.TestPlanInput	true	"the plan"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestPlanDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans/{planId} [put]
func (s *Service) handleTestPlanUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "planId")
		if !ok {
			return
		}
		input := thunderdome.TestPlanInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		plan, err := s.Data.UpdateTestPlan(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failed(w, r, "update test plan", err)
			return
		}

		web.Success(w, http.StatusOK, plan, nil)
	}
}

// handleTestPlanDelete removes a plan
//
//	@Summary		Delete Test Plan
//	@Description	removes a test plan and its runs, unless results were recorded in one of them
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			planId		path		string	true	"the test plan ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-plans/{planId} [delete]
func (s *Service) handleTestPlanDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "planId")
		if !ok {
			return
		}
		if err := s.Data.DeleteTestPlan(r.Context(), ids[0], ids[1]); err != nil {
			s.failed(w, r, "delete test plan", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}
