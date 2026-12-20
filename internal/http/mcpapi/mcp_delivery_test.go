package mcpapi

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPDeliveryTools(t *testing.T) {
	const (
		teamID = "11111111-1111-4111-8111-111111111111"
		orgID  = "22222222-2222-4222-8222-222222222222"
		deptID = "33333333-3333-4333-8333-333333333333"
		id     = "44444444-4444-4444-8444-444444444444"
	)
	project := "/api/projects/" + id
	tests := []struct {
		name  string
		tool  string
		args  map[string]any
		path  string // empty when the tool refuses without calling
		query string
	}{
		{"team objectives", "get_objectives", map[string]any{"teamId": teamID}, "/api/teams/" + teamID + "/objectives", ""},
		{"one department objective", "get_objectives",
			map[string]any{"organizationId": orgID, "departmentId": deptID, "objectiveId": id},
			"/api/organizations/" + orgID + "/departments/" + deptID + "/objectives/" + id, ""},
		{"organization initiatives", "get_initiatives", map[string]any{"organizationId": orgID},
			"/api/organizations/" + orgID + "/initiatives", ""},
		{"one team initiative", "get_initiatives", map[string]any{"teamId": teamID, "initiativeId": id},
			"/api/teams/" + teamID + "/initiatives/" + id, ""},
		{"project services", "get_services", map[string]any{"projectId": id}, project + "/services", ""},
		{"one team service", "get_services", map[string]any{"teamId": teamID, "serviceId": id},
			"/api/teams/" + teamID + "/services/" + id, ""},
		{"no owner", "get_objectives", map[string]any{}, "", ""},
		{"department without organization", "get_initiatives", map[string]any{"departmentId": deptID}, "", ""},
		{"a service of a project", "get_services", map[string]any{"projectId": id, "serviceId": id}, "", ""},
		{"forecast", "get_project_report", map[string]any{"projectId": id, "report": "forecast", "items": 5,
			"releaseId": id, "date": "2027-01-01"}, project + "/forecast", "date=2027-01-01&items=5&releaseId=" + id},
		{"tech debt", "get_project_report", map[string]any{"projectId": id, "report": "tech_debt", "months": 12},
			project + "/tech-debt", "months=12"},
		{"incidents", "get_project_report", map[string]any{"projectId": id, "report": "incidents", "days": 30},
			project + "/incidents/report", "days=30"},
		{"traceability", "get_project_report", map[string]any{"projectId": id, "report": "traceability",
			"releaseId": "none"}, project + "/traceability", "releaseId=none"},
		{"dependencies", "get_project_report", map[string]any{"projectId": id, "report": "dependencies"},
			project + "/dependency-graph", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &mcpRecorder{}
			session := mcpDirectSession(t, &Config{FeatureProject: true}, rec)

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})

			require.NoError(t, err)
			assert.Equal(t, tt.path == "", result.IsError, mcpText0(t, result))
			assert.Equal(t, tt.path, rec.path)
			assert.Equal(t, tt.query, rec.query)
		})
	}

	t.Run("an incident comes with its timeline and actions", func(t *testing.T) {
		session := mcpDirectSession(t, &Config{FeatureProject: true}, &mcpRecorder{})

		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "get_incident", Arguments: map[string]any{"projectId": id, "itemId": id},
		})

		require.NoError(t, err)
		require.False(t, result.IsError, mcpText0(t, result))
		for _, key := range []string{`"incident"`, `"timeline"`, `"actions"`} {
			assert.Contains(t, mcpText0(t, result), key)
		}
	})
}
