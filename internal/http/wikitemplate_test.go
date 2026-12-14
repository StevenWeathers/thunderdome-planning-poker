package http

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
			s.WikiDataSvc = stub
			s.TeamDataSvc = teamSubscriptionStub{subscribed: tt.subscribed}

			rec := serveProject(s.handleWikiTemplateCreate("teamId"), http.MethodPost, tt.body, "REGISTERED", "", path)

			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Equal(t, tt.wantSaved, stub.created)
		})
	}
}
