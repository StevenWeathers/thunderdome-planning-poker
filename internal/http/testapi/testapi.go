// Package testapi holds the REST handlers of a project's tests.
package testapi

import (
	"context"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// DataSvc keeps the tests of projects
type DataSvc interface {
	ListTestCases(ctx context.Context, projectID string, archived bool) ([]*thunderdome.TestCaseSummary, error)
	GetTestCase(ctx context.Context, projectID string, caseID string) (*thunderdome.TestCase, error)
	CreateTestCase(ctx context.Context, projectID string, userID string, input thunderdome.TestCaseInput) (*thunderdome.TestCase, error)
	UpdateTestCase(ctx context.Context, projectID string, caseID string, input thunderdome.TestCaseInput) (*thunderdome.TestCase, error)
	SetTestCaseArchived(ctx context.Context, projectID string, caseID string, archived bool) error
	DeleteTestCase(ctx context.Context, projectID string, caseID string) error
	ListTestCaseItems(ctx context.Context, projectID string, caseID string) ([]*thunderdome.TestLinkedItem, error)
	ListItemTestCases(ctx context.Context, projectID string, itemID string) ([]*thunderdome.TestCaseSummary, error)
	LinkTestCaseItem(ctx context.Context, projectID string, caseID string, itemID string) error
	UnlinkTestCaseItem(ctx context.Context, projectID string, caseID string, itemID string) error
	ListTestFolders(ctx context.Context, projectID string) ([]*thunderdome.TestFolder, error)
	CreateTestFolder(ctx context.Context, projectID string, input thunderdome.TestFolderInput) (*thunderdome.TestFolder, error)
	UpdateTestFolder(ctx context.Context, projectID string, folderID string, input thunderdome.TestFolderInput) (*thunderdome.TestFolder, error)
	DeleteTestFolder(ctx context.Context, projectID string, folderID string) error
	ListTestCaseAttachments(ctx context.Context, projectID string, caseID string) ([]*thunderdome.ItemAttachment, int64, error)
	CreateTestCaseAttachment(ctx context.Context, projectID string, caseID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	GetTestCaseAttachment(ctx context.Context, projectID string, caseID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteTestCaseAttachment(ctx context.Context, projectID string, caseID string, attachmentID string, userID string, isAdmin bool) error
}

// Service serves the REST API of tests
type Service struct {
	Logger *otelzap.Logger
	Guard  *access.Guard
	Data   DataSvc
	// AttachmentsEnabled is whether files can be attached, which needs them kept outside the database
	AttachmentsEnabled         bool
	ProjectAttachmentsMaxBytes int64
	AttachmentMaxBytes         int64
}

// failed responds to a data service error
func (s *Service) failed(w http.ResponseWriter, r *http.Request, action string, err error) {
	failure.Reporter{Logger: s.Logger}.WorkItem(w, r, action, err)
}

// sessionUser is who made the request
func sessionUser(r *http.Request) string {
	userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

	return userID
}
