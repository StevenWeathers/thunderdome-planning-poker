package mcpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/wikiapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// mcpMaxWikiSaveBytes is the most read of a page while saving it. A save answers with the whole page, its source and
// its HTML both, which can be far more than an agent is given, and reporting that as a failure would be wrong once the
// page is saved.
const mcpMaxWikiSaveBytes = 32 << 20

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

type mcpCreateWikiPageInput struct {
	mcpWikiOwnerInput
	Title    string  `json:"title" jsonschema:"the title of the page"`
	Markdown string  `json:"markdown" jsonschema:"the text of the page, as Markdown"`
	ParentID *string `json:"parentId,omitempty" jsonschema:"the ID of the page to put it under, at the top when left out"`
}

// mcpUpdateWikiPageInput leaves what isn't sent as it is
type mcpUpdateWikiPageInput struct {
	mcpWikiOwnerInput
	PageID   string  `json:"pageId" jsonschema:"the wiki page ID"`
	Version  int     `json:"version" jsonschema:"the version of the page that was read, from get_wiki_page"`
	Title    *string `json:"title,omitempty" jsonschema:"the new title"`
	Markdown *string `json:"markdown,omitempty" jsonschema:"the new text as Markdown, replacing all of the page's text"`
}

// mcpWikiPage is what of a page the tools read from the REST API
type mcpWikiPage struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parentId"`
	Title    string  `json:"title"`
	Format   string  `json:"format"`
	Version  int     `json:"version"`
	Markdown string  `json:"markdown,omitempty"`
	BodyHTML string  `json:"bodyHtml,omitempty"`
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

// addWikiTools adds the tools to read and write wikis
func (c *mcpCaller) addWikiTools(server *mcp.Server) {
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name: "search_wiki",
		Description: "Find wiki (documentation) pages by words in their title or text, across every wiki the person " +
			"can read, with the IDs get_wiki_page takes. Use this when the person doesn't say where a page is",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiSearchInput) (*mcp.CallToolResult, any, error) {
		query := pageQuery(in.Limit, in.Offset)
		query.Set("q", strings.TrimSpace(in.Query))

		return mcpText(c.call(ctx, http.MethodGet, "/users/"+url.PathEscape(c.userID)+"/wiki-search", query, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_wiki_pages",
		Description: "List all pages of one wiki, a project's, team's, department's or organization's, with their " +
			"parents but not their text. To find a page by its words use search_wiki",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiOwnerInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.call(ctx, http.MethodGet, path, nil, nil))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "get_wiki_page",
		Description: "Get a wiki page with its version and its text, naming the wiki it is in. markdown is the text as " +
			"Markdown, whether the page's format is rich or markdown",
		Annotations: readOnly,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpWikiPageInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}
		if in.PageID == "" {
			return nil, nil, errors.New("give pageId")
		}

		return mcpText(c.getWikiPage(ctx, path+"/"+url.PathEscape(in.PageID)))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "create_wiki_page",
		Description: "Add a new page (doc), written in Markdown, to a wiki. To change a page that exists use " +
			"update_wiki_page",
		// it only adds, but marked destructive so clients ask first, as create_work_item is
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpCreateWikiPageInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.saveWikiPage(ctx, http.MethodPost, path, wikiapi.WikiPageCreateRequestBody{
			ParentID: in.ParentID, Title: in.Title, Format: thunderdome.WikiFormatMarkdown, Markdown: in.Markdown,
		}))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "update_wiki_page",
		Description: "Change the title or text of a wiki page. Read it with get_wiki_page first: markdown replaces " +
			"all of its text, and a page saved since the version given is refused with WIKI_PAGE_CHANGED, so read it " +
			"again and redo the change. The page stays rich text or Markdown as it was",
		// it replaces what is there, so clients should ask first. Sending it again changes nothing, the version having
		// moved on
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpUpdateWikiPageInput) (*mcp.CallToolResult, any, error) {
		path, err := in.wikiPages(c.config.FeatureProject)
		if err != nil {
			return nil, nil, err
		}
		if in.PageID == "" {
			return nil, nil, errors.New("give pageId")
		}
		if in.Title == nil && in.Markdown == nil {
			return nil, nil, errors.New("give title or markdown")
		}
		body, err := c.wikiPageUpdate(ctx, path, in)
		if err != nil {
			return nil, nil, err
		}

		return mcpText(c.saveWikiPage(ctx, http.MethodPut, path+"/"+url.PathEscape(in.PageID), body))
	})
}

