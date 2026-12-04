package linear

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most pages of an issue's comments that are read, which is more than are kept to have the kept ones come first
const commentPages = 6

type comment struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	User      *user     `json:"user"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type commentPage struct {
	Nodes    []comment `json:"nodes"`
	PageInfo pageInfo  `json:"pageInfo"`
}

const commentFields = `id body createdAt updatedAt user { id name email }`

const exportQuery = `query($filter: IssueFilter, $last: Int, $before: String) {
	issues(filter: $filter, last: $last, before: $before, includeArchived: true) {
		nodes {
			` + issueFields + ` description
			comments(first: 20) { nodes { ` + commentFields + ` } pageInfo { hasNextPage endCursor } }
			relations(first: 20) { nodes { type relatedIssue { identifier } } }
		}
		pageInfo { hasPreviousPage startCursor }
	}
}`

const moreCommentsQuery = `query($id: String!, $after: String) {
	issue(id: $id) { comments(first: 50, after: $after) { nodes { ` + commentFields + ` } pageInfo { hasNextPage endCursor } } }
}`

// Export returns a page of the issues of a team with everything an import needs, oldest first. Linear lists issues
// newest first and has no other order, so the list is read from its end backwards, and each page is turned around.
func (c *client) Export(ctx context.Context, team string, cursor string) (thunderdome.ImportPage, error) {
	if !teamKey.MatchString(team) || (cursor != "" && !cursorOK.MatchString(cursor)) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}

	vars := map[string]any{
		"filter": map[string]any{"team": map[string]any{"key": map[string]any{"eq": team}}}, "last": pageSize,
	}
	if cursor != "" {
		vars["before"] = cursor
	}
	var data struct {
		Issues struct {
			Nodes    []issue  `json:"nodes"`
			PageInfo pageInfo `json:"pageInfo"`
		} `json:"issues"`
	}
	if err := c.query(ctx, exportQuery, vars, &data); err != nil {
		return thunderdome.ImportPage{}, err
	}
	issues := data.Issues.Nodes
	slices.Reverse(issues)

	items := make([]thunderdome.ImportItem, len(issues))
	err := inParallel(len(issues), func(i int) error {
		comments := issues[i].Comments.Nodes
		more := issues[i].Comments.PageInfo
		for page := 1; more.HasNextPage && page < commentPages; page++ {
			var extra struct {
				Issue struct {
					Comments commentPage `json:"comments"`
				} `json:"issue"`
			}
			if err := c.query(ctx, moreCommentsQuery, map[string]any{"id": issues[i].ID, "after": more.EndCursor}, &extra); err != nil {
				return err
			}
			comments = append(comments, extra.Issue.Comments.Nodes...)
			more = extra.Issue.Comments.PageInfo
		}
		items[i] = c.importItem(issues[i], comments, more.HasNextPage)

		return nil
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	next := ""
	if data.Issues.PageInfo.HasPreviousPage {
		next = data.Issues.PageInfo.StartCursor
	}

	return thunderdome.ImportPage{Items: items, NextCursor: next}, nil
}

func (c *client) importItem(found issue, comments []comment, unread bool) thunderdome.ImportItem {
	priority, rank := found.priority()
	kind, subTask := found.kind()
	html := bodyOf(found.Description)
	item := thunderdome.ImportItem{
		ID: found.ID, Key: found.Identifier, URL: found.URL, Title: strings.TrimSpace(found.Title),
		DescriptionHTML: c.portable(html), Type: kind, IsSubTask: subTask, Priority: priority, PriorityRank: rank,
		Labels: found.labelNames(), StoryPoints: formatEstimate(found.Estimate), Links: []thunderdome.ImportLink{},
		Sprints: []thunderdome.ImportSprint{}, Releases: []thunderdome.ImportRelease{},
		Comments: []thunderdome.ImportComment{}, CommentAuthors: []thunderdome.ImportPerson{},
		Attachments: []thunderdome.ImportAttachment{}, CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
		Assignee: person(found.Assignee), Reporter: person(found.Creator),
	}
	item.DescriptionImagesHTML, item.Pictures = c.images(html)
	if found.Parent != nil {
		item.ParentKey = found.Parent.Identifier
	}

	// a state is of a kind, whatever the team calls it
	item.Status, item.StatusCategory = found.State.Name, thunderdome.ItemCategoryToDo
	switch found.State.Type {
	case "started":
		item.StatusCategory = thunderdome.ItemCategoryInProgress
	case "completed", "canceled":
		item.StatusCategory = thunderdome.ItemCategoryDone
		switch {
		case found.CompletedAt != nil:
			item.ResolvedAt = *found.CompletedAt
		case found.CanceledAt != nil:
			item.ResolvedAt = *found.CanceledAt
		}
	}

	for _, relation := range found.Relations.Nodes {
		if kind := linkKind(relation.Type); kind != "" && relation.RelatedIssue.Identifier != "" {
			item.Links = append(item.Links, thunderdome.ImportLink{
				Kind: kind, Key: relation.RelatedIssue.Identifier, Outward: true,
			})
		}
	}

	// a cycle is Linear's sprint
	if cycle := found.Cycle; cycle != nil {
		sprint := thunderdome.ImportSprint{
			ID: cycle.ID, Name: strings.TrimSpace(cycle.Name), State: thunderdome.ImportSprintFuture,
			StartDate: cycle.StartsAt, EndDate: cycle.EndsAt,
		}
		if sprint.Name == "" {
			sprint.Name = "Cycle " + strconv.Itoa(cycle.Number)
		}
		now := time.Now()
		switch {
		case cycle.CompletedAt != nil:
			sprint.State, sprint.CompleteDate = thunderdome.ImportSprintClosed, *cycle.CompletedAt
		case now.After(cycle.EndsAt):
			sprint.State = thunderdome.ImportSprintClosed
		case now.After(cycle.StartsAt):
			sprint.State = thunderdome.ImportSprintActive
		}
		item.Sprints = append(item.Sprints, sprint)
	}

	// what an issue is to be done for is a milestone of its project, or the project, which is a release here
	switch {
	case found.ProjectMilest != nil && strings.TrimSpace(found.ProjectMilest.Name) != "":
		release := thunderdome.ImportRelease{
			ID: found.ProjectMilest.ID, Name: strings.TrimSpace(found.ProjectMilest.Name),
			Description: strings.TrimSpace(found.ProjectMilest.Description),
		}
		if found.ProjectMilest.TargetDate != nil {
			if date, err := time.Parse(time.DateOnly, *found.ProjectMilest.TargetDate); err == nil {
				release.ReleaseDate = date
			}
		}
		item.Releases = append(item.Releases, release)
	case found.Project != nil && strings.TrimSpace(found.Project.Name) != "":
		item.Releases = append(item.Releases, thunderdome.ImportRelease{
			ID: found.Project.ID, Name: strings.TrimSpace(found.Project.Name),
		})
	}

	c.setComments(&item, comments, unread)

	return item
}

// linkKind is the name of a relation as the other tools' links are named, empty for one that isn't imported
func linkKind(relation string) string {
	switch relation {
	case "blocks":
		return "Blocks"
	case "duplicate":
		return "Duplicate"
	case "related", "similar":
		return "Related"
	}

	return ""
}

// person is who a user is, nil for nobody. Linear gives the email of the members of a workspace.
func person(u *user) *thunderdome.ImportPerson {
	if u == nil || (u.ID == "" && u.Name == "") {
		return nil
	}

	return &thunderdome.ImportPerson{ID: u.ID, Name: u.Name, Email: u.Email}
}

// setComments puts the comments that can be imported on the item, counting those that can't. unread is set when
// there were more than were read.
func (c *client) setComments(item *thunderdome.ImportItem, comments []comment, unread bool) {
	for _, found := range comments {
		if len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		html := bodyOf(found.Body)
		body := c.portable(html)
		if body == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{
			ID: found.ID, BodyHTML: body, Author: person(found.User), CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
		}
		if pictures, n := c.images(html); n > 0 {
			imported.ImagesHTML = pictures
			item.Pictures += n
		}
		item.Comments = append(item.Comments, imported)
		if author := imported.Author; author != nil && !hasAuthor(item.CommentAuthors, *author) {
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	// Linear doesn't count them, so what is known is that there were more
	if unread {
		item.CommentsOver++
	}
	item.CommentCount = len(item.Comments)
}

func hasAuthor(authors []thunderdome.ImportPerson, author thunderdome.ImportPerson) bool {
	for _, known := range authors {
		if known.Key() == author.Key() {
			return true
		}
	}

	return false
}
