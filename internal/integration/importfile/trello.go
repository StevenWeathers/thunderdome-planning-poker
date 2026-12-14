package importfile

import (
	"cmp"
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/russross/blackfriday/v2"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// what a card becomes, as Trello has no types
const trelloType = "Card"

// the status of a card whose list the export doesn't have
const trelloNoList = "No list"

// TrelloMember and the types below are the parts of a board read from its export, and from Trello itself
type TrelloMember struct {
	ID       string `json:"id"`
	FullName string `json:"fullName"`
	Username string `json:"username"`
}

type TrelloList struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Closed bool    `json:"closed"`
	Pos    float64 `json:"pos"`
}

type TrelloLabel struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type TrelloAttachment struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	IsUpload bool   `json:"isUpload"`
}

type TrelloCard struct {
	ID               string                  `json:"id"`
	IDShort          int                     `json:"idShort"`
	ShortLink        string                  `json:"shortLink"`
	URL              string                  `json:"url"`
	ShortURL         string                  `json:"shortUrl"`
	Name             string                  `json:"name"`
	Desc             string                  `json:"desc"`
	Closed           bool                    `json:"closed"`
	IDList           string                  `json:"idList"`
	Pos              float64                 `json:"pos"`
	Labels           []TrelloLabel           `json:"labels"`
	IDMembers        []string                `json:"idMembers"`
	Start            string                  `json:"start"`
	Due              string                  `json:"due"`
	DateLastActivity string                  `json:"dateLastActivity"`
	Attachments      []TrelloAttachment      `json:"attachments"`
	CustomFieldItems []TrelloCustomFieldItem `json:"customFieldItems"`
	Badges           struct {
		Comments int `json:"comments"`
	} `json:"badges"`
}

type TrelloCheckItem struct {
	Name  string  `json:"name"`
	State string  `json:"state"`
	Pos   float64 `json:"pos"`
}

type TrelloChecklist struct {
	IDCard     string            `json:"idCard"`
	Name       string            `json:"name"`
	Pos        float64           `json:"pos"`
	CheckItems []TrelloCheckItem `json:"checkItems"`
}

type TrelloAction struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Date string `json:"date"`
	Data struct {
		Text           string `json:"text"`
		DateLastEdited string `json:"dateLastEdited"`
		Card           struct {
			ID string `json:"id"`
		} `json:"card"`
	} `json:"data"`
	MemberCreator TrelloMember `json:"memberCreator"`
}

type TrelloBoard struct {
	CustomFields []TrelloCustomField `json:"customFields"`
	Name         string              `json:"name"`
	Lists        []TrelloList        `json:"lists"`
	Cards        []TrelloCard        `json:"cards"`
	Checklists   []TrelloChecklist   `json:"checklists"`
	Members      []TrelloMember      `json:"members"`
	Actions      []TrelloAction      `json:"actions"`
}

// ParseTrelloJSON reads the cards of a Trello board's JSON export, returning the board's name with them in the order of
// the lists and of the cards within them. The files attached to cards are only linked in the export, so they become web
// links. The export holds no more than the board's latest activity, so older comments may be missing, which is said.
func ParseTrelloJSON(data []byte) (string, []thunderdome.ImportItem, error) {
	var board TrelloBoard
	if err := json.Unmarshal(data, &board); err != nil || board.Lists == nil || board.Cards == nil {
		return "", nil, thunderdome.ErrImportFileInvalid
	}
	if len(board.Cards) == 0 {
		return "", nil, thunderdome.ErrImportFileEmpty
	}
	if len(board.Cards) > thunderdome.ImportMaxItems {
		return "", nil, thunderdome.ErrImportFileTooMany
	}

	lists := make(map[string]TrelloList, len(board.Lists))
	for _, list := range board.Lists {
		lists[list.ID] = list
	}
	members := make(map[string]TrelloMember, len(board.Members))
	for _, member := range board.Members {
		members[member.ID] = member
	}
	checklists := map[string][]TrelloChecklist{}
	for _, checklist := range board.Checklists {
		checklists[checklist.IDCard] = append(checklists[checklist.IDCard], checklist)
	}
	comments := trelloComments(board.Actions)

	SortTrelloCards(board.Cards, lists)
	cardKeys, err := TrelloKeys(board.Cards)
	if err != nil {
		return "", nil, err
	}

	items := make([]thunderdome.ImportItem, 0, len(board.Cards))
	for i, card := range board.Cards {
		item := TrelloItem(card, cardKeys[i], lists[card.IDList], members, board.CustomFields, checklists[card.ID],
			comments[card.ID])
		items = append(items, item)
	}

	return truncate(strings.TrimSpace(board.Name), 200), items, nil
}

