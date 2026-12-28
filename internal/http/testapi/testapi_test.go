package testapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	testProjectID = "11111111-1111-1111-1111-111111111111"
	testCaseID    = "22222222-2222-2222-2222-222222222222"
	testUserID    = "33333333-3333-3333-3333-333333333333"
)

type stub struct {
	DataSvc
	err      error
	called   bool
	userID   string
	archived bool
}

func (s *stub) ListTestCases(_ context.Context, _ string, archived bool) ([]*thunderdome.TestCaseSummary, error) {
	s.called, s.archived = true, archived
	return []*thunderdome.TestCaseSummary{}, s.err
}

func (s *stub) CreateTestCase(_ context.Context, _ string, userID string, input thunderdome.TestCaseInput,
) (*thunderdome.TestCase, error) {
	s.called, s.userID = true, userID
	return &thunderdome.TestCase{}, s.err
}

func (s *stub) SetTestCaseArchived(_ context.Context, _ string, _ string, archived bool) error {
	s.called, s.archived = true, archived
	return s.err
}

func (s *stub) CreateTestFolder(context.Context, string, thunderdome.TestFolderInput) (*thunderdome.TestFolder, error) {
	s.called = true
	return nil, s.err
}

func TestHandlers(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		err     error
		status  int
		calls   bool
		userID  string
		archive bool
	}{
		{name: "lists archived cases", method: "GET", path: "/test-cases?archived=true", status: 200, calls: true, archive: true},
		{name: "rejects a bad project", method: "GET", path: "bad", status: 400},
		{name: "creates for the session user", method: "POST", path: "/test-cases", body: `{"title":"a"}`, status: 200, calls: true, userID: testUserID},
		{name: "rejects a folder that isn't an ID", method: "POST", path: "/test-cases", body: `{"title":"a","folderId":"x"}`, status: 400},
		{name: "archives", method: "PUT", path: "/test-cases/" + testCaseID + "/archive", status: 200, calls: true, archive: true},
		{name: "restores", method: "DELETE", path: "/test-cases/" + testCaseID + "/archive", status: 200, calls: true},
		{name: "says a folder is too deep", method: "POST", path: "/test-folders", body: `{"name":"a"}`, err: thunderdome.ErrTestFolderTooDeep, status: 400, calls: true},
		{name: "says a case is missing", method: "PUT", path: "/test-cases/" + testCaseID + "/archive", err: thunderdome.ErrTestCaseNotFound, status: 404, calls: true, archive: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stub{err: tt.err}
			router := http.NewServeMux()
			service := &Service{Logger: otelzap.New(zap.NewNop()), Data: data}
			service.RegisterRoutes(router, "", func(h http.HandlerFunc) http.HandlerFunc { return h })

			url := "/api/projects/" + testProjectID + tt.path
			if tt.path == "bad" {
				url = "/api/projects/bad/test-cases"
			}
			request := httptest.NewRequest(tt.method, url, strings.NewReader(tt.body))
			request = request.WithContext(context.WithValue(request.Context(), web.ContextKeyUserID, testUserID))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assert.Equal(t, tt.status, response.Code, response.Body.String())
			assert.Equal(t, tt.calls, data.called)
			assert.Equal(t, tt.userID, data.userID)
			assert.Equal(t, tt.archive, data.archived)
		})
	}
}

func TestIsAttachmentUpload(t *testing.T) {
	upload := "/api/projects/" + testProjectID + "/test-cases/" + testCaseID + "/attachments"
	assert.True(t, IsAttachmentUpload(httptest.NewRequest("POST", "/td"+upload, nil), "/td"))
	assert.False(t, IsAttachmentUpload(httptest.NewRequest("GET", upload, nil), ""))
	assert.False(t, IsAttachmentUpload(httptest.NewRequest("POST", upload+"/x", nil), ""))
}
