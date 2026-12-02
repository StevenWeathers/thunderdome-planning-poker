package thunderdome

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ItemWebLinkMaxPerItem is the most web links a work item has
	ItemWebLinkMaxPerItem = 50
	// ItemWebLinkMaxURLLength is the longest address kept, in characters
	ItemWebLinkMaxURLLength = 2000
	// ItemWebLinkMaxTitleLength is the longest title kept, in characters
	ItemWebLinkMaxTitleLength = 200
)

var (
	// ErrWebLinkNotFound is returned when the item has no such web link
	ErrWebLinkNotFound = errors.New("WEB_LINK_NOT_FOUND")
	// ErrWebLinkInvalid is returned when an address isn't a web address or a title is too long
	ErrWebLinkInvalid = errors.New("WEB_LINK_INVALID")
	// ErrWebLinkExists is returned when the item already has that address
	ErrWebLinkExists = errors.New("WEB_LINK_EXISTS")
	// ErrWebLinkLimitReached is returned when the item has as many web links as it may
	ErrWebLinkLimitReached = errors.New("WEB_LINK_LIMIT_REACHED")
)

// ItemWebLink is a link to a page on the web that is useful for a work item, such as a design, a document or a pull
// request
type ItemWebLink struct {
	ID        string    `json:"id"`
	ItemID    string    `json:"itemId"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	// CreatedBy is nil when their account is gone
	CreatedBy *ItemAssignee `json:"createdBy"`
}

// ItemWebLinkInput is what is needed to add a web link to a work item
type ItemWebLinkInput struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// NewItemWebLinkInput checks the address and title of a web link. Only http and https addresses with a host are
// kept, so that a link can never run script when it is followed. Without a title the address's host is used.
func NewItemWebLinkInput(address string, title string) (ItemWebLinkInput, error) {
	address = strings.TrimSpace(address)
	title = strings.TrimSpace(title)

	if address == "" || utf8.RuneCountInString(address) > ItemWebLinkMaxURLLength ||
		utf8.RuneCountInString(title) > ItemWebLinkMaxTitleLength {
		return ItemWebLinkInput{}, ErrWebLinkInvalid
	}
	for _, r := range address {
		// spaces and control characters have no place in an address, they would have to be encoded
		if r <= ' ' || r == 0x7f {
			return ItemWebLinkInput{}, ErrWebLinkInvalid
		}
	}

	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return ItemWebLinkInput{}, ErrWebLinkInvalid
	}
	// a name and password in the address are never wanted, and are used to make an address look like another
	if parsed.User != nil {
		return ItemWebLinkInput{}, ErrWebLinkInvalid
	}

	if title == "" {
		title = parsed.Hostname()
	}

	return ItemWebLinkInput{URL: parsed.String(), Title: title}, nil
}
