package riskapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func (s *stubData) AddRiskComment(_ context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	_ string, html string, _ string) error {
	s.scope, s.actor, s.html = scope, actor, html

	return s.err
}

func TestHandleCommentCreate(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{"saved", `{"comment":"<p>hi</p>"}`, nil, http.StatusOK},
		{"nothing said", `{}`, nil, http.StatusBadRequest},
		{"bad reply", `{"comment":"a","parentId":"x"}`, nil, http.StatusBadRequest},
		{"empty HTML", `{"comment":"<p></p>"}`, thunderdome.ErrCommentEmpty, http.StatusBadRequest},
		{"viewer", `{"comment":"a"}`, thunderdome.ErrRiskForbidden, http.StatusForbidden},
		{"gone", `{"comment":"a"}`, thunderdome.ErrRiskNotFound, http.StatusNotFound},
		{"not theirs", `{"comment":"a"}`, thunderdome.ErrCommentForbidden, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &stubData{err: tt.err}
			s := &Service{Logger: otelzap.New(zap.NewNop()), RiskDataSvc: data}
			h := s.handleCommentCreate("teamId")

			w := serve(t, func(w http.ResponseWriter, r *http.Request) {
				r.SetPathValue("riskId", riskID)
				h(w, r)
			}, "/risks/x/comments", tt.body, map[any]any{web.ContextKeyUserTeamRoles: &thunderdome.UserTeamRoleInfo{}})

			assert.Equal(t, tt.status, w.Code)
			if tt.status == http.StatusOK {
				assert.Equal(t, "<p>hi</p>", data.html)
			}
		})
	}
}
