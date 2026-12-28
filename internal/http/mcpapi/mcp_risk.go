package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mcpListRisksInput struct {
	mcpProjectOrOwnerInput
	State  string `json:"state,omitempty" jsonschema:"open (the default), closed or all"`
	Offset int    `json:"offset,omitempty" jsonschema:"risks to skip, the nextOffset of the answer before"`
}

type mcpRiskInput struct {
	mcpProjectOrOwnerInput
	RiskID string `json:"riskId" jsonschema:"the risk ID, from list_risks"`
}

type mcpAddRiskInput struct {
	mcpProjectOrOwnerInput
	Title          string `json:"title" jsonschema:"what might go wrong"`
	Likelihood     int    `json:"likelihood" jsonschema:"1 rare to 5 almost certain"`
	Impact         int    `json:"impact" jsonschema:"1 minimal to 5 severe"`
	Description    string `json:"description,omitempty"`
	Response       string `json:"response,omitempty" jsonschema:"avoid, mitigate, transfer or accept"`
	MitigationPlan string `json:"mitigationPlan,omitempty"`
	OwnerID        string `json:"ownerId,omitempty" jsonschema:"the user ID of who owns it, a member of where it is registered"`
	ReviewDate     string `json:"reviewDate,omitempty" jsonschema:"when to look at it again, YYYY-MM-DD"`
}

type mcpUpdateRiskInput struct {
	mcpRiskInput
	Title          *string `json:"title,omitempty"`
	Likelihood     *int    `json:"likelihood,omitempty" jsonschema:"1 rare to 5 almost certain"`
	Impact         *int    `json:"impact,omitempty" jsonschema:"1 minimal to 5 severe"`
	Description    *string `json:"description,omitempty"`
	Response       *string `json:"response,omitempty" jsonschema:"avoid, mitigate, transfer, accept or empty"`
	MitigationPlan *string `json:"mitigationPlan,omitempty"`
	OwnerID        *string `json:"ownerId,omitempty" jsonschema:"the user ID of who owns it, empty for no one"`
	ReviewDate     *string `json:"reviewDate,omitempty" jsonschema:"YYYY-MM-DD, or empty for none"`
}

// mcpRisk is a risk of a list, in short
type mcpRisk struct {
	ID         string                 `json:"id"`
	Title      string                 `json:"title"`
	Likelihood int                    `json:"likelihood"`
	Impact     int                    `json:"impact"`
	Score      int                    `json:"score"`
	Band       string                 `json:"band"`
	Response   string                 `json:"response,omitempty"`
	OwnerName  string                 `json:"ownerName,omitempty"`
	ReviewDate string                 `json:"reviewDate,omitempty"`
	ClosedAt   *time.Time             `json:"closedAt,omitempty"`
	Source     thunderdome.RiskSource `json:"source"`
}

// mcpRisksPage is how many risks one answer lists
const mcpRisksPage = 200

func (in mcpRiskInput) risk(projects bool, rest string) (string, error) {
	if in.RiskID == "" {
		return "", errors.New("give riskId")
	}

	return in.path(projects, "/risks/"+url.PathEscape(in.RiskID)+rest)
}

// onRisk makes the request on one risk
func (c *mcpCaller) onRisk(ctx context.Context, method string, in mcpRiskInput, rest string,
) (*mcp.CallToolResult, any, error) {
	path, err := in.risk(c.config.FeatureProject, rest)
	if err != nil {
		return nil, nil, err
	}

	return mcpText(c.call(ctx, method, path, nil, nil))
}

// addRiskTools adds the tools to read and keep the risk registers of projects, teams, departments and organizations.
// The routes they call check who may do what.
func (c *mcpCaller) addRiskTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_risks",
		Description: "List the risks (the risk register: what might go wrong) of a project, team, department or " +
			"organization, highest score first, those registered below it among them. source says where each is " +
			"registered: change it there",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpListRisksInput) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config.FeatureProject, "/risks")
		if err != nil {
			return nil, nil, err
		}
		query := url.Values{}
		if in.State != "" {
			query.Set("state", in.State)
		}
		var list struct {
			Risks []mcpRisk `json:"risks"`
		}
		if _, err := c.getDataUpTo(ctx, mcpMaxDrawingBytes, path, query, &list); err != nil {
			return nil, nil, err
		}
		from := min(max(in.Offset, 0), len(list.Risks))
		to := min(from+mcpRisksPage, len(list.Risks))
		next := 0
		if to < len(list.Risks) {
			next = to
		}

		return mcpJSON(struct {
			Risks      []mcpRisk `json:"risks"`
			NextOffset int       `json:"nextOffset,omitempty"`
		}{list.Risks[from:to], next})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_risk",
		Description: "Get one risk with its description, mitigation plan, owner, labels and what you may do with it",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRiskInput) (*mcp.CallToolResult, any, error) {
		return c.onRisk(ctx, http.MethodGet, in, "")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_risk",
		Description: "Register a risk with a project, team, department or organization",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpAddRiskInput) (*mcp.CallToolResult, any, error) {
		path, err := in.path(c.config.FeatureProject, "/risks")
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.call(ctx, http.MethodPost, path, nil, thunderdome.RiskInput{
			Title: in.Title, Description: in.Description, Likelihood: in.Likelihood, Impact: in.Impact,
			Response: in.Response, MitigationPlan: in.MitigationPlan, OwnerID: in.OwnerID, ReviewDate: in.ReviewDate,
		}))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_risk",
		Description: "Change a risk. What is left out stays as it is",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpUpdateRiskInput) (*mcp.CallToolResult, any, error) {
		path, err := in.risk(c.config.FeatureProject, "")
		if err != nil {
			return nil, nil, err
		}
		// the route saves the whole risk, so what isn't given is read first. Labels left out are kept.
		var saved thunderdome.RiskInput
		if _, err := c.getData(ctx, path, nil, &saved); err != nil {
			return nil, nil, err
		}
		saved.LabelIDs, saved.Origin = nil, nil
		set(&saved.Title, in.Title)
		set(&saved.Likelihood, in.Likelihood)
		set(&saved.Impact, in.Impact)
		set(&saved.Description, in.Description)
		set(&saved.Response, in.Response)
		set(&saved.MitigationPlan, in.MitigationPlan)
		set(&saved.OwnerID, in.OwnerID)
		set(&saved.ReviewDate, in.ReviewDate)

		return mcpText(c.call(ctx, http.MethodPut, path, nil, saved))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "close_risk",
		Description: "Close a risk that no longer needs watching. It can be reopened",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRiskInput) (*mcp.CallToolResult, any, error) {
		return c.onRisk(ctx, http.MethodPost, in, "/close")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "reopen_risk",
		Description: "Reopen a closed risk",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRiskInput) (*mcp.CallToolResult, any, error) {
		return c.onRisk(ctx, http.MethodPost, in, "/reopen")
	})
}

// set replaces the value with what is given, when something is
func set[T any](value *T, given *T) {
	if given != nil {
		*value = *given
	}
}
