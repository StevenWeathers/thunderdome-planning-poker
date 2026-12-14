package trello

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/integration/importfile"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// pageSize is how many cards a page has. A card takes up to two calls, so a page stays within what a token may make
	// in 10 seconds.
	pageSize = 40
	// listSize is the most cards or comments Trello lists in one call
	listSize = 1000
	// the most calls made for one card's comments, which is more than are kept
	commentCalls = 3
)

var boardID = regexp.MustCompile(`^[0-9a-f]{24}$`)

// ValidContainerKey reports whether a key is a board's ID
func (c *client) ValidContainerKey(key string) bool { return boardID.MatchString(key) }

type attachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FileName string `json:"fileName"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType"`
	Bytes    int64  `json:"bytes"`
	IsUpload bool   `json:"isUpload"`
	IDMember string `json:"idMember"`
	Date     string `json:"date"`
}

// cardDetail is a card with what is asked for along with it. Its attachments say more than those of an export.
type cardDetail struct {
	importfile.TrelloCard
	Attachments []attachment                 `json:"attachments"`
	Checklists  []importfile.TrelloChecklist `json:"checklists"`
	Members     []importfile.TrelloMember    `json:"members"`
}

// board is what of a board every page of its cards needs
type board struct {
	lists   map[string]importfile.TrelloList
	members map[string]importfile.TrelloMember
	fields  []importfile.TrelloCustomField
	// cards are all of them, in the order they are imported in, with only what that order and their keys need
	cards []importfile.TrelloCard
	keys  []string
}

// Export returns a page of a board's cards with everything an import needs, in the order of the lists and of the cards
// within them, which is what ranks them. Trello lists cards by when they were made, so the whole board is listed, with
// little of each, to find which come next. The cursor is how many have been read.
func (c *client) Export(ctx context.Context, key string, cursor string) (thunderdome.ImportPage, error) {
	offset := 0
	if cursor != "" {
		n, err := strconv.Atoi(cursor)
		if err != nil || n < 0 {
			return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
		}
		offset = n
	}
	if !c.ValidContainerKey(key) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	}

	found, err := c.board(ctx, key)
	if errors.Is(err, errNotFound) {
		return thunderdome.ImportPage{}, thunderdome.ErrIssueSelectionInvalid
	} else if err != nil {
		return thunderdome.ImportPage{}, err
	}

	start := min(offset, len(found.cards))
	end := min(start+pageSize, len(found.cards))
	items := make([]*thunderdome.ImportItem, end-start)
	err = inParallel(len(items), func(i int) error {
		item, err := c.card(ctx, found, start+i)
		// deleted since it was listed
		if errors.Is(err, errNotFound) {
			return nil
		}
		items[i] = item
		return err
	})
	if err != nil {
		return thunderdome.ImportPage{}, err
	}

	page := thunderdome.ImportPage{Items: make([]thunderdome.ImportItem, 0, len(items))}
	for _, item := range items {
		if item != nil {
			page.Items = append(page.Items, *item)
		}
	}
	if end < len(found.cards) {
		page.NextCursor = strconv.Itoa(end)
	}

	return page, nil
}

// board reads the lists, members, custom fields and cards of a board
func (c *client) board(ctx context.Context, key string) (board, error) {
	found := board{
		lists: map[string]importfile.TrelloList{}, members: map[string]importfile.TrelloMember{},
		cards: []importfile.TrelloCard{},
	}

	var lists []importfile.TrelloList
	if err := c.get(ctx, "/boards/"+key+"/lists", url.Values{"filter": {"all"}, "fields": {"name,closed,pos"}},
		&lists); err != nil {
		return found, err
	}
	for _, list := range lists {
		found.lists[list.ID] = list
	}

	var members []importfile.TrelloMember
	if err := c.get(ctx, "/boards/"+key+"/members", url.Values{"fields": {"fullName,username"}}, &members); err != nil {
		return found, err
	}
	for _, member := range members {
		found.members[member.ID] = member
	}

	// empty for a board without Custom Fields
	if err := c.get(ctx, "/boards/"+key+"/customFields", url.Values{}, &found.fields); err != nil {
		return found, err
	}

	seen := map[string]bool{}
	before := ""
	// one more call than an import can use, so that it can be told there was more
	for range thunderdome.ImportMaxItems/listSize + 1 {
		query := url.Values{
			"fields": {"idList,pos,idShort,shortLink"}, "limit": {strconv.Itoa(listSize)}, "sort": {"-id"},
		}
		if before != "" {
			query.Set("before", before)
		}
		var cards []importfile.TrelloCard
		if err := c.get(ctx, "/boards/"+key+"/cards/all", query, &cards); err != nil {
			return found, err
		}
		added := 0
		for _, card := range cards {
			if card.ID == "" || seen[card.ID] {
				continue
			}
			seen[card.ID] = true
			found.cards = append(found.cards, card)
			added++
			// ids start with when they were made, so the smallest is the oldest
			if before == "" || card.ID < before {
				before = card.ID
			}
		}
		if len(cards) < listSize || added == 0 {
			break
		}
	}

	importfile.SortTrelloCards(found.cards, found.lists)
	keys, err := importfile.TrelloKeys(found.cards)
	found.keys = keys

	return found, err
}

