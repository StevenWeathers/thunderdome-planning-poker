package http

import (
	"context"
	"net/http"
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
