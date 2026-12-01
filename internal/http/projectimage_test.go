package http

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type imageStub struct {
	WorkItemDataSvc
	err      error
	saved    thunderdome.ProjectImage
	maxTotal int64
}

type imageSubscriptionStub struct {
	SubscriptionDataSvc
	subscribed bool
}

func (s imageSubscriptionStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func (s *imageStub) CreateImage(_ context.Context, _ string, _ string, image thunderdome.ProjectImage,
	maxTotal int64,
) (string, error) {
	s.saved, s.maxTotal = image, maxTotal
	return scopeItemID, s.err
}

func (s *imageStub) GetImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}, s.err
}

// the header of a 1 by 1 pixel PNG, enough for the checks, which don't decode
var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")

// the same header declaring 65535 by 65535 pixels
var pngBomb = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\xff\xff\x00\x00\xff\xff\x08\x06\x00\x00\x00")

// imageHandler serves the whole router, so the global body limit applies as it does in production
func imageHandler(member bool, stub *imageStub) http.Handler {
	return imageHandlerWith(member, stub, true)
}

func imageHandlerWith(member bool, stub *imageStub, uploads bool) http.Handler {
	return imageRouter(member, stub, &Config{FeatureProject: true, FeatureProjectImageUploads: uploads}, nil)
}

func imageRouter(member bool, stub *imageStub, config *Config, subscriptions SubscriptionDataSvc) http.Handler {
	return New(Service{
		Config:              config,
		SubscriptionDataSvc: subscriptions,
		Logger:              otelzap.New(zap.NewNop()),
		Cookie:              routeCookieStub{},
		AuthDataSvc:         routeAuthStub{},
		AlertDataSvc:        routeAlertStub{},
		PokerDataSvc:        routePokerStub{},
		RetroDataSvc:        routeRetroStub{},
		StoryboardDataSvc:   routeStoryboardStub{},
		ProjectDataSvc:      routeProjectStub{member: member},
		WorkItemDataSvc:     stub,
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func pngBombWithChecksum() []byte {
	return binary.BigEndian.AppendUint32(bytes.Clone(pngBomb), crc32.ChecksumIEEE(pngBomb[12:]))
}

func TestProjectImageUpload(t *testing.T) {
	// larger than the limit on JSON requests
	large := append(bytes.Clone(pngHeader), make([]byte, 2*maxJSONRequestBodyBytes)...)
	tooLarge := append(bytes.Clone(pngHeader), make([]byte, thunderdome.ProjectImageMaxBytes)...)

	tests := []struct {
		name        string
		contentType string
		body        []byte
		member      bool
		err         error
		status      int
	}{
		{"a member uploads", "image/png", large, true, nil, http.StatusOK},
		{"an outsider doesn't", "image/png", large, false, nil, http.StatusForbidden},
		{"too large", "image/png", tooLarge, true, nil, http.StatusRequestEntityTooLarge},
		{"not declared as an image", "text/plain", pngHeader, true, nil, http.StatusBadRequest},
		{"a form post", "multipart/form-data; boundary=x", pngHeader, true, nil, http.StatusBadRequest},
		{"not really an image", "image/png", []byte("<html><script>"), true, nil, http.StatusBadRequest},
		{"a decompression bomb", "image/png", pngBombWithChecksum(), true, nil, http.StatusBadRequest},
		{"svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), true, nil, http.StatusBadRequest},
		{"project full", "image/png", pngHeader, true, thunderdome.ErrImageQuotaReached, http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &imageStub{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, "/api/projects/"+scopeProjectID+"/images",
				bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			imageHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.name == "a decompression bomb" {
				assert.Contains(t, rec.Body.String(), thunderdome.ErrImageDimensions.Error())
			}
			if tt.status == http.StatusOK {
				assert.Equal(t, "image/png", stub.saved.ContentType)
				assert.Len(t, stub.saved.Data, len(tt.body))
			}
		})
	}
}

func TestProjectImageLimit(t *testing.T) {
	tests := []struct {
		name          string
		subscriptions bool
		subscribed    bool
		want          int64
	}{
		{"without subscriptions", false, false, thunderdome.ProjectImagesMaxTotalBytes},
		{"a free project", true, false, thunderdome.ProjectImagesMaxFreeBytes},
		{"a subscribed project", true, true, thunderdome.ProjectImagesMaxTotalBytes},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &imageStub{}
			handler := imageRouter(true, stub, &Config{
				FeatureProject: true, FeatureProjectImageUploads: true, SubscriptionsEnabled: tt.subscriptions,
			}, imageSubscriptionStub{subscribed: tt.subscribed})
			req := httptest.NewRequest(http.MethodPost, "/api/projects/"+scopeProjectID+"/images",
				bytes.NewReader(pngHeader))
			req.Header.Set("Content-Type", "image/png")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, tt.want, stub.maxTotal)
		})
	}
}

func TestGetProjectImage(t *testing.T) {
	path := "/api/projects/" + scopeProjectID + "/images/" + scopeItemID
	get := func(member bool, err error) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		imageHandler(member, &imageStub{err: err}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	rec := get(true, nil)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	assert.Equal(t, "private, max-age=3600", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "pixels", rec.Body.String())

	assert.Equal(t, http.StatusForbidden, get(false, nil).Code)
	assert.Equal(t, http.StatusNotFound, get(true, thunderdome.ErrImageNotFound).Code)
}

func TestProjectImageUploadsTurnedOff(t *testing.T) {
	base := "/api/projects/" + scopeProjectID + "/images"
	handler := imageHandlerWith(true, &imageStub{}, false)
	do := func(method string, path string, body []byte) int {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "image/png")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	assert.Equal(t, http.StatusNotFound, do(http.MethodPost, base, pngHeader))
	// the path loses its exemption from the request limit too
	assert.Equal(t, http.StatusRequestEntityTooLarge,
		do(http.MethodPost, base, make([]byte, 2*maxJSONRequestBodyBytes)))
	assert.Equal(t, http.StatusOK, do(http.MethodGet, base+"/"+scopeItemID, nil))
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
		assert.Equal(t, tt.want, isImageUpload(req, "/p"), tt.method+" "+tt.path)
	}
}
