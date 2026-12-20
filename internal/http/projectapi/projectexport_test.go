package projectapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type projectExportProjects struct {
	ProjectDataSvc
	err error
}

func (p *projectExportProjects) GetProjectByID(context.Context, string) (*thunderdome.Project, error) {
	return &thunderdome.Project{ID: testProjectID, ProjectKey: "APP"}, p.err
}

type projectExportItems struct {
	WorkItemDataSvc
	// write is what the export writes, and err how it ends
	write []string
	err   error
	id    string
}

func (p *projectExportItems) ExportProject(_ context.Context, projectID string, w io.Writer) error {
	p.id = projectID
	for _, chunk := range p.write {
		if _, err := io.WriteString(w, chunk); err != nil {
			return err
		}
	}

	return p.err
}

func exportService(projects *projectExportProjects, items *projectExportItems) *Service {
	return &Service{Guard: &access.Guard{}, Config: &Config{}, Logger: otelzap.New(zap.NewNop()), ProjectDataSvc: projects, WorkItemDataSvc: items}
}

func TestHandleProjectExport(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	serve := func(s *Service) *httptest.ResponseRecorder {
		return serveProject(s.handleProjectExport(), http.MethodGet, "", "REGISTERED", "ADMIN", path)
	}

	t.Run("downloads the export as a zip named after the project", func(t *testing.T) {
		items := &projectExportItems{write: []string{"PK", "data"}}
		rec := serve(exportService(&projectExportProjects{}, items))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/zip", rec.Header().Get("Content-Type"))
		assert.Regexp(t, `^attachment; filename=thunderdome-APP-\d{4}-\d{2}-\d{2}\.zip$`, rec.Header().Get("Content-Disposition"))
		assert.Equal(t, "PKdata", rec.Body.String())
		assert.Equal(t, testProjectID, items.id)
	})

	t.Run("failing before anything is written is an answer", func(t *testing.T) {
		tests := []struct {
			name       string
			err        error
			wantStatus int
		}{
			{"a project that isn't there", thunderdome.ErrProjectNotFound, http.StatusNotFound},
			{"one already being exported", thunderdome.ErrProjectExportBusy, http.StatusTooManyRequests},
			{"anything else", errors.New("database is down"), http.StatusInternalServerError},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				rec := serve(exportService(&projectExportProjects{}, &projectExportItems{err: tt.err}))

				assert.Equal(t, tt.wantStatus, rec.Code)
				assert.NotEqual(t, "application/zip", rec.Header().Get("Content-Type"))
			})
		}
	})

	t.Run("an unknown project is not found", func(t *testing.T) {
		rec := serve(exportService(&projectExportProjects{err: thunderdome.ErrProjectNotFound}, &projectExportItems{}))

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("failing after the download began cuts the connection", func(t *testing.T) {
		s := exportService(&projectExportProjects{}, &projectExportItems{write: []string{"PK"}, err: errors.New("lost")})

		assert.PanicsWithValue(t, http.ErrAbortHandler, func() { serve(s) })
	})
}
