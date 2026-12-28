package mcpapi

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPTestTools(t *testing.T) {
	routes := &diagramRoutes{}
	session := mcpDirectSession(t, &Config{FeatureProject: true}, routes)
	call := func(name string, args map[string]any) (*mcp.CallToolResult, string) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)

		return result, mcpText0(t, result)
	}

	t.Run("lists cases", func(t *testing.T) {
		routes.answer = `{"data":[{"id":"c","title":"Pay"}]}`
		result, text := call("list_test_cases", map[string]any{"projectId": "p"})

		require.False(t, result.IsError, text)
		assert.Equal(t, "GET /api/projects/p/test-cases", routes.path)
		assert.Contains(t, text, `"title":"Pay"`)
	})

	t.Run("reads and writes plans, runs and results", func(t *testing.T) {
		routes.answer = `{"data":{}}`
		run := map[string]any{"projectId": "p", "runId": "r", "caseId": "c"}
		for name, test := range map[string]struct {
			args map[string]any
			path string
		}{
			"list_test_folders": {map[string]any{"projectId": "p"}, "GET /api/projects/p/test-folders"},
			"get_test_case":     {map[string]any{"projectId": "p", "caseId": "c"}, "GET /api/projects/p/test-cases/c"},
			"create_test_case":  {map[string]any{"projectId": "p", "title": "Pay"}, "POST /api/projects/p/test-cases"},
			"link_test_case": {map[string]any{"projectId": "p", "caseId": "c", "itemId": "i"},
				"POST /api/projects/p/test-cases/c/items"},
			"list_test_plans":   {map[string]any{"projectId": "p"}, "GET /api/projects/p/test-plans"},
			"get_test_plan":     {map[string]any{"projectId": "p", "planId": "l"}, "GET /api/projects/p/test-plans/l"},
			"create_test_plan":  {map[string]any{"projectId": "p", "name": "Smoke"}, "POST /api/projects/p/test-plans"},
			"create_test_run":   {map[string]any{"projectId": "p", "planId": "l"}, "POST /api/projects/p/test-plans/l/runs"},
			"get_test_run":      {map[string]any{"projectId": "p", "runId": "r"}, "GET /api/projects/p/test-runs/r"},
			"get_test_run_case": {run, "GET /api/projects/p/test-runs/r/cases/c"},
			"record_test_result": {map[string]any{"projectId": "p", "runId": "r", "caseId": "c", "status": "passed",
				"revision": 2}, "POST /api/projects/p/test-runs/r/cases/c/results"},
		} {
			result, text := call(name, test.args)
			require.False(t, result.IsError, text)
			assert.Equal(t, test.path, routes.path, name)
		}
	})

	t.Run("updates only what is given", func(t *testing.T) {
		routes.answer = `{"data":{"id":"c","title":"Pay","preconditions":"<p>Card</p>","priority":"high",` +
			`"steps":[{"action":"Pay","expected":"Paid"}],"labels":["smoke"],"folderId":""}}`
		result, text := call("update_test_case", map[string]any{"projectId": "p", "caseId": "c", "title": "Pay by card"})

		require.False(t, result.IsError, text)
		assert.Equal(t, "PUT /api/projects/p/test-cases/c", routes.path)
		assert.JSONEq(t, `{"folderId":"","title":"Pay by card","preconditions":"<p>Card</p>","priority":"high",`+
			`"steps":[{"action":"Pay","expected":"Paid"}],"labels":["smoke"]}`, routes.body)
	})

	t.Run("asks for the IDs it needs", func(t *testing.T) {
		result, text := call("get_test_run", map[string]any{"projectId": "p", "runId": ""})

		require.True(t, result.IsError)
		assert.Contains(t, text, "test-runs")
	})
}
