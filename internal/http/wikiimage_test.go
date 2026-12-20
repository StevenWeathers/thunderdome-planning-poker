package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *wikiStub) CreateImage(_ context.Context, _ thunderdome.WikiScope, _ string, _ string, image thunderdome.ProjectImage,
	maxTotal int64,
) (string, error) {
	s.calls++
	s.image, s.maxTotal = image, maxTotal
	return testPageID, s.err
}

func (s *wikiStub) GetImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, s.err
}

// the whole router, so the global body limit and project access apply as they do in production
func wikiImageRouter(member bool, stub *wikiStub, uploads bool) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true, FeatureWiki: true, FeatureProjectImageUploads: uploads},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc: routeProjectStub{member: member},
			WikiDataSvc:    stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func TestWikiImageRoutes(t *testing.T) {
	// larger than the limit on JSON requests
	large := append(bytes.Clone(pngHeader), make([]byte, 2*maxJSONRequestBodyBytes)...)
	files := "/api/projects/" + testProjectID + "/wiki/files"

	tests := []struct {
		name       string
		method     string
		path       string
		body       []byte
		member     bool
		uploads    bool
		wantStatus int
		wantCalls  int
	}{
		{"takes an image", http.MethodPost, files, large, true, true, http.StatusOK, 1},
		{"only an image", http.MethodPost, files, []byte("<svg/>"), true, true, http.StatusBadRequest, 0},
		{"only from those of the project", http.MethodPost, files, large, false, true, http.StatusForbidden, 0},
		{"serves to those of the project", http.MethodGet, files + "/" + testPageID, nil, true, true, http.StatusOK, 0},
		{"serves to no one else", http.MethodGet, files + "/" + testPageID, nil, false, true, http.StatusForbidden, 0},
		{"keeps serving with uploads off", http.MethodGet, files + "/" + testPageID, nil, true, false, http.StatusOK, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiStub{wikiID: "w1"}
			req := httptest.NewRequest(tt.method, tt.path, bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", "image/png")
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			rec := httptest.NewRecorder()

			wikiImageRouter(tt.member, stub, tt.uploads).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantCalls, stub.calls)
			if tt.wantCalls > 0 {
				assert.Equal(t, int64(thunderdome.ProjectImagesMaxTotalBytes), stub.maxTotal)
				assert.Len(t, stub.image.Data, len(tt.body))
			}
			if tt.method == http.MethodGet && tt.wantStatus == http.StatusOK {
				assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
				assert.Equal(t, "pixels", rec.Body.String())
			}
		})
	}
}
