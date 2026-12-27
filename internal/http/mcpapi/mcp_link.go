package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mcpSessionLinksInput struct {
	RetroID      string `json:"retroId,omitempty" jsonschema:"the retro ID"`
	StoryboardID string `json:"storyboardId,omitempty" jsonschema:"the storyboard ID"`
	GameID       string `json:"gameId,omitempty" jsonschema:"the Planning Poker game ID"`
	StoryID      string `json:"storyId,omitempty" jsonschema:"with gameId, the ID of the story, from get_poker_game"`
}

// path is the REST route of what one session, or one story of a game, has linked
func (in mcpSessionLinksInput) path(config *Config) (string, error) {
	var paths []string
	for _, session := range []struct {
		base, id string
		enabled  bool
	}{
		{"/retros/", in.RetroID, config.FeatureRetro},
		{"/storyboards/", in.StoryboardID, config.FeatureStoryboard},
		{"/battles/", in.GameID, config.FeaturePoker},
	} {
		if session.enabled && session.id != "" {
			paths = append(paths, session.base+url.PathEscape(session.id))
		}
	}
	if len(paths) != 1 || (in.StoryID != "" && in.GameID == "") {
		return "", errors.New("give one of retroId, storyboardId or gameId, and storyId only with gameId")
	}
	if in.StoryID != "" {
		paths[0] += "/plans/" + url.PathEscape(in.StoryID)
	}

	return paths[0] + "/links", nil
}

// linksOn reports whether there are sessions, and anything that can be linked to them
func linksOn(config *Config) bool {
	return (config.FeatureRetro || config.FeatureStoryboard || config.FeaturePoker) &&
		(config.FeatureWiki || config.FeatureDiagram || config.FeatureSketchboard)
}

// addLinkTools adds the tool to read what is linked to sessions
func (c *mcpCaller) addLinkTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_session_links",
		Description: "Get the wiki pages, diagrams and sketchboards of a retro, storyboard or Planning Poker story: " +
			"those linked to it, wiki pages linking to it, and for a story those of its work item. A game without " +
			"storyId gives only the wiki pages linking to the game. restricted counts those the person can't open. " +
			"targetId is the ID of the page, diagram or sketchboard",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpSessionLinksInput,
	) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})
}
