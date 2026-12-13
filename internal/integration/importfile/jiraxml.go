package importfile

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the pictures of Jira's own site, which can't be had without a connection to it, and that a description would
// otherwise have the viewer's browser fetch from there
var imageTag = regexp.MustCompile(`(?is)<img\b[^>]*>`)

type xmlNamed struct {
	Name string `xml:",chardata"`
}

type xmlPerson struct {
	Username string `xml:"username,attr"`
	Name     string `xml:",chardata"`
}

type xmlComment struct {
	ID      string `xml:"id,attr"`
	Author  string `xml:"author,attr"`
	Created string `xml:"created,attr"`
	// Level is set when only some people in Jira can see the comment
	Level string `xml:"level,attr"`
	Body  string `xml:",chardata"`
}

type xmlLinkedIssue struct {
	Key string `xml:"issuekey"`
}

type xmlLinkType struct {
	Name     string           `xml:"name"`
	Inward   []xmlLinkedIssue `xml:"inwardlinks>issuelink"`
	Outwards []xmlLinkedIssue `xml:"outwardlinks>issuelink"`
}

type xmlCustomField struct {
	Name   string   `xml:"customfieldname"`
	Values []string `xml:"customfieldvalues>customfieldvalue"`
}

type xmlItem struct {
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Key         struct {
		ID    string `xml:"id,attr"`
		Value string `xml:",chardata"`
	} `xml:"key"`
	Summary        string   `xml:"summary"`
	Title          string   `xml:"title"`
	Type           xmlNamed `xml:"type"`
	Priority       xmlNamed `xml:"priority"`
	Status         xmlNamed `xml:"status"`
	StatusCategory struct {
		Key string `xml:"key,attr"`
	} `xml:"statusCategory"`
	Assignee xmlPerson `xml:"assignee"`
	Reporter xmlPerson `xml:"reporter"`
	Labels   []string  `xml:"labels>label"`
	Created  string    `xml:"created"`
	Updated  string    `xml:"updated"`
	Resolved string    `xml:"resolved"`
	Parent   struct {
		Value string `xml:",chardata"`
	} `xml:"parent"`
	FixVersions []string         `xml:"fixVersion"`
	Links       []xmlLinkType    `xml:"issuelinks>issuelinktype"`
	Comments    []xmlComment     `xml:"comments>comment"`
	Custom      []xmlCustomField `xml:"customfields>customfield"`
}

// ParseJiraXML reads the issues of an export of Jira's issue navigator as XML, which holds what Jira shows of each issue
// as text. The files attached to the issues are only named in the export, so they are left out, as are the pictures
// in descriptions and comments.
func ParseJiraXML(data []byte) ([]thunderdome.ImportItem, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	items := make([]thunderdome.ImportItem, 0)
	keys := map[string]bool{}
	sawRoot := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, thunderdome.ErrImportFileInvalid
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !sawRoot {
			sawRoot = true
			if start.Name.Local != "rss" {
				return nil, thunderdome.ErrImportFileInvalid
			}
			continue
		}
		if start.Name.Local != "item" {
			continue
		}

		var raw xmlItem
		if err := decoder.DecodeElement(&raw, &start); err != nil {
			return nil, thunderdome.ErrImportFileInvalid
		}
		if len(items) >= thunderdome.ImportMaxItems {
			return nil, thunderdome.ErrImportFileTooMany
		}
		item := xmlIssue(raw)
		if item.Key == "" {
			return nil, thunderdome.ErrImportFileInvalid
		}
		if keys[item.Key] {
			return nil, thunderdome.ErrImportFileDuplicateKey
		}
		keys[item.Key] = true
		items = append(items, item)
	}
	if !sawRoot {
		return nil, thunderdome.ErrImportFileInvalid
	}
	if len(items) == 0 {
		return nil, thunderdome.ErrImportFileEmpty
	}

	return items, nil
}

