package importfile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the fields of an issue a column can hold
const (
	fieldKey = iota + 1
	fieldTitle
	fieldDescription
	fieldAcceptance
	fieldType
	fieldStatus
	fieldPriority
	fieldLabels
	fieldPoints
	fieldParent
	fieldAssignee
	fieldReporter
	fieldURL
	fieldCreated
	fieldUpdated
	fieldResolved
	fieldSprint
	fieldRelease
	fieldTechDebt
	fieldDebtImpact
	fieldDebtEffort
)

// the names a column goes by, which are matched with case, spaces and punctuation left out. They are the columns of
// Thunderdome's own template and those of Jira's CSV export.
var columnFields = map[string]int{
	"key": fieldKey, "issuekey": fieldKey, "referenceid": fieldKey, "reference": fieldKey,
	"title": fieldTitle, "summary": fieldTitle, "name": fieldTitle,
	"description":        fieldDescription,
	"acceptancecriteria": fieldAcceptance,
	"type":               fieldType, "issuetype": fieldType,
	"status":   fieldStatus,
	"priority": fieldPriority,
	"labels":   fieldLabels, "label": fieldLabels,
	"storypoints": fieldPoints, "storypoint": fieldPoints, "points": fieldPoints, "storypointestimate": fieldPoints,
	"customfieldstorypoints": fieldPoints, "customfieldstorypointestimate": fieldPoints,
	"parent": fieldParent, "parentkey": fieldParent, "parentissue": fieldParent,
	"assignee": fieldAssignee,
	"reporter": fieldReporter,
	"link":     fieldURL, "url": fieldURL,
	"created":  fieldCreated,
	"updated":  fieldUpdated,
	"resolved": fieldResolved, "resolutiondate": fieldResolved,
	"sprint": fieldSprint, "sprints": fieldSprint,
	"fixversions": fieldRelease, "fixversion": fieldRelease, "release": fieldRelease,
	"techdebt": fieldTechDebt, "debtimpact": fieldDebtImpact, "debteffort": fieldDebtEffort,
}

// normalizeColumn leaves a column's name as lower case letters and digits, so that "Issue key" and "issue_key" are one
func normalizeColumn(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}

	return b.String()
}

// detectDelimiter picks the character that separates the cells from the header line, as spreadsheets in some places
// write semicolons or tabs
func detectDelimiter(data []byte) rune {
	line, _, _ := bytes.Cut(data, []byte("\n"))
	best, most := ',', 0
	for _, d := range []rune{',', ';', '\t'} {
		if n := bytes.Count(line, []byte(string(d))); n > most {
			best, most = d, n
		}
	}

	return best
}

// ParseCSV reads issues from a CSV file with a header row. Columns are matched by name, those Thunderdome doesn't use
// are ignored. A column of labels, sprints or versions may be repeated, as Jira does.
func ParseCSV(data []byte) ([]thunderdome.ImportItem, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = detectDelimiter(data)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, thunderdome.ErrImportFileEmpty
	} else if err != nil {
		return nil, thunderdome.ErrImportFileInvalid
	}
	columns := make([]int, len(header))
	hasTitle := false
	for i, name := range header {
		columns[i] = columnFields[normalizeColumn(name)]
		hasTitle = hasTitle || columns[i] == fieldTitle
	}
	if !hasTitle {
		return nil, thunderdome.ErrImportFileInvalid
	}

	items := make([]thunderdome.ImportItem, 0)
	keys := map[string]bool{}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, thunderdome.ErrImportFileInvalid
		}

		cells := map[int][]string{}
		var extras []thunderdome.ImportField
		for i, cell := range record {
			if i < len(columns) && columns[i] != 0 && strings.TrimSpace(cell) != "" {
				cells[columns[i]] = append(cells[columns[i]], cell)
			} else if i < len(columns) && columns[i] == 0 {
				// a column that isn't one of an issue's own is a field of the other tool
				extras = appendField(extras, header[i], cell)
			}
		}
		if len(cells) == 0 {
			continue
		}
		if len(items) >= thunderdome.ImportMaxItems {
			return nil, thunderdome.ErrImportFileTooMany
		}

		// the line the row starts on is what a person finds in their spreadsheet
		row, _ := reader.FieldPos(0)
		item := csvItem(cells, row)
		item.Fields = extras
		if keys[item.Key] {
			return nil, thunderdome.ErrImportFileDuplicateKey
		}
		keys[item.Key] = true
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, thunderdome.ErrImportFileEmpty
	}

	return items, nil
}

