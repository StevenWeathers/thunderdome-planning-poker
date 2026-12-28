package mcpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type mcpListTestCasesInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	Archived  bool   `json:"archived,omitempty" jsonschema:"the archived cases instead of those in use"`
	Offset    int    `json:"offset,omitempty" jsonschema:"cases to skip, the nextOffset of the answer before"`
}

type mcpTestCaseInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	CaseID    string `json:"caseId" jsonschema:"the test case ID, from list_test_cases"`
}

type mcpCreateTestCaseInput struct {
	ProjectID     string                 `json:"projectId" jsonschema:"the project ID"`
	Title         string                 `json:"title" jsonschema:"what is checked"`
	FolderID      string                 `json:"folderId,omitempty" jsonschema:"from list_test_folders, left out for the top level"`
	Preconditions string                 `json:"preconditions,omitempty" jsonschema:"HTML of what has to be true first"`
	Steps         []thunderdome.TestStep `json:"steps,omitempty" jsonschema:"each an action and its expected result, both HTML"`
	Priority      string                 `json:"priority,omitempty" jsonschema:"low, medium (the default), high or critical"`
	Labels        []string               `json:"labels,omitempty"`
}

type mcpUpdateTestCaseInput struct {
	mcpTestCaseInput
	Title         *string                 `json:"title,omitempty"`
	FolderID      *string                 `json:"folderId,omitempty" jsonschema:"empty for the top level"`
	Preconditions *string                 `json:"preconditions,omitempty" jsonschema:"HTML"`
	Steps         *[]thunderdome.TestStep `json:"steps,omitempty" jsonschema:"replaces every step"`
	Priority      *string                 `json:"priority,omitempty" jsonschema:"low, medium, high or critical"`
	Labels        *[]string               `json:"labels,omitempty" jsonschema:"replaces every label"`
}

type mcpLinkTestCaseInput struct {
	mcpTestCaseInput
	ItemID string `json:"itemId" jsonschema:"the work item the case checks"`
}

type mcpTestPlanInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	PlanID    string `json:"planId" jsonschema:"the test plan ID, from list_test_plans"`
}

type mcpCreateTestPlanInput struct {
	ProjectID string   `json:"projectId" jsonschema:"the project ID"`
	Name      string   `json:"name"`
	ReleaseID string   `json:"releaseId,omitempty" jsonschema:"the release it is for, not with sprintId"`
	SprintID  string   `json:"sprintId,omitempty" jsonschema:"the sprint it is for, not with releaseId"`
	CaseIDs   []string `json:"caseIds,omitempty" jsonschema:"the cases to run"`
}

type mcpCreateTestRunInput struct {
	mcpTestPlanInput
	Build       string `json:"build,omitempty" jsonschema:"the build being tested"`
	Environment string `json:"environment,omitempty" jsonschema:"where it is tested"`
}

type mcpTestRunInput struct {
	ProjectID string `json:"projectId" jsonschema:"the project ID"`
	RunID     string `json:"runId" jsonschema:"the test run ID, from get_test_plan"`
}

type mcpTestRunCaseInput struct {
	mcpTestRunInput
	CaseID string `json:"caseId" jsonschema:"the test case ID, from get_test_run"`
}

type mcpRecordTestResultInput struct {
	mcpTestRunCaseInput
	Status   string `json:"status" jsonschema:"passed, failed, blocked or skipped"`
	Note     string `json:"note,omitempty" jsonschema:"HTML of what was seen"`
	Revision int    `json:"revision" jsonschema:"the case revision that was followed, from get_test_run_case"`
}

// mcpTestCasesPage is how many test cases one answer lists
const mcpTestCasesPage = 200

// testsPath is the REST path of something of a project's tests, the IDs given being escaped into it
func testsPath(projectID string, parts ...string) (string, error) {
	path := "/projects/" + url.PathEscape(projectID)
	if projectID == "" {
		return "", errors.New("give projectId")
	}
	for index, part := range parts {
		// every second part is an ID
		if index%2 == 1 {
			if part == "" {
				return "", errors.New("give the ID of " + parts[index-1])
			}
			part = url.PathEscape(part)
		}
		path += "/" + part
	}

	return path, nil
}

// onTests makes a request on something of a project's tests
func (c *mcpCaller) onTests(ctx context.Context, method string, body any, projectID string, parts ...string,
) (*mcp.CallToolResult, any, error) {
	path, err := testsPath(projectID, parts...)
	if err != nil {
		return nil, nil, err
	}

	return mcpText(c.call(ctx, method, path, nil, body))
}

