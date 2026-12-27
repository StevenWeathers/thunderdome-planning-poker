package mcpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the diagrams of an owner are all answered at once, which is read here and not handed to the agent
const mcpMaxDiagramBytes = 32 << 20

// mcpDiagramOwnerInput names whose diagrams they are: the most specific ID given is used
type mcpDiagramOwnerInput struct {
	ProjectID string `json:"projectId,omitempty" jsonschema:"the project whose it is"`
	mcpOwnerInput
}

// path is the REST path of the owner, followed by the rest
func (in mcpDiagramOwnerInput) path(projects bool, rest string) (string, error) {
	if in.ProjectID != "" {
		if !projects {
			return "", errors.New("projects are not available")
		}
		return "/projects/" + url.PathEscape(in.ProjectID) + rest, nil
	}
	if in.TeamID == "" && in.DepartmentID == "" && in.OrganizationID == "" {
		return "", errors.New("give projectId, teamId, departmentId or organizationId")
	}

	return in.mcpOwnerInput.path(rest)
}

type mcpDiagramInput struct {
	mcpDiagramOwnerInput
	DiagramID string `json:"diagramId" jsonschema:"the diagram ID, from list_diagrams"`
}

type mcpCreateDiagramInput struct {
	mcpDiagramOwnerInput
	Name string `json:"name" jsonschema:"the diagram's name"`
	thunderdome.DiagramSpec
}

type mcpCreateDiagramSQLInput struct {
	mcpDiagramOwnerInput
	Name     string   `json:"name" jsonschema:"the diagram's name"`
	SQL      string   `json:"sql" jsonschema:"a PostgreSQL, MySQL or SQL Server schema, CREATE TABLE and the keys added after"`
	Tables   []string `json:"tables,omitempty" jsonschema:"the tables to draw, as the script names them, all when left out"`
	KeysOnly bool     `json:"keysOnly,omitempty" jsonschema:"leave out the columns that are not part of a key"`
}

// mcpDiagram is a diagram without its drawing
type mcpDiagram struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"projectId,omitempty"`
	TeamID         string    `json:"teamId,omitempty"`
	DepartmentID   string    `json:"departmentId,omitempty"`
	OrganizationID string    `json:"organizationId,omitempty"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	Version        int       `json:"version"`
	UpdatedAt      time.Time `json:"updatedAt"`
	Shapes         int       `json:"shapes"`
	Connectors     int       `json:"connectors"`
}

func summarize(d thunderdome.Diagram) mcpDiagram {
	return mcpDiagram{
		ID: d.ID, ProjectID: d.ProjectID, TeamID: d.TeamID, DepartmentID: d.DepartmentID,
		OrganizationID: d.OrganizationID, Name: d.Name, Description: d.Description, Version: d.Version,
		UpdatedAt: d.UpdatedAt, Shapes: len(d.Data.Nodes), Connectors: len(d.Data.Edges),
	}
}

// diagramSchema is the input of create_diagram with the values each field takes, which its Go type can't say
func diagramSchema() *jsonschema.Schema {
	schema, err := jsonschema.For[mcpCreateDiagramInput](nil)
	if err != nil {
		// only when the type can't be described, which every test would meet
		panic(err)
	}
	choose := func(object *jsonschema.Schema, field string, description string, values []string) {
		property := object.Properties[field]
		property.Description = description
		if values != nil {
			property.Enum = make([]any, len(values))
			for i, v := range values {
				property.Enum[i] = v
			}
		}
	}
	// a list that may be null has its items beside its types
	nodes, edges := schema.Properties["nodes"], schema.Properties["edges"]
	nodes.Description, edges.Description = "the shapes", "what joins them"
	node, edge := nodes.Items, edges.Items
	choose(node, "id", "a name of your own for the shape, up to 40 characters, not starting with _", nil)
	choose(node, "type", "the shape. group, swimlane, lane and c4Boundary hold other shapes. A table's text is its "+
		"name, then a line per column as name, type and PK, FK or UQ", thunderdome.DiagramSpecShapes())
	choose(node, "text", "the label, a line break between lines", nil)
	choose(node, "color", "", thunderdome.DiagramColors())
	choose(node, "caption", "a card's small line, or the description of a C4 element", nil)
	choose(node, "tech", "the technology of a C4 element", nil)
	choose(node, "parent", "the id of the group the shape is inside", nil)
	for _, field := range []string{"x", "y", "w", "h"} {
		choose(node, field, "leave out to have the shape placed and sized. Give positions for every shape or none", nil)
	}
	choose(edge, "from", "the id of the shape it starts at", nil)
	choose(edge, "to", "the id of the shape it ends at", nil)
	choose(edge, "text", "the label", nil)
	choose(edge, "route", "elbow when left out", thunderdome.DiagramRoutes())
	choose(edge, "arrows", "end when left out", thunderdome.DiagramArrows())
	choose(edge, "color", "", thunderdome.DiagramColors())
	choose(edge, "startHead", "the arrowhead at from, such as a crow's foot of a data model", thunderdome.DiagramHeads())
	choose(edge, "endHead", "the arrowhead at to", thunderdome.DiagramHeads())

	return schema
}

