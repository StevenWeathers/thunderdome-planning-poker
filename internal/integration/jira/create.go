package jira

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most projects offered at once, more are found by searching
const containerLimit = 100

type project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Containers lists the projects matching the query, by key or name
func (c *client) Containers(ctx context.Context, query string) ([]thunderdome.Container, error) {
	jira, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	query = strings.TrimSpace(query)

	var projects []project
	if c.conn.Provider == thunderdome.ProviderJiraCloud {
		var page struct {
			Values []project `json:"values"`
		}
		// only projects the person may create issues in
		path := "project/search?action=create&orderBy=name&maxResults=100&query=" + url.QueryEscape(query)
		err = jira.Call(ctx, http.MethodGet, path, nil, &page)
		projects = page.Values
	} else {
		// Data Center lists them all and doesn't search
		err = jira.Call(ctx, http.MethodGet, "project", nil, &projects)
		lower := strings.ToLower(query)
		projects = slices.DeleteFunc(projects, func(p project) bool {
			return !strings.Contains(strings.ToLower(p.Key+" "+p.Name), lower)
		})
	}
	if err != nil {
		return nil, translate(err)
	}

	containers := make([]thunderdome.Container, 0, min(len(projects), containerLimit))
	for _, p := range projects[:min(len(projects), containerLimit)] {
		containers = append(containers, thunderdome.Container{Key: p.Key, Name: p.Name})
	}

	return containers, nil
}

// IssueTypes lists a project's kinds of issue, leaving out sub-tasks which need a parent
func (c *client) IssueTypes(ctx context.Context, containerKey string) ([]thunderdome.IssueType, error) {
	jira, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	var found struct {
		IssueTypes []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Subtask bool   `json:"subtask"`
		} `json:"issueTypes"`
	}
	if err := jira.Call(ctx, http.MethodGet, "project/"+url.PathEscape(containerKey), nil, &found); err != nil {
		return nil, translate(err)
	}

	types := make([]thunderdome.IssueType, 0, len(found.IssueTypes))
	for _, t := range found.IssueTypes {
		if !t.Subtask {
			types = append(types, thunderdome.IssueType{ID: t.ID, Name: t.Name})
		}
	}

	return types, nil
}

// Create makes an issue
func (c *client) Create(ctx context.Context, issue thunderdome.NewIssue) (thunderdome.ExternalIssue, error) {
	var made thunderdome.ExternalIssue
	jira, err := c.open(ctx)
	if err != nil {
		return made, err
	}

	fields := map[string]any{
		"project":   map[string]string{"key": issue.ContainerKey},
		"issuetype": map[string]string{"id": issue.TypeID},
		"summary":   issue.Title,
	}
	if issue.Description != "" {
		if c.conn.Provider == thunderdome.ProviderJiraCloud {
			fields["description"] = document(issue.Description)
		} else {
			fields["description"] = wikiText(issue.Description)
		}
	}

	var answer struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}
	if err := jira.Call(ctx, http.MethodPost, "issue", map[string]any{"fields": fields}, &answer); err != nil {
		return made, translate(err)
	}
	if !issueID.MatchString(answer.ID) || !issueKey.MatchString(answer.Key) {
		return made, errors.New("no issue in response")
	}

	return thunderdome.ExternalIssue{
		ID: answer.ID, Key: answer.Key, ContainerKey: issue.ContainerKey, Title: issue.Title, URL: c.browseURL(answer.Key),
	}, nil
}

// document is plain text in Jira Cloud's document format, where text is never read as markup. Blank lines separate
// paragraphs.
func document(text string) map[string]any {
	paragraphs := []any{}
	for _, block := range strings.Split(text, "\n\n") {
		content := []any{}
		for i, line := range strings.Split(strings.Trim(block, "\n"), "\n") {
			if i > 0 {
				content = append(content, map[string]any{"type": "hardBreak"})
			}
			// the format has no empty text
			if line != "" {
				content = append(content, map[string]any{"type": "text", "text": line})
			}
		}
		if len(content) > 0 {
			paragraphs = append(paragraphs, map[string]any{"type": "paragraph", "content": content})
		}
	}

	return map[string]any{"type": "doc", "version": 1, "content": paragraphs}
}

// stops Jira Data Center reading text as macros, links or embedded files
var wikiEscaper = strings.NewReplacer(`{`, `\{`, `[`, `\[`, `!`, `\!`)

func wikiText(text string) string {
	return wikiEscaper.Replace(text)
}
