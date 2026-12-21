package projectapi

import (
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"go.uber.org/zap"
)

// exportStall is how long the person's connection may take to accept more of an export, which is as long as the
// export as a whole may take as long as it keeps moving
const exportStall = 2 * time.Minute

// exportResponse starts the download with the first bytes, so that a failure before that is still an answer, and keeps
// the connection open while bytes move
type exportResponse struct {
	w        http.ResponseWriter
	rc       *http.ResponseController
	filename string
	started  bool
	extended time.Time
} //	@name	http.exportResponse

func (e *exportResponse) Write(p []byte) (int, error) {
	if !e.started {
		e.started = true
		h := e.w.Header()
		h.Set("Content-Type", "application/zip")
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": e.filename}))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "private, no-store")
		e.w.WriteHeader(http.StatusOK)
	}
	if now := time.Now(); now.Sub(e.extended) > exportStall/4 {
		_ = e.rc.SetWriteDeadline(now.Add(exportStall))
		e.extended = now
	}

	return e.w.Write(p)
}

var _ io.Writer = (*exportResponse)(nil)

// handleProjectExport downloads everything a project holds
//
//	@Summary		Export Project
//	@Description	downloads a ZIP of everything the project holds, so that nothing is locked in: its work items, with their
//	@Description	comments, links, history, worklogs and attachments, the pictures in descriptions, sprints, releases,
//	@Description	labels, board, workflow, custom fields, templates, status updates, members, time logged against
//	@Description	categories and scheduled ceremonies. Records are JSON lines in data/, the files are in attachments/ and
//	@Description	images/, and manifest.json says what is in it. Left out are secrets,
//	@Description	API keys, invitations and email addresses. For project admins and the admins of its owner, free, and an
//	@Description	archived project can be exported. One export of a project runs at a time.
//	@Tags			project
//	@Produce		application/zip
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{file}		file
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		429			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/export [get]
func (s *Service) handleProjectExport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		ctx := r.Context()

		project, err := s.ProjectDataSvc.GetProjectByID(ctx, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "export project", err)
			return
		}

		out := &exportResponse{
			w: w, rc: http.NewResponseController(w),
			filename: "thunderdome-" + project.ProjectKey + "-" + time.Now().UTC().Format("2006-01-02") + ".zip",
		}
		if err := s.WorkItemDataSvc.ExportProject(ctx, ids[0], out); err != nil {
			if !out.started {
				failure.Reporter{Logger: s.Logger}.Project(w, r, "export project", err)
				return
			}

			// the file is already on its way and can't say it failed, so the connection is cut and the download
			// fails rather than seem whole
			sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
			s.Logger.Ctx(ctx).Error("export project error", zap.Error(err), zap.String("project_id", ids[0]),
				zap.String("session_user_id", sessionUserID))
			panic(http.ErrAbortHandler)
		}
	}
}