// wikiData calls a wiki route and reads the data it answers with
func (c *mcpCaller) wikiData(ctx context.Context, method string, path string, body any, into any) error {
	response, err := c.callUpTo(ctx, mcpMaxWikiSaveBytes, method, path, nil, body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(response), &struct {
		Data any `json:"data"`
	}{Data: into}); err != nil {
		return fmt.Errorf("read wiki response: %w", err)
	}

	return nil
}

// getWikiPage gets a page, adding the Markdown of a rich text one, which is what update_wiki_page takes
func (c *mcpCaller) getWikiPage(ctx context.Context, path string) (string, error) {
	response, err := c.call(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return "", err
	}
	var envelope struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal([]byte(response), &envelope) != nil ||
		string(envelope.Data["format"]) != `"`+thunderdome.WikiFormatRich+`"` {
		return response, nil
	}
	// read after the page, so that a save in between leaves the version behind and an update is refused
	source, err := c.call(ctx, http.MethodGet, path+"/markdown", nil, nil)
	if err != nil {
		return "", fmt.Errorf("markdown: %w", err)
	}
	if envelope.Data["markdown"], err = json.Marshal(source); err != nil {
		return "", fmt.Errorf("encode markdown: %w", err)
	}
	out, err := json.Marshal(envelope)
	if err != nil {
		return "", fmt.Errorf("encode wiki page: %w", err)
	}

	return string(out), nil
}

// wikiPageUpdate is the whole page to save for a change to some of it. A rich text page stays one, and takes Markdown
// only when nothing of what it holds, or of the Markdown, would be lost on the way.
func (c *mcpCaller) wikiPageUpdate(ctx context.Context, path string, in mcpUpdateWikiPageInput) (
	wikiapi.WikiPageUpdateRequestBody, error,
) {
	var body wikiapi.WikiPageUpdateRequestBody
	var page mcpWikiPage
	if err := c.wikiData(ctx, http.MethodGet, path+"/"+url.PathEscape(in.PageID), nil, &page); err != nil {
		return body, err
	}
	body = wikiapi.WikiPageUpdateRequestBody{Title: page.Title, Format: page.Format, Version: in.Version}
	if in.Title != nil {
		body.Title = *in.Title
	}
	// only what the format keeps is sent back, the rendered HTML of a Markdown page would count against the size a
	// request may be for nothing
	if page.Format == thunderdome.WikiFormatMarkdown {
		body.Markdown = page.Markdown
		if in.Markdown != nil {
			body.Markdown = *in.Markdown
		}
		return body, nil
	}
	body.BodyHTML = page.BodyHTML
	if in.Markdown == nil {
		return body, nil
	}

	wiki := strings.TrimSuffix(path, "/pages")
	var current wikiapi.WikiConversion
	if err := c.wikiData(ctx, http.MethodPost, wiki+"/convert",
		wikiapi.WikiConvertRequestBody{BodyHTML: page.BodyHTML}, &current); err != nil {
		return body, err
	}
	if len(current.Lost) > 0 {
		return body, fmt.Errorf("this rich text page has formatting that Markdown can't hold (%s), so its text "+
			"can only be changed in the app", strings.Join(current.Lost, ", "))
	}
	var rendered wikiapi.WikiPreview
	if err := c.wikiData(ctx, http.MethodPost, wiki+"/preview",
		wikiapi.WikiPreviewRequestBody{Format: thunderdome.WikiFormatMarkdown, Markdown: *in.Markdown}, &rendered); err != nil {
		return body, err
	}
	if len(rendered.Lost) > 0 {
		return body, fmt.Errorf("this is a rich text page, which can't hold some of the Markdown (%s), so take "+
			"that out and try again", strings.Join(rendered.Lost, ", "))
	}
	body.BodyHTML = rendered.BodyHTML

	return body, nil
}

// saveWikiPage creates or updates a page and answers with where it is now, leaving out the text the agent sent
func (c *mcpCaller) saveWikiPage(ctx context.Context, method string, path string, body any) (string, error) {
	var page mcpWikiPage
	if err := c.wikiData(ctx, method, path, body, &page); err != nil {
		return "", err
	}
	page.Markdown, page.BodyHTML = "", ""
	out, err := json.Marshal(page)
	if err != nil {
		return "", fmt.Errorf("encode wiki page: %w", err)
	}

	return string(out), nil
}