// diagramData reads a diagram from a route's answer
func diagramData[T any](response string) (T, error) {
	var answer struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal([]byte(response), &answer); err != nil {
		return answer.Data, fmt.Errorf("read diagram response: %w", err)
	}

	return answer.Data, nil
}

// createDiagram draws the diagram the arguments of create_diagram describe
func (c *mcpCaller) createDiagram(ctx context.Context, arguments json.RawMessage) (*mcp.CallToolResult, error) {
	var in mcpCreateDiagramInput
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	// a misspelled field would otherwise be left out without a word
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		return nil, fmt.Errorf("read the arguments: %w", err)
	}
	path, err := in.path(c.config.FeatureProject, "/diagram-spec")
	if err != nil {
		return nil, err
	}
	response, err := c.callUpTo(ctx, mcpMaxDiagramBytes, http.MethodPost,
		path, nil, struct {
			Name string `json:"name"`
			thunderdome.DiagramSpec
		}{in.Name, in.DiagramSpec})
	if err != nil {
		return nil, err
	}
	diagram, err := diagramData[thunderdome.Diagram](response)
	if err != nil {
		return nil, err
	}
	result, _, err := mcpJSON(summarize(diagram))

	return result, err
}

// addDiagramTools adds the tools to read and make the diagrams of projects, teams, departments and organizations. There is none to change one, as saving
// replaces the whole drawing.
func (c *mcpCaller) addDiagramTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	// they only add, but are marked destructive so clients ask first, as create_work_item is
	adds := &mcp.ToolAnnotations{DestructiveHint: new(true)}

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_diagrams",
		Description: "List the diagrams of a project, team, department or organization with their IDs and how much " +
			"is drawn, without the drawings",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpDiagramOwnerInput) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config.FeatureProject, "/diagrams")
		if err != nil {
			return nil, nil, err
		}
		response, err := c.callUpTo(ctx, mcpMaxDiagramBytes, http.MethodGet, path, nil, nil)
		if err != nil {
			return nil, nil, err
		}
		diagrams, err := diagramData[[]thunderdome.Diagram](response)
		if err != nil {
			return nil, nil, err
		}
		list := make([]mcpDiagram, len(diagrams))
		for i, d := range diagrams {
			list[i] = summarize(d)
		}

		return mcpJSON(list)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_diagram",
		Description: "Get one diagram with its shapes, connectors and where they are",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpDiagramInput) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config.FeatureProject, "/diagrams/"+url.PathEscape(in.DiagramID))
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})

	// added without the checks of mcp.AddTool, which don't say which shape a wrong value is on: the route's do
	server.AddTool(&mcp.Tool{
		Name: "create_diagram",
		Description: "Draw a new diagram for a project, team, department or organization, such as an architecture, flow or data model, from its shapes " +
			"and connectors. Leave out positions: it is laid out for you. It can't change a diagram that exists",
		Annotations: adds,
		InputSchema: diagramSchema(),
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := c.createDiagram(ctx, req.Params.Arguments)
		if err != nil {
			result = &mcp.CallToolResult{}
			result.SetError(err)
		}

		return result, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_diagram_from_sql",
		Description: "Draw a new data model diagram from a SQL schema, for a project or another owner. Says what of the script was " +
			"skipped or not understood. The SQL is not kept",
		Annotations: adds,
	}, func(ctx context.Context, _ *mcp.CallToolRequest,
		in mcpCreateDiagramSQLInput) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.SQL) == "" {
			return nil, nil, errors.New("give sql")
		}
		path, err := in.path(c.config.FeatureProject, "/diagram-sql")
		if err != nil {
			return nil, nil, err
		}
		response, err := c.callUpTo(ctx, mcpMaxDiagramBytes, http.MethodPost, path, nil,
			map[string]any{"name": in.Name, "sql": in.SQL, "tables": in.Tables, "keysOnly": in.KeysOnly})
		if err != nil {
			return nil, nil, err
		}
		made, err := diagramData[struct {
			Diagram thunderdome.Diagram `json:"diagram"`
			Skipped json.RawMessage     `json:"skipped"`
		}](response)
		if err != nil {
			return nil, nil, err
		}

		return mcpJSON(struct {
			mcpDiagram
			Skipped json.RawMessage `json:"skipped"`
		}{summarize(made.Diagram), made.Skipped})
	})
}
