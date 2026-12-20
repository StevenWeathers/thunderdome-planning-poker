package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type pageStub struct {
	IntegrationSvc
	err   error
	page  thunderdome.NewPage
	actor integration.Actor
	conn  string
}

func (s *pageStub) PublishPage(_ context.Context, actor integration.Actor, connectionID string, page thunderdome.NewPage,
) (thunderdome.PublishedPage, error) {
	s.actor, s.conn, s.page = actor, connectionID, page
	return thunderdome.PublishedPage{ID: "7", Title: page.Title, URL: "https://wiki/7"}, s.err
}

type pageRetroStub struct {
	RetroDataSvc
	retro *thunderdome.Retro
	err   error
}

func (s *pageRetroStub) RetroGetByID(string, string) (*thunderdome.Retro, error) {
	return s.retro, s.err
}

func completedRetro() *thunderdome.Retro {
	return &thunderdome.Retro{
		ID: childID, Phase: "completed", Facilitators: []string{ownerUserID},
		Template: thunderdome.RetroTemplate{Format: &thunderdome.RetroTemplateFormat{Columns: []thunderdome.RetroTemplateFormatColumn{
			{Name: "worked", Label: "Went well"}, {Name: "improve", Label: "Needs work"},
		}}},
		Items: []*thunderdome.RetroItem{
			{Type: "improve", Content: "Flaky CI", Tags: []string{"infra"}},
			{Type: "worked", Content: "Demo"},
		},
		ActionItems: []*thunderdome.RetroAction{
			{Content: "Fix CI", Completed: true, Assignees: []*thunderdome.User{{Name: "Ana"}}},
		},
	}
}

func publishRetroPage(pages *pageStub, retro *pageRetroStub, userID string, userType string, body string,
) *httptest.ResponseRecorder {
	validate = validator.New()
	s := &Service{IntegrationSvc: pages, RetroDataSvc: retro, Logger: otelzap.New(zap.NewNop())}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.SetPathValue("retroId", childID)
	ctx := context.WithValue(req.Context(), web.ContextKeyUserID, userID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, userType)
	res := httptest.NewRecorder()
	s.handlePublishRetroPage()(res, req.WithContext(ctx))

	return res
}

func TestHandlePublishRetroPage(t *testing.T) {
	body := `{"connectionId":"` + childID + `","spaceKey":"ENG","parentId":"11","title":"Sprint 4","actionItemsLabel":"Action Items"}`

	t.Run("a facilitator publishes the retro as it is stored", func(t *testing.T) {
		pages := &pageStub{}
		res := publishRetroPage(pages, &pageRetroStub{retro: completedRetro()}, ownerUserID, thunderdome.RegisteredUserType, body)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Contains(t, res.Body.String(), "https://wiki/7")
		assert.Equal(t, childID, pages.conn)
		assert.Equal(t, ownerUserID, pages.actor.UserID)
		assert.Equal(t, "ENG", pages.page.SpaceKey)
		assert.Equal(t, "11", pages.page.ParentID)

		done := true
		assert.Equal(t, []thunderdome.PageSection{
			{Heading: "Went well", Items: []thunderdome.PageItem{{Text: "Demo"}}},
			{Heading: "Needs work", Items: []thunderdome.PageItem{{Text: "Flaky CI", Tags: []string{"infra"}}}},
			{Heading: "Action Items", Items: []thunderdome.PageItem{{Text: "Fix CI", Done: &done, Assignees: []string{"Ana"}}}},
		}, pages.page.Sections)
	})

	t.Run("someone who isn't a facilitator is refused", func(t *testing.T) {
		pages := &pageStub{}
		res := publishRetroPage(pages, &pageRetroStub{retro: completedRetro()}, "someone-else", thunderdome.RegisteredUserType, body)

		assert.Equal(t, http.StatusForbidden, res.Code)
		assert.Contains(t, res.Body.String(), "REQUIRES_FACILITATOR")
		assert.Empty(t, pages.conn)
	})

	t.Run("an admin may publish", func(t *testing.T) {
		pages := &pageStub{}
		res := publishRetroPage(pages, &pageRetroStub{retro: completedRetro()}, "an-admin", thunderdome.AdminUserType, body)

		assert.Equal(t, http.StatusOK, res.Code)
		assert.True(t, pages.actor.IsAdmin)
	})

	t.Run("a retro that isn't completed isn't published", func(t *testing.T) {
		retro := completedRetro()
		retro.Phase = "action"
		pages := &pageStub{}
		res := publishRetroPage(pages, &pageRetroStub{retro: retro}, ownerUserID, thunderdome.RegisteredUserType, body)

		assert.Equal(t, http.StatusBadRequest, res.Code)
		assert.Contains(t, res.Body.String(), "RETRO_NOT_COMPLETED")
		assert.Empty(t, pages.conn)
	})

	t.Run("a missing retro is not found", func(t *testing.T) {
		res := publishRetroPage(&pageStub{}, &pageRetroStub{err: assert.AnError}, ownerUserID, thunderdome.RegisteredUserType, body)

		assert.Equal(t, http.StatusNotFound, res.Code)
	})

	t.Run("the wiki's refusals reach the person", func(t *testing.T) {
		pages := &pageStub{err: &thunderdome.WriteRefusedError{Message: "A page with this title already exists"}}
		res := publishRetroPage(pages, &pageRetroStub{retro: completedRetro()}, ownerUserID, thunderdome.RegisteredUserType, body)

		assert.Equal(t, http.StatusBadRequest, res.Code)
		assert.Contains(t, res.Body.String(), "A page with this title already exists")
	})

	t.Run("a page that may exist is said to be unknown", func(t *testing.T) {
		pages := &pageStub{err: thunderdome.ErrPageOutcomeUnknown}
		res := publishRetroPage(pages, &pageRetroStub{retro: completedRetro()}, ownerUserID, thunderdome.RegisteredUserType, body)

		assert.Equal(t, http.StatusBadRequest, res.Code)
		assert.Contains(t, res.Body.String(), "PAGE_OUTCOME_UNKNOWN")
	})

	t.Run("a body without what is needed is refused", func(t *testing.T) {
		res := publishRetroPage(&pageStub{}, &pageRetroStub{retro: completedRetro()}, ownerUserID, thunderdome.RegisteredUserType,
			`{"connectionId":"`+childID+`","spaceKey":"","title":"T","actionItemsLabel":"A"}`)

		assert.Equal(t, http.StatusBadRequest, res.Code)
	})
}
