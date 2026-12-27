package mcpapi

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPSessionAttachments(t *testing.T) {
	routes := &diagramRoutes{answer: `{"data":{"attachments":[],"restricted":1}}`}
	session := mcpDirectSession(t, &Config{FeatureWiki: true, FeatureRetro: true, FeatureStoryboard: true,
		FeaturePoker: true}, routes)

	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "of a retro", args: map[string]any{"retroId": "r"}, want: "GET /api/retros/r/attachments"},
		{name: "of a storyboard", args: map[string]any{"storyboardId": "s"}, want: "GET /api/storyboards/s/attachments"},
		{name: "of a game as a whole", args: map[string]any{"gameId": "g"}, want: "GET /api/battles/g/attachments"},
		{name: "of a story", args: map[string]any{"gameId": "g", "storyId": "p"},
			want: "GET /api/battles/g/plans/p/attachments"},
		{name: "of nothing", args: map[string]any{}},
		{name: "of two sessions", args: map[string]any{"retroId": "r", "gameId": "g"}},
		{name: "of a story without its game", args: map[string]any{"retroId": "r", "storyId": "p"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes.path = ""
			result, err := session.CallTool(t.Context(),
				&mcp.CallToolParams{Name: "get_session_attachments", Arguments: tt.args})
			require.NoError(t, err)

			assert.Equal(t, tt.want, routes.path)
			assert.Equal(t, tt.want == "", result.IsError, mcpText0(t, result))
		})
	}
}
