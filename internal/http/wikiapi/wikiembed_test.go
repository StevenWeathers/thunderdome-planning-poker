package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiEmbedStub struct {
	WikiDataSvc
	wikiID  string
	err     error
	wiki    string
	viewer  string
	queried thunderdome.WikiEmbedQuery
}

func (s *wikiEmbedStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return s.wikiID, nil
}

func (s *wikiEmbedStub) EmbeddedItems(_ context.Context, wikiID string, viewerID string, query thunderdome.WikiEmbedQuery,
) ([]*thunderdome.WikiEmbeddedItem, error) {
	s.wiki, s.viewer, s.queried = wikiID, viewerID, query
	return []*thunderdome.WikiEmbeddedItem{{Key: "TD-1", Title: "Plan", Assignees: []string{}}}, s.err
}

func TestWikiItemsHandler(t *testing.T) {
	path := map[string]string{"projectId": testProjectID}
	serve := func(stub *wikiEmbedStub, target, role string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, target, nil)
		for name, value := range path {
			req.SetPathValue(name, value)
		}
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, role)
		rec := httptest.NewRecorder()
		s.handleGetWikiItems("projectId")(rec, req.WithContext(ctx))
		return rec.Code, rec.Body.String()
	}

	t.Run("the table's items are read by anyone who reads the wiki, as asked", func(t *testing.T) {
		stub := &wikiEmbedStub{wikiID: "wiki"}
		code, body := serve(stub, "/items?project=TD&status=open&type=Bug&sprint=current&release=1.0&assignee=me&label=ops&limit=5",
			"VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"key":"TD-1"`)
		assert.Equal(t, "wiki", stub.wiki)
		assert.Equal(t, testUserID, stub.viewer)
		assert.Equal(t, thunderdome.WikiEmbedQuery{
			Project: "TD", Status: "open", Type: "Bug", Sprint: "current", Release: "1.0", Assignee: "me", Label: "ops",
			UserID: testUserID, Limit: 5,
		}, stub.queried)
	})

	t.Run("a project that can't be used is not found, whatever the reason", func(t *testing.T) {
		code, body := serve(&wikiEmbedStub{wikiID: "wiki", err: thunderdome.ErrWikiEmbedProject}, "/items?project=XX", "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
		assert.Contains(t, body, "WIKI_EMBED_PROJECT_NOT_FOUND")
	})

	t.Run("a failure reads as an internal error", func(t *testing.T) {
		code, body := serve(&wikiEmbedStub{wikiID: "wiki", err: assert.AnError}, "/items?project=TD", "MEMBER")
		assert.Equal(t, http.StatusInternalServerError, code)
		assert.NotContains(t, body, assert.AnError.Error())
	})
}

type wikiOptionsStub struct {
	WikiDataSvc
	options *thunderdome.WikiEmbedOptions
	asked   string
}

func (s *wikiOptionsStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiOptionsStub) EmbedOptions(_ context.Context, _ string, _ string, key string,
) (*thunderdome.WikiEmbedOptions, error) {
	s.asked = key
	return s.options, nil
}

type lookupsStub struct {
	WorkItemDataSvc
	asked string
}

func (s *lookupsStub) GetProjectItemLookups(_ context.Context, projectID string) (*thunderdome.ItemLookups, error) {
	s.asked = projectID
	return &thunderdome.ItemLookups{
		Statuses: []*thunderdome.ItemLookup{
			{Name: "to_do", Key: "to-do", IsGlobal: true}, {Name: "Done"}, {Name: "TO_DO"},
		},
		Types: []*thunderdome.ItemLookup{{Name: "Bug"}},
	}, nil
}

func TestWikiItemOptionsHandler(t *testing.T) {
	serve := func(options *thunderdome.WikiEmbedOptions, target string) (*wikiOptionsStub, *lookupsStub, int, string) {
		stub, lookups := &wikiOptionsStub{options: options}, &lookupsStub{}
		s := wikiService(&wikiStub{})
		s.WikiDataSvc, s.WorkItemDataSvc = stub, lookups
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.SetPathValue("projectId", testProjectID)
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, "VIEWER")
		rec := httptest.NewRecorder()
		s.handleGetWikiItemOptions("projectId")(rec, req.WithContext(ctx))

		return stub, lookups, rec.Code, rec.Body.String()
	}

	t.Run("a project's statuses and types are the names its lookups have, each once", func(t *testing.T) {
		stub, lookups, code, body := serve(&thunderdome.WikiEmbedOptions{
			Projects:  []*thunderdome.WikiEmbedProject{{Key: "TD", Name: "Tracker"}},
			ProjectID: "project-id", Sprints: []string{"Sprint 1"},
		}, "/items/options?project=TD")

		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, "TD", stub.asked)
		assert.Equal(t, "project-id", lookups.asked)
		assert.Contains(t, body, `"statuses":[{"name":"to_do","key":"to-do","isGlobal":true},{"name":"Done","key":"","isGlobal":false}]`)
		assert.Contains(t, body, `"types":[{"name":"Bug","key":"","isGlobal":false}]`)
		assert.Contains(t, body, `"sprints":["Sprint 1"]`)
		assert.Contains(t, body, `"key":"TD"`)
		assert.NotContains(t, body, "project-id", "the project's ID isn't sent")
	})

	t.Run("without a project, or one that can't be used, only the projects are listed", func(t *testing.T) {
		_, lookups, code, body := serve(&thunderdome.WikiEmbedOptions{
			Projects: []*thunderdome.WikiEmbedProject{{Key: "TD", Name: "Tracker"}}, Statuses: []*thunderdome.WikiEmbedLookup{},
		}, "/items/options")

		assert.Equal(t, http.StatusOK, code)
		assert.Empty(t, lookups.asked)
		assert.Contains(t, body, `"statuses":[]`)
	})
}

type wikiReportStub struct {
	WikiDataSvc
	err     error
	wiki    string
	queried thunderdome.WikiReportQuery
}

func (s *wikiReportStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiReportStub) ReportPages(_ context.Context, wikiID string, query thunderdome.WikiReportQuery,
) ([]*thunderdome.WikiReportRow, error) {
	s.wiki, s.queried = wikiID, query
	return []*thunderdome.WikiReportRow{{ID: "p1", Title: "Runbook", Labels: []string{"ops"}}}, s.err
}

func TestWikiReportHandler(t *testing.T) {
	serve := func(stub *wikiReportStub, target string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.SetPathValue("projectId", testProjectID)
		ctx := context.WithValue(req.Context(), web.ContextKeyUserID, testUserID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, "REGISTERED")
		ctx = context.WithValue(ctx, web.ContextKeyUserProjectRole, "VIEWER")
		rec := httptest.NewRecorder()
		s.handleGetWikiReport("projectId")(rec, req.WithContext(ctx))
		return rec.Code, rec.Body.String()
	}

	t.Run("anyone who reads the wiki gets the pages asked for", func(t *testing.T) {
		stub := &wikiReportStub{}
		code, body := serve(stub, "/report?label=ops&review=overdue&owner=me&limit=5")

		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"title":"Runbook"`)
		assert.Equal(t, "wiki", stub.wiki)
		assert.Equal(t, thunderdome.WikiReportQuery{
			Label: "ops", Review: "overdue", Owner: "me", UserID: testUserID, Limit: 5,
		}, stub.queried)
	})

	t.Run("a failure reads as an internal error", func(t *testing.T) {
		code, body := serve(&wikiReportStub{err: assert.AnError}, "/report")

		assert.Equal(t, http.StatusInternalServerError, code)
		assert.NotContains(t, body, assert.AnError.Error())
	})
}
