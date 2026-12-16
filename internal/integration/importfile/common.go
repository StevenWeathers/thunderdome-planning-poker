// Package importfile reads the issues of a file a person uploads, in the shape every import turns issues into, so that
// they are matched and written like those read from a connection to another tool.
package importfile

import (
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the formats of a time that files give, the first that fits is used
var timeLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 -0700",
	"Mon, 02 Jan 2006 15:04:05 -0700",
	"2/Jan/06 3:04 PM",
	"02/Jan/06 3:04 PM",
	"2/Jan/06 15:04",
	"02/Jan/2006 15:04",
	"2/Jan/2006 3:04 PM",
	"1/2/2006 15:04",
	"1/2/2006 15:04:05",
	"1/2/2006",
	"2006/01/02",
}

// parseTime reads a time in any of the usual formats, and returns the zero time for what it can't read
func parseTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC()
		}
	}

	return time.Time{}
}

// parsePoints keeps story points as the person wrote them, without the ".0" that spreadsheets and Jira add
func parsePoints(value string) string {
	value = strings.TrimSpace(value)
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}

	return value
}

var (
	doneStatuses       = []string{"done", "closed", "resolved", "complete", "released", "fixed", "won't do", "wont do", "cancel", "reject", "deployed", "shipped"}
	inProgressStatuses = []string{"progress", "doing", "review", "testing", "test", "started", "active", "develop", "qa", "verify"}
)

// statusCategory guesses where a status is in the flow of work from its name, as files don't say
func statusCategory(status string) string {
	name := strings.ToLower(status)
	for _, word := range doneStatuses {
		if strings.Contains(name, word) {
			return thunderdome.ItemCategoryDone
		}
	}
	for _, word := range inProgressStatuses {
		if strings.Contains(name, word) {
			return thunderdome.ItemCategoryInProgress
		}
	}

	return thunderdome.ItemCategoryToDo
}

// priorityRank places the usual names of a priority in order, 1 being the highest, and gives 0 to any other
func priorityRank(priority string) int {
	switch strings.ToLower(strings.TrimSpace(priority)) {
	case "highest", "blocker", "critical", "urgent", "p0", "p1":
		return 1
	case "high", "major", "p2":
		return 2
	case "medium", "normal", "moderate", "p3":
		return 3
	case "low", "minor", "p4":
		return 4
	case "lowest", "trivial", "p5":
		return 5
	}

	return 0
}

// isSubTask is whether the name of a type is one that needs a parent
func isSubTask(kind string) bool {
	name := strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(kind))

	return name == "subtask"
}

// textToHTML makes plain text safe to show: paragraphs at blank lines and line breaks inside them
func textToHTML(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"))
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, paragraph := range regexp.MustCompile(`\n\s*\n`).Split(text, -1) {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(html.EscapeString(paragraph), "\n", "<br>"))
		b.WriteString("</p>")
	}

	return b.String()
}

// person is someone named in a file, which gives a name or an email and seldom anything else
func person(value string) *thunderdome.ImportPerson {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	p := &thunderdome.ImportPerson{Name: value}
	if strings.Contains(value, "@") && !strings.ContainsAny(value, " <>") {
		p.Email = value
	}

	return p
}

// sprintsOf makes the sprints an issue has been in from their names. The file doesn't say how far a sprint got, so
// those before the last are taken as closed and the last as planned.
func sprintsOf(names []string) []thunderdome.ImportSprint {
	sprints := make([]thunderdome.ImportSprint, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		sprints = append(sprints, thunderdome.ImportSprint{ID: name, Name: name, State: thunderdome.ImportSprintClosed})
	}
	if len(sprints) > 0 {
		sprints[len(sprints)-1].State = thunderdome.ImportSprintFuture
	}

	return sprints
}

// releasesOf makes the versions an issue is to be fixed in from their names
func releasesOf(names []string) []thunderdome.ImportRelease {
	releases := make([]thunderdome.ImportRelease, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		releases = append(releases, thunderdome.ImportRelease{ID: name, Name: name})
	}

	return releases
}

// labelsOf splits what a file gives for labels, which may be one cell with several or several cells
func labelsOf(values []string) []string {
	labels := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		for _, label := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' }) {
			label = strings.TrimSpace(label)
			if label != "" && !seen[label] {
				seen[label] = true
				labels = append(labels, label)
			}
		}
	}

	return labels
}

// appendField adds the value of one of the other tool's fields to an issue's, leaving out an empty value, a field
// without a name, and those past the most an issue keeps. The same name read twice keeps the first value.
func appendField(fields []thunderdome.ImportField, name string, value string) []thunderdome.ImportField {
	name = strings.TrimSpace(strings.ToValidUTF8(name, ""))
	value = strings.TrimSpace(strings.ToValidUTF8(value, ""))
	if name == "" || value == "" || len(fields) >= thunderdome.ImportFieldsMax {
		return fields
	}
	if slices.ContainsFunc(fields, func(have thunderdome.ImportField) bool { return have.Name == name }) {
		return fields
	}

	return append(fields, thunderdome.ImportField{
		Name:  string([]rune(name)[:min(len([]rune(name)), thunderdome.CustomFieldNameMaxLength)]),
		Value: string([]rune(value)[:min(len([]rune(value)), thunderdome.CustomFieldTextMaxLength)]),
	})
}

// StatusCategory guesses where a status is in the flow of work from its name, for sources that don't say
func StatusCategory(status string) string { return statusCategory(status) }

// AppendField adds the value of one of the other tool's fields to an issue's, as the files do
func AppendField(fields []thunderdome.ImportField, name string, value string) []thunderdome.ImportField {
	return appendField(fields, name, value)
}
