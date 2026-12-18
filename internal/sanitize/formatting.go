package sanitize

import "github.com/microcosm-cc/bluemonday"

// FormattingPolicy allows formatted text and nothing else, so no images, uploads, embeds or styling. It is what
// review answers are kept to.
func FormattingPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote", "ul", "ol", "li",
		"strong", "b", "em", "i", "u", "s", "sub", "sup")
	p.AllowStandardURLs()
	p.AllowAttrs("href").OnElements("a")
	p.RequireNoReferrerOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)

	return p
}
