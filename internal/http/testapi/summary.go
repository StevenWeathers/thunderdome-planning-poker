package testapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/google/uuid"
)

// handleGetTestSummary counts the test results of a release or a sprint
//
//	@Summary		Get Test Summary
//	@Description	counts where the cases of the test plans of a release or a sprint stand, and lists their runs
//	@Tags			test
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	query		string	false	"the release, when not asking for a sprint"
//	@Param			sprintId	query		string	false	"the sprint, when not asking for a release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.TestSummary}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/test-summary [get]
func (s *Service) handleGetTestSummary() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		releaseID, sprintID := r.URL.Query().Get("releaseId"), r.URL.Query().Get("sprintId")
		id := releaseID + sprintID
		if (releaseID == "") == (sprintID == "") || uuid.Validate(id) != nil {
			s.failed(w, r, "get test summary", thunderdome.ErrTestPlanInvalid)
			return
		}
		summary, err := s.Data.GetTestSummary(r.Context(), ids[0], releaseID, sprintID)
		if err != nil {
			s.failed(w, r, "get test summary", err)
			return
		}

		web.Success(w, http.StatusOK, summary, nil)
	}
}
