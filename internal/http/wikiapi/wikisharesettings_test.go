package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiShareSettingsStub struct {
	WikiDataSvc
	saved   []thunderdome.WikiShareSettings
	viewers []thunderdome.WikiViewer
	err     error
}

func (s *wikiShareSettingsStub) WikiID(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiShareSettingsStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiShareSettingsStub) GetShareSettings(context.Context, string) (*thunderdome.WikiShareSettings, error) {
	return &thunderdome.WikiShareSettings{AdminOnly: true}, nil
}

func (s *wikiShareSettingsStub) SetShareSettings(_ context.Context, _ string, settings thunderdome.WikiShareSettings) error {
	s.saved = append(s.saved, settings)
	return nil
}

func (s *wikiShareSettingsStub) SetPageOwner(ctx context.Context, _ string, _ string, _ string) error {
	viewer, _ := thunderdome.WikiViewerFrom(ctx)
	s.viewers = append(s.viewers, viewer)
	return s.err
}

func (s *wikiShareSettingsStub) MovePage(context.Context, string, string, string, *string, int) error {
	return s.err
}

func TestWikiShareSettings(t *testing.T) {
	stub := &wikiShareSettingsStub{}
	s := wikiServiceWith(stub)
	path := map[string]string{"projectId": testProjectID}

	rec := serveProject(s.handleGetWikiShareSettings("projectId"), http.MethodGet, "", "", "MEMBER", path)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"adminOnly":true`)

	rec = serveProject(s.handleWikiShareSettingsUpdate("projectId"), http.MethodPut, `{"adminOnly":true}`, "", "ADMIN", path)
	assert.Equal(t, http.StatusOK, rec.Code)
	rec = serveProject(s.handleWikiShareSettingsUpdate("projectId"), http.MethodPut, `{"adminOnly":`, "", "ADMIN", path)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, []thunderdome.WikiShareSettings{{AdminOnly: true}}, stub.saved)
}

func TestWikiHardeningFailures(t *testing.T) {
	stub := &wikiShareSettingsStub{}
	s := wikiServiceWith(stub)
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	owner := `{"ownerId":"` + testUserID + `"}`

	t.Run("the data service is told who asks and whether they are an admin", func(t *testing.T) {
		rec := serveProject(s.handleWikiPageOwner("projectId"), http.MethodPut, owner, "", "MEMBER", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		rec = serveProject(s.handleWikiPageOwner("projectId"), http.MethodPut, owner, "", "ADMIN", path)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, []thunderdome.WikiViewer{{UserID: testUserID}, {UserID: testUserID, Admin: true}}, stub.viewers)
	})

	t.Run("one who isn't the owner is refused", func(t *testing.T) {
		stub.err = thunderdome.ErrWikiPageForbidden
		rec := serveProject(s.handleWikiPageOwner("projectId"), http.MethodPut, owner, "", "MEMBER", path)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, rec.Body.String(), "WIKI_PAGE_FORBIDDEN")
	})

	t.Run("a page isn't put under a public link by one who isn't an admin", func(t *testing.T) {
		stub.err = thunderdome.ErrWikiSharedAdminOnly
		rec := serveProject(s.handleWikiPageMove("projectId"), http.MethodPut, `{"position":0}`, "", "MEMBER", path)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, rec.Body.String(), "WIKI_SHARED_ADMIN_ONLY")
	})

	t.Run("an owner approving their own page is refused", func(t *testing.T) {
		rec := serveProject(func(w http.ResponseWriter, r *http.Request) {
			s.wikiFailure(w, r, "decide", thunderdome.ErrWikiApprovalOwnPage)
		}, http.MethodPost, "", "", "MEMBER", path)
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Contains(t, rec.Body.String(), "WIKI_APPROVAL_OWN_PAGE")
	})
}