// addTestTools adds the tools for the test cases, plans, runs and results of projects. The routes they call check who
// may do what.
func (c *mcpCaller) addTestTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	// clients ask before writes, so what an agent read can't be copied into another project unseen
	creates := &mcp.ToolAnnotations{DestructiveHint: new(true)}
	changes := &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_test_folders", Description: "List the folders a project's test cases are kept in", Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpProjectInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-folders")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_test_cases",
		Description: "List a project's test cases by title, without their steps",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpListTestCasesInput) (*mcp.CallToolResult, any, error) {
		path, err := testsPath(in.ProjectID, "test-cases")
		if err != nil {
			return nil, nil, err
		}
		var cases []*thunderdome.TestCaseSummary
		query := url.Values{"archived": {strconv.FormatBool(in.Archived)}}
		if _, err := c.getDataUpTo(ctx, mcpMaxDrawingBytes, path, query, &cases); err != nil {
			return nil, nil, err
		}
		from := min(max(in.Offset, 0), len(cases))
		to := min(from+mcpTestCasesPage, len(cases))
		next := 0
		if to < len(cases) {
			next = to
		}

		return mcpJSON(struct {
			TestCases  []*thunderdome.TestCaseSummary `json:"testCases"`
			NextOffset int                            `json:"nextOffset,omitempty"`
		}{cases[from:to], next})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_test_case",
		Description: "Get a test case with its preconditions and steps",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTestCaseInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-cases", in.CaseID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_test_case", Description: "Write a test case", Annotations: creates,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateTestCaseInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodPost, thunderdome.TestCaseInput{
			Title: in.Title, FolderID: in.FolderID, Preconditions: in.Preconditions, Steps: in.Steps,
			Priority: in.Priority, Labels: in.Labels,
		}, in.ProjectID, "test-cases")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_test_case", Description: "Change a test case. What is left out stays as it is",
		Annotations: changes,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpUpdateTestCaseInput) (*mcp.CallToolResult, any, error) {
		path, err := testsPath(in.ProjectID, "test-cases", in.CaseID)
		if err != nil {
			return nil, nil, err
		}
		// the route saves the whole case, so what isn't given is read first
		var saved thunderdome.TestCaseInput
		if _, err := c.getData(ctx, path, nil, &saved); err != nil {
			return nil, nil, err
		}
		set(&saved.Title, in.Title)
		set(&saved.FolderID, in.FolderID)
		set(&saved.Preconditions, in.Preconditions)
		set(&saved.Steps, in.Steps)
		set(&saved.Priority, in.Priority)
		set(&saved.Labels, in.Labels)

		return mcpText(c.call(ctx, http.MethodPut, path, nil, saved))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "link_test_case", Description: "Link a test case to a work item it checks", Annotations: changes,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpLinkTestCaseInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodPost, thunderdome.TestItemLinkInput{ItemID: in.ItemID},
			in.ProjectID, "test-cases", in.CaseID, "items")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_test_plans", Description: "List a project's test plans, newest first", Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpProjectInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-plans")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_test_plan",
		Description: "Get a test plan with its cases and its runs, each with its result counts",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTestPlanInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-plans", in.PlanID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_test_plan", Description: "Make a test plan, a list of cases to run", Annotations: creates,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateTestPlanInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodPost, thunderdome.TestPlanInput{
			Name: in.Name, ReleaseID: in.ReleaseID, SprintID: in.SprintID, CaseIDs: in.CaseIDs,
		}, in.ProjectID, "test-plans")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_test_run", Description: "Start a run of a test plan", Annotations: creates,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateTestRunInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodPost,
			thunderdome.TestRunInput{Build: in.Build, Environment: in.Environment},
			in.ProjectID, "test-plans", in.PlanID, "runs")
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_test_run",
		Description: "Get a test run with where each of its cases stands",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTestRunInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-runs", in.RunID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_test_run_case",
		Description: "Get one case of a test run with its steps and the results recorded for it",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTestRunCaseInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodGet, nil, in.ProjectID, "test-runs", in.RunID, "cases", in.CaseID)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "record_test_result",
		Description: "Record the result of a case in an open test run. Only record what was really checked: " +
			"Thunderdome doesn't run tests",
		Annotations: creates,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRecordTestResultInput) (*mcp.CallToolResult, any, error) {
		return c.onTests(ctx, http.MethodPost,
			thunderdome.TestResultInput{Status: in.Status, Note: in.Note, Revision: in.Revision},
			in.ProjectID, "test-runs", in.RunID, "cases", in.CaseID, "results")
	})
}
