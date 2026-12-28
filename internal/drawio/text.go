package drawio

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the elements of a label that start a line of their own
var blocks = map[string]bool{
	"div": true, "p": true, "li": true, "tr": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true,
	"h6": true, "ul": true, "ol": true, "table": true, "hr": true,
}

// markup is the text of a label written as HTML
func markup(value string) string {
	var out strings.Builder
	line := func() {
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteByte('\n')
		}
	}
	tokens := html.NewTokenizer(strings.NewReader(value))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return out.String()
		case html.TextToken:
			out.WriteString(strings.ReplaceAll(string(tokens.Text()), "\u00a0", " "))
		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			name, _ := tokens.TagName()
			switch {
			case string(name) == "br":
				out.WriteByte('\n')
			case blocks[string(name)]:
				line()
			case (string(name) == "td" || string(name) == "th") && out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") && !strings.HasSuffix(out.String(), " "):
				out.WriteByte(' ')
			}
		}
	}
}

// plain is a label of a cell as text
func plain(c *cell, value string) string {
	// an object's label can name its other attributes, as %name%
	if c.data["placeholders"] == "1" {
		value = fill(value, c.data)
	}
	if c.style.on("html") {
		value = markup(value)
	}

	return strings.TrimSpace(value)
}

var placeholder = regexp.MustCompile(`%([^%\s]+)%`)

// fill puts the attributes a label names in their places, stopping once there is far more than a shape holds, as a few
// names can stand for a great deal of text
func fill(value string, data map[string]string) string {
	const most = 8 * thunderdome.DiagramTextMaxLength
	var out strings.Builder
	from := 0
	for _, found := range placeholder.FindAllStringSubmatchIndex(value, -1) {
		with, known := data[value[found[2]:found[3]]]
		if !known || value[found[2]:found[3]] == "label" {
			continue
		}
		out.WriteString(value[from:found[0]])
		out.WriteString(with[:min(len(with), most)])
		from = found[1]
		if out.Len() > most {
			return out.String()
		}
	}
	out.WriteString(value[from:])

	return out.String()
}
