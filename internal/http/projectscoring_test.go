package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type scoringStub struct {
	WorkItemDataSvc
	filter thunderdome.ItemFilter
}

func (s *scoringStub) GetProjectScoring(context.Context, string) (*thunderdome.ScoringModel, error) {
	return &thunderdome.ScoringModel{Model: thunderdome.ScoringICE, Inputs: []*thunderdome.ScoringInput{}}, nil
}

func (s *scoringStub) ListItems(_ context.Context, _ string, filter thunderdome.ItemFilter, _ int, _ int,
) ([]*thunderdome.Item, int, error) {
	s.filter = filter

	return []*thunderdome.Item{}, 0, nil
}

func TestProjectScoringRoutes(t *testing.T) {
	base := "/api/projects/" + scopeProjectID
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		member bool
		status int
		check  func(t *testing.T, stub *scoringStub, body string)
	}{
		{"a member reads the model", http.MethodGet, base + "/scoring", "", true, http.StatusOK,
			func(t *testing.T, _ *scoringStub, body string) { assert.Contains(t, body, `"model":"ice"`) }},
		{"an outsider can't read it", http.MethodGet, base + "/scoring", "", false, http.StatusForbidden, nil},
		{"a member can't set it", http.MethodPut, base + "/scoring", `{"model":"rice"}`, true, http.StatusForbidden, nil},
		{"a member can't remove it", http.MethodDelete, base + "/scoring", "", true, http.StatusForbidden, nil},
		{"a member can't rank the backlog", http.MethodPost, base + "/scoring/rank", "", true, http.StatusForbidden, nil},
		{"items are filtered by score", http.MethodGet, base + "/items?scored=true&minScore=2.5&sort=score&order=desc", "", true,
			http.StatusOK, func(t *testing.T, s *scoringStub, _ string) {
				assert.Equal(t, "true", s.filter.Scored)
				assert.Equal(t, "2.5", s.filter.MinScore)
				assert.Equal(t, "score", s.filter.Sort)
			}},
		{"scored is true or false", http.MethodGet, base + "/items?scored=maybe", "", true, http.StatusBadRequest, nil},
		{"a minimum score is a number", http.MethodGet, base + "/items?minScore=high", "", true, http.StatusBadRequest, nil},
		{"a minimum score is not infinite", http.MethodGet, base + "/items?minScore=Inf", "", true, http.StatusBadRequest, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &scoringStub{}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			definitionHandler(tt.member, &definitionStub{WorkItemDataSvc: stub}).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.check != nil {
				tt.check(t, stub, rec.Body.String())
			}
		})
	}
}
