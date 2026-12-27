package diagramapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type sharedDiagramStub struct {
	DiagramDataSvc
}

func (sharedDiagramStub) GetSharedDiagram(_ context.Context, token string) (*thunderdome.SharedDiagram, error) {
	if token != "good" {
		return nil, thunderdome.ErrDiagramNotFound
	}

	return &thunderdome.SharedDiagram{Name: "Flow", Version: 2, Scope: thunderdome.DiagramScope{ProjectID: "hidden-project"},
		Data: thunderdome.DiagramData{Nodes: []thunderdome.DiagramNode{{ID: "a", Type: "image", Image: "shown"}}}}, nil
}

type sharedImageStub struct {
	Images
}

func (sharedImageStub) Get(_ context.Context, scope thunderdome.DiagramScope,
	imageID string,
) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte(scope.ProjectID + "/" + imageID)}, nil
}

func TestSharedDiagram(t *testing.T) {
	s := &Service{PublicLinks: true, Logger: otelzap.New(zap.NewNop()),
		DiagramDataSvc: sharedDiagramStub{}, Images: sharedImageStub{}}
	read := func(h http.HandlerFunc, token string, fileID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("token", token)
		req.SetPathValue("fileId", fileID)
		rec := httptest.NewRecorder()
		h(rec, req)

		return rec
	}

	t.Run("serves the drawing, neither kept nor listed, without saying where it is from", func(t *testing.T) {
		rec := read(s.handleGetSharedDiagram(), "good", "")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		assert.Equal(t, "noindex", rec.Header().Get("X-Robots-Tag"))
		assert.Contains(t, rec.Body.String(), `"name":"Flow"`)
		assert.NotContains(t, rec.Body.String(), "hidden-project")
	})

	t.Run("has no drawing for another token", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, read(s.handleGetSharedDiagram(), "other", "").Code)
		assert.Equal(t, http.StatusNotFound, read(s.handleGetSharedDiagramFile(), "other", "shown").Code)
	})

	t.Run("serves only the images the drawing shows", func(t *testing.T) {
		rec := read(s.handleGetSharedDiagramFile(), "good", "shown")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "hidden-project/shown", rec.Body.String())
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		for _, id := range []string{"another", ""} {
			assert.Equal(t, http.StatusNotFound, read(s.handleGetSharedDiagramFile(), "good", id).Code, id)
		}
	})

	t.Run("limits how often a client reads", func(t *testing.T) {
		limited := *s
		limited.ShareLimiters = NewSharedDiagramLimiters()
		var last int
		for range sharedDiagramLimit + 1 {
			last = read(limited.handleGetSharedDiagram(), "good", "").Code
		}

		assert.Equal(t, http.StatusTooManyRequests, last)
	})
}
