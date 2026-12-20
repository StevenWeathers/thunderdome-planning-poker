package workitems

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemexport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// traceabilityRelease reads the release the report is limited to from the query: a release ID, or none for the
// requirements that are in no release
func (s *Service) traceabilityRelease(w http.ResponseWriter, r *http.Request) (string, bool) {
	release := r.URL.Query().Get("releaseId")
	if release != "" && release != thunderdome.TraceabilityNoRelease {
		if err := validate.Var(release, "uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid release"))
			return "", false
		}
	}

	return release, true
}

// handleGetProjectTraceability traces a project's requirements to the work that satisfies them
//
//	@Summary		Get Project Traceability
//	@Description	traces the requirements of a project to the work that satisfies and verifies them: the requirements with
//	@Description	no work, those whose work is not done, and the work that satisfies or verifies no requirement, with the coverage of
//	@Description	each release. Work in projects the user can't open counts, but shows only its key.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	query		string	false	"limit it to the requirements of a release, or none for those in no release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Traceability}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/traceability [get]
func (s *Service) handleGetProjectTraceability() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		release, ok := s.traceabilityRelease(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetTraceability(r.Context(), ids[0], release, access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "get traceability", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
	}
}

// handleProjectTraceabilityExport downloads the traceability report
//
//	@Summary		Export Project Traceability
//	@Description	downloads the traceability report of a project as CSV, a row for each requirement and for each piece of
//	@Description	work that satisfies none
//	@Tags			workItem
//	@Produce		text/csv
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	query		string	false	"limit it to the requirements of a release, or none for those in no release"
//	@Success		200			{file}		file
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/traceability/export [get]
func (s *Service) handleProjectTraceabilityExport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		release, ok := s.traceabilityRelease(w, r)
		if !ok {
			return
		}

		report, err := s.WorkItemDataSvc.GetTraceability(r.Context(), ids[0], release, access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "export traceability", err)
			return
		}

		// written in full first, so that a failure can still be reported
		var file bytes.Buffer
		if err := itemexport.WriteTraceability(&file, report); err != nil {
			s.failures().WorkItem(w, r, "write traceability export", err)
			return
		}

		w.Header().Set("Content-Type", itemexport.CSV.ContentType())
		w.Header().Set("Content-Disposition",
			fmt.Sprintf(`attachment; filename="traceability-%s.csv"`, time.Now().UTC().Format(time.DateOnly)))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := w.Write(file.Bytes()); err != nil {
			s.Logger.Ctx(r.Context()).Warn("send traceability export error", zap.Error(err))
		}
	}
}
