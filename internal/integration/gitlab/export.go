package gitlab

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most pages of an issue's comments that are read, which is more than are kept to have the kept ones come first
const commentPages = 6

type note struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	System    bool      `json:"system"`
	Internal  bool      `json:"internal"`
	Author    *user     `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Export returns a page of the issues of a project with everything an import needs, oldest first
func (c *client) Export(ctx context.Context, project string, cursor string) (thunderdome.ImportPage, error) {
	if !isProject(project) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	page, err := pageOf(cursor, maxPage)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	var issues []issue
	header, err := c.get(ctx, "/projects/"+url.PathEscape(project)+"/issues", url.Values{
		"state": {"all"}, "scope": {"all"}, "order_by": {"created_at"}, "sort": {"asc"},
		"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)},
	}, &issues)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	items := make([]thunderdome.ImportItem, len(issues))
	err = inParallel(len(issues), func(i int) error {
		found := issues[i]
		if found.References.Full == "" {
			found.References.Full = project + "#" + strconv.Itoa(found.IID)
		}
		rendered, err := c.render(ctx, project, found.Description)
		if err != nil {
			return err
		}
		item := c.importItem(found, rendered)
		if found.UserNotesCount > 0 {
			notes, err := c.notes(ctx, project, found.IID)
			if err != nil {
				return err
			}
			if err := c.setComments(ctx, project, &item, notes, found.UserNotesCount); err != nil {
				return err
			}
		}
		items[i] = item

		return nil
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	return thunderdome.ImportPage{Items: items, NextCursor: nextPage(header)}, nil
}

func (c *client) importItem(found issue, rendered string) thunderdome.ImportItem {
	priority, rank := found.priority()
	html := bodyHTML(rendered, found.Description)
	item := thunderdome.ImportItem{
		ID: strconv.FormatInt(found.ID, 10), Key: found.key(c.web), URL: found.WebURL, Title: strings.TrimSpace(found.Title),
		DescriptionHTML: portableHTML(html, c.web), Type: found.kind(), Priority: priority, PriorityRank: rank,
		Labels: found.labelNames(), Links: []thunderdome.ImportLink{}, Sprints: []thunderdome.ImportSprint{},
		Releases: []thunderdome.ImportRelease{}, Comments: []thunderdome.ImportComment{},
		CommentAuthors: []thunderdome.ImportPerson{}, Attachments: []thunderdome.ImportAttachment{},
		CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt, Reporter: person(found.Author),
	}
	item.DescriptionImagesHTML, item.Pictures = imagesOf(html, c.web)
	if len(found.Assignees) > 0 {
		item.Assignee = person(&found.Assignees[0])
	}
	// weight is the estimate where GitLab has it
	if found.Weight != nil {
		item.StoryPoints = strconv.Itoa(*found.Weight)
	}

	item.Status, item.StatusCategory = "Open", thunderdome.ItemCategoryToDo
	if found.State == "closed" {
		item.Status, item.StatusCategory = "Closed", thunderdome.ItemCategoryDone
		if found.ClosedAt != nil {
			item.ResolvedAt = *found.ClosedAt
		}
	}

	// a milestone is what an issue is to be done for, which is a release here
	if m := found.Milestone; m != nil && strings.TrimSpace(m.Title) != "" {
		release := thunderdome.ImportRelease{
			ID: strconv.FormatInt(m.ID, 10), Name: strings.TrimSpace(m.Title), Description: strings.TrimSpace(m.Description),
			Released: m.State == "closed", StartDate: day(m.StartDate), ReleaseDate: day(m.DueDate),
		}
		item.Releases = append(item.Releases, release)
	}

	return item
}

// day reads the date GitLab gives, zero when there is none
func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}
	}

	return parsed
}

// person is who a user is, nil for nobody. GitLab doesn't show a person's email, so the account's own ID names them.
func person(u *user) *thunderdome.ImportPerson {
	if u == nil || u.Username == "" {
		return nil
	}
	name := strings.TrimSpace(u.Name)
	if name == "" {
		name = u.Username
	}

	return &thunderdome.ImportPerson{ID: strconv.FormatInt(u.ID, 10), Name: name}
}

// notes reads the notes of an issue, the first pages of them, oldest first
func (c *client) notes(ctx context.Context, project string, iid int) ([]note, error) {
	var all []note
	for page := 1; page <= commentPages; page++ {
		var found []note
		header, err := c.get(ctx, "/projects/"+url.PathEscape(project)+"/issues/"+strconv.Itoa(iid)+"/notes", url.Values{
			"order_by": {"created_at"}, "sort": {"asc"}, "per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)},
		}, &found)
		if err != nil {
			return nil, err
		}
		all = append(all, found...)
		if nextPage(header) == "" {
			break
		}
	}

	return all, nil
}

// setComments puts the comments that can be imported on the item, counting those that can't. total is how many
// comments GitLab says the issue has, of which those not read are counted as left out. What GitLab writes about the
// issue's own changes, such as a new label, isn't a comment.
func (c *client) setComments(ctx context.Context, project string, item *thunderdome.ImportItem, notes []note, total int,
) error {
	read := 0
	for _, found := range notes {
		if found.System {
			continue
		}
		read++
		switch {
		case found.Internal:
			// it would be seen by everyone here
			item.CommentsRestricted++
			continue
		case len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem:
			item.CommentsOver++
			continue
		}
		rendered, err := c.render(ctx, project, found.Body)
		if err != nil {
			return err
		}
		html := bodyHTML(rendered, found.Body)
		body := portableHTML(html, c.web)
		if body == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{
			ID: strconv.FormatInt(found.ID, 10), BodyHTML: body, Author: person(found.Author),
			CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
		}
		if pictures, n := imagesOf(html, c.web); n > 0 {
			imported.ImagesHTML = pictures
			item.Pictures += n
		}
		item.Comments = append(item.Comments, imported)
		if author := imported.Author; author != nil && !hasAuthor(item.CommentAuthors, *author) {
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	// comments past the pages that are read
	if unread := total - read; unread > 0 {
		item.CommentsOver += unread
	}
	item.CommentCount = len(item.Comments)

	return nil
}

func hasAuthor(authors []thunderdome.ImportPerson, author thunderdome.ImportPerson) bool {
	for _, known := range authors {
		if known.Key() == author.Key() {
			return true
		}
	}

	return false
}
