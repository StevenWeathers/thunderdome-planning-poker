package wikiapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type subscribedStub struct {
	access.Subscriptions
	subscribed bool
}

func (s subscribedStub) ProjectIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

type wikiRestrictionStub struct {
	wikiStub
	restriction *thunderdome.WikiRestriction
	set         []thunderdome.WikiRestrictionInput
	setAdmin    bool
	setUser     string
	viewer      thunderdome.WikiViewer
	viewerKnown bool
}

func (s *wikiRestrictionStub) GetPage(ctx context.Context, _ string, _ string) (*thunderdome.WikiPage, error) {
	s.viewer, s.viewerKnown = thunderdome.WikiViewerFrom(ctx)
	return &thunderdome.WikiPage{BodyHTML: "<p>saved</p>"}, s.err
}

func (s *wikiRestrictionStub) CreatePageShare(context.Context, string, string, bool) (string, error) {
	return "token", s.err
}

func (s *wikiRestrictionStub) GetPageRestriction(context.Context, string, string) (*thunderdome.WikiRestriction, error) {
	return s.restriction, s.err
}

func (s *wikiRestrictionStub) SetPageRestriction(_ context.Context, _ string, _ string, userID string, admin bool,
	input thunderdome.WikiRestrictionInput,
) error {
	s.set = append(s.set, input)
	s.setAdmin, s.setUser = admin, userID
	return s.err
}

func TestWikiPageRestriction(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	person := "7b1f6a77-9e5b-4c5e-8d2d-6a0e4f7b2c11"

	t.Run("gets who a page is restricted to", func(t *testing.T) {
		stub := &wikiRestrictionStub{restriction: &thunderdome.WikiRestriction{
			ReadRestricted: true, People: []*thunderdome.WikiRestrictionPerson{{UserID: person, Name: "Bob"}},
		}}
		rec := serveProject(restrictionService(stub).handleGetWikiRestriction("projectId"),
			http.MethodGet, "", "", "MEMBER", path)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"readRestricted":true`)
		assert.Contains(t, rec.Body.String(), `"name":"Bob"`)
	})

	t.Run("a page that can't be read is not found", func(t *testing.T) {
		stub := &wikiRestrictionStub{}
		stub.err = thunderdome.ErrWikiPageNotFound
		rec := serveProject(restrictionService(stub).handleGetWikiRestriction("projectId"),
			http.MethodGet, "", "", "MEMBER", path)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	tests := []struct {
		name       string
		body       string
		role       string
		userType   string
		subscribed bool
		err        error
		code       int
		saved      bool
		admin      bool
	}{
		{name: "an admin of the owner restricts", body: `{"readRestricted":true,"people":[{"userId":"` + person + `","canEdit":true}]}`,
			role: "ADMIN", subscribed: true, code: http.StatusOK, saved: true, admin: true},
		{name: "a member who may change the page asks, which the data service decides on",
			body: `{"editRestricted":true,"people":[]}`, role: "MEMBER", subscribed: true, code: http.StatusOK, saved: true},
		{name: "a viewer can't", body: `{"readRestricted":true,"people":[]}`, role: "VIEWER", subscribed: true,
			code: http.StatusForbidden},
		{name: "restricting needs a subscription", body: `{"readRestricted":true,"people":[]}`, role: "ADMIN",
			code: http.StatusForbidden},
		{name: "a global admin needs none", body: `{"readRestricted":true,"people":[]}`, role: "MEMBER",
			userType: thunderdome.AdminUserType, code: http.StatusOK, saved: true, admin: true},
		{name: "lifting a restriction needs none", body: `{"people":[]}`, role: "ADMIN", code: http.StatusOK, saved: true,
			admin: true},
		{name: "someone twice", body: `{"readRestricted":true,"people":[{"userId":"` + person + `"},{"userId":"` + person + `"}]}`,
			role: "ADMIN", subscribed: true, code: http.StatusBadRequest},
		{name: "not a person", body: `{"readRestricted":true,"people":[{"userId":"nobody"}]}`, role: "ADMIN",
			subscribed: true, code: http.StatusBadRequest},
		{name: "someone who can't read the wiki", body: `{"readRestricted":true,"people":[]}`, role: "ADMIN",
			subscribed: true, err: thunderdome.ErrWikiRestrictionInvalid, code: http.StatusBadRequest, saved: true,
			admin: true},
		{name: "neither an admin nor the owner", body: `{"readRestricted":true,"people":[]}`, role: "MEMBER",
			subscribed: true, err: thunderdome.ErrWikiPageForbidden, code: http.StatusForbidden, saved: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiRestrictionStub{restriction: &thunderdome.WikiRestriction{People: []*thunderdome.WikiRestrictionPerson{}}}
			stub.err = tt.err
			s := restrictionService(stub)
			s.Config.SubscriptionsEnabled = true
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.Guard.Subscriptions = subscribedStub{subscribed: tt.subscribed}

			rec := serveProject(s.handleWikiRestrictionSet("projectId"), http.MethodPut, tt.body, tt.userType, tt.role, path)

			assert.Equal(t, tt.code, rec.Code, rec.Body.String())
			assert.Equal(t, tt.saved, len(stub.set) == 1, "whether the data service was asked")
			if tt.saved {
				assert.Equal(t, tt.admin, stub.setAdmin)
				assert.Equal(t, testUserID, stub.setUser)
			}
		})
	}
}

// the page's reader is the viewer of everything the data service gives for the request, which is what holds back the
// pages that aren't theirs to open
func TestWikiRequestsAreMadeAsTheirViewer(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	tests := []struct {
		name     string
		userType string
		role     string
		viewer   thunderdome.WikiViewer
	}{
		{"a member", "", "MEMBER", thunderdome.WikiViewer{UserID: testUserID}},
		{"an admin of the owner", "", "ADMIN", thunderdome.WikiViewer{UserID: testUserID, Admin: true}},
		{"a viewer", "", "VIEWER", thunderdome.WikiViewer{UserID: testUserID}},
		{"a global admin, who is held to nothing", thunderdome.AdminUserType, "", thunderdome.WikiViewer{Admin: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiRestrictionStub{}
			rec := serveProject(restrictionService(stub).handleGetWikiPage("projectId"),
				http.MethodGet, "", tt.userType, tt.role, path)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.True(t, stub.viewerKnown)
			assert.Equal(t, tt.viewer, stub.viewer)
		})
	}
}

func TestWikiRestrictionErrors(t *testing.T) {
	path := map[string]string{"projectId": testProjectID, "pageId": testPageID}
	for _, tt := range []struct {
		err  error
		code int
	}{
		{thunderdome.ErrWikiPageRestricted, http.StatusConflict},
		{thunderdome.ErrWikiRestrictionInvalid, http.StatusBadRequest},
	} {
		t.Run(tt.err.Error(), func(t *testing.T) {
			stub := &wikiRestrictionStub{}
			stub.err = tt.err
			s := restrictionService(stub)
			rec := serveProject(s.handleWikiShareCreate("projectId"), http.MethodPost, "",
				thunderdome.AdminUserType, "", path)

			assert.Equal(t, tt.code, rec.Code, strings.TrimSpace(rec.Body.String()))
		})
	}
}

func restrictionService(stub *wikiRestrictionStub) *Service {
	stub.wikiID = "w1"
	s := wikiService(&stub.wikiStub)
	s.WikiDataSvc = stub

	return s
}
