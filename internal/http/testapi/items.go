package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetTestCaseItems lists the work items a test case is linked to
//
//	@Summary		Get Test Case Work Items
//	@Description	get the work items a test case is linked to
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestLinkedItem}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/items [get]
func (s *Service) handleGetTestCaseItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		items, err := s.Data.ListTestCaseItems(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "list test case items", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleTestCaseItemLink links a test case to a work item
//
//	@Summary		Link Test Case To Work Item
//	@Description	links a test case to a work item of the same project
//	@Tags			test
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			caseId		path		string							true	"the test case ID"
//	@Param			item		body		thunderdome.TestItemLinkInput	true	"the work item"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/items [post]
func (s *Service) handleTestCaseItemLink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId")
		if !ok {
			return
		}
		input := thunderdome.TestItemLinkInput{}
		if !web.DecodeValid(w, r, &input) {
			return
		}
		if err := s.Data.LinkTestCaseItem(r.Context(), ids[0], ids[1], input.ItemID); err != nil {
			s.failed(w, r, "link test case item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleTestCaseItemUnlink takes a work item off a test case
//
//	@Summary		Unlink Test Case From Work Item
//	@Description	takes a work item off a test case
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			caseId		path		string	true	"the test case ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-cases/{caseId}/items/{itemId} [delete]
func (s *Service) handleTestCaseItemUnlink() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "caseId", "itemId")
		if !ok {
			return
		}
		if err := s.Data.UnlinkTestCaseItem(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			s.failed(w, r, "unlink test case item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetItemTestCases lists the test cases linked to a work item
//
//	@Summary		Get Work Item Test Cases
//	@Description	get the test cases linked to a work item
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.TestCaseSummary}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/test-cases [get]
func (s *Service) handleGetItemTestCases() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		cases, err := s.Data.ListItemTestCases(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failed(w, r, "list item test cases", err)
			return
		}

		web.Success(w, http.StatusOK, cases, nil)
	}
}
