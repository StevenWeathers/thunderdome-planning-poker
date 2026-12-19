package thunderdome

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCompetencyInputSkills(t *testing.T) {
	id := uuid.NewString()
	many := make([]CompetencySkillInput, CompetencyMaxSkills+1)
	for i := range many {
		many[i].SkillID = uuid.NewString()
	}
	tests := []struct {
		name   string
		skills []CompetencySkillInput
		ok     bool
	}{
		{"none", []CompetencySkillInput{}, true},
		{"with and without a level", []CompetencySkillInput{{SkillID: id, Level: "expert"}, {SkillID: uuid.NewString()}}, true},
		{"not a skill", []CompetencySkillInput{{SkillID: "go"}}, false},
		{"not a level", []CompetencySkillInput{{SkillID: id, Level: "wizard"}}, false},
		{"listed twice", []CompetencySkillInput{{SkillID: id}, {SkillID: id}}, false},
		{"too many", many, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := CompetencyInput{Name: "Delivery", Levels: []string{"a"}, Skills: &tt.skills}
			err := input.Normalize()
			if tt.ok {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrCompetencyInvalid)
			}
		})
	}
}
