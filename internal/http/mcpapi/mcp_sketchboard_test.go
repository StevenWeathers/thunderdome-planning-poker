package mcpapi

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPSketchboardTools(t *testing.T) {
	routes := &diagramRoutes{}
	session := mcpDirectSession(t, &Config{FeatureProject: true, FeatureSketchboard: true}, routes)
	call := func(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, string) {
		t.Helper()
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)

		return result, mcpText0(t, result)
	}
	const board = `{"id":"s","projectId":"p","name":"Wireframe","description":"Sign in","revision":7,` +
		`"elementCount":2,"canDelete":true,"createdBy":"u","updatedAt":"2026-12-01T10:00:00Z"`

	t.Run("lists the sketchboards of an owner", func(t *testing.T) {
		routes.answer = `{"data":[` + board + `,"labels":["l"]}]}`
		result, text := call(t, session, "list_sketchboards", map[string]any{"projectId": "p"})

		require.False(t, result.IsError, text)
		assert.Equal(t, "GET /api/projects/p/sketchboards", routes.path)
		assert.JSONEq(t, `[{"id":"s","projectId":"p","name":"Wireframe","description":"Sign in","elementCount":2,`+
			`"updatedAt":"2026-12-01T10:00:00Z"}]`, text)
	})

	t.Run("gets what is on a sketchboard without how it is drawn", func(t *testing.T) {
		routes.answer = `{"data":` + board + `,"background":"gray","elements":[` +
			`{"id":"a","type":"note","x":10.4,"y":-20.6,"w":200,"h":100,"angle":0,"z":3,"style":"sketchy",` +
			`"text":"Email","color":"teal","font":"hand","fontSize":20,"opacity":50,"locked":true},` +
			`{"id":"b","type":"draw","x":0,"y":0,"w":30,"h":40,"angle":1.5,"z":4,"style":"clean",` +
			`"points":[0,0,30,40],"pressures":[0.5,0.7],"strokeWidth":2},` +
			`{"id":"c","type":"arrow","x":1,"y":2,"w":-3,"h":4,"angle":0,"z":5,"style":"clean","from":"a","to":"b",` +
			`"group":"g","link":"https://example.com","linkLabel":"","fill":"red","dash":"dotted"}]}}`
		result, text := call(t, session, "get_sketchboard", map[string]any{"projectId": "p", "sketchboardId": "s"})

		require.False(t, result.IsError, text)
		assert.Equal(t, "GET /api/projects/p/sketchboards/s", routes.path)
		assert.JSONEq(t, `{"id":"s","projectId":"p","name":"Wireframe","description":"Sign in","elementCount":2,`+
			`"updatedAt":"2026-12-01T10:00:00Z","background":"gray","elements":[`+
			`{"id":"a","type":"note","x":10,"y":-21,"w":200,"h":100,"text":"Email","color":"teal"},`+
			`{"id":"b","type":"draw","x":0,"y":0,"w":30,"h":40,"angle":1.5},`+
			`{"id":"c","type":"arrow","x":1,"y":2,"w":-3,"h":4,"from":"a","to":"b","group":"g",`+
			`"link":"https://example.com","fill":"red","dash":"dotted"}]}`, text)
	})

	t.Run("pages through a board too large to give at once", func(t *testing.T) {
		element := `{"type":"note","text":"` + strings.Repeat("x", 2000) + `","id":"e`
		elements := make([]string, 1000)
		for i := range elements {
			elements[i] = element + strconv.Itoa(i) + `"}`
		}
		routes.answer = `{"data":` + board + `,"elements":[` + strings.Join(elements, ",") + `]}}`

		var ids []string
		offset, pages := 0, 0
		for {
			result, text := call(t, session, "get_sketchboard",
				map[string]any{"teamId": "t", "sketchboardId": "s", "offset": offset})
			require.False(t, result.IsError, text)
			assert.LessOrEqual(t, len(text), mcpMaxResponseBytes)
			var page struct {
				Elements   []struct{ ID string }
				NextOffset int
			}
			require.NoError(t, json.Unmarshal([]byte(text), &page))
			for _, e := range page.Elements {
				ids = append(ids, e.ID)
			}
			pages++
			if page.NextOffset == 0 {
				break
			}
			require.Greater(t, page.NextOffset, offset)
			offset = page.NextOffset
		}

		assert.Greater(t, pages, 1)
		require.Len(t, ids, 1000)
		assert.Equal(t, "e999", ids[999])
	})

	t.Run("reads a board that is mostly pen points", func(t *testing.T) {
		points := strings.Repeat("12345.5,", 3_000_000)
		routes.answer = `{"data":` + board + `,"elements":[{"id":"a","type":"draw","points":[` + points + `1]}]}}`
		result, text := call(t, session, "get_sketchboard", map[string]any{"teamId": "t", "sketchboardId": "s"})

		require.False(t, result.IsError, text)
		assert.Contains(t, text, `"id":"a"`)
	})

	const orgPath = "GET /api/organizations/o/departments/d/sketchboards"
	for name, owner := range map[string]struct {
		args map[string]any
		path string
	}{
		"a team's":          {map[string]any{"teamId": "t"}, "GET /api/teams/t/sketchboards"},
		"a department's":    {map[string]any{"organizationId": "o", "departmentId": "d"}, orgPath},
		"an organization's": {map[string]any{"organizationId": "o"}, "GET /api/organizations/o/sketchboards"},
	} {
		t.Run("lists "+name, func(t *testing.T) {
			routes.answer = `{"data":[]}`
			_, text := call(t, session, "list_sketchboards", owner.args)

			assert.Equal(t, owner.path, routes.path)
			assert.Equal(t, `[]`, text)
		})
	}

	t.Run("searches", func(t *testing.T) {
		rec := &mcpRecorder{}
		searching := mcpDirectSession(t, &Config{FeatureSketchboard: true}, rec)
		call(t, searching, "list_sketchboards", map[string]any{"teamId": "t", "search": " sign in "})

		assert.Equal(t, "search=sign+in", rec.query)
	})

	t.Run("needs an owner", func(t *testing.T) {
		result, text := call(t, session, "list_sketchboards", map[string]any{})

		assert.True(t, result.IsError)
		assert.Contains(t, text, "teamId")
	})

	t.Run("needs a sketchboard", func(t *testing.T) {
		routes.path = ""
		result, _ := call(t, session, "get_sketchboard", map[string]any{"teamId": "t", "sketchboardId": ""})

		assert.True(t, result.IsError)
		assert.Empty(t, routes.path, "an empty ID would ask for the list")
	})

	t.Run("refuses a project where there are none", func(t *testing.T) {
		result, text := call(t, mcpDirectSession(t, &Config{FeatureSketchboard: true}, routes),
			"list_sketchboards", map[string]any{"projectId": "p"})

		assert.True(t, result.IsError)
		assert.Contains(t, text, "projects are not available")
	})
}
