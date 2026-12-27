package mcpapi

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	mcpTestKey    = "test-api-key"
	testProjectID = "6c4c4bf7-5c6f-4d3b-b1c9-9f9b4c8f5b11"
	testPageID    = "0b0a1d8e-4a57-4f4e-9f43-2d4f9b0f3a11"
	ownerUserID   = "e0a1f5c2-3b7d-4a4e-9d0e-6f1a2b3c4d5e"
)

func TestMCPInstructionsFollowFeatures(t *testing.T) {
	// what each feature adds to the instructions, the area it names and the tools it points to
	features := []struct {
		name  string
		on    func(*Config)
		words []string
	}{
		{"projects", func(c *Config) { c.FeatureProject = true },
			[]string{"projects (", "tickets", "get_project_options", "find_work_items", "get_project_report", "itemKey",
				"objectives", "incidents", "get_services"}},
		{"wikis", func(c *Config) { c.FeatureWiki = true }, []string{"wikis", "search_wiki"}},
		{"diagrams", func(c *Config) { c.FeatureDiagram = true }, []string{"diagrams", "create_diagram"}},
		{"sketchboards", func(c *Config) { c.FeatureSketchboard = true }, []string{"sketchboards", "get_sketchboard"}},
		{"health checks", func(c *Config) { c.FeatureHealthCheck = true }, []string{"health checks"}},
		{"poker", func(c *Config) { c.FeaturePoker = true }, []string{"Planning Poker"}},
		{"retros", func(c *Config) { c.FeatureRetro = true }, []string{"retrospectives"}},
		{"storyboards", func(c *Config) { c.FeatureStoryboard = true }, []string{"storyboards"}},
	}
	all := &Config{}
	for _, feature := range features {
		feature.on(all)
	}

	for _, feature := range features {
		t.Run(feature.name, func(t *testing.T) {
			only := &Config{}
			feature.on(only)
			for _, word := range feature.words {
				assert.Contains(t, mcpInstructionsFor(only), word)
				assert.Contains(t, mcpInstructionsFor(all), word)
				assert.NotContains(t, mcpInstructionsFor(&Config{}), word)
			}
		})
	}

	t.Run("what every instance has", func(t *testing.T) {
		for _, word := range []string{"teams", "check-ins", "list_teams"} {
			assert.Contains(t, mcpInstructionsFor(&Config{}), word)
		}
	})
	t.Run("fits what clients show", func(t *testing.T) {
		assert.LessOrEqual(t, len(mcpInstructionsFor(all)), 2048)
	})
}

// an agent mustn't be sent to a tool its instance doesn't have
func TestMCPTextNamesOnlyToolsThatExist(t *testing.T) {
	all := Config{FeaturePoker: true, FeatureRetro: true, FeatureStoryboard: true, FeatureHealthCheck: true,
		FeatureProject: true, FeatureWiki: true, FeatureDiagram: true, FeatureSketchboard: true}
	configs := map[string]Config{"everything": all, "nothing": {}}
	for name, off := range map[string]func(*Config){
		"no projects": func(c *Config) { c.FeatureProject = false },
		"no wikis":    func(c *Config) { c.FeatureWiki = false },
		"no retros":   func(c *Config) { c.FeatureRetro = false },
	} {
		config := all
		off(&config)
		configs[name] = config
	}
	toolName := regexp.MustCompile(`\b(list|get|find|search|create|update|add)(_[a-z]+)+\b`)

	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			tools, err := mcpDirectSession(t, &config, &mcpRecorder{}).ListTools(t.Context(), nil)
			require.NoError(t, err)
			names := make([]string, 0, len(tools.Tools))
			text := mcpInstructionsFor(&config)
			for _, tool := range tools.Tools {
				names = append(names, tool.Name)
				text += " " + tool.Description
			}
			for _, mentioned := range toolName.FindAllString(text, -1) {
				assert.Contains(t, names, mentioned)
			}
		})
	}
}
func TestMCPResponseCap(t *testing.T) {
	res := &mcpResponse{header: http.Header{}}

	_, _ = res.Write(make([]byte, mcpMaxResponseBytes))
	assert.False(t, res.tooLong)
	_, _ = res.Write([]byte("x"))

	assert.True(t, res.tooLong)
	assert.Equal(t, mcpMaxResponseBytes, res.body.Len())
	assert.Equal(t, http.StatusOK, res.code)
}

func mcpText0(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)

	return text.Text
}
