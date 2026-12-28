package itemexport

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var traceabilityHeader = []string{
	"Key", "Title", "Kind", "Status", "Release", "Work", "Work done", "Progress", "Verified", "Gap", "Test result",
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}

	return ""
}

// WriteTraceability writes a traceability report as CSV, a row for each requirement and then one for each piece of
// work that satisfies none
func WriteTraceability(w io.Writer, report *thunderdome.Traceability) error {
	if _, err := io.WriteString(w, byteOrderMark); err != nil {
		return err
	}

	writer := csv.NewWriter(w)
	if err := writer.Write(traceabilityHeader); err != nil {
		return err
	}
	for _, r := range report.Requirements {
		work := make([]string, 0, len(r.Work))
		for _, item := range r.Work {
			work = append(work, item.ItemKey)
		}
		record := []string{
			r.ItemKey, r.Title, "requirement", r.Status.Name, r.ReleaseName, strings.Join(work, listSeparator),
			strconv.Itoa(r.WorkDone) + "/" + strconv.Itoa(r.WorkTotal), strconv.Itoa(r.Progress) + "%",
			yesNo(r.Verified), r.Gap, testVerdictName(r.Verdict),
		}
		for index := range record {
			record[index] = cell(record[index])
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	for _, item := range report.WithoutRequirement {
		record := []string{
			item.ItemKey, item.Title, "work", item.Status.Name, "", "", "", "", "", thunderdome.TraceGapNoRequirement, "",
		}
		for index := range record {
			record[index] = cell(record[index])
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()

	return writer.Error()
}

// testVerdictName is how the verdict of a requirement's test cases reads, empty without any
func testVerdictName(verdict string) string {
	switch verdict {
	case thunderdome.TestResultPassed:
		return "Passed"
	case thunderdome.TestResultFailed:
		return "Failed"
	case thunderdome.TestVerdictNotRun:
		return "Not run"
	default:
		return ""
	}
}