// SortTrelloCards puts cards in the order of their lists, and of their places within them
func SortTrelloCards(cards []TrelloCard, lists map[string]TrelloList) {
	slices.SortStableFunc(cards, func(a, b TrelloCard) int {
		return cmp.Or(cmp.Compare(lists[a.IDList].Pos, lists[b.IDList].Pos), cmp.Compare(a.IDList, b.IDList),
			cmp.Compare(a.Pos, b.Pos))
	})
}

// TrelloKeys gives each card of a board its key: its number, or its short link where two have the same, as cards moved
// between boards may. They are chosen across the whole board, so a board read in parts has the same ones.
func TrelloKeys(cards []TrelloCard) ([]string, error) {
	keys := make([]string, len(cards))
	ids := map[string]bool{}
	taken := map[string]bool{}
	for i, card := range cards {
		if card.ID == "" {
			return nil, thunderdome.ErrImportFileInvalid
		}
		if ids[card.ID] {
			return nil, thunderdome.ErrImportFileDuplicateKey
		}
		ids[card.ID] = true

		key := "#" + strconv.Itoa(card.IDShort)
		if card.IDShort <= 0 || taken[key] {
			key = cmp.Or(card.ShortLink, card.ID)
		}
		if taken[key] {
			return nil, thunderdome.ErrImportFileDuplicateKey
		}
		taken[key] = true
		keys[i] = key
	}

	return keys, nil
}

// TrelloItem makes an issue of a card, with its list, which is empty when the board has no such list, the board's
// members by ID and custom fields, and the card's checklists and comments
func TrelloItem(card TrelloCard, key string, list TrelloList, members map[string]TrelloMember,
	fields []TrelloCustomField, checklists []TrelloChecklist, comments []TrelloAction,
) thunderdome.ImportItem {
	status := strings.TrimSpace(list.Name)
	if status == "" {
		status = trelloNoList
	}
	item := trelloItem(card, key, status)
	item.Archived = card.Closed || list.Closed
	trelloAssignees(&item, card.IDMembers, members)
	trelloChecklistEntries(&item, checklists)
	item.Fields = trelloFields(card.CustomFieldItems, fields)
	trelloAddComments(&item, comments)
	item.CommentsMissing = card.Badges.Comments > len(comments)

	return item
}

// truncate shortens text to a number of characters
func truncate(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	return string([]rune(text)[:limit])
}

