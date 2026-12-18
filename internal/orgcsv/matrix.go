package orgcsv

import (
	"io"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// WriteSkillMatrix writes people against skills, a column a skill. A cell holds the level, "yes" when none was given,
// or "wants to learn".
func WriteSkillMatrix(w io.Writer, matrix *thunderdome.SkillMatrix) error {
	header := []string{"Name", "Email"}
	for _, s := range matrix.Skills {
		header = append(header, s.Name)
	}
	rows := make([][]string, 0, len(matrix.People))
	for _, person := range matrix.People {
		cells := make(map[string]string, len(person.Cells))
		for _, c := range person.Cells {
			value := c.Level
			switch {
			case c.Learning:
				value = "wants to learn"
			case value == "":
				value = "yes"
			}
			if c.Mentor {
				value += " (mentor)"
			}
			cells[c.SkillID] = value
		}
		row := []string{person.Name, person.Email}
		for _, s := range matrix.Skills {
			row = append(row, cells[s.ID])
		}
		rows = append(rows, row)
	}

	return writeTable(w, header, rows)
}
