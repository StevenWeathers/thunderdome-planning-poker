package azuredevops

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// stateCategory says where a state of a kind of work item is in the flow of work. Azure DevOps puts each state in a
// category, which is what a process is changed by, so the names don't matter. Resolved work is still being checked, and
// removed work is closed without being delivered. A state it doesn't know the category of is told by its name.
func (c *client) stateCategory(ctx context.Context, project string, kind string, state string) (string, error) {
	c.lookups.Lock()
	defer c.lookups.Unlock()

	key := strings.ToLower(project + "\x00" + kind)
	categories, ok := c.states[key]
	if !ok {
		var states struct {
			Value []struct {
				Name     string `json:"name"`
				Category string `json:"category"`
			} `json:"value"`
		}
		_, err := c.get(ctx, "/"+url.PathEscape(project)+"/_apis/wit/workitemtypes/"+url.PathEscape(kind)+"/states", nil, &states)
		if err != nil && !errors.Is(err, errNotFound) {
			return "", err
		}
		categories = make(map[string]string, len(states.Value))
		for _, s := range states.Value {
			categories[strings.ToLower(s.Name)] = s.Category
		}
		if c.states == nil {
			c.states = map[string]map[string]string{}
		}
		c.states[key] = categories
	}

	switch categories[strings.ToLower(state)] {
	case "Proposed":
		return thunderdome.ItemCategoryToDo, nil
	case "InProgress", "Resolved":
		return thunderdome.ItemCategoryInProgress, nil
	case "Completed", "Removed":
		return thunderdome.ItemCategoryDone, nil
	}

	return importfile.StatusCategory(state), nil
}

type iterationNode struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	Attributes struct {
		StartDate  *time.Time `json:"startDate"`
		FinishDate *time.Time `json:"finishDate"`
	} `json:"attributes"`
	Children []iterationNode `json:"children"`
}

// iterations lists the iterations of a project as sprints by the lowercase path work items name them by, the project
// first. Iterations are the project's own, whichever teams use them.
func (c *client) iterations(ctx context.Context, project string) (map[string]thunderdome.ImportSprint, error) {
	c.lookups.Lock()
	defer c.lookups.Unlock()

	key := strings.ToLower(project)
	if sprints, ok := c.sprints[key]; ok {
		return sprints, nil
	}

	var root iterationNode
	_, err := c.get(ctx, "/"+url.PathEscape(project)+"/_apis/wit/classificationnodes/iterations", url.Values{"$depth": {"10"}}, &root)
	if err != nil && !errors.Is(err, errNotFound) {
		return nil, err
	}

	sprints := map[string]thunderdome.ImportSprint{}
	now := time.Now()
	var walk func(node iterationNode, path string)
	walk = func(node iterationNode, path string) {
		for _, child := range node.Children {
			childPath := path + `\` + child.Name
			sprint := thunderdome.ImportSprint{
				ID: child.Identifier, Name: strings.TrimSpace(child.Name), State: thunderdome.ImportSprintFuture,
			}
			if start := child.Attributes.StartDate; start != nil {
				sprint.StartDate = day(*start)
			}
			if finish := child.Attributes.FinishDate; finish != nil {
				sprint.EndDate = day(*finish)
			}
			// the last day is a whole one
			switch {
			case !sprint.EndDate.IsZero() && now.After(sprint.EndDate.AddDate(0, 0, 1)):
				sprint.State, sprint.CompleteDate = thunderdome.ImportSprintClosed, sprint.EndDate
			case !sprint.StartDate.IsZero() && now.After(sprint.StartDate):
				sprint.State = thunderdome.ImportSprintActive
			}
			if sprint.Name != "" {
				sprints[strings.ToLower(childPath)] = sprint
			}
			walk(child, childPath)
		}
	}
	walk(root, root.Name)

	if c.sprints == nil {
		c.sprints = map[string]map[string]thunderdome.ImportSprint{}
	}
	c.sprints[key] = sprints

	return sprints, nil
}

// fieldNames gives the names of fields as people read them, by the names the API knows them by. Without them a custom
// field is known by what its reference name ends in.
func (c *client) fieldNames(ctx context.Context) (map[string]string, error) {
	c.lookups.Lock()
	defer c.lookups.Unlock()

	if c.fieldsRan {
		return c.fieldName, nil
	}
	var found struct {
		Value []struct {
			ReferenceName string `json:"referenceName"`
			Name          string `json:"name"`
		} `json:"value"`
	}
	if _, err := c.get(ctx, "/_apis/wit/fields", nil, &found); err != nil && !errors.Is(err, errNotFound) {
		return nil, err
	}
	c.fieldName = make(map[string]string, len(found.Value))
	for _, field := range found.Value {
		c.fieldName[field.ReferenceName] = field.Name
	}
	c.fieldsRan = true

	return c.fieldName, nil
}