// trelloItem makes an issue of what a card says of itself
func trelloItem(card TrelloCard, key string, status string) thunderdome.ImportItem {
	item := thunderdome.ImportItem{
		ID: card.ID, Key: key, URL: trelloURL(card),
		Title: strings.TrimSpace(card.Name), Type: trelloType,
		Status: status, StatusCategory: statusCategory(status),
		Labels:    make([]string, 0, len(card.Labels)),
		StartDate: parseTime(card.Start), DueDate: parseTime(card.Due),
		CreatedAt: trelloCreated(card.ID), UpdatedAt: parseTime(card.DateLastActivity),
		Sprints: make([]thunderdome.ImportSprint, 0), Releases: make([]thunderdome.ImportRelease, 0),
		Links: make([]thunderdome.ImportLink, 0), Comments: make([]thunderdome.ImportComment, 0),
		CommentAuthors: make([]thunderdome.ImportPerson, 0), Attachments: make([]thunderdome.ImportAttachment, 0),
		DescriptionHTML: trelloMarkdown(card.Desc),
	}
	if item.Title == "" {
		item.Title = key
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = item.UpdatedAt
	}

	// a label with no name is known by its color
	seen := map[string]bool{}
	for _, label := range card.Labels {
		name := strings.TrimSpace(label.Name)
		if name == "" {
			name = strings.ReplaceAll(label.Color, "_", " ")
		}
		if name != "" && !seen[name] {
			seen[name] = true
			item.Labels = append(item.Labels, name)
		}
	}

	// Trello lets a card have one address attached twice, which a work item's web links don't
	linked := map[string]bool{}
	for _, attachment := range card.Attachments {
		title := truncate(strings.TrimSpace(attachment.Name), thunderdome.ItemWebLinkMaxTitleLength)
		link, err := thunderdome.NewItemWebLinkInput(attachment.URL, title)
		if err == nil && linked[link.URL] {
			continue
		}
		if err != nil || len(item.WebLinks) >= thunderdome.ItemWebLinkMaxPerItem {
			item.WebLinksOver++
			continue
		}
		linked[link.URL] = true
		item.WebLinks = append(item.WebLinks, thunderdome.ImportWebLink(link))
		if attachment.IsUpload {
			item.FilesLinked++
		}
	}

	return item
}

// trelloURL is the card's address, only when it is a web page
func trelloURL(card TrelloCard) string {
	address := cmp.Or(card.URL, card.ShortURL)
	if address == "" && card.ShortLink != "" {
		address = thunderdome.ImportTrelloBaseURL + "/c/" + card.ShortLink
	}
	link, err := thunderdome.NewItemWebLinkInput(address, "")
	if err != nil {
		return ""
	}

	return link.URL
}

// trelloCreated reads when a card was made from its ID, which starts with that as seconds in hexadecimal
func trelloCreated(id string) time.Time {
	if len(id) != 24 {
		return time.Time{}
	}
	seconds, err := strconv.ParseInt(id[:8], 16, 64)
	if err != nil {
		return time.Time{}
	}

	return time.Unix(seconds, 0).UTC()
}

func trelloPerson(member TrelloMember) *thunderdome.ImportPerson {
	name := cmp.Or(strings.TrimSpace(member.FullName), member.Username)
	if name == "" {
		return nil
	}

	return &thunderdome.ImportPerson{ID: member.ID, Name: name}
}

// trelloAssignees assigns the card's members, the first as the assignee
func trelloAssignees(item *thunderdome.ImportItem, ids []string, members map[string]TrelloMember) {
	for _, id := range ids {
		p := trelloPerson(members[id])
		switch {
		case p == nil:
		case item.Assignee == nil:
			item.Assignee = p
		default:
			item.CoAssignees = append(item.CoAssignees, *p)
		}
	}
}

// trelloChecklistEntries puts a card's checklists into the one a work item has, saying which each entry is from when
// there are several
func trelloChecklistEntries(item *thunderdome.ImportItem, checklists []TrelloChecklist) {
	slices.SortStableFunc(checklists, func(a, b TrelloChecklist) int { return cmp.Compare(a.Pos, b.Pos) })
	for _, checklist := range checklists {
		slices.SortStableFunc(checklist.CheckItems, func(a, b TrelloCheckItem) int { return cmp.Compare(a.Pos, b.Pos) })
		for _, entry := range checklist.CheckItems {
			text := strings.Join(strings.Fields(entry.Name), " ")
			if text == "" {
				continue
			}
			if name := strings.Join(strings.Fields(checklist.Name), " "); len(checklists) > 1 && name != "" {
				text = name + ": " + text
			}
			if len(item.Checklist) >= thunderdome.ItemChecklistMaxPerItem {
				item.ChecklistOver++
				continue
			}
			if utf8.RuneCountInString(text) > thunderdome.ItemChecklistMaxTextLength {
				text = truncate(text, thunderdome.ItemChecklistMaxTextLength)
				item.ChecklistCut++
			}
			item.Checklist = append(item.Checklist, thunderdome.ImportChecklistEntry{
				Text: text, Checked: entry.State == "complete",
			})
		}
	}
}

