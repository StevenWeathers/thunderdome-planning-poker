package linear

import (
	"strings"

	"github.com/russross/blackfriday/v2"
)

// markdownHTML renders the markdown Linear keeps descriptions and comments in, as it gives no HTML of them. Raw HTML in
// the text is left out, and what is written is sanitized again before it is stored.
func markdownHTML(markdown string) string {
	if markdown == "" {
		return ""
	}
	renderer := blackfriday.NewHTMLRenderer(blackfriday.HTMLRendererParameters{
		Flags: blackfriday.UseXHTML | blackfriday.SkipHTML,
	})
	extensions := blackfriday.NoIntraEmphasis | blackfriday.Tables | blackfriday.FencedCode | blackfriday.Autolink |
		blackfriday.Strikethrough | blackfriday.HardLineBreak | blackfriday.BackslashLineBreak

	return strings.TrimSpace(string(blackfriday.Run([]byte(markdown), blackfriday.WithRenderer(renderer),
		blackfriday.WithExtensions(extensions))))
}

// bodyOf is a markdown text as HTML ready to be made portable
func bodyOf(markdown string) string {
	return bodyHTML(markdownHTML(markdown), markdown)
}

// portable is HTML made to work away from Linear
func (c *client) portable(html string) string {
	return portableHTML(html, siteURL, c.copyable)
}

// images is HTML with the pictures that can be copied left in place, and how many there are
func (c *client) images(html string) (string, int) {
	return imagesOf(html, siteURL, c.copyable)
}
