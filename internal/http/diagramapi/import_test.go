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

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type importStub struct {
	DiagramDataSvc
	created []string
}

func (s *importStub) DropForeignDiagramLinks(context.Context, thunderdome.DiagramScope, *thunderdome.DiagramData) error {
	return nil
}

func (s *importStub) CreateDiagram(_ context.Context, _ thunderdome.DiagramScope, _ string, name string,
	_ thunderdome.DiagramData) (*thunderdome.Diagram, error) {
	s.created = append(s.created, name)

	return &thunderdome.Diagram{Name: name}, nil
}

func TestHandleProjectDiagramImport(t *testing.T) {
	const head = `{"format":"thunderdome-diagram","version":1,"name":" Flow ",`
	tests := []struct {
		name    string
		body    string
		status  int
		says    string
		created []string
	}{
		{"imports", head + `"data":{"nodes":[],"edges":[]}}`, http.StatusOK, "", []string{"Flow"}},
		{"not JSON", "<svg/>", http.StatusBadRequest, "DIAGRAM_FILE_UNREADABLE", nil},
		{"some other JSON", `{"nodes":[]}`, http.StatusBadRequest, "DIAGRAM_FILE_UNREADABLE", nil},
		{"a newer version", `{"format":"thunderdome-diagram","version":2}`, http.StatusBadRequest,
			"DIAGRAM_FILE_NEWER", nil},
		{"says what is wrong", head + `"data":{"nodes":[{"id":"a","type":"blob"}],"edges":[]}}`, http.StatusBadRequest,
			"DIAGRAM_INVALID: shape 1 is of an unknown type", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.SetPathValue("projectId", "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55")
			rec := httptest.NewRecorder()

			s.handleDiagramImport("projectId")(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.says)
			assert.Equal(t, tt.created, stub.created)
		})
	}
}

func TestIsDiagramImport(t *testing.T) {
	request := func(method string, path string) *http.Request { return httptest.NewRequest(method, path, nil) }

	assert.True(t, IsDiagramImport(request(http.MethodPost, "/x/api/projects/1/diagram-import"), "/x"))
	assert.True(t, IsDiagramImport(request(http.MethodPost, "/api/teams/1/diagram-drawio"), ""))
	assert.False(t, IsDiagramImport(request(http.MethodPost, "/api/projects/1/diagrams"), ""))
	assert.False(t, IsDiagramImport(request(http.MethodPut, "/api/projects/1/diagram-import"), ""))
}
