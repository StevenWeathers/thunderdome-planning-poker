package orgcsv

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWriteSkillMatrix(t *testing.T) {
	var file bytes.Buffer
	require.NoError(t, WriteSkillMatrix(&file, &thunderdome.SkillMatrix{
		Skills: []*thunderdome.SkillMatrixSkill{{ID: "1", Name: "=Go"}, {ID: "2", Name: "Rust"}},
		People: []*thunderdome.SkillMatrixPerson{
			{Name: "@Amy", Email: "amy@example.com", Cells: []thunderdome.SkillMatrixCell{
				{SkillID: "1", Level: "expert", Mentor: true}, {SkillID: "2", Learning: true},
			}},
			{Name: "Ben", Cells: []thunderdome.SkillMatrixCell{{SkillID: "2"}}},
		},
	}))
	assert.Equal(t, byteOrderMark+"Name,Email,'=Go,Rust\n'@Amy,amy@example.com,expert (mentor),wants to learn\nBen,,,yes\n",
		file.String())
}