// card reads one card and makes an issue of it
func (c *client) card(ctx context.Context, found board, at int) (*thunderdome.ImportItem, error) {
	listed := found.cards[at]
	var card cardDetail
	if err := c.get(ctx, "/cards/"+url.PathEscape(listed.ID), url.Values{
		"fields": {"all"}, "attachments": {"true"}, "attachment_fields": {"all"}, "checklists": {"all"},
		"members": {"true"}, "member_fields": {"fullName,username"}, "customFieldItems": {"true"},
	}, &card); err != nil {
		return nil, err
	}

	var comments []importfile.TrelloAction
	if card.Badges.Comments > 0 {
		var err error
		if comments, err = c.comments(ctx, listed.ID); err != nil {
			return nil, err
		}
	}

	// someone on a card may have left the board since
	members := map[string]importfile.TrelloMember{}
	for _, id := range card.IDMembers {
		members[id] = found.members[id]
	}
	for _, member := range card.Members {
		members[member.ID] = member
	}

	// a link is a web link, as in an export, while a file is one to copy
	var uploads []attachment
	for _, a := range card.Attachments {
		if a.IsUpload {
			uploads = append(uploads, a)
			continue
		}
		card.TrelloCard.Attachments = append(card.TrelloCard.Attachments, importfile.TrelloAttachment{
			Name: a.Name, URL: a.URL,
		})
	}

	item := importfile.TrelloItem(card.TrelloCard, found.keys[at], found.lists[card.IDList], members, found.fields, card.Checklists,
		comments)
	addFiles(&item, uploads, found.members)
	c.addPictures(&item, card.Desc, comments)

	return &item, nil
}

// comments are a card's, however many calls it takes to list them
func (c *client) comments(ctx context.Context, cardID string) ([]importfile.TrelloAction, error) {
	var all []importfile.TrelloAction
	before := ""
	for range commentCalls {
		query := url.Values{"filter": {"commentCard,copyCommentCard"}, "limit": {strconv.Itoa(listSize)}}
		if before != "" {
			query.Set("before", before)
		}
		var actions []importfile.TrelloAction
		if err := c.get(ctx, "/cards/"+url.PathEscape(cardID)+"/actions", query, &actions); err != nil {
			return nil, err
		}
		all = append(all, actions...)
		if len(actions) < listSize {
			break
		}
		// they are listed newest first
		before = actions[len(actions)-1].ID
	}

	return all, nil
}

// addFiles puts the files uploaded to a card on its issue, to be copied when the import is asked to
func addFiles(item *thunderdome.ImportItem, uploads []attachment, members map[string]importfile.TrelloMember) {
	for _, a := range uploads {
		if a.ID == "" || a.URL == "" {
			continue
		}
		if len(item.Attachments) >= thunderdome.ImportMaxAttachmentsPerItem {
			item.AttachmentsOver++
			continue
		}
		// what an attachment is called can be changed to something its file isn't
		name := a.Name
		if !thunderdome.ItemAttachmentNameAllowed(name) && thunderdome.ItemAttachmentNameAllowed(a.FileName) {
			name = a.FileName
		}
		file := thunderdome.ImportAttachment{ID: a.ID, Name: name, ContentType: a.MimeType, Size: a.Bytes, URL: a.URL}
		file.CreatedAt, _ = time.Parse(time.RFC3339, a.Date)
		if member, ok := members[a.IDMember]; ok {
			who := member.FullName
			if who == "" {
				who = member.Username
			}
			file.Author = &thunderdome.ImportPerson{ID: member.ID, Name: who}
		}
		item.Attachments = append(item.Attachments, file)
	}
}

// addPictures notes the pictures uploaded to Trello that the card's description and comments show
func (c *client) addPictures(item *thunderdome.ImportItem, description string, comments []importfile.TrelloAction) {
	item.DescriptionImagesHTML, item.Pictures = importfile.TrelloPictures(description, c.copyable)

	texts := make(map[string]string, len(comments))
	for _, comment := range comments {
		texts[comment.ID] = comment.Data.Text
	}
	for i := range item.Comments {
		pictures, n := importfile.TrelloPictures(texts[item.Comments[i].ID], c.copyable)
		item.Comments[i].ImagesHTML = pictures
		item.Pictures += n
	}
}
