package orgcsv

import (
	"archive/zip"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the columns every file has for the person of a row, by which the files can be joined
var personHeader = []string{"User ID", "Email", "External ID", "Name"}

func personCells(p thunderdome.OrganizationPersonRef, more ...string) []string {
	return append([]string{p.UserID, p.Email, p.ExternalID, p.Name}, more...)
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}

func status(disabled bool) string {
	if disabled {
		return "Disabled"
	}

	return "Active"
}

type peopleFile struct {
	name   string
	header []string
	rows   [][]string
}

// WritePeople writes a zip of CSV files of who is in an organization. The files and columns of roles, reporting lines
// and profiles are left out while the organization has those switched off. It can't be imported.
func WritePeople(w io.Writer, people *thunderdome.OrganizationPeople) error {
	files := []peopleFile{membersFile(people), teamsFile(people.Teams)}
	if people.StructureEnabled {
		files = append(files, reportingFile(people.ReportingLines))
	}
	if people.ProfilesEnabled {
		files = append(files, skillsFile(people.Skills), certificationsFile(people.Certifications))
	}

	archive := zip.NewWriter(w)
	now := time.Now().UTC()
	for _, f := range files {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate, Modified: now})
		if err != nil {
			return err
		}
		if err := writeTable(entry, f.header, f.rows); err != nil {
			return err
		}
	}

	return archive.Close()
}

func membersFile(people *thunderdome.OrganizationPeople) peopleFile {
	type column struct {
		name  string
		value func(*thunderdome.OrganizationPerson) string
	}
	type person = thunderdome.OrganizationPerson
	columns := []column{
		{"Status", func(m *person) string { return status(m.Disabled) }},
		{"Permission role", func(m *person) string { return m.Role }},
	}
	if people.StructureEnabled {
		columns = append(columns,
			column{"Organization roles", func(m *person) string { return strings.Join(m.Roles, "; ") }})
	}
	columns = append(columns, column{"Job title", func(m *person) string { return m.JobTitle }})
	if people.ProfilesEnabled {
		columns = append(columns,
			column{"Start date", func(m *person) string { return m.StartDate }},
			column{"Bio", func(m *person) string { return m.Bio }},
			column{"Ask me about", func(m *person) string { return m.AskMeAbout }})
	}
	for _, field := range people.ContactFields {
		columns = append(columns, column{field, func(m *person) string { return m.Contacts[field] }})
	}

	header := slices.Clone(personHeader)
	for _, c := range columns {
		header = append(header, c.name)
	}
	rows := make([][]string, 0, len(people.Members))
	for _, m := range people.Members {
		row := personCells(m.OrganizationPersonRef)
		for _, c := range columns {
			row = append(row, c.value(m))
		}
		rows = append(rows, row)
	}

	return peopleFile{"members.csv", header, rows}
}

func teamsFile(memberships []thunderdome.OrganizationPersonTeam) peopleFile {
	rows := make([][]string, 0, len(memberships))
	for _, t := range memberships {
		rows = append(rows, personCells(t.OrganizationPersonRef,
			yesNo(t.OrganizationMember), t.Department, t.Team, t.Role, status(t.Disabled)))
	}

	return peopleFile{"teams.csv", slices.Concat(personHeader, []string{
		"Organization member", "Department", "Team", "Permission role", "Status"}), rows}
}

func reportingFile(lines []thunderdome.OrganizationPersonLead) peopleFile {
	rows := make([][]string, 0, len(lines))
	for _, l := range lines {
		primary := ""
		if l.Primary != nil {
			primary = yesNo(*l.Primary)
		}
		rows = append(rows, personCells(l.Person,
			l.Lead.UserID, l.Lead.Email, l.Lead.ExternalID, l.Lead.Name, l.LeadRole, primary))
	}

	return peopleFile{"reporting-lines.csv", slices.Concat(personHeader, []string{
		"Lead user ID", "Lead email", "Lead external ID", "Lead", "Lead role", "Primary"}), rows}
}

func skillsFile(skills []thunderdome.OrganizationPersonSkill) peopleFile {
	rows := make([][]string, 0, len(skills))
	for _, s := range skills {
		rows = append(rows, personCells(s.OrganizationPersonRef, s.Skill, s.Level, yesNo(s.Mentor), yesNo(s.Learning)))
	}

	return peopleFile{"skills.csv", slices.Concat(personHeader, []string{"Skill", "Level", "Mentor", "Wants to learn"}), rows}
}

// certificationsFile is the certification export with the user ID the other files have
func certificationsFile(records []thunderdome.CredentialExportRow) peopleFile {
	rows := make([][]string, 0, len(records))
	for _, r := range records {
		rows = append(rows, append([]string{r.UserID}, credentialCells(r)...))
	}

	return peopleFile{"certifications.csv", append([]string{personHeader[0]}, credentialHeader...), rows}
}
