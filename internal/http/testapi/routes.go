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

	router.Handle("GET "+path+"/test-folders", projectUser(s.handleGetTestFolders()))
	router.Handle("POST "+path+"/test-folders", projectUser(s.handleTestFolderCreate()))
	router.Handle("PUT "+path+"/test-folders/{folderId}", projectUser(s.handleTestFolderUpdate()))
	router.Handle("DELETE "+path+"/test-folders/{folderId}", projectUser(s.handleTestFolderDelete()))
}
