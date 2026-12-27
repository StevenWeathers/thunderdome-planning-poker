package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// the tools below only read the goals, plans, services and incidents of the instances with projects on

// mcpOwnerInput names whose it is: the most specific ID given is used
type mcpOwnerInput struct {
	TeamID         string `json:"teamId,omitempty" jsonschema:"the team whose it is"`
	DepartmentID   string `json:"departmentId,omitempty" jsonschema:"the department whose it is, when no teamId is given, which needs organizationId"`
	OrganizationID string `json:"organizationId,omitempty" jsonschema:"the organization whose it is, when nothing narrower is given"`
}

type mcpObjectivesInput struct {
	mcpOwnerInput
	ObjectiveID string `json:"objectiveId,omitempty" jsonschema:"one objective with its check-ins, otherwise the owner's are listed"`
}

type mcpInitiativesInput struct {
	mcpOwnerInput
	InitiativeID string `json:"initiativeId,omitempty" jsonschema:"one initiative with its work, otherwise the owner's are listed"`
}

type mcpServicesInput struct {
	mcpOwnerInput
	ProjectID string `json:"projectId,omitempty" jsonschema:"the services of a project, instead of an owner"`
	ServiceID string `json:"serviceId,omitempty" jsonschema:"one service of the owner, with what it depends on"`
}

type mcpIncidentInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	ItemID    string `json:"itemId" jsonschema:"the work item ID of the incident"`
}

// path is the REST path of a collection the owner has
func (in mcpOwnerInput) path(collection string) (string, error) {
	switch {
	case in.TeamID != "":
		return "/teams/" + url.PathEscape(in.TeamID) + collection, nil
	case in.DepartmentID != "" && in.OrganizationID == "":
		return "", errors.New("organizationId is needed with departmentId")
	case in.DepartmentID != "":
		return "/organizations/" + url.PathEscape(in.OrganizationID) + "/departments/" +
			url.PathEscape(in.DepartmentID) + collection, nil
	case in.OrganizationID != "":
		return "/organizations/" + url.PathEscape(in.OrganizationID) + collection, nil
	default:
		return "", errors.New("give teamId, departmentId or organizationId")
	}
}

// mcpProjectOrOwnerInput names whose something is, a project being one that may: the most specific ID given is used
type mcpProjectOrOwnerInput struct {
	ProjectID string `json:"projectId,omitempty" jsonschema:"the project whose it is"`
	mcpOwnerInput
}

// path is the REST path of the owner, followed by the rest
func (in mcpProjectOrOwnerInput) path(projects bool, rest string) (string, error) {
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

// owned gets the owner's collection, or one of it when an ID is given
func (c *mcpCaller) owned(
	ctx context.Context, owner mcpOwnerInput, collection string, id string,
) (*mcp.CallToolResult, any, error) {
	path, err := owner.path(collection)
	if err != nil {
		return nil, nil, err
	}
	if id != "" {
		path += "/" + url.PathEscape(id)
	}

	return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
}

// addDeliveryTools adds the tools for goals, initiatives, services and incidents
func (c *mcpCaller) addDeliveryTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_objectives",
		Description: "Get the objectives and key results (OKRs, goals) of a team, department or organization with " +
			"their progress and status, or one objective",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpObjectivesInput) (*mcp.CallToolResult, any, error) {
		return c.owned(ctx, in.mcpOwnerInput, "/objectives", in.ObjectiveID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_initiatives",
		Description: "Get the initiatives (cross-project efforts on a roadmap or quarterly plan) of a team, department " +
			"or organization with their dates, status and progress, or one initiative",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpInitiativesInput) (*mcp.CallToolResult, any, error) {
		return c.owned(ctx, in.mcpOwnerInput, "/initiatives", in.InitiativeID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_services",
		Description: "Get the service catalog (systems and components, who runs them and how critical they are) of a " +
			"project, team, department or organization, or one service",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpServicesInput) (*mcp.CallToolResult, any, error) {
		if in.ProjectID == "" {
			return c.owned(ctx, in.mcpOwnerInput, "/services", in.ServiceID)
		}
		if in.ServiceID != "" {
			return nil, nil, errors.New("give serviceId with the owner of the service, not projectId")
		}

		return mcpText(c.call(ctx, http.MethodGet, "/projects/"+url.PathEscape(in.ProjectID)+"/services", nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_incident",
		Description: "Get what happened in an incident (outage): severity, times, affected services, timeline, follow " +
			"up actions and its postmortem page. To list incidents use get_project_report with incidents",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpIncidentInput) (*mcp.CallToolResult, any, error) {
		base := "/projects/" + url.PathEscape(in.ProjectID) + "/items/" + url.PathEscape(in.ItemID) + "/incident"
		incident, err := c.call(ctx, http.MethodGet, base, nil, nil)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.withExtras(ctx, incident, "incident", base,
			[]mcpExtra{{"timeline", "/events"}, {"actions", "/actions"}}))
	})
}