// trelloComments are the comments among the board's activity by card, oldest first
func trelloComments(actions []TrelloAction) map[string][]TrelloAction {
	comments := map[string][]TrelloAction{}
	for _, action := range actions {
		if action.Type == "commentCard" || action.Type == "copyCommentCard" {
			comments[action.Data.Card.ID] = append(comments[action.Data.Card.ID], action)
		}
	}

	return comments
}

// trelloAddComments adds the comments that can be imported, counting those left out
func trelloAddComments(item *thunderdome.ImportItem, actions []TrelloAction) {
	slices.SortStableFunc(actions, func(a, b TrelloAction) int { return parseTime(a.Date).Compare(parseTime(b.Date)) })
	authors := map[string]bool{}
	for _, action := range actions {
		body := trelloMarkdown(action.Data.Text)
		if len(body) > thunderdome.ImportCommentMaxBytes || len(item.Comments) >= thunderdome.ImportMaxCommentsPerItem {
			item.CommentsOver++
			continue
		}
		created := parseTime(action.Date)
		updated := parseTime(action.Data.DateLastEdited)
		if updated.IsZero() {
			updated = created
		}
		author := trelloPerson(action.MemberCreator)
		item.Comments = append(item.Comments, thunderdome.ImportComment{
			ID: action.ID, Author: author, BodyHTML: body, CreatedAt: created, UpdatedAt: updated,
		})
		if author != nil && !authors[author.Key()] {
			authors[author.Key()] = true
			item.CommentAuthors = append(item.CommentAuthors, *author)
		}
	}
	item.CommentCount = len(item.Comments)
}

var markdownImage = regexp.MustCompile(`<img src="([^"]*)" alt="([^"]*)"[^>]*>`)

var trailingBreak = regexp.MustCompile(`<br />\s*(</li>|</p>|<ul>|<ol>)`)

// trelloMarkdown renders the markdown Trello keeps descriptions and comments in. Raw HTML is left out, and what is
// written is sanitized again before it is stored. Pictures become links, as they would otherwise be fetched from where
// they are by everyone who reads the text.
func trelloMarkdown(markdown string) string {
	return withoutImages(markdownImage.ReplaceAllStringFunc(trelloRendered(markdown), imageLink))
}

// TrelloPictures renders markdown with the pictures that can be copied left in place, for them to be replaced by the
// copies, and reports how many there are. It gives nothing when there are none.
func TrelloPictures(markdown string, copyable func(address string) bool) (string, int) {
	count := 0
	rendered := markdownImage.ReplaceAllStringFunc(trelloRendered(markdown), func(tag string) string {
		if !copyable(html.UnescapeString(markdownImage.FindStringSubmatch(tag)[1])) {
			return imageLink(tag)
		}
		count++
		return tag
	})
	if count == 0 {
		return "", 0
	}

	return strings.TrimSpace(rendered), count
}

// imageLink is a link to a picture in place of the picture
func imageLink(tag string) string {
	parts := markdownImage.FindStringSubmatch(tag)
	text := cmp.Or(parts[2], html.EscapeString(html.UnescapeString(parts[1])))

	return `<a href="` + parts[1] + `">` + text + `</a>`
}

// trelloRendered is the markdown as HTML, its pictures still in place
func trelloRendered(markdown string) string {
	markdown = strings.TrimSpace(strings.ReplaceAll(markdown, "\r\n", "\n"))
	if markdown == "" {
		return ""
	}
	renderer := blackfriday.NewHTMLRenderer(blackfriday.HTMLRendererParameters{
		Flags: blackfriday.UseXHTML | blackfriday.SkipHTML,
	})
	extensions := blackfriday.NoIntraEmphasis | blackfriday.FencedCode | blackfriday.Autolink |
		blackfriday.Strikethrough | blackfriday.HardLineBreak | blackfriday.BackslashLineBreak
	rendered := string(blackfriday.Run([]byte(markdown), blackfriday.WithRenderer(renderer),
		blackfriday.WithExtensions(extensions)))

	// the end of a line before a list or the end of an item is not a break of its own
	rendered = trailingBreak.ReplaceAllString(rendered, "$1")

	return rendered
}
