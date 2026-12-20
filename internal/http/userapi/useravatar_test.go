package userapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUserAvatarUpload(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/p/api/users/1/avatar", true},
		{http.MethodPut, "/p/api/users/1/avatar", false},
		{http.MethodPost, "/p/api/users/1/avatars", false},
		{http.MethodPost, "/p/api/users/1/teams/2/avatar", false},
		{http.MethodPost, "/p/api/users//avatar", false},
		{http.MethodPost, "/api/users/1/avatar", false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", strings.NewReader(""))
		req.URL.Path = tt.path
		assert.Equal(t, tt.want, IsUserAvatarUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
