package http

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpWikiOwnerInput names whose wiki it is, as a search result does: the most specific ID given is used
type mcpWikiOwnerInput struct {
	ProjectID      string `json:"projectId,omitempty" jsonschema:"the project whose wiki it is"`
	TeamID         string `json:"teamId,omitempty" jsonschema:"the team whose wiki it is, when no projectId is given"`
	DepartmentID   string `json:"departmentId,omitempty" jsonschema:"the department whose wiki it is, which needs organizationId"`
	OrganizationID string `json:"organizationId,omitempty" jsonschema:"the organization whose wiki it is, when nothing narrower is given"`
}

type mcpWikiPageInput struct {
	mcpWikiOwnerInput
	PageID string `json:"pageId" jsonschema:"the wiki page ID"`
}

type mcpWikiSearchInput struct {
	Query  string `json:"query" jsonschema:"words to find in page titles and text, all of which a page must have"`
	Limit  int    `json:"limit,omitempty" jsonschema:"most pages to return, defaults to 20"`
	Offset int    `json:"offset,omitempty" jsonschema:"pages to skip"`
}

// wikiPages is the REST path of the pages of the wiki named
func (in mcpWikiOwnerInput) wikiPages(projects bool) (string, error) {
	switch {
	case in.ProjectID != "":
		if !projects {
			return "", errors.New("projects are not available")
		}
		return "/projects/" + url.PathEscape(in.ProjectID) + "/wiki/pages", nil
	case in.TeamID != "":
		return "/teams/" + url.PathEscape(in.TeamID) + "/wiki/pages", nil
	case in.DepartmentID != "" && in.OrganizationID == "":
		return "", errors.New("organizationId is needed with departmentId")
	case in.DepartmentID != "":
		return "/organizations/" + url.PathEscape(in.OrganizationID) + "/departments/" +
			url.PathEscape(in.DepartmentID) + "/wiki/pages", nil
	case in.OrganizationID != "":
		return "/organizations/" + url.PathEscape(in.OrganizationID) + "/wiki/pages", nil
	default:
		return "", errors.New("give projectId, teamId, departmentId or organizationId")
	}
}

// addWikiTools adds the read only tools for wikis
func (c *mcpCaller) addWikiTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "search_wiki",
		Description: "Find wiki pages by words in their title or text, across every wiki the person can read, with " +
			"the IDs get_wiki_page takes",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiSearchInput) (*mcp.CallToolResult, any, error) {
		query := pageQuery(in.Limit, in.Offset)
		query.Set("q", strings.TrimSpace(in.Query))

		return mcpText(c.call(ctx, http.MethodGet, "/users/"+url.PathEscape(c.userID)+"/wiki-search", query, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_wiki_pages",
		Description: "List the pages of a project's, team's, department's or organization's wiki, with their parents",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiOwnerInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_wiki_page",
		Description: "Get a wiki page with its text, naming the wiki it is in",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiPageInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}
		if in.PageID == "" {
			return nil, nil, errors.New("give pageId")
		}

		return mcpText(c.call(ctx, http.MethodGet, path+"/"+url.PathEscape(in.PageID), nil, nil))
	})
}
