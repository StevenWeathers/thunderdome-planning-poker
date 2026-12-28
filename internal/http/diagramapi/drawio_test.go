package diagramapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func TestHandleDiagramDrawio(t *testing.T) {
	const drawn = `<mxfile><diagram name="Web"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
		`<mxCell id="a" value="API" vertex="1" parent="1"/></root></mxGraphModel></diagram>` +
		`<diagram name="Empty"><mxGraphModel><root/></mxGraphModel></diagram></mxfile>`
	tests := []struct {
		name    string
		body    map[string]any
		status  int
		says    []string
		created []string
	}{
		{"previews every page", map[string]any{"drawio": drawn, "preview": true}, http.StatusOK,
			[]string{`{"name":"Web","shapes":1,"connectors":0,"tooLarge":false,"skipped":[]}`, `"name":"Empty"`}, nil},
		{"makes a diagram of a page", map[string]any{"drawio": drawn, "page": 0, "name": " Web "}, http.StatusOK,
			[]string{`"diagram":{`}, []string{"Web"}},
		{"not draw.io", map[string]any{"drawio": "{}", "preview": true}, http.StatusBadRequest,
			[]string{"DRAWIO_UNREADABLE"}, nil},
		{"too large", map[string]any{"drawio": strings.Repeat(" ", 6<<20), "preview": true}, http.StatusBadRequest,
			[]string{"DRAWIO_TOO_LARGE"}, nil},
		{"a page with nothing on it", map[string]any{"drawio": drawn, "page": 1, "name": "x"}, http.StatusBadRequest,
			[]string{"DRAWIO_EMPTY"}, nil},
		{"no such page", map[string]any{"drawio": drawn, "page": 2, "name": "x"}, http.StatusBadRequest,
			[]string{"DRAWIO_EMPTY"}, nil},
		{"no name", map[string]any{"drawio": drawn, "page": 0}, http.StatusBadRequest, []string{"DIAGRAM_INVALID"}, nil},
		{"a request too large", map[string]any{"drawio": strings.Repeat(" ", 17<<20)},
			http.StatusRequestEntityTooLarge, []string{"REQUEST_TOO_LARGE"}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &importStub{}
			s := &Service{Logger: otelzap.New(zap.NewNop()), DiagramDataSvc: stub}
			body, err := json.Marshal(tt.body)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
			req.SetPathValue("projectId", "7b6f9c1d-52f4-4f0e-8b0a-6d1a4e2c3f55")
			rec := httptest.NewRecorder()

			s.handleDiagramDrawio("projectId")(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			for _, says := range tt.says {
				assert.Contains(t, rec.Body.String(), says)
			}
			assert.Equal(t, tt.created, stub.created)
		})
	}
}
