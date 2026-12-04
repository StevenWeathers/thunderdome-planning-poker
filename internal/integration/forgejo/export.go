package forgejo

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

type comment struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	User      *user     `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Export returns a page of the issues of a repository with everything an import needs, in the order the instance
// gives them, which is the newest first. Pull requests are left out.
func (c *client) Export(ctx context.Context, repository string, cursor string) (thunderdome.ImportPage, error) {
	if !repositoryPattern.MatchString(repository) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	page, err := pageOf(cursor, maxPage)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	var found []issue
	header, err := c.get(ctx, "/repos/"+repository+"/issues", url.Values{
		"type": {"issues"}, "state": {"all"}, "page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(perPage)},
	}, &found)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}
	issues := make([]issue, 0, len(found))
	for _, item := range found {
		if item.PullRequest == nil {
			issues = append(issues, item)
		}
	}

	items := make([]thunderdome.ImportItem, len(issues))
	err = inParallel(len(issues), func(i int) error {
		rendered, err := c.render(ctx, repository, issues[i].Body)
		if err != nil {
			return err
		}
		item := c.importItem(repository, issues[i], rendered)
		if issues[i].Comments > 0 {
			comments, err := c.comments(ctx, repository, issues[i].Number)
			if err != nil {
				return err
			}
			if err := c.setComments(ctx, repository, &item, comments, issues[i].Comments); err != nil {
				return err
			}
		}
		items[i] = item

		return nil
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	next := ""
	if hasNext(header) {
		next = strconv.Itoa(page + 1)
	}

	return thunderdome.ImportPage{Items: items, NextCursor: next}, nil
}

func (c *client) importItem(repository string, found issue, rendered string) thunderdome.ImportItem {
	priority, rank := found.priority()
	html := bodyHTML(rendered, found.Body)
	item := thunderdome.ImportItem{
		ID: strconv.FormatInt(found.ID, 10), Key: found.key(repository), URL: found.HTMLURL,
		Title: strings.TrimSpace(found.Title), DescriptionHTML: portableHTML(html, c.web), Type: found.kind(),
		Priority: priority, PriorityRank: rank, Labels: found.labelNames(), Links: []thunderdome.ImportLink{},
		Sprints: []thunderdome.ImportSprint{}, Releases: []thunderdome.ImportRelease{},
		Comments: []thunderdome.ImportComment{}, CommentAuthors: []thunderdome.ImportPerson{},
		Attachments: []thunderdome.ImportAttachment{}, CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
		Reporter: person(found.User),
	}
	item.DescriptionImagesHTML, item.Pictures = imagesOf(html, c.web)
	if len(found.Assignees) > 0 {
		item.Assignee = person(&found.Assignees[0])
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
			Released: m.State == "closed",
		}
		if m.DueOn != nil {
			release.ReleaseDate = *m.DueOn
		}
		item.Releases = append(item.Releases, release)
	}

	return item
}

// person is who a user is, nil for nobody. The instance doesn't show a person's email to others, so the login names them.
func person(u *user) *thunderdome.ImportPerson {
	if u == nil || u.Login == "" {
		return nil
	}
	name := strings.TrimSpace(u.FullName)
	if name == "" {
		name = u.Login
	}

	return &thunderdome.ImportPerson{ID: u.Login, Name: name}
}

// comments reads the comments of an issue, the first pages of them
func (c *client) comments(ctx context.Context, repository string, number int) ([]comment, error) {
	var all []comment
	for page := 1; page <= commentPages; page++ {
		var found []comment
		header, err := c.get(ctx, "/repos/"+repository+"/issues/"+strconv.Itoa(number)+"/comments", url.Values{
			"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(perPage)},
		}, &found)
		if err != nil {
			return nil, err
		}
		all = append(all, found...)
		if !hasNext(header) {
			break
		}
	}

	return all, nil
}

// setComments puts the comments that can be imported on the item, counting those that can't. total is how many
// comments the instance says the issue has, of which those not read are counted as left out.
func (c *client) setComments(ctx context.Context, repository string, item *thunderdome.ImportItem, comments []comment,
	total int,
) error {
	for _, found := range comments {
		if len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		rendered, err := c.render(ctx, repository, found.Body)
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
			ID: strconv.FormatInt(found.ID, 10), BodyHTML: body, Author: person(found.User),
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
	if unread := total - len(comments); unread > 0 {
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