// xmlIssue makes an issue of an item of the export
func xmlIssue(raw xmlItem) thunderdome.ImportItem {
	key := strings.TrimSpace(raw.Key.Value)
	item := thunderdome.ImportItem{
		ID: strings.TrimSpace(raw.Key.ID), Key: key, URL: strings.TrimSpace(raw.Link),
		Title:    strings.TrimSpace(raw.Summary),
		Type:     strings.TrimSpace(raw.Type.Name),
		Status:   strings.TrimSpace(raw.Status.Name),
		Priority: strings.TrimSpace(raw.Priority.Name),
		Labels:   labelsOf(raw.Labels), ParentKey: strings.TrimSpace(raw.Parent.Value),
		Releases:  releasesOf(raw.FixVersions),
		CreatedAt: parseTime(raw.Created), UpdatedAt: parseTime(raw.Updated), ResolvedAt: parseTime(raw.Resolved),
		Links: make([]thunderdome.ImportLink, 0), Comments: make([]thunderdome.ImportComment, 0),
		CommentAuthors: make([]thunderdome.ImportPerson, 0), Attachments: make([]thunderdome.ImportAttachment, 0),
	}
	if item.ID == "" {
		item.ID = key
	}
	if item.Title == "" {
		// the title of an item is "[KEY] summary"
		item.Title = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw.Title), "["+key+"]"))
	}
	if item.Title == "" {
		item.Title = key
	}
	item.IsSubTask = isSubTask(item.Type)
	item.PriorityRank = priorityRank(item.Priority)
	item.StatusCategory = xmlCategory(raw.StatusCategory.Key, item.Status)
	// Jira names nobody as the user "-1"
	if raw.Assignee.Name != "" && raw.Assignee.Username != "-1" {
		item.Assignee = &thunderdome.ImportPerson{ID: raw.Assignee.Username, Name: strings.TrimSpace(raw.Assignee.Name)}
	}
	if raw.Reporter.Name != "" && raw.Reporter.Username != "-1" {
		item.Reporter = &thunderdome.ImportPerson{ID: raw.Reporter.Username, Name: strings.TrimSpace(raw.Reporter.Name)}
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}

	var sprints []string
	acceptance := ""
	var extras []thunderdome.ImportField
	for _, field := range raw.Custom {
		values := make([]string, 0, len(field.Values))
		for _, v := range field.Values {
			if v = strings.TrimSpace(v); v != "" {
				values = append(values, v)
			}
		}
		if len(values) == 0 {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(field.Name)) {
		case "story points", "story point estimate":
			item.StoryPoints = parsePoints(values[0])
		case "sprint":
			sprints = append(sprints, values...)
		case "epic link":
			if item.ParentKey == "" {
				item.ParentKey = values[0]
			}
		case "acceptance criteria":
			acceptance = values[0]
		default:
			extras = appendField(extras, field.Name, strings.Join(values, ", "))
		}
	}
	item.Sprints = sprintsOf(sprints)
	item.Fields = extras

	item.DescriptionHTML = withoutImages(raw.Description)
	if acceptance != "" {
		item.DescriptionHTML += "<h3>Acceptance criteria</h3>" + withoutImages(acceptance)
	}

	for _, kind := range raw.Links {
		for _, other := range kind.Outwards {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: kind.Name, Key: strings.TrimSpace(other.Key), Outward: true})
		}
		for _, other := range kind.Inward {
			item.Links = append(item.Links, thunderdome.ImportLink{Kind: kind.Name, Key: strings.TrimSpace(other.Key)})
		}
	}

	xmlComments(&item, raw.Comments)

	return item
}

// xmlCategory takes the category Jira gives a status, and when the export doesn't have it guesses from the name
func xmlCategory(category string, status string) string {
	switch category {
	case "new":
		return thunderdome.ItemCategoryToDo
	case "indeterminate":
		return thunderdome.ItemCategoryInProgress
	case "done":
		return thunderdome.ItemCategoryDone
	}

	return statusCategory(status)
}

// xmlComments adds the comments that can be imported, saying how many were left out and why
func xmlComments(item *thunderdome.ImportItem, comments []xmlComment) {
	authors := map[string]bool{}
	for _, c := range comments {
		if c.Level != "" {
			item.CommentsRestricted++
			continue
		}
		body := withoutImages(c.Body)
		if len(body) > thunderdome.ImportCommentMaxBytes || len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem ||
			!utf8.ValidString(body) {
			item.CommentsOver++
			continue
		}
		created := parseTime(c.Created)
		author := &thunderdome.ImportPerson{ID: c.Author, Name: c.Author}
		item.Comments = append(item.Comments, thunderdome.ImportComment{
			ID: c.ID, Author: author, BodyHTML: body, CreatedAt: created, UpdatedAt: created,
		})
		if c.Author != "" && !authors[c.Author] {
			authors[c.Author] = true
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	item.CommentCount = len(item.Comments)
}

func withoutImages(html string) string {
	return strings.TrimSpace(imageTag.ReplaceAllString(html, ""))
}
