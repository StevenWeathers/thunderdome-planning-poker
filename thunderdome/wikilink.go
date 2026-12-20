package thunderdome

import (
	"html"
	"regexp"
	"strings"
)

// What a link in a wiki page can point to
const (
	WikiLinkPage       = "page"
	WikiLinkItem       = "item"
	WikiLinkRetro      = "retro"
	WikiLinkStoryboard = "storyboard"
	WikiLinkGame       = "game"
)

// How a link reads to the person looking at the page. A restricted target says nothing of what it is called, and is
// told from a deleted one only by whether it ever existed.
const (
	WikiLinkOK         = "ok"
	WikiLinkDeleted    = "deleted"
	WikiLinkRestricted = "restricted"
)

// WikiMaxLinks is the most links of one page that are looked at, and the most targets a picker gives
const (
	WikiMaxLinks       = 200
	WikiLinkTargetsMax = 8
)

// WikiLinkRef is a link in a page to another page, work item, retro, storyboard or Planning Poker game
type WikiLinkRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	// ProjectID is that of a work item, which its address holds
	ProjectID string `json:"projectId,omitempty"`
	// Text is what the page calls the link, which is the writer's own and not the target's title
	Text string `json:"text"`
}

// WikiResolvedLink is a link of a page as the reader may see it
type WikiResolvedLink struct {
	WikiLinkRef
	State string `json:"state"`
	// Title is empty unless the link can be opened
	Title string `json:"title"`
}

// WikiLinkTarget is something the picker offers to link to
type WikiLinkTarget struct {
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	ProjectID string `json:"projectId,omitempty"`
	// Key is a work item's key
	Key string `json:"key,omitempty"`
}

// WikiBrokenLink is a link in a page whose target is gone
type WikiBrokenLink struct {
	PageID    string `json:"pageId"`
	PageTitle string `json:"pageTitle"`
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	// Text is what the page calls the link
	Text string `json:"text"`
}

var (
	wikiAnchorPattern = regexp.MustCompile(`(?is)<a\s[^>]*?href="([^"]*)"[^>]*>(.*?)</a>`)
	wikiLinkPattern   = regexp.MustCompile(
		`(?i)(?:^|/)(?:projects/([0-9a-f-]{36})/items/([0-9a-f-]{36})|(wiki|retro|storyboard|game|battle)/([0-9a-f-]{36}))(?:[/?#]|$)`)
	uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// LinkRefOf reads what an address points to, which is empty when it is none of those a page can link to
func LinkRefOf(address string) (WikiLinkRef, bool) {
	match := wikiLinkPattern.FindStringSubmatch(html.UnescapeString(address))
	if match == nil {
		return WikiLinkRef{}, false
	}
	if match[2] != "" {
		return WikiLinkRef{Kind: WikiLinkItem, ID: strings.ToLower(match[2]), ProjectID: strings.ToLower(match[1])},
			uuidPattern.MatchString(match[2]) && uuidPattern.MatchString(match[1])
	}
	kinds := map[string]string{
		"wiki": WikiLinkPage, "retro": WikiLinkRetro, "storyboard": WikiLinkStoryboard,
		"game": WikiLinkGame, "battle": WikiLinkGame,
	}

	return WikiLinkRef{Kind: kinds[strings.ToLower(match[3])], ID: strings.ToLower(match[4])},
		uuidPattern.MatchString(match[4])
}

// PageLinkRefs finds the links of sanitized HTML that point to something a page can link to, each target once
// and no more than WikiMaxLinks of them
func PageLinkRefs(body string) []WikiLinkRef {
	refs := make([]WikiLinkRef, 0)
	seen := make(map[string]bool)
	for _, anchor := range wikiAnchorPattern.FindAllStringSubmatch(body, -1) {
		ref, ok := LinkRefOf(anchor[1])
		key := ref.Kind + ":" + ref.ID
		if !ok || seen[key] || len(refs) >= WikiMaxLinks {
			continue
		}
		seen[key] = true
		ref.Text = strings.TrimSpace(html.UnescapeString(htmlTagPattern.ReplaceAllString(anchor[2], "")))
		refs = append(refs, ref)
	}

	return refs
}
