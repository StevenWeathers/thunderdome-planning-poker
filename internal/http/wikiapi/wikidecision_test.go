package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiDecisionStub struct {
	WikiDataSvc
	calls []string
	err   error
	input thunderdome.WikiDecisionInput
	query thunderdome.WikiDecisionQuery
}

func (s *wikiDecisionStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiDecisionStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiDecisionStub) SetDecision(_ context.Context, _ string, _ string, input thunderdome.WikiDecisionInput) error {
	s.calls, s.input = append(s.calls, "set"), input
	return s.err
}

func (s *wikiDecisionStub) GetDecision(context.Context, string, string) (*thunderdome.WikiDecision, error) {
	return &thunderdome.WikiDecision{Number: 3, Status: s.input.Status}, nil
}

func (s *wikiDecisionStub) RemoveDecision(context.Context, string, string) error {
	s.calls = append(s.calls, "remove")
	return s.err
}

func (s *wikiDecisionStub) DecisionLog(_ context.Context, _ string, query thunderdome.WikiDecisionQuery,
) ([]*thunderdome.WikiDecisionRow, error) {
	s.query = query
	return []*thunderdome.WikiDecisionRow{{PageID: "p1", Number: 1, Title: "Use Postgres", Status: "accepted"}}, s.err
}

func TestWikiDecisionHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	serve := func(stub *wikiDecisionStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		rec := serveProject(handler(wikiServiceWith(stub)), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	set := func(s *Service) http.HandlerFunc { return s.handleWikiDecisionSet("projectId") }
	remove := func(s *Service) http.HandlerFunc { return s.handleWikiDecisionRemove("projectId") }
	log := func(s *Service) http.HandlerFunc { return s.handleGetWikiDecisions("projectId") }

	t.Run("editors make a page a record and viewers can't", func(t *testing.T) {
		stub := &wikiDecisionStub{}
		code, _ := serve(stub, set, http.MethodPut, `{"status":"accepted"}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		assert.Empty(t, stub.calls)

		code, body := serve(stub, set, http.MethodPut, `{"status":"accepted","decidedOn":"2026-12-01","supersedesId":"`+testPageID+`"}`,
			"MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"number":3`)
		assert.Equal(t, thunderdome.WikiDecisionInput{Status: "accepted", DecidedOn: "2026-12-01", SupersedesID: testPageID},
			stub.input)
	})

	t.Run("a replaced record that isn't an ID is refused", func(t *testing.T) {
		stub := &wikiDecisionStub{}
		code, _ := serve(stub, set, http.MethodPut, `{"supersedesId":"not-an-id"}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Empty(t, stub.calls)
	})

	t.Run("the service's errors are told", func(t *testing.T) {
		code, _ := serve(&wikiDecisionStub{err: thunderdome.ErrWikiDecisionInvalid}, set, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusBadRequest, code)
		code, body := serve(&wikiDecisionStub{err: thunderdome.ErrWikiDecisionNeedsApproval}, set, http.MethodPut,
			`{"status":"accepted"}`, "MEMBER")
		assert.Equal(t, http.StatusConflict, code)
		assert.Contains(t, body, "WIKI_DECISION_NEEDS_APPROVAL")
		code, _ = serve(&wikiDecisionStub{err: thunderdome.ErrWikiPageNotFound}, set, http.MethodPut, `{}`, "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("a record is removed by editors", func(t *testing.T) {
		stub := &wikiDecisionStub{}
		code, _ := serve(stub, remove, http.MethodDelete, "", "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, remove, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"remove"}, stub.calls)
	})

	t.Run("the log is read by viewers with its filters", func(t *testing.T) {
		stub := &wikiDecisionStub{}
		rec := serveProject(log(wikiServiceWith(stub)), http.MethodGet, "", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"title":"Use Postgres"`)
		code, _ := serve(&wikiDecisionStub{err: thunderdome.ErrWikiDecisionInvalid}, log, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusBadRequest, code)
	})
}
