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
	ListTestPlans(ctx context.Context, projectID string) ([]*thunderdome.TestPlan, error)
	GetTestPlan(ctx context.Context, projectID string, planID string) (*thunderdome.TestPlanDetail, error)
	CreateTestPlan(ctx context.Context, projectID string, input thunderdome.TestPlanInput) (*thunderdome.TestPlanDetail, error)
	UpdateTestPlan(ctx context.Context, projectID string, planID string, input thunderdome.TestPlanInput) (*thunderdome.TestPlanDetail, error)
	DeleteTestPlan(ctx context.Context, projectID string, planID string) error
	CreateTestRun(ctx context.Context, projectID string, planID string, userID string, input thunderdome.TestRunInput) (*thunderdome.TestRunDetail, error)
	GetTestRun(ctx context.Context, projectID string, runID string) (*thunderdome.TestRunDetail, error)
	UpdateTestRun(ctx context.Context, projectID string, runID string, input thunderdome.TestRunInput) error
	SetTestRunClosed(ctx context.Context, projectID string, runID string, userID string, closed bool) error
	DeleteTestRun(ctx context.Context, projectID string, runID string) error
	AddTestRunCases(ctx context.Context, projectID string, runID string, caseIDs []string) error
	RemoveTestRunCase(ctx context.Context, projectID string, runID string, caseID string) error
	GetTestRunCase(ctx context.Context, projectID string, runID string, caseID string) (*thunderdome.TestRunCaseDetail, error)
	RecordTestResult(ctx context.Context, projectID string, runID string, caseID string, userID string, input thunderdome.TestResultInput) (*thunderdome.TestResult, error)
	CreateTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string, userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (*thunderdome.ItemAttachment, error)
	ListTestResultAttachments(ctx context.Context, projectID string, runID string, resultID string) ([]*thunderdome.ItemAttachment, int64, error)
	GetTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string, attachmentID string) (*thunderdome.ItemAttachment, []byte, error)
	DeleteTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string, attachmentID string, userID string, isAdmin bool) error
	AssignTestRunCase(ctx context.Context, projectID string, runID string, caseID string, assigneeID string, actorID string) error
	LinkTestResultBug(ctx context.Context, projectID string, runID string, resultID string, itemID string, userID string) error
	UnlinkTestResultBug(ctx context.Context, projectID string, runID string, resultID string, itemID string) error
	ListTestCaseBugs(ctx context.Context, projectID string, caseID string) ([]*thunderdome.TestLinkedItem, error)
	GetTestSummary(ctx context.Context, projectID string, releaseID string, sprintID string) (*thunderdome.TestSummary, error)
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
