package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var _ integration.PagePublisher = (*client)(nil)

// wikiListLimit is the most projects or pages offered at once, more are found by searching
const wikiListLimit = 100

// Spaces lists the projects the person can write a wiki page in, which GitLab keeps a wiki for each of. A project is
// keyed by its path.
func (c *client) Spaces(ctx context.Context, query string) ([]thunderdome.Container, error) {
	query = strings.TrimSpace(query)

	if isProject(query) {
		var one struct {
			PathWithNamespace string `json:"path_with_namespace"`
		}
		if _, err := c.get(ctx, "/projects/"+url.PathEscape(query), nil, &one); err != nil {
			var refused *apiError
			if errors.As(err, &refused) && refused.status == http.StatusNotFound {
				return []thunderdome.Container{}, nil
			}
			return nil, err
		}

		return []thunderdome.Container{{Key: one.PathWithNamespace, Name: one.PathWithNamespace}}, nil
	}

	// Developers and above may make wiki pages
	params := url.Values{
		"membership": {"true"}, "simple": {"true"}, "order_by": {"last_activity_at"}, "min_access_level": {"30"},
		"per_page": {strconv.Itoa(wikiListLimit)},
	}
	if query != "" {
		params.Set("search", query)
		params.Set("search_namespaces", "true")
	}
	var projects []struct {
		PathWithNamespace string `json:"path_with_namespace"`
	}
	if _, err := c.get(ctx, "/projects", params, &projects); err != nil {
		return nil, err
	}
	found := make([]thunderdome.Container, 0, len(projects))
	for _, p := range projects {
		found = append(found, thunderdome.Container{Key: p.PathWithNamespace, Name: p.PathWithNamespace})
	}

	return found, nil
}

// Pages lists the wiki pages of a project that another can be made under, matching the query by title. A page is
// identified by its slug, which is the path it is found at.
func (c *client) Pages(ctx context.Context, projectPath string, query string) ([]thunderdome.PageParent, error) {
	if !isProject(projectPath) {
		return nil, thunderdome.ErrPageInvalid
	}
	var wiki []struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
	}
	if _, err := c.get(ctx, "/projects/"+url.PathEscape(projectPath)+"/wikis", nil, &wiki); err != nil {
		var refused *apiError
		if errors.As(err, &refused) && refused.status == http.StatusNotFound {
			// no wiki to go under, or none the person may see
			return []thunderdome.PageParent{}, nil
		}
		return nil, err
	}

	lower := strings.ToLower(strings.TrimSpace(query))
	pages := make([]thunderdome.PageParent, 0, len(wiki))
	for _, page := range wiki {
		if page.Slug != "" && strings.Contains(strings.ToLower(page.Title), lower) {
			pages = append(pages, thunderdome.PageParent{ID: page.Slug, Title: page.Title})
		}
	}
	slices.SortFunc(pages, func(a, b thunderdome.PageParent) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})

	return pages[:min(len(pages), wikiListLimit)], nil
}

// CreatePage makes a wiki page in the project. GitLab nests a page under the one whose slug starts its title.
func (c *client) CreatePage(ctx context.Context, page thunderdome.NewPage) (thunderdome.PublishedPage, error) {
	if !isProject(page.SpaceKey) || !validParentSlug(page.ParentID) {
		return thunderdome.PublishedPage{}, thunderdome.ErrPageInvalid
	}
	// a slash in a title would make a parent of its own
	title := strings.ReplaceAll(page.Title, "/", "-")
	if page.ParentID != "" {
		title = page.ParentID + "/" + title
	}

	body := map[string]string{"title": title, "content": markdown(page.Sections), "format": "markdown"}
	var made struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
	}
	if _, err := c.do(ctx, http.MethodPost, "/projects/"+url.PathEscape(page.SpaceKey)+"/wikis", nil, body, &made); err != nil {
		var refused *apiError
		if errors.As(err, &refused) {
			switch refused.status {
			case http.StatusBadRequest, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity:
				// what the person can do about it is in GitLab's own words, such as a title the wiki already has
				return thunderdome.PublishedPage{}, &thunderdome.WriteRefusedError{Message: refused.message}
			}
		}
		return thunderdome.PublishedPage{}, err
	}
	if made.Slug == "" {
		// the address answers, but isn't GitLab's wiki
		return thunderdome.PublishedPage{}, errors.New("gitlab didn't say which page it made")
	}

	segments := strings.Split(made.Slug, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}

	return thunderdome.PublishedPage{
		ID: made.Slug, Title: made.Title,
		URL: c.web + "/" + page.SpaceKey + "/-/wikis/" + strings.Join(segments, "/"),
	}, nil
}

// validParentSlug is for the slug of a page to go under, which is placed in the title of the new page
func validParentSlug(slug string) bool {
	if slug == "" {
		return true
	}
	if len(slug) > thunderdome.PageTitleMaxLength || strings.ContainsFunc(slug, unicode.IsControl) {
		return false
	}

	return noDotSegments(slug)
}

// markdown renders sections as GitLab Flavored Markdown. Everything a person wrote is escaped, so that it can only ever
// be shown as text.
func markdown(sections []thunderdome.PageSection) string {
	var b strings.Builder

	for _, section := range sections {
		b.WriteString("## " + inline(section.Heading) + "\n\n")
		for _, item := range section.Items {
			switch {
			case item.Done == nil:
				b.WriteString("- ")
			case *item.Done:
				b.WriteString("- [x] ")
			default:
				b.WriteString("- [ ] ")
			}
			b.WriteString(itemMarkdown(item) + "\n")
		}
		if len(section.Items) > 0 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func itemMarkdown(item thunderdome.PageItem) string {
	out := escape(item.Text)
	for _, tag := range item.Tags {
		out += " _\\[" + inline(tag) + "\\]_"
	}
	if len(item.Assignees) > 0 {
		names := make([]string, 0, len(item.Assignees))
		for _, name := range item.Assignees {
			names = append(names, inline(name))
		}
		out += " — " + strings.Join(names, ", ")
	}

	return out
}

// inline is text on a single line
func inline(s string) string {
	return escape(strings.Join(strings.Fields(s), " "))
}

// escape makes text safe to place in markdown, keeping its line breaks as ones inside the list item it is in
func escape(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r == '\r' || (r >= 0x20 && r != 0x7f && !unicode.Is(unicode.Cs, r)) {
			return r
		}

		return -1
	}, s)
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		var b strings.Builder
		for j, r := range line {
			if strings.ContainsRune("\\`*_[]<>#|~&!", r) || (j == 0 && (r == '-' || r == '+')) {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
			// a number and a dot or bracket at the start of a line would make a list
			if j+1 < len(line) && (line[j+1] == '.' || line[j+1] == ')') && startsWithNumber(line, j) {
				b.WriteByte('\\')
			}
		}
		lines[i] = b.String()
	}

	// two spaces end a line inside a list item, whose continuation is indented to sit within it
	return strings.Join(lines, "  \n  ")
}

// startsWithNumber is whether the line is only digits up to and including index i
func startsWithNumber(line string, i int) bool {
	for _, r := range line[:i+1] {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
