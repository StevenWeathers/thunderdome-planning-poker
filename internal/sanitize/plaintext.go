package sanitize

import (
	"html"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	textOnly   = bluemonday.StrictPolicy()
	lineBreaks = strings.NewReplacer("</p>", "</p>\n", "</li>", "</li>\n", "</h1>", "</h1>\n", "</h2>", "</h2>\n",
		"</h3>", "</h3>\n", "<br>", "\n", "<br/>", "\n", "<br />", "\n")
)

// PlainText is what rich text says, with each paragraph, heading and list entry on its own line
func PlainText(richText string) string {
	return strings.TrimSpace(html.UnescapeString(textOnly.Sanitize(lineBreaks.Replace(richText))))
}
