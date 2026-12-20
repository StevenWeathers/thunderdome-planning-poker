package workitems

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsAttachmentUpload(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/p/api/projects/1/items/2/attachments", true},
		{http.MethodGet, "/p/api/projects/1/items/2/attachments", false},
		{http.MethodPost, "/p/api/projects/1/items/2/attachments/3", false},
		{http.MethodPost, "/p/api/projects/1/items/2/comments", false},
		{http.MethodPost, "/p/api/projects//items/2/attachments", false},
		{http.MethodPost, "/p/api/projects/1/items//attachments", false},
		{http.MethodPost, "/api/projects/1/items/2/attachments", false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", strings.NewReader(""))
		req.URL.Path = tt.path
		assert.Equal(t, tt.want, IsAttachmentUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
