package thunderdome

import (
	"errors"
	"time"
)

const (
	// ProjectExportFormat names what a project export file is, in its manifest
	ProjectExportFormat = "thunderdome-project-export"
	// ProjectExportVersion changes when a file in the export changes in a way a reader would have to know about
	ProjectExportVersion = 1
)

// ErrProjectExportBusy is returned when the project is already being exported, so that one project can't be made to
// read all of its files many times at once
var ErrProjectExportBusy = errors.New("PROJECT_EXPORT_BUSY")

// ProjectExportManifest is the last file of a project export, which says what was written
type ProjectExportManifest struct {
	Format     string    `json:"format"`
	Version    int       `json:"version"`
	ExportedAt time.Time `json:"exportedAt"`
	Project    struct {
		ID         string `json:"id"`
		ProjectKey string `json:"projectKey"`
		Name       string `json:"name"`
	} `json:"project"`
	// Records is how many rows each data file holds
	Records map[string]int `json:"records"`
	// Attachments and Images are the files written, and the IDs of those whose bytes could not be found
	Attachments ProjectExportFiles `json:"attachments"`
	Images      ProjectExportFiles `json:"images"`
	// TestAttachments are the files of test cases and results
	TestAttachments ProjectExportFiles `json:"testAttachments"`
}

// ProjectExportFiles counts the files of one kind in an export
type ProjectExportFiles struct {
	Exported int      `json:"exported"`
	Missing  []string `json:"missing"`
}
