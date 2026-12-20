package wikiapi

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiRunbookStub struct {
	WikiDataSvc
	calls []string
	err   error
	input thunderdome.WikiRunbookInput
	query thunderdome.WikiRunbookQuery
}

func (s *wikiRunbookStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiRunbookStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiRunbookStub) SetRunbook(_ context.Context, _ string, _ string, _ string,
	input thunderdome.WikiRunbookInput,
) error {
	s.calls, s.input = append(s.calls, "set"), input
	return s.err
}

func (s *wikiRunbookStub) GetRunbook(context.Context, string, string) (*thunderdome.WikiRunbook, error) {
	return &thunderdome.WikiRunbook{Severity: s.input.Severity}, nil
}

func (s *wikiRunbookStub) RemoveRunbook(context.Context, string, string) error {
	s.calls = append(s.calls, "remove")
	return s.err
}

func (s *wikiRunbookStub) RunbookList(_ context.Context, _ string, query thunderdome.WikiRunbookQuery,
) ([]*thunderdome.WikiRunbookRow, error) {
	s.query = query
	return []*thunderdome.WikiRunbookRow{{PageID: "p1", Title: "Restart checkout", Severity: "sev1"}}, s.err
}

func (s *wikiRunbookStub) RunbookServices(context.Context, string) ([]thunderdome.WikiRunbookService, error) {
	return []thunderdome.WikiRunbookService{{ID: "s1", Name: "Checkout"}}, s.err
}

func TestWikiRunbookHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	serve := func(stub *wikiRunbookStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		rec := serveProject(handler(wikiServiceWith(stub)), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	set := func(s *Service) http.HandlerFunc { return s.handleWikiRunbookSet("projectId") }
	remove := func(s *Service) http.HandlerFunc { return s.handleWikiRunbookRemove("projectId") }
	list := func(s *Service) http.HandlerFunc { return s.handleGetWikiRunbooks("projectId") }
	services := func(s *Service) http.HandlerFunc { return s.handleGetWikiRunbookServices("projectId") }

	t.Run("editors make a page a runbook and viewers can't", func(t *testing.T) {
		stub := &wikiRunbookStub{}
		code, _ := serve(stub, set, http.MethodPut, `{"severity":"sev1"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, stub.calls)

		code, body := serve(stub, set, http.MethodPut,
			`{"severity":"sev2","lastTestedOn":"2026-12-01","serviceIds":["`+testPageID+`"]}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"severity":"sev2"`)
		assert.Equal(t, "sev2", stub.input.Severity)
		assert.Equal(t, "2026-12-01", stub.input.LastTestedOn)
		assert.Equal(t, []string{testPageID}, *stub.input.ServiceIDs)
	})

	t.Run("a service that isn't an ID is refused", func(t *testing.T) {
		stub := &wikiRunbookStub{}
		code, _ := serve(stub, set, http.MethodPut, `{"serviceIds":["not-an-id"]}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Empty(t, stub.calls)
	})

	t.Run("the service's errors are told", func(t *testing.T) {
		code, _ := serve(&wikiRunbookStub{err: thunderdome.ErrWikiRunbookInvalid}, set, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, body := serve(&wikiRunbookStub{err: thunderdome.ErrWikiRunbookLimitReached}, set, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusConflict, code)
		assert.Contains(t, body, "WIKI_RUNBOOK_LIMIT_REACHED")
		code, _ = serve(&wikiRunbookStub{err: thunderdome.ErrWikiPageNotFound}, set, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("a runbook is removed by editors", func(t *testing.T) {
		stub := &wikiRunbookStub{}
		code, _ := serve(stub, remove, http.MethodDelete, "", "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, remove, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"remove"}, stub.calls)
	})

	t.Run("the list is read by viewers with its filters", func(t *testing.T) {
		stub := &wikiRunbookStub{}
		query := url.Values{"service": {"none"}, "label": {"db"}, "severity": {"sev1"}, "untestedDays": {"90"}}
		rec := serveProjectQuery(list(wikiServiceWith(stub)), "?"+query.Encode(), "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"title":"Restart checkout"`)
		assert.Equal(t, thunderdome.WikiRunbookQuery{ServiceID: "none", Label: "db", Severity: "sev1", UntestedDays: 90},
			stub.query)

		code, _ := serve(&wikiRunbookStub{err: thunderdome.ErrWikiRunbookInvalid}, list, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("days that are not a number are refused", func(t *testing.T) {
		rec := serveProjectQuery(list(wikiServiceWith(&wikiRunbookStub{})), "?untestedDays=soon", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("the services a runbook can be for are read by viewers", func(t *testing.T) {
		code, body := serve(&wikiRunbookStub{}, services, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"name":"Checkout"`)
	})
}
