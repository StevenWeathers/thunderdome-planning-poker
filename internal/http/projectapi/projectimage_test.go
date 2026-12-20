package projectapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/stretchr/testify/assert"
)

type imageSubscriptionStub struct {
	access.Subscriptions
	subscribed bool
}

func (s imageSubscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func TestIsImageUpload(t *testing.T) {
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/p/api/projects/1/images", true},
		{http.MethodPut, "/p/api/projects/1/images", false},
		{http.MethodPost, "/p/api/projects/1/items", false},
		{http.MethodPost, "/p/api/projects/1/items/2/images", false},
		{http.MethodPost, "/p/api/projects//images", false},
		{http.MethodPost, "/api/projects/1/images", false},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", strings.NewReader(""))
		req.URL.Path = tt.path
		assert.Equal(t, tt.want, IsImageUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
