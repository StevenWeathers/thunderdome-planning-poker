package thunderdome

import (
	"slices"

	"github.com/google/uuid"
)

// CompetencyMaxSkills is the most catalog skills a competency can list
const CompetencyMaxSkills = 10

// SkillChoice is a skill from the organization's catalog that can be linked to something
type SkillChoice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// CompetencySkill is a catalog skill related to a competency
type CompetencySkill struct {
	ItemSkill
	// Level is the skill level expected: beginner, intermediate, advanced, expert, or empty
	Level string `json:"level"`
}

// CompetencySkillInput is a skill to relate to a competency
type CompetencySkillInput struct {
	SkillID string
	Level   string
}

// normalizeCompetencySkills checks the skills asked for, each listed once at a level there is
func normalizeCompetencySkills(skills *[]CompetencySkillInput) error {
	if skills == nil {
		return nil
	}
	if len(*skills) > CompetencyMaxSkills {
		return ErrCompetencyInvalid
	}
	seen := make(map[string]bool, len(*skills))
	for i, skill := range *skills {
		id, err := uuid.Parse(skill.SkillID)
		if err != nil || seen[id.String()] || !slices.Contains(MemberSkillLevels, skill.Level) {
			return ErrCompetencyInvalid
		}
		seen[id.String()] = true
		(*skills)[i].SkillID = id.String()
	}

	return nil
}

// SkillMentor is someone who offers to mentor a skill
type SkillMentor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
