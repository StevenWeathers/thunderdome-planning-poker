package thunderdome

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrWikiLookInvalid is returned when an icon or cover isn't one a page can have
var ErrWikiLookInvalid = errors.New("WIKI_LOOK_INVALID")

// WikiIconMaxLength is the most characters an icon has, as one emoji may be made of several
const WikiIconMaxLength = 10

// wikiCover is a named color, or an image uploaded to a wiki, told by a path of this app so that a page never loads
// anything from elsewhere
var wikiCover = regexp.MustCompile(`^(color:(blue|green|purple|amber|red|gray)|` +
	`(/[A-Za-z0-9_-]+)+/wiki/files/[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12})$`)

// WikiPageLook is how a page is told apart from others, neither of which is part of what it says
type WikiPageLook struct {
	// Icon is an emoji shown with the title, empty for none
	Icon string `json:"icon"`
	// Cover is color: and a name, or the path of an uploaded image, empty for none
	Cover string `json:"cover"`
}

// Normalize tidies and validates the look
func (l *WikiPageLook) Normalize() error {
	l.Icon = strings.TrimSpace(l.Icon)
	if !utf8.ValidString(l.Icon) || utf8.RuneCountInString(l.Icon) > WikiIconMaxLength ||
		strings.ContainsFunc(l.Icon, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return ErrWikiLookInvalid
	}
	if l.Cover != "" && !wikiCover.MatchString(l.Cover) {
		return ErrWikiLookInvalid
	}

	return nil
}