// acceptanceCriteria reads a cell as the criteria it lists, one for each line. A line starting [x] is met, one starting
// [ ] or a bullet isn't, which is how an export writes them. Lines past what an item holds are left out.
func acceptanceCriteria(cell string) []thunderdome.ImportAcceptanceCriterion {
	criteria := make([]thunderdome.ImportAcceptanceCriterion, 0)
	for _, line := range strings.Split(strings.ReplaceAll(cell, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		met := false
		switch {
		case strings.HasPrefix(line, "[x]"), strings.HasPrefix(line, "[X]"):
			met = true
			line = line[3:]
		case strings.HasPrefix(line, "[ ]"):
			line = line[3:]
		default:
			line = strings.TrimLeft(line, "-*• ")
		}
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if len(criteria) >= thunderdome.ItemAcceptanceMaxPerItem {
			break
		}
		criteria = append(criteria, thunderdome.ImportAcceptanceCriterion{
			Text: truncate(line, thunderdome.ItemAcceptanceMaxTextLength), Met: met,
		})
	}

	return criteria
}

// csvItem makes an issue of the cells of one row. A row without a key is given one that no other can have, as the
// issues of an import are told apart by them.
func csvItem(cells map[int][]string, row int) thunderdome.ImportItem {
	first := func(field int) string {
		if values := cells[field]; len(values) > 0 {
			return strings.TrimSpace(values[0])
		}

		return ""
	}

	item := thunderdome.ImportItem{
		Key: first(fieldKey), URL: first(fieldURL), Title: first(fieldTitle),
		Type: first(fieldType), Status: first(fieldStatus), Priority: first(fieldPriority),
		StoryPoints: parsePoints(first(fieldPoints)), ParentKey: first(fieldParent),
		Assignee: person(first(fieldAssignee)), Reporter: person(first(fieldReporter)),
		Labels:    labelsOf(cells[fieldLabels]),
		Sprints:   sprintsOf(cells[fieldSprint]),
		Releases:  releasesOf(cells[fieldRelease]),
		CreatedAt: parseTime(first(fieldCreated)), UpdatedAt: parseTime(first(fieldUpdated)),
		ResolvedAt: parseTime(first(fieldResolved)),
		Links:      make([]thunderdome.ImportLink, 0), Comments: make([]thunderdome.ImportComment, 0),
		CommentAuthors: make([]thunderdome.ImportPerson, 0), Attachments: make([]thunderdome.ImportAttachment, 0),
	}
	item.ID = item.Key
	if item.Key == "" {
		item.Key = fmt.Sprintf("row_%d", row)
		item.ID = uuid.NewString()
	}
	if item.Title == "" {
		item.Title = item.Key
	}
	item.IsSubTask = isSubTask(item.Type)
	item.StatusCategory = statusCategory(item.Status)
	item.PriorityRank = priorityRank(item.Priority)

	item.DescriptionHTML = textToHTML(first(fieldDescription))
	item.AcceptanceCriteria = acceptanceCriteria(first(fieldAcceptance))
	item.TechDebt = isYes(first(fieldTechDebt))
	if item.TechDebt {
		item.DebtImpact, item.DebtEffort = debtRating(first(fieldDebtImpact)), debtRating(first(fieldDebtEffort))
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}

	return item
}

// isYes reads a cell as a yes, as the spreadsheet of an export writes it or a person would
func isYes(cell string) bool {
	switch strings.ToLower(strings.TrimSpace(cell)) {
	case "yes", "y", "true", "1", "x":
		return true
	}

	return false
}

// debtRating reads a cell as a rating of tech debt, empty when it isn't one
func debtRating(cell string) string {
	rating, err := thunderdome.NormalizeDebtRating(cell)
	if err != nil {
		return ""
	}

	return rating
}
