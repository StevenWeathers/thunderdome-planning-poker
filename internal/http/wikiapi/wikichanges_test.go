package wikiapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiChangesStub struct {
	wikiStub
	filter  thunderdome.WikiChangeFilter
	deleted bool
}

func (s *wikiChangesStub) ListChanges(_ context.Context, _ string, filter thunderdome.WikiChangeFilter,
) ([]*thunderdome.WikiChange, int, error) {
	s.filter = filter
	return []*thunderdome.WikiChange{{ID: testPageID, Title: "Plan", Kind: thunderdome.WikiChangeEdited}}, 41, nil
}

func (s *wikiChangesStub) ChangeAuthors(_ context.Context, _ string, deleted bool,
) ([]*thunderdome.WikiChangeAuthor, error) {
	s.deleted = deleted
	return []*thunderdome.WikiChangeAuthor{{ID: testUserID, Name: "Ada"}}, nil
}

func TestWikiChanges(t *testing.T) {
	serve := func(stub *wikiChangesStub, role string, query string) *httptest.ResponseRecorder {
		s := wikiService(&stub.wikiStub)
		s.WikiDataSvc = stub
		h := s.handleGetWikiChanges("projectId")
		return serveProject(func(w http.ResponseWriter, r *http.Request) {
			r.URL.RawQuery = query
			h(w, r)
		}, http.MethodGet, "", "REGISTERED", role, map[string]string{"projectId": testProjectID})
	}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	stub := &wikiChangesStub{wikiStub: wikiStub{wikiID: "w1"}}
	rec := serve(stub, "MEMBER",
		"userId="+testUserID+"&from=2026-01-01T00:00:00Z&to=2026-02-01T00:00:00Z&limit=500&offset=20")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, thunderdome.WikiChangeFilter{
		UserID: testUserID, From: &from, To: &to, Deleted: true, Limit: thunderdome.WikiChangesMax, Offset: 20,
	}, stub.filter)
	assert.Contains(t, rec.Body.String(), `"count":41`)

	// viewers aren't told of deleted pages
	rec = serve(stub, thunderdome.EntityViewerUserType, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.False(t, stub.filter.Deleted)

	for query, code := range map[string]string{"userId=me": "INVALID_USER_ID", "from=yesterday": "INVALID_DATE",
		"to=2026-01-01": "INVALID_DATE"} {
		rec = serve(stub, "MEMBER", query)
		assert.Equal(t, http.StatusBadRequest, rec.Code, query)
		assert.Contains(t, rec.Body.String(), code, query)
	}

	// a wiki nothing has been written in has no changes
	rec = serve(&wikiChangesStub{}, "MEMBER", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"data":[]`)

	for role, deleted := range map[string]bool{"MEMBER": true, thunderdome.EntityViewerUserType: false} {
		s := wikiService(&stub.wikiStub)
		s.WikiDataSvc = stub
		rec = serveProject(s.handleGetWikiChangeAuthors("projectId"), http.MethodGet, "", "REGISTERED", role,
			map[string]string{"projectId": testProjectID})
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, deleted, stub.deleted, role)
	}
}
