package confluence

import (
	"html"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storageFormat renders sections as Confluence's storage format. Everything a person wrote is escaped, so that it can
// only ever be shown as text.
func storageFormat(sections []thunderdome.PageSection) string {
	var b strings.Builder
	taskID := 0

	for _, section := range sections {
		b.WriteString("<h2>" + text(section.Heading) + "</h2>")
		if len(section.Items) == 0 {
			continue
		}

		if section.Items[0].Done != nil {
			b.WriteString("<ac:task-list>")
			for _, item := range section.Items {
				taskID++
				status := "incomplete"
				if item.Done != nil && *item.Done {
					status = "complete"
				}
				b.WriteString("<ac:task><ac:task-id>" + strconv.Itoa(taskID) + "</ac:task-id><ac:task-status>" + status +
					"</ac:task-status><ac:task-body>" + itemHTML(item) + "</ac:task-body></ac:task>")
			}
			b.WriteString("</ac:task-list>")
			continue
		}

		b.WriteString("<ul>")
		for _, item := range section.Items {
			b.WriteString("<li>" + itemHTML(item) + "</li>")
		}
		b.WriteString("</ul>")
	}

	return b.String()
}

func itemHTML(item thunderdome.PageItem) string {
	out := text(item.Text)
	for _, tag := range item.Tags {
		out += " <em>[" + text(tag) + "]</em>"
	}
	if len(item.Assignees) > 0 {
		names := make([]string, 0, len(item.Assignees))
		for _, name := range item.Assignees {
			names = append(names, text(name))
		}
		out += " &mdash; " + strings.Join(names, ", ")
	}

	return out
}

// text escapes what a person wrote, keeping its line breaks and leaving out characters that XML can't hold
func text(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t' || r == '\r':
			return r
		case r < 0x20 || r == 0xFFFE || r == 0xFFFF || (r >= 0xD800 && r <= 0xDFFF):
			return -1
		}

		return r
	}, s)
	s = html.EscapeString(strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")))

	return strings.ReplaceAll(s, "\n", "<br />")
}
