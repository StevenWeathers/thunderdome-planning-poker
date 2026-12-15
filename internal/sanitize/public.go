package sanitize

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

var wikiPagePath = regexp.MustCompile(`^/[^/].*/wiki/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})([?#].*)?$`)

var wikiFilePath = regexp.MustCompile(`^/[^/].*/wiki/files/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$`)

// outside reports whether an address leads out of the app, which is all a reader without an account can follow
func outside(address string) bool {
	lower := strings.ToLower(address)

	return strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "mailto:")
}

// PublicImage gives the address an image of a wiki page has for a reader without an account: that of fileURL for one
// of the wiki's own files, itself for one from elsewhere, and empty for anything else in the app.
func PublicImage(src string, fileURL func(fileID string) string) string {
	if match := wikiFilePath.FindStringSubmatch(src); match != nil {
		return fileURL(strings.ToLower(match[1]))
	}
	if outside(src) {
		return src
	}

	return ""
}

// PublicPage makes sanitized rich text fit to be read without an account. Links into the app, attachments among them,
// become their text, images are those PublicImage gives, and mentions lose whose they are.
func PublicPage(body string, fileURL func(fileID string) string) string {
	return PublicPageIn(body, fileURL, nil)
}

// PublicPageIn is PublicPage for a page read among others: a link to a wiki page leads to the address pageURL gives
// for it, and stays text when that is empty, as for a page outside what is shared.
func PublicPageIn(body string, fileURL func(fileID string) string, pageURL func(pageID string) string) string {
	var out strings.Builder
	// links don't nest, so the end of one left out is the next to come
	unlinked := false
	tokens := html.NewTokenizer(strings.NewReader(body))
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			return out.String()
		}
		token := tokens.Token()
		switch {
		case kind == html.EndTagToken && token.Data == "a" && unlinked:
			unlinked = false
			continue
		case kind != html.StartTagToken && kind != html.SelfClosingTagToken:
		case token.Data == "a":
			href := attr(token, "href")
			if !outside(href) && !strings.HasPrefix(href, "#") {
				if address := sharedPageAddress(href, pageURL); address != "" {
					for i := range token.Attr {
						if token.Attr[i].Key == "href" {
							token.Attr[i].Val = address
						}
					}
					out.WriteString(token.String())
					continue
				}
				unlinked = true
				continue
			}
		case token.Data == "img":
			src := PublicImage(attr(token, "src"), fileURL)
			if src == "" {
				continue
			}
			for i := range token.Attr {
				if token.Attr[i].Key == "src" {
					token.Attr[i].Val = src
				}
			}
		}
		token.Attr = slices.DeleteFunc(token.Attr, func(a html.Attribute) bool { return a.Key == "data-mention" })
		out.WriteString(token.String())
	}
}

func attr(token html.Token, name string) string {
	for _, a := range token.Attr {
		if a.Key == name {
			return a.Val
		}
	}

	return ""
}

// sharedPageAddress gives where a link to a wiki page of the app leads among the pages shared, empty when there is
// none for it. The part after the page, such as a heading, is kept.
func sharedPageAddress(href string, pageURL func(pageID string) string) string {
	if pageURL == nil {
		return ""
	}
	match := wikiPagePath.FindStringSubmatch(href)
	if match == nil {
		return ""
	}
	address := pageURL(strings.ToLower(match[1]))
	if address == "" {
		return ""
	}
	if i := strings.Index(match[2], "#"); i >= 0 {
		address += match[2][i:]
	}

	return address
}
