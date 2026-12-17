// Package orgcsv reads and writes an organization's roles and reporting lines as CSV
package orgcsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var header = []string{"Email", "Name", "Roles", "Lead email", "Lead role", "Primary"}

// the byte order mark has spreadsheets read the file as UTF-8
const byteOrderMark = "\ufeff"

// these first characters make a spreadsheet run a value as a formula, so they are written after an apostrophe
const formulaStarts = "=+-@\t\r"

func escape(value string) string {
	if value != "" && strings.ContainsRune(formulaStarts, rune(value[0])) {
		return "'" + value
	}

	return value
}

func unescape(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 1 && value[0] == '\'' && strings.ContainsRune(formulaStarts, rune(value[1])) {
		return value[1:]
	}

	return value
}

// Write writes the rows, one for each lead of a member
func Write(w io.Writer, rows []thunderdome.OrganizationReportingRow) error {
	if _, err := io.WriteString(w, byteOrderMark); err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	if err := writer.Write(header); err != nil {
		return err
	}
	for _, row := range rows {
		primary := ""
		if row.Primary != nil {
			primary = "no"
			if *row.Primary {
				primary = "yes"
			}
		}
		record := []string{row.Email, row.Name, strings.Join(row.Roles, "; "), row.LeadEmail, row.LeadRole, primary}
		for i := range record {
			record[i] = escape(record[i])
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()

	return writer.Error()
}

// the character separating the cells, as spreadsheets in some places write semicolons or tabs
func delimiter(data []byte) rune {
	line, _, _ := bytes.Cut(data, []byte("\n"))
	best, most := ',', 0
	for _, d := range []rune{',', ';', '\t'} {
		if n := bytes.Count(line, []byte(string(d))); n > most {
			best, most = d, n
		}
	}

	return best
}

// column leaves a header as lower case letters, so that "Lead email" and "lead_email" are one
func column(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, strings.ToLower(name))
}

// Parse reads a file with a header row. Columns are matched by name, only Email is required.
func Parse(data []byte) ([]thunderdome.OrganizationReportingRow, error) {
	data = bytes.TrimPrefix(data, []byte(byteOrderMark))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter(data)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	names, err := reader.Read()
	if err != nil {
		return nil, thunderdome.ErrOrganizationImportInvalid
	}
	columns := map[string]int{}
	for i, name := range names {
		columns[column(name)] = i
	}
	if _, ok := columns["email"]; !ok {
		return nil, thunderdome.ErrOrganizationImportInvalid
	}

	rows := make([]thunderdome.OrganizationReportingRow, 0)
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, thunderdome.ErrOrganizationImportInvalid
		}
		cell := func(name string) string {
			if i, ok := columns[name]; ok && i < len(record) {
				return unescape(record[i])
			}
			return ""
		}
		// the line the row starts on is what a person finds in their spreadsheet
		line, _ := reader.FieldPos(0)
		row := thunderdome.OrganizationReportingRow{
			Row: line, Email: cell("email"), Name: cell("name"), LeadEmail: cell("leademail"), LeadRole: cell("leadrole"),
		}
		for role := range strings.SplitSeq(cell("roles"), ";") {
			if role = strings.TrimSpace(role); role != "" {
				row.Roles = append(row.Roles, role)
			}
		}
		switch strings.ToLower(cell("primary")) {
		case "yes", "y", "true", "1":
			yes := true
			row.Primary = &yes
		case "no", "n", "false", "0":
			no := false
			row.Primary = &no
		}
		// a row that changes nothing, such as an exported member without roles or a lead
		if len(row.Roles) == 0 && row.LeadEmail == "" && row.LeadRole == "" {
			continue
		}
		if len(rows) >= thunderdome.OrganizationReportingImportMaxRows {
			return nil, thunderdome.ErrOrganizationImportTooMany
		}
		rows = append(rows, row)
	}

	return rows, nil
}
