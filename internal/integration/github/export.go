package github

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the most pages of an issue's comments that are read, which is more than are kept to have the kept ones come first
const commentPages = 6

// maxExportPage is the last page of a repository's issues that is read, which is more than ImportMaxItems can fill
const maxExportPage = 1000

type comment struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	BodyHTML  string    `json:"body_html"`
	User      *user     `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Export returns a page of the issues of a repository with everything an import needs, oldest first. The pull requests
// GitHub counts among them are left out.
func (c *client) Export(ctx context.Context, repository string, cursor string) (thunderdome.ImportPage, error) {
	if !repositoryPattern.MatchString(repository) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}
	page, err := pageOf(cursor, maxExportPage)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	var issues []issue
	header, err := c.get(ctx, "/repos/"+repository+"/issues", url.Values{
		"state": {"all"}, "sort": {"created"}, "direction": {"asc"},
		"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)},
	}, &issues)
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	items := make([]thunderdome.ImportItem, 0, len(issues))
	for _, found := range issues {
		if found.PullRequest != nil {
			continue
		}
		item := c.importItem(found)
		if found.Comments > 0 {
			comments, err := c.comments(ctx, repository, found.Number)
			if err != nil {
				return thunderdome.ImportPage{}, err
			}
			c.setComments(&item, comments, found.Comments)
		}
		items = append(items, item)
	}

	next := ""
	if hasNext(header) {
		next = strconv.Itoa(page + 1)
	}

	return thunderdome.ImportPage{Items: items, NextCursor: next}, nil
}

func (c *client) importItem(found issue) thunderdome.ImportItem {
	priority, rank := found.priority()
	rendered := bodyHTML(found.BodyHTML, found.Body)
	item := thunderdome.ImportItem{
		ID: strconv.FormatInt(found.ID, 10), Key: found.key(), URL: found.HTMLURL, Title: strings.TrimSpace(found.Title),
		DescriptionHTML: portableHTML(rendered, c.web), Type: found.kind(), Priority: priority, PriorityRank: rank,
		Labels: found.labelNames(), Links: []thunderdome.ImportLink{}, Sprints: []thunderdome.ImportSprint{},
		Releases: []thunderdome.ImportRelease{}, Comments: []thunderdome.ImportComment{},
		CommentAuthors: []thunderdome.ImportPerson{}, Attachments: []thunderdome.ImportAttachment{},
		CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt, ParentKey: parentKey(found.ParentIssueURL),
		Assignee: person(found.Assignee), Reporter: person(found.User),
	}
	item.DescriptionImagesHTML, item.Pictures = imagesOf(rendered, c.web)

	// an issue is open or closed, and why it was closed says more than that
	item.Status, item.StatusCategory = "Open", thunderdome.ItemCategoryToDo
	if found.State == "closed" {
		item.StatusCategory = thunderdome.ItemCategoryDone
		item.Status = "Closed"
		switch found.StateReason {
		case "not_planned":
			item.Status = "Closed (not planned)"
		case "duplicate":
			item.Status = "Closed (duplicate)"
		}
		if found.ClosedAt != nil {
			item.ResolvedAt = *found.ClosedAt
		}
	}

	// a milestone is what an issue is to be done for, which is a release here
	if m := found.Milestone; m != nil && strings.TrimSpace(m.Title) != "" {
		release := thunderdome.ImportRelease{
			ID: strconv.Itoa(m.Number), Name: strings.TrimSpace(m.Title), Description: strings.TrimSpace(m.Description),
			Released: m.State == "closed",
		}
		if m.DueOn != nil {
			release.ReleaseDate = *m.DueOn
		}
		item.Releases = append(item.Releases, release)
	}

	return item
}

// issuePath is how an issue is named in its address
var issuePath = regexp.MustCompile(`/repos/([^/]+/[^/]+)/issues/([0-9]+)/?$`)

// parentKey is the key of the issue whose address is given, empty for none
func parentKey(address string) string {
	if found := issuePath.FindStringSubmatch(address); found != nil {
		return found[1] + "#" + found[2]
	}

	return ""
}

// person is who a user is, nil for nobody. GitHub only shows a person's name and email when they have chosen to, which
// an issue never does, so the login is the name.
func person(u *user) *thunderdome.ImportPerson {
	if u == nil || u.Login == "" {
		return nil
	}

	return &thunderdome.ImportPerson{ID: u.Login, Name: u.Login}
}

// comments reads the comments of an issue, the first pages of them
func (c *client) comments(ctx context.Context, repository string, number int) ([]comment, error) {
	var all []comment
	for page := 1; page <= commentPages; page++ {
		var found []comment
		header, err := c.get(ctx, "/repos/"+repository+"/issues/"+strconv.Itoa(number)+"/comments", url.Values{
			"per_page": {strconv.Itoa(perPage)}, "page": {strconv.Itoa(page)},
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
// comments GitHub says the issue has, of which those not read are counted as left out.
func (c *client) setComments(item *thunderdome.ImportItem, comments []comment, total int) {
	for _, found := range comments {
		if len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		rendered := bodyHTML(found.BodyHTML, found.Body)
		body := portableHTML(rendered, c.web)
		if body == "" || len(body) > thunderdome.ImportCommentMaxBytes {
			item.CommentsOver++
			continue
		}

		imported := thunderdome.ImportComment{
			ID: strconv.FormatInt(found.ID, 10), BodyHTML: body, Author: person(found.User),
			CreatedAt: found.CreatedAt, UpdatedAt: found.UpdatedAt,
		}
		if pictures, n := imagesOf(rendered, c.web); n > 0 {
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
}

func hasAuthor(authors []thunderdome.ImportPerson, author thunderdome.ImportPerson) bool {
	for _, known := range authors {
		if known.Key() == author.Key() {
			return true
		}
	}

	return false
}
