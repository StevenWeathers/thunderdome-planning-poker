package feedbackapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	notesImageID = "11111111-1111-1111-1111-111111111111"
	draftImageID = "22222222-2222-2222-2222-222222222222"
)

type notesStub struct{ portalStub }

func (notesStub) GetPublicReleaseNotes(context.Context, string, string) (*thunderdome.FeedbackReleaseNotes, error) {
	return &thunderdome.FeedbackReleaseNotes{
		Body: `<img src="/thunder/api/projects/` + scopeProjectID + `/images/` + notesImageID + `">`,
	}, nil
}

func (notesStub) PublicReleaseNotesImage(_ context.Context, _ string, imageID string) (bool, error) {
	return imageID == notesImageID, nil
}

type imageStub struct{ WorkItemDataSvc }

func (imageStub) GetImage(context.Context, string, string) (*thunderdome.ProjectImage, error) {
	return &thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("png")}, nil
}

func TestPublicReleaseNotes(t *testing.T) {
	svc := &Service{
		Config: &Config{}, Logger: otelzap.New(zap.NewNop()), Guard: &access.Guard{},
		FeedbackDataSvc: notesStub{}, WorkItemDataSvc: imageStub{},
	}
	request := func(handler http.HandlerFunc, values map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetPathValue("slug", "Ideas")
		for name, value := range values {
			req.SetPathValue(name, value)
		}
		rec := httptest.NewRecorder()
		handler(rec, req)

		return rec
	}

	t.Run("images are addressed through the portal", func(t *testing.T) {
		rec := request(svc.handleGetPublicReleaseNotes(), map[string]string{"releaseId": notesImageID})

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), "/thunder/api/shared/feedback/ideas/images/"+notesImageID)
		assert.NotContains(t, rec.Body.String(), scopeProjectID)
	})

	t.Run("only the images of published notes are served", func(t *testing.T) {
		rec := request(svc.handleGetPublicReleaseNotesImage(), map[string]string{"imageId": notesImageID})
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "png", rec.Body.String())

		rec = request(svc.handleGetPublicReleaseNotesImage(), map[string]string{"imageId": draftImageID})
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
