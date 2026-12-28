package mcpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type diagramRoutes struct {
	path, body string
	status     int
	answer     string
}

func (d *diagramRoutes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	d.path, d.body = r.Method+" "+r.URL.Path, string(body)
	if d.status != 0 {
		w.WriteHeader(d.status)
	}
	_, _ = w.Write([]byte(d.answer))
}

func TestMCPDiagramTools(t *testing.T) {
	routes := &diagramRoutes{}
	session := mcpDirectSession(t, &Config{FeatureProject: true, FeatureDiagram: true}, routes)
	call := func(name string, args map[string]any) (*mcp.CallToolResult, string) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)

		return result, result.Content[0].(*mcp.TextContent).Text
	}
	const drawing = `{"id":"d","projectId":"p","name":"Flow","data":{"nodes":[{"id":"a","text":"secret shape"}],"edges":[]}}`

	t.Run("says which values each field takes", func(t *testing.T) {
		tools, err := session.ListTools(t.Context(), nil)
		require.NoError(t, err)
		for _, tool := range tools.Tools {
			if tool.Name != "create_diagram" {
				continue
			}
			schema, err := json.Marshal(tool.InputSchema)
			require.NoError(t, err)
			for _, value := range []string{`"c4Container"`, `"loadbalancer"`, `teal|`, `"elbow"`, `"both"`, `"zeroOrMany"`} {
				assert.Contains(t, string(schema), value)
			}
			assert.NotContains(t, string(schema), `"image"`)
			assert.Contains(t, string(schema), `"strokeColor"`)
			assert.Contains(t, string(schema), `#[0-9a-fA-F]{6}`)
			assert.True(t, *tool.Annotations.DestructiveHint, "clients ask first")
		}
	})

	t.Run("sends the description and answers without the drawing", func(t *testing.T) {
		routes.answer = `{"data":` + drawing + `}`
		result, text := call("create_diagram", map[string]any{
			"projectId": "p", "name": "Flow",
			"nodes": []map[string]any{{"id": "a", "type": "server", "text": "API"}},
			"edges": []map[string]any{},
		})

		require.False(t, result.IsError, text)
		assert.Equal(t, "POST /api/projects/p/diagram-spec", routes.path)
		assert.JSONEq(t, `{"name":"Flow","nodes":[{"id":"a","type":"server","text":"API"}],"edges":[]}`, routes.body)
		assert.Contains(t, text, `"shapes":1`)
		assert.NotContains(t, text, "secret shape")
	})

	t.Run("lists diagrams without their drawings", func(t *testing.T) {
		routes.answer = `{"data":[` + drawing + `]}`
		_, text := call("list_diagrams", map[string]any{"projectId": "p"})

		assert.Contains(t, text, `"name":"Flow"`)
		assert.NotContains(t, text, "secret shape")
	})

	t.Run("says what of the SQL was skipped", func(t *testing.T) {
		routes.answer = `{"data":{"diagram":` + drawing + `,"skipped":[{"statement":"INSERT INTO","reason":"unsupported","count":2}]}}`
		_, text := call("create_diagram_from_sql", map[string]any{"projectId": "p", "name": "Data", "sql": "create table a (id int)"})

		assert.Equal(t, "POST /api/projects/p/diagram-sql", routes.path)
		assert.Contains(t, text, `"reason":"unsupported"`)
	})

	t.Run("leaves wrong values to the route, which says where they are", func(t *testing.T) {
		routes.answer = `{"data":` + drawing + `}`
		call("create_diagram", map[string]any{
			"projectId": "p", "name": "Flow", "edges": []map[string]any{},
			"nodes": []map[string]any{{"id": "a", "type": "server", "color": "beige"}},
		})

		assert.Contains(t, routes.body, "beige")
	})

	t.Run("refuses a misspelled field", func(t *testing.T) {
		result, text := call("create_diagram", map[string]any{
			"projectId": "p", "name": "Flow", "edges": []map[string]any{},
			"nodes": []map[string]any{{"id": "a", "type": "server", "colour": "teal"}},
		})

		assert.True(t, result.IsError)
		assert.Contains(t, text, "colour")
	})

	t.Run("passes on why a description is refused", func(t *testing.T) {
		routes.status, routes.answer = http.StatusBadRequest, `{"error":"shape \"a\": has the unknown color \"beige\""}`
		result, text := call("create_diagram", map[string]any{
			"projectId": "p", "name": "Flow", "nodes": []map[string]any{}, "edges": []map[string]any{},
		})

		assert.True(t, result.IsError)
		assert.Contains(t, text, "has the unknown color")
	})
}
