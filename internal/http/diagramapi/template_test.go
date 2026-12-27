package diagramapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type templateStub struct {
	DiagramDataSvc
	made []string
}

func (s *templateStub) CreateDiagramTemplate(_ context.Context, _ thunderdome.DiagramScope, diagramID string, _ string,
	name string) error {
	if name == "Taken" {
		return thunderdome.ErrDiagramTemplateExists
	}
	s.made = append(s.made, diagramID+" "+name)

	return nil
}

func TestProjectDiagramTemplateCreate(t *testing.T) {
	const id = "4f1b2c3d-0000-4000-8000-000000000001"
	tests := []struct {
		name   string
		body   string
		status int
		made   []string
	}{
		{"keeps the diagram under its trimmed name", `{"name":" Web ","diagramId":"` + id + `"}`, http.StatusOK,
			[]string{id + " Web"}},
		{"needs a name", `{"name":"  ","diagramId":"` + id + `"}`, http.StatusBadRequest, nil},
		{"needs a diagram", `{"name":"Web"}`, http.StatusNotFound, nil},
		{"says when the name is taken", `{"name":"Taken","diagramId":"` + id + `"}`, http.StatusConflict, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &templateStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub,
				Guard: &access.Guard{}}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", id)
			rec := httptest.NewRecorder()

			s.handleDiagramTemplateCreate("projectId")(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.made, stub.made)
		})
	}
}
