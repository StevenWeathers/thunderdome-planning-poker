package testapi

import "net/http"

// RegisterRoutes adds the routes of a project's tests. projectUser lets in those who may work in the project, keeping
// viewers to reading.
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string,
	projectUser func(http.HandlerFunc) http.HandlerFunc,
) {
	path := prefix + "/api/projects/{projectId}"

	router.Handle("GET "+path+"/test-cases", projectUser(s.handleGetTestCases()))
	router.Handle("POST "+path+"/test-cases", projectUser(s.handleTestCaseCreate()))
	router.Handle("GET "+path+"/test-cases/{caseId}", projectUser(s.handleGetTestCase()))
	router.Handle("PUT "+path+"/test-cases/{caseId}", projectUser(s.handleTestCaseUpdate()))
	router.Handle("DELETE "+path+"/test-cases/{caseId}", projectUser(s.handleTestCaseDelete()))
	router.Handle("PUT "+path+"/test-cases/{caseId}/archive", projectUser(s.handleTestCaseArchive(true)))
	router.Handle("DELETE "+path+"/test-cases/{caseId}/archive", projectUser(s.handleTestCaseRestore()))

	links := path + "/test-cases/{caseId}/items"
	router.Handle("GET "+links, projectUser(s.handleGetTestCaseItems()))
	router.Handle("POST "+links, projectUser(s.handleTestCaseItemLink()))
	router.Handle("DELETE "+links+"/{itemId}", projectUser(s.handleTestCaseItemUnlink()))
	router.Handle("GET "+path+"/items/{itemId}/test-cases", projectUser(s.handleGetItemTestCases()))

	router.Handle("GET "+path+"/test-summary", projectUser(s.handleGetTestSummary()))

	plans := path + "/test-plans"
	router.Handle("GET "+plans, projectUser(s.handleGetTestPlans()))
	router.Handle("POST "+plans, projectUser(s.handleTestPlanCreate()))
	router.Handle("GET "+plans+"/{planId}", projectUser(s.handleGetTestPlan()))
	router.Handle("PUT "+plans+"/{planId}", projectUser(s.handleTestPlanUpdate()))
	router.Handle("DELETE "+plans+"/{planId}", projectUser(s.handleTestPlanDelete()))
	router.Handle("POST "+plans+"/{planId}/runs", projectUser(s.handleTestRunCreate()))

	run := path + "/test-runs/{runId}"
	router.Handle("GET "+run, projectUser(s.handleGetTestRun()))
	router.Handle("PUT "+run, projectUser(s.handleTestRunUpdate()))
	router.Handle("DELETE "+run, projectUser(s.handleTestRunDelete()))
	router.Handle("PUT "+run+"/closed", projectUser(s.handleTestRunClose()))
	router.Handle("DELETE "+run+"/closed", projectUser(s.handleTestRunReopen()))
	router.Handle("POST "+run+"/cases", projectUser(s.handleTestRunCasesAdd()))
	router.Handle("GET "+run+"/cases/{caseId}", projectUser(s.handleGetTestRunCase()))
	router.Handle("DELETE "+run+"/cases/{caseId}", projectUser(s.handleTestRunCaseRemove()))
	router.Handle("PUT "+run+"/cases/{caseId}/assignee", projectUser(s.handleTestRunCaseAssign()))
	router.Handle("POST "+run+"/cases/{caseId}/results", projectUser(s.handleTestResultRecord()))
	bugs := run + "/results/{resultId}/bugs"
	router.Handle("POST "+bugs, projectUser(s.handleTestResultBugLink()))
	router.Handle("DELETE "+bugs+"/{itemId}", projectUser(s.handleTestResultBugUnlink()))
	router.Handle("GET "+path+"/test-cases/{caseId}/bugs", projectUser(s.handleGetTestCaseBugs()))

	ofResult := run + "/results/{resultId}/attachments"
	router.Handle("GET "+ofResult, projectUser(s.handleGetResultAttachments()))
	if s.AttachmentsEnabled {
		router.Handle("POST "+ofResult, projectUser(s.handleResultAttachmentUpload()))
	}
	router.Handle("GET "+ofResult+"/{attachmentId}", projectUser(s.handleGetResultAttachment()))
	router.Handle("DELETE "+ofResult+"/{attachmentId}", projectUser(s.handleResultAttachmentDelete()))

	// files already attached stay readable and removable when files go back into the database
	attachments := path + "/test-cases/{caseId}/attachments"
	router.Handle("GET "+attachments, projectUser(s.handleGetAttachments()))
	if s.AttachmentsEnabled {
		router.Handle("POST "+attachments, projectUser(s.handleAttachmentUpload()))
	}
	router.Handle("GET "+attachments+"/{attachmentId}", projectUser(s.handleGetAttachment()))
	router.Handle("DELETE "+attachments+"/{attachmentId}", projectUser(s.handleAttachmentDelete()))

	router.Handle("GET "+path+"/test-folders", projectUser(s.handleGetTestFolders()))
	router.Handle("POST "+path+"/test-folders", projectUser(s.handleTestFolderCreate()))
	router.Handle("PUT "+path+"/test-folders/{folderId}", projectUser(s.handleTestFolderUpdate()))
	router.Handle("DELETE "+path+"/test-folders/{folderId}", projectUser(s.handleTestFolderDelete()))
}
