package mcpapi

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPRiskTools(t *testing.T) {
	routes := &diagramRoutes{}
	session := mcpDirectSession(t, &Config{FeatureRisks: true}, routes)
	call := func(name string, args map[string]any) (*mcp.CallToolResult, string) {
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)

		return result, mcpText0(t, result)
	}
	const risk = `{"id":"r","title":"Vendor","description":"Late","likelihood":4,"impact":3,"score":12,"band":"medium",` +
		`"response":"mitigate","mitigationPlan":"Second supplier","ownerId":"u","ownerName":"Freya",` +
		`"reviewDate":"2027-05-01","labels":[{"id":"l","name":"Supplier"}],"source":{"kind":"team","id":"t","name":"Core"}}`

	t.Run("lists the open risks of a register, in short", func(t *testing.T) {
		routes.answer = `{"data":{"risks":[` + risk + `],"canAdd":true}}`
		result, text := call("list_risks", map[string]any{"teamId": "t"})

		require.False(t, result.IsError, text)
		assert.Equal(t, "GET /api/teams/t/risks", routes.path)
		assert.Contains(t, text, `"title":"Vendor"`)
		assert.NotContains(t, text, "Second supplier")
	})

	t.Run("reads, adds, closes and reopens", func(t *testing.T) {
		routes.answer = `{"data":` + risk + `}`
		for name, test := range map[string]struct {
			args map[string]any
			path string
		}{
			"get_risk":    {map[string]any{"teamId": "t", "riskId": "r"}, "GET /api/teams/t/risks/r"},
			"close_risk":  {map[string]any{"teamId": "t", "riskId": "r"}, "POST /api/teams/t/risks/r/close"},
			"reopen_risk": {map[string]any{"teamId": "t", "riskId": "r"}, "POST /api/teams/t/risks/r/reopen"},
			"add_risk": {map[string]any{"organizationId": "o", "title": "Vendor", "likelihood": 4, "impact": 3},
				"POST /api/organizations/o/risks"},
		} {
			result, text := call(name, test.args)
			require.False(t, result.IsError, text)
			assert.Equal(t, test.path, routes.path, name)
		}
	})

	t.Run("updates only what is given", func(t *testing.T) {
		routes.answer = `{"data":` + risk + `}`
		result, text := call("update_risk", map[string]any{"teamId": "t", "riskId": "r", "likelihood": 2,
			"reviewDate": ""})

		require.False(t, result.IsError, text)
		assert.Equal(t, "PUT /api/teams/t/risks/r", routes.path)
		assert.JSONEq(t, `{"title":"Vendor","description":"Late","likelihood":2,"impact":3,"response":"mitigate",`+
			`"mitigationPlan":"Second supplier","ownerId":"u","reviewDate":""}`, routes.body)
	})

	t.Run("there are none when risks are off", func(t *testing.T) {
		tools, err := mcpDirectSession(t, &Config{}, routes).ListTools(t.Context(), nil)
		require.NoError(t, err)
		for _, tool := range tools.Tools {
			assert.NotContains(t, tool.Name, "risk")
		}
	})
}
