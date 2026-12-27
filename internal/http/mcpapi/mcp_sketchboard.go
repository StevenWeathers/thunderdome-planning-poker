package mcpapi

import (
	"context"
	"errors"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mcpListSketchboardsInput struct {
	mcpProjectOrOwnerInput
	Search string `json:"search,omitempty" jsonschema:"only those whose name, description or writing hold this"`
}

type mcpSketchboardInput struct {
	mcpProjectOrOwnerInput
	SketchboardID string `json:"sketchboardId" jsonschema:"the sketchboard ID, from list_sketchboards"`
}

// mcpSketchboard is a sketchboard without what only the app has a use for
type mcpSketchboard struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"projectId,omitempty"`
	TeamID         string    `json:"teamId,omitempty"`
	DepartmentID   string    `json:"departmentId,omitempty"`
	OrganizationID string    `json:"organizationId,omitempty"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	ElementCount   int       `json:"elementCount"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// mcpSketchElement is what an element is, says, joins and takes up. How it is drawn, such as the points of a pen stroke,
// is left out: it says little to an agent and would fill what it can read.
type mcpSketchElement struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	// Angle stays as it is, being in radians
	Angle     float64 `json:"angle,omitempty"`
	Text      string  `json:"text,omitempty"`
	From      string  `json:"from,omitempty"`
	To        string  `json:"to,omitempty"`
	Group     string  `json:"group,omitempty"`
	Color     string  `json:"color,omitempty"`
	Fill      string  `json:"fill,omitempty"`
	Link      string  `json:"link,omitempty"`
	LinkLabel string  `json:"linkLabel,omitempty"`
}

func summarizeSketchboard(s thunderdome.Sketchboard) mcpSketchboard {
	return mcpSketchboard{
		ID: s.ID, ProjectID: s.ProjectID, TeamID: s.TeamID, DepartmentID: s.DepartmentID,
		OrganizationID: s.OrganizationID, Name: s.Name, Description: s.Description, ElementCount: s.ElementCount,
		UpdatedAt: s.UpdatedAt,
	}
}

func sketchElements(elements []*thunderdome.SketchElement) []mcpSketchElement {
	whole := func(v float64) int { return int(math.Round(v)) }
	list := make([]mcpSketchElement, len(elements))
	for i, e := range elements {
		list[i] = mcpSketchElement{
			ID: e.ID, Type: e.Type, X: whole(e.X), Y: whole(e.Y), W: whole(e.W), H: whole(e.H), Angle: e.Angle,
			Text: e.Text, From: e.From, To: e.To, Group: e.Group, Color: e.Color, Fill: e.Fill,
			Link: e.Link, LinkLabel: e.LinkLabel,
		}
	}

	return list
}

// addSketchboardTools adds the tools to read the sketchboards of projects, teams, departments and organizations
func (c *mcpCaller) addSketchboardTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_sketchboards",
		Description: "List the sketchboards (whiteboards and wireframes) of a project, team, department or " +
			"organization with their IDs and how much is on each",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpListSketchboardsInput) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config.FeatureProject, "/sketchboards")
		if err != nil {
			return nil, nil, err
		}
		query := url.Values{}
		if search := strings.TrimSpace(in.Search); search != "" {
			query.Set("search", search)
		}
		var boards []thunderdome.Sketchboard
		if _, err := c.getData(ctx, path, query, &boards); err != nil {
			return nil, nil, err
		}
		list := make([]mcpSketchboard, len(boards))
		for i, board := range boards {
			list[i] = summarizeSketchboard(board)
		}

		return mcpJSON(list)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_sketchboard",
		Description: "Get what is on one sketchboard now, back to front: shapes, frames, notes, text, lines, arrows, " +
			"pen strokes and pictures, with what they say and link to. x and y are the top left, w and h the size; " +
			"of a line or arrow x and y are its start and w and h the offset to its end. from and to are the elements " +
			"its ends are attached to, and angle is in radians. Pen strokes and pictures give only where they are",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpSketchboardInput) (*mcp.CallToolResult, any, error) {
		if in.SketchboardID == "" {
			return nil, nil, errors.New("give sketchboardId")
		}
		path, err := in.path(c.config.FeatureProject, "/sketchboards/"+url.PathEscape(in.SketchboardID))
		if err != nil {
			return nil, nil, err
		}
		var board thunderdome.Sketchboard
		if _, err := c.getData(ctx, path, nil, &board); err != nil {
			return nil, nil, err
		}

		return mcpJSON(struct {
			mcpSketchboard
			Background string             `json:"background,omitempty"`
			Elements   []mcpSketchElement `json:"elements"`
		}{summarizeSketchboard(board), board.Background, sketchElements(board.Elements)})
	})
}
