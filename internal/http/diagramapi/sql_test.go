package diagramapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramSQLStub struct {
	DiagramDataSvc
	created thunderdome.DiagramData
	name    string
}

func (s *diagramSQLStub) CreateDiagram(_ context.Context, _ thunderdome.DiagramScope, _ string, name string,
	data thunderdome.DiagramData) (*thunderdome.Diagram, error) {
	s.name, s.created = name, data

	return &thunderdome.Diagram{Name: name, Data: data}, nil
}

func TestHandleProjectDiagramSQL(t *testing.T) {
	const project = "f1b4b1f0-5b1a-4b5e-9a9a-0d9a2b8d9a01"
	script := `"sql":"create table a (id int primary key, note text); create table b (a_id int references a); select 'secret';"`
	stub := &diagramSQLStub{}
	s := &Service{DiagramDataSvc: stub, Logger: otelzap.New(zap.NewNop())}
	call := func(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		r.SetPathValue("projectId", project)
		r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "u"))
		w := httptest.NewRecorder()
		handler(w, r)

		return w
	}

	t.Run("lists the tables", func(t *testing.T) {
		w := call(s.handleDiagramSQLTables("projectId"), "{"+script+"}")
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `{"name":"b","columns":1,"references":["a"]}`)
		assert.Contains(t, w.Body.String(), `"statement":"SELECT"`)
		assert.NotContains(t, w.Body.String(), "secret")
	})

	t.Run("draws those chosen", func(t *testing.T) {
		w := call(s.handleDiagramSQLCreate("projectId"), `{`+script+`,"name":" Shop ","keysOnly":true}`)
		assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.Equal(t, "Shop", stub.name)
		assert.Len(t, stub.created.Nodes, 2)
		assert.Len(t, stub.created.Edges, 1)
		assert.Equal(t, "a\nid int PK", stub.created.Nodes[0].Text)

		w = call(s.handleDiagramSQLCreate("projectId"), `{`+script+`,"name":"Shop","tables":["b"]}`)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Len(t, stub.created.Nodes, 1)
	})

	t.Run("refuses what it can't draw", func(t *testing.T) {
		for body, status := range map[string]int{
			`{"sql":"select 1","name":"x"}`: http.StatusBadRequest,
			`{` + script + `,"name":" "}`:   http.StatusBadRequest,
			`{`:                             http.StatusBadRequest,
			`{"sql":"` + strings.Repeat("a", int(diagramSQLMaxBytes)) + `"}`: http.StatusRequestEntityTooLarge,
		} {
			assert.Equal(t, status, call(s.handleDiagramSQLCreate("projectId"), body).Code)
		}
	})

	t.Run("has its own size limit", func(t *testing.T) {
		for path, want := range map[string]bool{
			"/app/api/projects/p/diagram-sql": true, "/app/api/projects/p/diagram-sql/tables": true,
			"/app/api/projects/p/diagrams": false, "/app/api/projects/p/diagram-sql/other": false,
		} {
			assert.Equal(t, want, IsDiagramSQL(httptest.NewRequest(http.MethodPost, path, nil), "/app"), path)
		}
	})
}
