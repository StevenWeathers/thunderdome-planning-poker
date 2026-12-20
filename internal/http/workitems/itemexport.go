package workitems

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/itemexport"
)

type itemExportRequestBody struct {
	// ItemIDs holds at most thunderdome.ItemExportMaxItems
	ItemIDs []string `json:"itemIds" validate:"required,min=1,max=500,dive,uuid"`
	Format  string   `json:"format" validate:"required,oneof=csv xml json"`
} //	@name	http.itemExportRequestBody

// handleProjectItemExport writes chosen work items to a file
//
//	@Summary		Export Project Items
//	@Description	downloads up to 500 of a project's work items as CSV, XML or JSON, without images or attachments
//	@Tags			workItem
//	@Accept			json
//	@Produce		json,xml,text/csv
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			export		body		itemExportRequestBody	true	"the items and the format"
//	@Success		200			{file}		file
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-export [post]
func (s *Service) handleProjectItemExport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body itemExportRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		items, err := s.WorkItemDataSvc.ExportItems(r.Context(), ids[0], body.ItemIDs)
		if err != nil {
			s.failures().WorkItem(w, r, "export items", err)
			return
		}

		format := itemexport.Format(body.Format)
		// written in full first, so that a failure can still be reported
		var file bytes.Buffer
		if err := itemexport.Write(&file, format, items); err != nil {
			s.failures().WorkItem(w, r, "write item export", err)
			return
		}

		w.Header().Set("Content-Type", format.ContentType())
		w.Header().Set("Content-Disposition",
			fmt.Sprintf(`attachment; filename="work-items-%s.%s"`, time.Now().UTC().Format(time.DateOnly), format))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := w.Write(file.Bytes()); err != nil {
			s.Logger.Ctx(r.Context()).Warn("send item export error", zap.Error(err))
		}
	}
}
