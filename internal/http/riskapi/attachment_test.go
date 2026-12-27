package riskapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsAttachmentUpload(t *testing.T) {
	tests := map[string]struct {
		method string
		path   string
		upload bool
	}{
		"a team's risk":      {http.MethodPost, "/api/teams/t/risks/r/attachments", true},
		"a department's":     {http.MethodPost, "/api/organizations/o/departments/d/risks/r/attachments", true},
		"a work item's":      {http.MethodPost, "/api/projects/p/items/i/attachments", false},
		"listing them":       {http.MethodGet, "/api/teams/t/risks/r/attachments", false},
		"another risk route": {http.MethodPost, "/api/teams/t/risks/r/comments", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.upload, IsAttachmentUpload(httptest.NewRequest(test.method, test.path, nil), ""))
		})
	}
}
