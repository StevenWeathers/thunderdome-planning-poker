package wikiapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiTemplateStub struct {
	WikiDataSvc
	created string
	updated thunderdome.WikiPageInput
	renamed string
	failure error
}

func (s *wikiTemplateStub) EnsureWiki(context.Context, thunderdome.WikiScope) (string, error) {
	return "wiki", nil
}

func (s *wikiTemplateStub) CreateTemplate(_ context.Context, _ string, pageID string, name string) (string, error) {
	s.created = pageID + " " + name
	return "template", nil
}

type teamSubscriptionStub struct {
	TeamDataSvc
	subscribed bool
}

func (s teamSubscriptionStub) TeamIsSubscribed(context.Context, string) (bool, error) {
	return s.subscribed, nil
}

func TestWikiTemplateCreate(t *testing.T) {
	path := map[string]string{"teamId": testEntityID}
	body := `{"pageId":"` + testPageID + `","name":" Retro notes "}`
	tests := []struct {
		name       string
		body       string
		subscribed bool
		wantStatus int
		wantSaved  string
	}{
		{"saves a page as one", body, true, http.StatusOK, testPageID + " Retro notes"},
		{"needs a subscription", body, false, http.StatusForbidden, ""},
		{"needs a name", `{"pageId":"` + testPageID + `","name":" "}`, true, http.StatusBadRequest, ""},
		{"needs a page", `{"name":"Retro"}`, true, http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiTemplateStub{}
			s := wikiService(&wikiStub{})
			s.Config.SubscriptionsEnabled = true
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.WikiDataSvc = stub
			s.TeamDataSvc = teamSubscriptionStub{subscribed: tt.subscribed}

			rec := serveProject(s.handleWikiTemplateCreate("teamId"), http.MethodPost, tt.body, "REGISTERED", "", path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantSaved, stub.created)
		})
	}
}

func (s *wikiTemplateStub) UpdateTemplate(_ context.Context, _ string, templateID string, name string,
	input thunderdome.WikiPageInput,
) error {
	s.renamed = templateID + " " + name
	s.updated = input

	return s.failure
}

func TestWikiTemplateUpdate(t *testing.T) {
	path := map[string]string{"teamId": testEntityID, "templateId": testPageID}
	tests := []struct {
		name       string
		body       string
		subscribed bool
		failure    error
		wantStatus int
		wantSaved  string
		wantInput  thunderdome.WikiPageInput
	}{
		{"saves a rich text body under a trimmed name", `{"name":" Retro notes ","bodyHtml":"<p>hi</p>"}`, true, nil,
			http.StatusOK, testPageID + " Retro notes",
			thunderdome.WikiPageInput{Title: "Retro notes", Format: "rich", BodyHTML: "<p>hi</p>"}},
		{"saves a Markdown body, which replaces the other", `{"name":"Notes","format":"markdown","markdown":"# hi","bodyHtml":"<p>x</p>"}`,
			true, nil, http.StatusOK, testPageID + " Notes",
			thunderdome.WikiPageInput{Title: "Notes", Format: "markdown", Markdown: "# hi"}},
		{"needs a subscription", `{"name":"Notes"}`, false, nil, http.StatusForbidden, "", thunderdome.WikiPageInput{}},
		{"needs a name", `{"name":" "}`, true, nil, http.StatusBadRequest, "", thunderdome.WikiPageInput{}},
		{"knows no other format", `{"name":"Notes","format":"wikitext"}`, true, nil, http.StatusBadRequest, "",
			thunderdome.WikiPageInput{}},
		{"can't take a name that is taken", `{"name":"Notes"}`, true, thunderdome.ErrWikiTemplateNameTaken,
			http.StatusConflict, testPageID + " Notes", thunderdome.WikiPageInput{Title: "Notes", Format: "rich"}},
		{"can't change one that isn't there", `{"name":"Notes"}`, true, thunderdome.ErrWikiTemplateNotFound,
			http.StatusNotFound, testPageID + " Notes", thunderdome.WikiPageInput{Title: "Notes", Format: "rich"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &wikiTemplateStub{failure: tt.failure}
			s := wikiService(&wikiStub{})
			s.Config.SubscriptionsEnabled = true
			s.Guard.Options.SubscriptionsEnabled = s.Config.SubscriptionsEnabled
			s.WikiDataSvc = stub
			s.TeamDataSvc = teamSubscriptionStub{subscribed: tt.subscribed}

			rec := serveProject(s.handleWikiTemplateUpdate("teamId"), http.MethodPut, tt.body, "REGISTERED", "", path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantSaved, stub.renamed)
			assert.Equal(t, tt.wantInput, stub.updated)
		})
	}
}
