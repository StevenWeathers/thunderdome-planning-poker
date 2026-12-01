package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// a project key is placed in a query, so nothing but a key is let through
var projectKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_]{0,99}$`)

// the most issues one page of an export holds
const exportPageSize = 100

// the custom field Jira Data Center links an issue to its epic with
const epicLinkType = "com.pyxis.greenhopper.jira:gh-epic-link"

// jiraTime is how Jira writes a moment, with an offset that has no colon
const jiraTime = "2006-01-02T15:04:05.000-0700"

type jiraPerson struct {
	AccountID    string `json:"accountId"`
	Key          string `json:"key"`
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
}

type jiraIssue struct {
	ID     string                     `json:"id"`
	Key    string                     `json:"key"`
	Fields map[string]json.RawMessage `json:"fields"`
	// RenderedFields has the descriptions as HTML
	RenderedFields struct {
		Description string `json:"description"`
	} `json:"renderedFields"`
}

type jiraField struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Schema struct {
		Type   string `json:"type"`
		Custom string `json:"custom"`
	} `json:"schema"`
}

// exportFields are the fields of this site that the standard ones don't cover, which differ between sites
type exportFields struct {
	storyPoints string
	epicLink    string
}

// Export returns a page of the issues of a project with everything an import needs, oldest first
func (c *client) Export(ctx context.Context, projectKey string, cursor string) (thunderdome.ImportPage, error) {
	if !projectKeyPattern.MatchString(projectKey) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	jira, err := c.open(ctx)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}
	custom, err := c.exportFields(ctx, jira)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	fields := []string{
		"summary", "description", "issuetype", "status", "priority", "labels", "parent", "assignee", "reporter",
		"issuelinks", "created", "updated",
	}
	for _, id := range []string{custom.storyPoints, custom.epicLink} {
		if id != "" {
			fields = append(fields, id)
		}
	}
	query := url.Values{
		"jql":        {fmt.Sprintf(`project = "%s" ORDER BY created ASC, key ASC`, projectKey)},
		"fields":     {strings.Join(fields, ",")},
		"expand":     {"renderedFields"},
		"maxResults": {strconv.Itoa(exportPageSize)},
	}

	var issues []jiraIssue
	next := ""
	if c.conn.Provider == thunderdome.ProviderJiraCloud {
		if cursor != "" {
			query.Set("nextPageToken", cursor)
		}
		var page struct {
			Issues        []jiraIssue `json:"issues"`
			NextPageToken string      `json:"nextPageToken"`
		}
		if err := jira.Call(ctx, http.MethodGet, "search/jql?"+query.Encode(), nil, &page); err != nil {
			return thunderdome.ImportPage{}, translate(err)
		}
		issues, next = page.Issues, page.NextPageToken
	} else {
		start := 0
		if cursor != "" {
			if start, err = strconv.Atoi(cursor); err != nil || start < 0 {
				return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
			}
		}
		query.Set("startAt", strconv.Itoa(start))
		var page struct {
			Issues []jiraIssue `json:"issues"`
			Total  int         `json:"total"`
		}
		if err := jira.Call(ctx, http.MethodGet, "search?"+query.Encode(), nil, &page); err != nil {
			return thunderdome.ImportPage{}, translate(err)
		}
		issues = page.Issues
		if end := start + len(issues); len(issues) > 0 && end < page.Total {
			next = strconv.Itoa(end)
		}
	}

	items := make([]thunderdome.ImportItem, 0, len(issues))
	for _, issue := range issues {
		items = append(items, c.importItem(issue, custom))
	}

	return thunderdome.ImportPage{Items: items, NextCursor: next}, nil
}

// exportFields finds this site's story points and epic link fields, whose ids differ between sites
func (c *client) exportFields(ctx context.Context, jira api) (exportFields, error) {
	var all []jiraField
	if err := jira.Call(ctx, http.MethodGet, "field", nil, &all); err != nil {
		return exportFields{}, translate(err)
	}

	var found exportFields
	for _, field := range all {
		if !customField.MatchString(field.ID) {
			continue
		}
		name := strings.ToLower(field.Name)
		switch {
		case field.Schema.Custom == epicLinkType:
			found.epicLink = field.ID
		case field.Schema.Type == "number" &&
			(field.Schema.Custom == storyPointsType || name == "story points" || name == "story point estimate"):
			// the one Jira's own boards use wins over another that is named alike
			if found.storyPoints == "" || field.Schema.Custom == storyPointsType {
				found.storyPoints = field.ID
			}
		}
	}

	return found, nil
}

func (c *client) importItem(issue jiraIssue, custom exportFields) thunderdome.ImportItem {
	item := thunderdome.ImportItem{
		ID: issue.ID, Key: issue.Key, URL: c.browseURL(issue.Key), Labels: []string{}, Links: []thunderdome.ImportLink{},
	}
	read := func(name string, out any) bool {
		raw, ok := issue.Fields[name]
		return ok && string(raw) != "null" && json.Unmarshal(raw, out) == nil
	}

	read("summary", &item.Title)
	item.DescriptionHTML = portableHTML(issue.RenderedFields.Description, c.conn.BaseURL)
	read("labels", &item.Labels)
	if item.Labels == nil {
		item.Labels = []string{}
	}

	var named struct {
		Name     string `json:"name"`
		Subtask  bool   `json:"subtask"`
		Category struct {
			Key string `json:"key"`
		} `json:"statusCategory"`
	}
	if read("issuetype", &named) {
		item.Type, item.IsSubTask = named.Name, named.Subtask
	}
	named.Category.Key = ""
	if read("status", &named) {
		item.Status = named.Name
		// Jira calls the categories new, indeterminate and done
		switch named.Category.Key {
		case "new":
			item.StatusCategory = thunderdome.ItemCategoryToDo
		case "done":
			item.StatusCategory = thunderdome.ItemCategoryDone
		default:
			item.StatusCategory = thunderdome.ItemCategoryInProgress
		}
	}
	named.Name = ""
	if read("priority", &named) {
		item.Priority = named.Name
	}

	var parent struct {
		Key string `json:"key"`
	}
	if read("parent", &parent) {
		item.ParentKey = parent.Key
	}
	if custom.epicLink != "" && item.ParentKey == "" {
		read(custom.epicLink, &item.ParentKey)
	}
	if custom.storyPoints != "" {
		var points float64
		if read(custom.storyPoints, &points) && points >= 0 {
			item.StoryPoints = strconv.FormatFloat(points, 'f', -1, 64)
		}
	}

	item.Assignee = person(issue, "assignee")
	item.Reporter = person(issue, "reporter")

	var links []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
		InwardIssue  *struct{ Key string } `json:"inwardIssue"`
		OutwardIssue *struct{ Key string } `json:"outwardIssue"`
	}
	read("issuelinks", &links)
	for _, link := range links {
		// an outward issue is the other end of a link this issue is the source of
		if link.OutwardIssue != nil {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: link.Type.Name, Key: link.OutwardIssue.Key, Outward: true})
		} else if link.InwardIssue != nil {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: link.Type.Name, Key: link.InwardIssue.Key})
		}
	}

	var moment string
	if read("created", &moment) {
		item.CreatedAt, _ = time.Parse(jiraTime, moment)
	}
	if read("updated", &moment) {
		item.UpdatedAt, _ = time.Parse(jiraTime, moment)
	}

	return item
}

// person reads who a field names, nil when nobody
func person(issue jiraIssue, field string) *thunderdome.ImportPerson {
	raw, ok := issue.Fields[field]
	if !ok || string(raw) == "null" {
		return nil
	}
	var p jiraPerson
	if json.Unmarshal(raw, &p) != nil {
		return nil
	}
	id := p.AccountID
	if id == "" {
		id = p.Key
	}
	if id == "" {
		id = p.Name
	}
	if id == "" && p.DisplayName == "" {
		return nil
	}

	return &thunderdome.ImportPerson{ID: id, Name: p.DisplayName, Email: strings.TrimSpace(p.EmailAddress)}
}
