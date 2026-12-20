package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type acceptanceStub struct {
	WorkItemDataSvc
	err     error
	added   thunderdome.ItemAcceptanceCriterionInput
	patch   thunderdome.ItemAcceptanceCriterionPatch
	deleted string
}

func (s *acceptanceStub) ListItemAcceptanceCriteria(context.Context, string, string,
) ([]*thunderdome.ItemAcceptanceCriterion, error) {
	return []*thunderdome.ItemAcceptanceCriterion{{ID: "c1", Text: "works"}}, s.err
}

func (s *acceptanceStub) AddItemAcceptanceCriterion(_ context.Context, _ string, _ string, _ string,
	input thunderdome.ItemAcceptanceCriterionInput,
) (*thunderdome.ItemAcceptanceCriterion, error) {
	s.added = input
	return &thunderdome.ItemAcceptanceCriterion{ID: "c1"}, s.err
}

func (s *acceptanceStub) UpdateItemAcceptanceCriterion(_ context.Context, _ string, _ string, _ string, _ string,
	patch thunderdome.ItemAcceptanceCriterionPatch,
) (*thunderdome.ItemAcceptanceCriterion, error) {
	s.patch = patch
	return &thunderdome.ItemAcceptanceCriterion{ID: "c1"}, s.err
}

func (s *acceptanceStub) DeleteItemAcceptanceCriterion(_ context.Context, _ string, _ string, id string, _ string,
) error {
	s.deleted = id
	return s.err
}

func acceptanceHandler(member bool, stub *acceptanceStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  routeProjectStub{member: member},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

func acceptancePath(rest string) string {
	return "/api/projects/" + scopeProjectID + "/items/" + scopeItemID + "/acceptance-criteria" + rest
}

func TestItemAcceptanceCriteria(t *testing.T) {
	yes, first := true, 0
	given := "a user"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		err    error
		status int
		check  func(t *testing.T, stub *acceptanceStub)
	}{
		{"a member lists", http.MethodGet, acceptancePath(""), "", true, nil, http.StatusOK, nil},
		{"an outsider can't list", http.MethodGet, acceptancePath(""), "", false, nil, http.StatusForbidden, nil},
		{"a member adds with its steps trimmed", http.MethodPost, acceptancePath(""),
			`{"text":" Sign in ","given":" a user ","when":"","then":"they are in"}`, true, nil, http.StatusOK,
			func(t *testing.T, s *acceptanceStub) {
				assert.Equal(t, thunderdome.ItemAcceptanceCriterionInput{Text: "Sign in", Given: "a user", Then: "they are in"},
					s.added)
			}},
		{"an outsider can't add", http.MethodPost, acceptancePath(""), `{"text":"one"}`, false, nil, http.StatusForbidden, nil},
		{"blank text", http.MethodPost, acceptancePath(""), `{"text":"  "}`, true, nil, http.StatusBadRequest, nil},
		{"text over a line", http.MethodPost, acceptancePath(""), `{"text":"a\nb"}`, true, nil, http.StatusBadRequest, nil},
		{"text too long", http.MethodPost, acceptancePath(""), `{"text":"` + strings.Repeat("a", 256) + `"}`, true, nil,
			http.StatusBadRequest, nil},
		{"a step too long", http.MethodPost, acceptancePath(""),
			`{"text":"one","given":"` + strings.Repeat("a", 501) + `"}`, true, nil, http.StatusBadRequest, nil},
		{"too many", http.MethodPost, acceptancePath(""), `{"text":"one"}`, true, thunderdome.ErrAcceptanceLimitReached,
			http.StatusConflict, nil},
		{"item archived", http.MethodPost, acceptancePath(""), `{"text":"one"}`, true, thunderdome.ErrItemArchived,
			http.StatusConflict, nil},
		{"a member meets and moves", http.MethodPut, acceptancePath("/" + scopeProjectID),
			`{"met":true,"position":0,"given":"a user"}`, true, nil, http.StatusOK, func(t *testing.T, s *acceptanceStub) {
				assert.Equal(t, thunderdome.ItemAcceptanceCriterionPatch{Met: &yes, Position: &first, Given: &given}, s.patch)
			}},
		{"an outsider can't change", http.MethodPut, acceptancePath("/" + scopeProjectID), `{"met":true}`, false, nil,
			http.StatusForbidden, nil},
		{"blank text isn't a change", http.MethodPut, acceptancePath("/" + scopeProjectID), `{"text":" "}`, true, nil,
			http.StatusBadRequest, nil},
		{"a place before the first", http.MethodPut, acceptancePath("/" + scopeProjectID), `{"position":-1}`, true, nil,
			http.StatusBadRequest, nil},
		{"gone", http.MethodPut, acceptancePath("/" + scopeProjectID), `{"met":true}`, true,
			thunderdome.ErrAcceptanceCriterionNotFound, http.StatusNotFound, nil},
		{"a member removes", http.MethodDelete, acceptancePath("/" + scopeProjectID), "", true, nil, http.StatusOK,
			func(t *testing.T, s *acceptanceStub) { assert.Equal(t, scopeProjectID, s.deleted) }},
		{"an outsider can't remove", http.MethodDelete, acceptancePath("/" + scopeProjectID), "", false, nil,
			http.StatusForbidden, nil},
		{"not an ID", http.MethodDelete, acceptancePath("/nope"), "", true, nil, http.StatusBadRequest, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &acceptanceStub{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			acceptanceHandler(tt.member, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil && tt.status == http.StatusOK {
				tt.check(t, stub)
			}
		})
	}
}
