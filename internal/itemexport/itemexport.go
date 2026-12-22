// Package itemexport writes work items out as CSV, XML or JSON files
package itemexport

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Format is a kind of file work items can be written as
type Format string

const (
	CSV  Format = "csv"
	XML  Format = "xml"
	JSON Format = "json"
)

// ContentType is the media type of a file in the format
func (f Format) ContentType() string {
	switch f {
	case CSV:
		return "text/csv; charset=utf-8"
	case XML:
		return "application/xml; charset=utf-8"
	default:
		return "application/json; charset=utf-8"
	}
}

// listSeparator parts the assignees and labels sharing a CSV cell
const listSeparator = "; "

// byteOrderMark has Excel read a CSV file as UTF-8, without it other alphabets are garbled
const byteOrderMark = "\xef\xbb\xbf"

var csvHeader = []string{
	"Key", "Type", "Title", "Description", "Status", "Status Category", "Priority", "Story Points", "Parent Key",
	"Assignees", "Reporter", "Labels", "Release", "Sprint", "Start Date", "End Date", "External Reference",
	"External Link", "Created", "Updated", "Archived", "Acceptance Criteria", "Tech Debt", "Debt Impact", "Debt Effort",
	"Score", "Solution", "Rabbit Holes", "No-gos", "Appetite", "Pitch State", "Nice To Have",
	"Hill Position", "Cooldown",
}

// Write puts the items into w in the format
func Write(w io.Writer, format Format, items []*thunderdome.ExportedItem) error {
	switch format {
	case CSV:
		return writeCSV(w, items)
	case XML:
		return writeXML(w, items)
	case JSON:
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		// the descriptions are HTML, which reads better unescaped
		encoder.SetEscapeHTML(false)
		return encoder.Encode(items)
	default:
		return fmt.Errorf("unknown export format %q", format)
	}
}

// cell keeps a spreadsheet from running a value as a formula, which it would for these first characters
func cell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}

	return value
}

func writeCSV(w io.Writer, items []*thunderdome.ExportedItem) error {
	if _, err := io.WriteString(w, byteOrderMark); err != nil {
		return err
	}

	writer := csv.NewWriter(w)
	// every item lists the same fields, so the first one names the columns
	header := slices.Clone(csvHeader)
	if len(items) > 0 {
		for _, field := range items[0].CustomFields {
			header = append(header, cell(field.Name))
		}
	}
	if err := writer.Write(header); err != nil {
		return err
	}
	for _, item := range items {
		archived := ""
		if item.ArchivedAt != nil {
			archived = item.ArchivedAt.UTC().Format(time.RFC3339)
		}
		record := []string{
			item.Key, item.Type, item.Title, item.Description, item.Status, item.StatusCategory, item.Priority,
			item.StoryPoints, item.ParentKey, strings.Join(item.Assignees, listSeparator), item.Reporter,
			strings.Join(item.Labels, listSeparator), item.Release, item.Sprint, item.StartDate, item.EndDate,
			item.ExternalReferenceID, item.ExternalReferenceLink, item.CreatedAt.UTC().Format(time.RFC3339),
			item.UpdatedAt.UTC().Format(time.RFC3339), archived, criteriaCell(item.AcceptanceCriteria), yesNo(item.TechDebt), item.DebtImpact, item.DebtEffort,
			scoreCell(item.Score), item.Solution, item.RabbitHoles, item.NoGos, item.Appetite, item.PitchState, strconv.FormatBool(item.NiceToHave),
			strconv.Itoa(item.HillPosition), item.Cooldown,
		}
		for index := range record {
			record[index] = cell(record[index])
		}
		for _, field := range item.CustomFields {
			// a number, even a negative one, is no formula
			if field.Type == thunderdome.CustomFieldNumber {
				record = append(record, field.Value)
			} else {
				record = append(record, cell(field.Value))
			}
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()

	return writer.Error()
}

// scoreCell writes a score as it is, empty for an item without one
func scoreCell(score *float64) string {
	if score == nil {
		return ""
	}

	return strconv.FormatFloat(*score, 'f', -1, 64)
}

// criteriaCell lists the criteria one to a line, as [x] or [ ] and the text, in the form an import reads
func criteriaCell(criteria []thunderdome.ExportedAcceptanceCriterion) string {
	lines := make([]string, 0, len(criteria))
	for _, c := range criteria {
		mark := "[ ] "
		if c.Met {
			mark = "[x] "
		}
		lines = append(lines, mark+c.Text)
	}

	return strings.Join(lines, "\n")
}

func writeXML(w io.Writer, items []*thunderdome.ExportedItem) error {
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")

	return encoder.Encode(struct {
		XMLName xml.Name                    `xml:"items"`
		Items   []*thunderdome.ExportedItem `xml:"item"`
	}{Items: items})
}
