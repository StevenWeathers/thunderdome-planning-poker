package mcpapi

import (
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	mcpPeopleOrgID = "22222222-2222-4222-8222-222222222222"
	mcpPersonID    = "44444444-4444-4444-8444-444444444444"
)

// mcpRoutes answers each path with its own response, and remembers the queries asked
type mcpRoutes struct {
	responses map[string]string
	// refused are the paths that answer 403 with this error
	refused map[string]string
	queries map[string]string
}

func (m *mcpRoutes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.queries[r.URL.Path] = r.URL.RawQuery
	w.Header().Set("Content-Type", "application/json")
	if code, ok := m.refused[r.URL.Path]; ok {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"success":false,"error":"` + code + `"}`))
		return
	}
	_, _ = w.Write([]byte(m.responses[r.URL.Path]))
}

const mcpDirectoryResponse = `{"success":true,"meta":{"count":7},"data":[{"id":"` + mcpPersonID + `",
	"name":"Ada","gravatarHash":"abc123","pictureUrl":"/picture","avatar":"robohash","title":"Engineer",
	"orgRole":"Staff engineer","skills":["Go"],"askMeAbout":"reach me at ada@example.com",
	"teams":[{"id":"t1","name":"Platform"}],"contacts":[{"label":"Email","value":"ada@example.com"}]}]}`

func mcpPeopleRoutes() *mcpRoutes {
	org := "/api/organizations/" + mcpPeopleOrgID

	return &mcpRoutes{
		queries: map[string]string{},
		refused: map[string]string{},
		responses: map[string]string{
			org + "/directory": mcpDirectoryResponse,
			org + "/reporting-links": `{"success":true,"data":[
				{"userId":"` + mcpPersonID + `","userName":"Ada","leadId":"l1","leadName":"Grace","roleName":"Manager",
					"roleKind":"reporting","isPrimary":true},
				{"userId":"r1","userName":"Linus","leadId":"` + mcpPersonID + `","leadName":"Ada","roleName":"Mentor",
					"roleKind":"support","isPrimary":false},
				{"userId":"r2","userName":"Disabled report","leadId":"` + mcpPersonID + `","leadName":"Ada",
					"roleKind":"reporting","userDisabled":true},
				{"userId":"` + mcpPersonID + `","userName":"Ada","leadId":"l2","leadName":"Disabled lead",
					"roleKind":"reporting","leadDisabled":true},
				{"userId":"x","userName":"Other","leadId":"y","leadName":"Else","roleKind":"reporting"}]}`,
			org + "/user-roles": `{"success":true,"data":[{"userId":"` + mcpPersonID + `","name":"Mentor"},
				{"userId":"` + mcpPersonID + `","name":"Staff engineer","isPrimary":true},
				{"userId":"x","name":"Director"}]}`,
			org + "/users/" + mcpPersonID + "/profile": `{"success":true,"data":{"bio":"secret bio",
				"skillEntries":[{"name":"Go","category":"Languages","level":"expert","mentor":true}],
				"contacts":[{"value":"ada@example.com"}]}}`,
		},
	}
}

func mcpPeopleCall(t *testing.T, routes *mcpRoutes, tool string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	session := mcpDirectSession(t, &Config{OrganizationsEnabled: true}, routes)
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	require.NoError(t, err)

	return result
}

func TestMCPFindPeople(t *testing.T) {
	routes := mcpPeopleRoutes()

	result := mcpPeopleCall(t, routes, "find_people", map[string]any{
		"organizationId": mcpPeopleOrgID, "skill": " Go ", "level": "advanced", "mentor": true, "roleId": "role-1",
		"limit": 5,
	})

	require.False(t, result.IsError, mcpText0(t, result))
	assert.Equal(t, "level=advanced&limit=5&mentor=true&role=role-1&skill=Go",
		routes.queries["/api/organizations/"+mcpPeopleOrgID+"/directory"])
	assert.JSONEq(t, `{"total":7,"people":[{"userId":"`+mcpPersonID+`","name":"Ada","title":"Engineer",
		"organizationRole":"Staff engineer","skills":["Go"],"teams":[{"id":"t1","name":"Platform"}]}]}`,
		mcpText0(t, result))
}

func TestMCPPeopleFiltersAndUnapprovedSkills(t *testing.T) {
	org := "/api/organizations/" + mcpPeopleOrgID
	routes := mcpPeopleRoutes()
	routes.responses[org+"/directory/filters"] = `{"success":true,"data":{"teams":[],"departments":[],
		"roles":[{"id":"r","name":"Manager"}],"certifications":["CKA"]}}`
	routes.responses[org+"/users/"+mcpPersonID+"/profile"] = `{"success":true,"data":{"skillEntries":[
		{"name":"Zig","pending":true},{"name":"COBOL","retired":true}]}}`

	filters := mcpPeopleCall(t, routes, "get_people_filters", map[string]any{"organizationId": mcpPeopleOrgID})
	person := mcpPeopleCall(t, routes, "get_person",
		map[string]any{"organizationId": mcpPeopleOrgID, "userId": mcpPersonID})

	assert.JSONEq(t, `{"teams":[],"departments":[],"roles":[{"id":"r","name":"Manager"}]}`, mcpText0(t, filters))
	assert.Contains(t, mcpText0(t, person), `{"name":"Zig","mentor":false,"learning":false,"pending":true}`)
	assert.Contains(t, mcpText0(t, person), `{"name":"COBOL","mentor":false,"learning":false,"retired":true}`)
}

func TestMCPGetPerson(t *testing.T) {
	org := "/api/organizations/" + mcpPeopleOrgID
	const base = `"userId":"` + mcpPersonID + `","name":"Ada","title":"Engineer","teams":[{"id":"t1","name":"Platform"}]`
	const structure = `"roles":["Staff engineer","Mentor"],
		"leads":[{"userId":"l1","name":"Grace","role":"Manager","kind":"reporting","primary":true}],
		"reports":[{"userId":"r1","name":"Linus","role":"Mentor","kind":"support","primary":false}]`
	const skills = `"skills":[{"name":"Go","category":"Languages","level":"expert","mentor":true,"learning":false}]`

	tests := []struct {
		name    string
		refused map[string]string
		want    string
	}{
		{name: "everything, without contact details or disabled people", want: "{" + base + "," + structure + "," + skills + "}"},
		{
			name:    "roles and reporting lines switched off",
			refused: map[string]string{org + "/reporting-links": "ORGANIZATION_STRUCTURE_DISABLED"},
			want:    "{" + base + "," + skills + "}",
		},
		{
			name:    "on a team of the organization without belonging to it",
			refused: map[string]string{org + "/users/" + mcpPersonID + "/profile": "ORGANIZATION_MEMBER_NOT_FOUND"},
			want:    "{" + base + "," + structure + "}",
		},
		{
			name:    "profiles switched off",
			refused: map[string]string{org + "/users/" + mcpPersonID + "/profile": "ORGANIZATION_PROFILES_DISABLED"},
			want:    "{" + base + "," + structure + "}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes := mcpPeopleRoutes()
			routes.refused = tt.refused

			result := mcpPeopleCall(t, routes, "get_person",
				map[string]any{"organizationId": mcpPeopleOrgID, "userId": mcpPersonID})

			require.False(t, result.IsError, mcpText0(t, result))
			assert.JSONEq(t, tt.want, mcpText0(t, result))
			assert.Equal(t, "user="+mcpPersonID, routes.queries[org+"/directory"])
		})
	}

	t.Run("someone the directory doesn't list is asked about no further", func(t *testing.T) {
		routes := mcpPeopleRoutes()
		routes.responses[org+"/directory"] = `{"success":true,"data":[]}`

		result := mcpPeopleCall(t, routes, "get_person",
			map[string]any{"organizationId": mcpPeopleOrgID, "userId": mcpPersonID})

		assert.True(t, result.IsError)
		assert.Contains(t, mcpText0(t, result), "PERSON_NOT_FOUND")
		assert.Len(t, routes.queries, 1)
	})

	t.Run("other refusals are reported", func(t *testing.T) {
		routes := mcpPeopleRoutes()
		routes.refused[org+"/directory"] = "ORGANIZATION_USER_REQUIRED"

		result := mcpPeopleCall(t, routes, "get_person",
			map[string]any{"organizationId": mcpPeopleOrgID, "userId": mcpPersonID})

		assert.True(t, result.IsError)
		assert.Contains(t, mcpText0(t, result), "ORGANIZATION_USER_REQUIRED")
	})
}

func TestMCPPeopleToolsFollowOrganizations(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		tools, err := mcpDirectSession(t, &Config{OrganizationsEnabled: enabled}, &mcpRecorder{}).ListTools(t.Context(), nil)
		require.NoError(t, err)
		var names []string
		for _, tool := range tools.Tools {
			names = append(names, tool.Name)
		}
		if enabled {
			assert.Subset(t, names, []string{"get_people_filters", "find_people", "get_person"})
		} else {
			assert.NotContains(t, names, "find_people")
		}
	}
}
