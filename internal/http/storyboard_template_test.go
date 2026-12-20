package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const templateID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"

type storyboardTemplateStub struct {
	StoryboardTemplateDataSvc
	available []*thunderdome.StoryboardTemplate
	appliedTo string
}

func (s *storyboardTemplateStub) GetAvailableStoryboardTemplates(context.Context, string, bool) ([]*thunderdome.StoryboardTemplate, error) {
	return s.available, nil
}

func (s *storyboardTemplateStub) ApplyStoryboardTemplate(_ context.Context, storyboardID string, _ string, _ string, _ bool, _ bool) error {
	s.appliedTo = storyboardID

	return nil
}

type storyboardTemplateBoardStub struct {
	StoryboardDataSvc
	created bool
}

func (s *storyboardTemplateBoardStub) CreateStoryboard(context.Context, string, string, string, string, string, []*thunderdome.Color) (*thunderdome.Storyboard, error) {
	s.created = true

	return &thunderdome.Storyboard{ID: pokerBoardID}, nil
}

func (s *storyboardTemplateBoardStub) ConfirmStoryboardFacilitator(string, string) error {
	return nil
}

func storyboardTemplateRouter(board *storyboardTemplateBoardStub, templates *storyboardTemplateStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureStoryboard: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:              routePokerStub{},
			RetroDataSvc:              routeRetroStub{},
			StoryboardDataSvc:         board,
			StoryboardTemplateDataSvc: templates,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func templateRequest(handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestStoryboardTemplates(t *testing.T) {
	createPath := "/api/users/" + ownerUserID + "/storyboards"

	t.Run("anyone signed in lists the built in templates", func(t *testing.T) {
		templates := &storyboardTemplateStub{available: []*thunderdome.StoryboardTemplate{{ID: templateID, Name: "Story map"}}}

		rec := templateRequest(storyboardTemplateRouter(&storyboardTemplateBoardStub{}, templates), http.MethodGet, "/api/storyboard-templates", "")

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), "Story map")
	})

	t.Run("a storyboard starts from an available template", func(t *testing.T) {
		board := &storyboardTemplateBoardStub{}
		templates := &storyboardTemplateStub{available: []*thunderdome.StoryboardTemplate{{ID: templateID}}}

		rec := templateRequest(storyboardTemplateRouter(board, templates), http.MethodPost, createPath,
			`{"storyboardName":"New","templateId":"`+templateID+`"}`)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.True(t, board.created)
		assert.Equal(t, pokerBoardID, templates.appliedTo)
	})

	t.Run("a template that isn't available makes no storyboard", func(t *testing.T) {
		board := &storyboardTemplateBoardStub{}
		templates := &storyboardTemplateStub{}

		rec := templateRequest(storyboardTemplateRouter(board, templates), http.MethodPost, createPath,
			`{"storyboardName":"New","templateId":"`+templateID+`"}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.False(t, board.created)
		assert.Empty(t, templates.appliedTo)
	})

	t.Run("a template id that isn't an id is refused", func(t *testing.T) {
		board := &storyboardTemplateBoardStub{}

		rec := templateRequest(storyboardTemplateRouter(board, &storyboardTemplateStub{}), http.MethodPost, createPath,
			`{"storyboardName":"New","templateId":"nope"}`)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.False(t, board.created)
	})

	t.Run("only an admin saves a built in template", func(t *testing.T) {
		rec := templateRequest(storyboardTemplateRouter(&storyboardTemplateBoardStub{}, &storyboardTemplateStub{}), http.MethodPost,
			"/api/admin/storyboard-templates", `{"storyboardId":"`+pokerBoardID+`","name":"x"}`)

		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("a template to save needs a name and a storyboard", func(t *testing.T) {
		for _, b := range []storyboardapi.StoryboardTemplateRequestBody{{StoryboardID: pokerBoardID}, {StoryboardID: "nope", Name: "x"}} {
			assert.Error(t, validate.Struct(b))
		}
	})
}
