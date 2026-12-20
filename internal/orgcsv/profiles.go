package orgcsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var skillHeader = []string{"Name", "Category"}

var credentialHeader = []string{
	"External ID", "Email", "Person", "Type", "Certification", "Issuer", "Earned", "Expires", "Credential ID", "Link",
	"Skills", "Verified",
}

// writeTable writes a header and rows, none of which a spreadsheet will run as a formula
func writeTable(w io.Writer, names []string, rows [][]string) error {
	if _, err := io.WriteString(w, byteOrderMark); err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	for _, row := range append([][]string{names}, rows...) {
		cells := slices.Clone(row)
		for i := range cells {
			cells[i] = escape(cells[i])
		}
		if err := writer.Write(cells); err != nil {
			return err
		}
	}
	writer.Flush()

	return writer.Error()
}

type tableRow struct {
	line int
	// cell gets the value of a column by its name as column gives it, empty when the file lacks it
	cell func(string) string
}

// readTable reads a file with a header row, which must have at least one column of each set of required ones
func readTable(data []byte, required ...[]string) ([]tableRow, error) {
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
	for _, any := range required {
		if !slices.ContainsFunc(any, func(name string) bool { _, ok := columns[name]; return ok }) {
			return nil, thunderdome.ErrOrganizationImportInvalid
		}
	}

	rows := make([]tableRow, 0)
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		} else if err != nil {
			return nil, thunderdome.ErrOrganizationImportInvalid
		}
		if !slices.ContainsFunc(record, func(v string) bool { return strings.TrimSpace(v) != "" }) {
			continue
		}
		if len(rows) >= thunderdome.ProfileImportMaxRows {
			return nil, thunderdome.ErrOrganizationImportTooMany
		}
		line, _ := reader.FieldPos(0)
		rows = append(rows, tableRow{line: line, cell: func(name string) string {
			if i, ok := columns[name]; ok && i < len(record) {
				return unescape(record[i])
			}
			return ""
		}})
	}
}

// WriteSkills writes the skill catalog
func WriteSkills(w io.Writer, skills []*thunderdome.OrganizationSkill) error {
	rows := make([][]string, 0, len(skills))
	for _, s := range skills {
		rows = append(rows, []string{s.Name, s.Category})
	}

	return writeTable(w, skillHeader, rows)
}

// ParseSkills reads a skill catalog file, which needs a Name column
func ParseSkills(data []byte) ([]thunderdome.SkillImportRow, error) {
	table, err := readTable(data, []string{"name"})
	if err != nil {
		return nil, err
	}
	rows := make([]thunderdome.SkillImportRow, 0, len(table))
	for _, r := range table {
		rows = append(rows, thunderdome.SkillImportRow{Row: r.line, Name: r.cell("name"), Category: r.cell("category")})
	}

	return rows, nil
}

// WriteCredentials writes certification records, one a row
func WriteCredentials(w io.Writer, records []thunderdome.CredentialExportRow) error {
	rows := make([][]string, 0, len(records))
	for _, r := range records {
		rows = append(rows, credentialCells(r))
	}

	return writeTable(w, credentialHeader, rows)
}

// credentialCells are the values of a record under credentialHeader
func credentialCells(r thunderdome.CredentialExportRow) []string {
	return []string{
		r.ExternalID, r.Email, r.Name, r.Record.Kind, r.Record.Name, r.Record.Issuer, r.Record.EarnedDate,
		r.Record.ExpiryDate, r.Record.CredentialNumber, r.Record.URL, strings.Join(r.Skills, "; "), yesNo(r.Verified),
	}
}

// ParseCredentials reads a certification records file. It needs a Certification column and one of Email or External
// ID. The Person and Verified columns of an export are not read.
func ParseCredentials(data []byte) ([]thunderdome.CredentialImportRow, error) {
	table, err := readTable(data, []string{"certification"}, []string{"email", "externalid"})
	if err != nil {
		return nil, err
	}
	rows := make([]thunderdome.CredentialImportRow, 0, len(table))
	for _, r := range table {
		kind := strings.ToLower(r.cell("type"))
		switch kind {
		case "training", "course or training":
			kind = "course"
		}
		skills := make([]string, 0)
		for name := range strings.SplitSeq(r.cell("skills"), ";") {
			if name = strings.TrimSpace(name); name != "" {
				skills = append(skills, name)
			}
		}
		rows = append(rows, thunderdome.CredentialImportRow{
			Row: r.line, ExternalID: r.cell("externalid"), Email: r.cell("email"), Skills: skills,
			Record: thunderdome.MemberCredentialInput{
				Kind: kind, Name: r.cell("certification"), Issuer: r.cell("issuer"), EarnedDate: r.cell("earned"),
				ExpiryDate: r.cell("expires"), CredentialNumber: r.cell("credentialid"), URL: r.cell("link"),
			},
		})
	}

	return rows, nil
}
