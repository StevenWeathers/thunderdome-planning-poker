package orgcsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// labelSeparator parts the labels sharing a cell, which no label's name has
const labelSeparator = ";"

var riskHeader = []string{
	"Title", "Description", "Likelihood", "Impact", "Score", "Band", "Response", "Mitigation Plan", "Owner",
	"Review Date", "Labels", "Status", "Register", "Created", "Closed",
}

// WriteRisks writes risks, one a row
func WriteRisks(w io.Writer, risks []*thunderdome.Risk) error {
	rows := make([][]string, 0, len(risks))
	for _, r := range risks {
		labels := make([]string, 0, len(r.Labels))
		for _, l := range r.Labels {
			labels = append(labels, l.Name)
		}
		status, closed := "Open", ""
		if r.ClosedAt != nil {
			status, closed = "Closed", r.ClosedAt.UTC().Format(time.DateOnly)
		}
		rows = append(rows, []string{
			r.Title, r.Description, strconv.Itoa(r.Likelihood), strconv.Itoa(r.Impact), strconv.Itoa(r.Score), r.Band,
			r.Response, r.MitigationPlan, r.OwnerName, r.ReviewDate, strings.Join(labels, labelSeparator+" "), status,
			r.Source.Name, r.CreatedAt.UTC().Format(time.DateOnly), closed,
		})
	}

	return writeTable(w, riskHeader, rows)
}

// ParseRisks reads a file of risks, which needs Title, Likelihood and Impact columns. Other columns of an export are
// left out.
func ParseRisks(data []byte) ([]thunderdome.RiskImportRow, error) {
	data = bytes.TrimPrefix(data, []byte(byteOrderMark))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter(data)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	names, err := reader.Read()
	if err != nil {
		return nil, thunderdome.ErrRiskImportInvalid
	}
	columns := map[string]int{}
	for i, name := range names {
		columns[column(name)] = i
	}
	for _, needed := range []string{"title", "likelihood", "impact"} {
		if _, ok := columns[needed]; !ok {
			return nil, thunderdome.ErrRiskImportInvalid
		}
	}

	rows := make([]thunderdome.RiskImportRow, 0)
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		} else if err != nil {
			return nil, thunderdome.ErrRiskImportInvalid
		}
		if strings.TrimSpace(strings.Join(record, "")) == "" {
			continue
		}
		if len(rows) >= thunderdome.RisksMax {
			return nil, thunderdome.ErrRiskImportTooMany
		}
		cell := func(name string) string {
			if i, ok := columns[name]; ok && i < len(record) {
				return unescape(record[i])
			}
			return ""
		}
		line, _ := reader.FieldPos(0)
		row := thunderdome.RiskImportRow{
			Row: line, Title: cell("title"), Description: cell("description"), Likelihood: cell("likelihood"),
			Impact: cell("impact"), Response: cell("response"), MitigationPlan: cell("mitigationplan"),
			Owner: cell("owner"), ReviewDate: cell("reviewdate"), Status: cell("status"),
		}
		for label := range strings.SplitSeq(cell("labels"), labelSeparator) {
			if label = strings.TrimSpace(label); label != "" {
				row.Labels = append(row.Labels, label)
			}
		}
		rows = append(rows, row)
	}
}
