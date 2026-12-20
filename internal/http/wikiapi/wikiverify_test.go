package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiVerifyStub struct {
	WikiDataSvc
	calls    []string
	err      error
	days     int
	settings thunderdome.WikiVerifySettings
	status   string
}

func (s *wikiVerifyStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiVerifyStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiVerifyStub) SetPageVerification(_ context.Context, _ string, _ string, _ string, days int) error {
	s.calls, s.days = append(s.calls, "verify"), days
	return s.err
}

func (s *wikiVerifyStub) ClearPageVerification(context.Context, string, string) error {
	s.calls = append(s.calls, "clear")
	return s.err
}

func (s *wikiVerifyStub) GetVerifySettings(context.Context, string) (*thunderdome.WikiVerifySettings, error) {
	chars := 50
	return &thunderdome.WikiVerifySettings{ClearChars: &chars, RequiresApproval: true}, s.err
}

func (s *wikiVerifyStub) SetVerifySettings(_ context.Context, _ string, settings thunderdome.WikiVerifySettings) error {
	s.calls, s.settings = append(s.calls, "settings"), settings
	return s.err
}

func (s *wikiVerifyStub) VerifyReport(_ context.Context, _ string, status string, _ string,
) ([]*thunderdome.WikiVerifyReportRow, error) {
	s.status = status
	return []*thunderdome.WikiVerifyReportRow{{ID: "p1", Title: "Runbook", Status: "expired"}}, s.err
}

func TestWikiVerifyHandlers(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	serve := func(stub *wikiVerifyStub, handler func(*Service) http.HandlerFunc, method, body, role string) (int, string) {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		rec := serveProject(handler(s), method, body, "REGISTERED", role, path)
		return rec.Code, rec.Body.String()
	}
	verify := func(s *Service) http.HandlerFunc { return s.handleWikiPageVerify("projectId") }
	clear := func(s *Service) http.HandlerFunc { return s.handleWikiPageUnverify("projectId") }
	settings := func(s *Service) http.HandlerFunc { return s.handleWikiVerifySettingsUpdate("projectId") }
	report := func(s *Service) http.HandlerFunc { return s.handleGetWikiVerifyReport("projectId") }

	t.Run("a page is verified by editors for a number of days, or without an end", func(t *testing.T) {
		stub := &wikiVerifyStub{}
		code, _ := serve(stub, verify, http.MethodPut, `{"days":30}`, "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		for _, bad := range []string{`{"days":-1}`, `{"days":3651}`, `{"days":"soon"}`} {
			code, _ = serve(stub, verify, http.MethodPut, bad, "MEMBER")
			assert.Equal(t, http.StatusBadRequest, code, bad)
		}
		assert.Empty(t, stub.calls)
		code, _ = serve(stub, verify, http.MethodPut, `{"days":90}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, 90, stub.days)
		code, _ = serve(stub, verify, http.MethodPut, `{"days":0}`, "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Zero(t, stub.days)
	})

	t.Run("a page that needs sign off is refused as a conflict", func(t *testing.T) {
		code, body := serve(&wikiVerifyStub{err: thunderdome.ErrWikiVerifyNeedsApproval}, verify, http.MethodPut,
			`{"days":30}`, "MEMBER")
		assert.Equal(t, http.StatusConflict, code)
		assert.Contains(t, body, "WIKI_VERIFY_NEEDS_APPROVAL")
		code, _ = serve(&wikiVerifyStub{err: thunderdome.ErrWikiPageNotFound}, verify, http.MethodPut, `{"days":30}`, "MEMBER")
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("a verification is cleared by editors", func(t *testing.T) {
		stub := &wikiVerifyStub{}
		code, _ := serve(stub, clear, http.MethodDelete, "", "VIEWER")
		assert.Equal(t, http.StatusForbidden, code)
		code, _ = serve(stub, clear, http.MethodDelete, "", "MEMBER")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, []string{"clear"}, stub.calls)
	})

	t.Run("settings are read by anyone who reads the wiki and checked when set", func(t *testing.T) {
		code, body := serve(&wikiVerifyStub{}, func(s *Service) http.HandlerFunc { return s.handleGetWikiVerifySettings("projectId") },
			http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusOK, code)
		assert.Contains(t, body, `"clearChars":50`)
		assert.Contains(t, body, `"requiresApproval":true`)

		stub := &wikiVerifyStub{}
		code, _ = serve(stub, settings, http.MethodPut, `{"clearChars":10001}`, "ADMIN")
		assert.Equal(t, http.StatusBadRequest, code)
		code, _ = serve(stub, settings, http.MethodPut, `{"clearChars":200,"requiresApproval":true}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		assert.Equal(t, 200, *stub.settings.ClearChars)
		assert.True(t, stub.settings.RequiresApproval)
		code, _ = serve(stub, settings, http.MethodPut, `{"clearChars":null}`, "ADMIN")
		assert.Equal(t, http.StatusOK, code)
		assert.Nil(t, stub.settings.ClearChars, "null is no limit")
		code, _ = serve(&wikiVerifyStub{err: thunderdome.ErrWikiVerifyInvalid}, settings, http.MethodPut, `{}`, "ADMIN")
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("the report passes the filter and tells a bad one", func(t *testing.T) {
		stub := &wikiVerifyStub{}
		rec := serveProject(report(wikiServiceWith(stub)), http.MethodGet, "", "REGISTERED", "VIEWER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"title":"Runbook"`)
		code, _ := serve(&wikiVerifyStub{err: thunderdome.ErrWikiVerifyInvalid}, report, http.MethodGet, "", "VIEWER")
		assert.Equal(t, http.StatusBadRequest, code)
	})
}

func wikiServiceWith(stub WikiDataSvc) *Service {
	s := wikiService(&wikiStub{})
	s.WikiDataSvc = stub
	return s
}
