package wikiapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiCommentStub struct {
	WikiDataSvc
	calls     int
	moderator bool
	err       error
}

func (s *wikiCommentStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiCommentStub) AddComment(context.Context, string, string, string, string, string) error {
	s.calls++
	return s.err
}

func (s *wikiCommentStub) DeleteComment(_ context.Context, _ string, _ string, _ string, moderator bool) error {
	s.calls, s.moderator = s.calls+1, moderator
	return s.err
}

func TestWikiComments(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID, "commentId": testEntityID}
	serve := func(stub *wikiCommentStub, handler func(*Service) http.HandlerFunc, method, body, role string) int {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		return serveProject(handler(s), method, body, "REGISTERED", role, path).Code
	}
	create := func(s *Service) http.HandlerFunc { return s.handleWikiCommentCreate("projectId") }
	remove := func(s *Service) http.HandlerFunc { return s.handleWikiCommentDelete("projectId") }

	stub := &wikiCommentStub{}
	assert.Equal(t, http.StatusForbidden, serve(stub, create, http.MethodPost, `{"comment":"<p>x</p>"}`, "VIEWER"))
	assert.Equal(t, http.StatusBadRequest, serve(stub, create, http.MethodPost, `{}`, "MEMBER"))
	assert.Zero(t, stub.calls)
	assert.Equal(t, http.StatusOK, serve(stub, create, http.MethodPost, `{"comment":"<p>x</p>"}`, "MEMBER"))

	for role, moderator := range map[string]bool{"MEMBER": false, "ADMIN": true} {
		assert.Equal(t, http.StatusOK, serve(stub, remove, http.MethodDelete, "", role))
		assert.Equal(t, moderator, stub.moderator, role)
	}

	stub.err = thunderdome.ErrWikiCommentForbidden
	assert.Equal(t, http.StatusForbidden, serve(stub, remove, http.MethodDelete, "", "MEMBER"))
}

type wikiCommentThreadStub struct {
	wikiCommentStub
	anchor   *thunderdome.WikiCommentAnchor
	resolved []bool
}

func (s *wikiCommentThreadStub) AddAnchoredComment(_ context.Context, _ string, _ string, _ string, _ string,
	_ string, anchor *thunderdome.WikiCommentAnchor,
) error {
	s.calls, s.anchor = s.calls+1, anchor
	return s.err
}

func (s *wikiCommentThreadStub) ResolveComment(_ context.Context, _ string, _ string, _ string, resolved bool) error {
	s.calls, s.resolved = s.calls+1, append(s.resolved, resolved)
	return s.err
}

func TestWikiCommentThreads(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID, "commentId": testEntityID}
	serve := func(stub *wikiCommentThreadStub, handler func(*Service) http.HandlerFunc, body, role string) int {
		s := wikiService(&wikiStub{})
		s.WikiDataSvc = stub
		return serveProject(handler(s), http.MethodPut, body, "REGISTERED", role, path).Code
	}
	create := func(s *Service) http.HandlerFunc { return s.handleWikiCommentCreate("projectId") }
	resolve := func(s *Service) http.HandlerFunc { return s.handleWikiCommentResolve("projectId") }

	t.Run("a comment carries the text it is about", func(t *testing.T) {
		stub := &wikiCommentThreadStub{}
		assert.Equal(t, http.StatusOK, serve(stub, create,
			`{"comment":"<p>x</p>","anchor":{"quote":"the date","prefix":"move ","suffix":" to"}}`, "MEMBER"))
		assert.Equal(t, &thunderdome.WikiCommentAnchor{Quote: "the date", Prefix: "move ", Suffix: " to"}, stub.anchor)

		stub.anchor = &thunderdome.WikiCommentAnchor{}
		assert.Equal(t, http.StatusOK, serve(stub, create, `{"comment":"<p>x</p>"}`, "MEMBER"))
		assert.Nil(t, stub.anchor, "none given is none kept")
	})

	t.Run("an oversized anchor is refused", func(t *testing.T) {
		stub := &wikiCommentThreadStub{}
		body := `{"comment":"<p>x</p>","anchor":{"quote":"` + strings.Repeat("x", 501) + `"}}`
		assert.Equal(t, http.StatusBadRequest, serve(stub, create, body, "MEMBER"))
		assert.Zero(t, stub.calls)
	})

	t.Run("a thread is resolved and reopened by those who can write", func(t *testing.T) {
		stub := &wikiCommentThreadStub{}
		assert.Equal(t, http.StatusForbidden, serve(stub, resolve, `{"resolved":true}`, "VIEWER"))
		assert.Zero(t, stub.calls)
		assert.Equal(t, http.StatusOK, serve(stub, resolve, `{"resolved":true}`, "MEMBER"))
		assert.Equal(t, http.StatusOK, serve(stub, resolve, `{"resolved":false}`, "ADMIN"))
		assert.Equal(t, []bool{true, false}, stub.resolved)
	})

	t.Run("a comment that isn't there is not found", func(t *testing.T) {
		stub := &wikiCommentThreadStub{wikiCommentStub: wikiCommentStub{err: thunderdome.ErrWikiCommentNotFound}}
		assert.Equal(t, http.StatusNotFound, serve(stub, resolve, `{"resolved":true}`, "MEMBER"))
	})
}

func (s *wikiCommentStub) AddAnchoredComment(_ context.Context, _ string, _ string, _ string, _ string, _ string,
	_ *thunderdome.WikiCommentAnchor,
) error {
	s.calls++
	return s.err
}
