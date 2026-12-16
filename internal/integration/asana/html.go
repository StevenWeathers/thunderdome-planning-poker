package asana

import (
	"html"
	"regexp"
	"strings"
)

var (
	bodyTags = regexp.MustCompile(`(?is)^\s*<body[^>]*>|</body>\s*$`)
	// a picture or a mention of a person or task, which can't be shown outside Asana: the address of a picture stops
	// working, and a mention is only a reference that Asana fills in with a name
	pictures = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	mentions = regexp.MustCompile(`(?is)<a\b[^>]*data-asana-gid=[^>]*/>|<a\b[^>]*data-asana-gid=[^>]*>\s*</a>`)
	// the line breaks of Asana's text that are only the layout of its blocks, and mean nothing
	blockBreaks = regexp.MustCompile(`(?i)\n?(</?(?:ul|ol|li|h1|h2|blockquote)\b[^>]*>|<hr\s*/?>)\n?`)
	pre         = regexp.MustCompile(`(?is)<pre\b.*?</pre>`)
)

// textHTML is what Asana wrote as rich text, which is HTML without paragraphs: the line breaks of the text are the
// paragraphs. Without it the plain text is made safe to show.
func textHTML(rich string, plain string) string {
	rich = strings.TrimSpace(strings.ReplaceAll(rich, "\r\n", "\n"))
	if rich == "" {
		return plainHTML(plain)
	}

	rich = bodyTags.ReplaceAllString(rich, "")
	rich = pictures.ReplaceAllString(rich, "")
	rich = mentions.ReplaceAllString(rich, "")

	// code keeps its own lines
	var out strings.Builder
	last := 0
	for _, at := range pre.FindAllStringIndex(rich, -1) {
		out.WriteString(breaks(rich[last:at[0]]))
		out.WriteString(rich[at[0]:at[1]])
		last = at[1]
	}
	out.WriteString(breaks(rich[last:]))

	return strings.TrimSpace(out.String())
}

func breaks(text string) string {
	text = blockBreaks.ReplaceAllString(text, "$1")

	return strings.ReplaceAll(text, "\n", "<br>")
}

func plainHTML(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return ""
	}

	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br>")
}
