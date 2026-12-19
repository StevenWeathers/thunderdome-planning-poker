package thunderdome

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	CompetencyNameMaxLength = 128
	// CompetencyTextMaxLength is the longest description of a competency or of one of its levels
	CompetencyTextMaxLength = 2000
	CompetencyMaxLevels     = 10
	// CompetencyMaxPerOrganization is the most competencies an organization has
	CompetencyMaxPerOrganization = 100
)

var (
	ErrCompetencyNotFound   = errors.New("COMPETENCY_NOT_FOUND")
	ErrCompetencyInvalid    = errors.New("COMPETENCY_INVALID")
	ErrCompetencyExists     = errors.New("COMPETENCY_EXISTS")
	ErrCompetencyLimit      = errors.New("COMPETENCY_LIMIT")
	ErrCompetencyLevelInUse = errors.New("COMPETENCY_LEVEL_IN_USE")
)

// CompetencyOrganization is an organization whose competencies the person can read
type CompetencyOrganization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Competency is something an organization expects of its people, described level by level
type Competency struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Levels      []string `json:"levels"`
	// Skills are related catalog skills, informing only. None while the organization has profiles off.
	Skills []*CompetencySkill `json:"skills"`
}

// CompetencyExpectation is the level of a competency a role expects, counted from 1
type CompetencyExpectation struct {
	CompetencyID string `json:"competencyId"`
	Level        int    `json:"level"`
}

// CompetencyRole is an organization role with what it expects
type CompetencyRole struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	DepartmentID   string `json:"departmentId"`
	DepartmentName string `json:"departmentName"`
	// Mine is set on the roles the reader holds
	Mine      bool                    `json:"mine"`
	CanManage bool                    `json:"canManage"`
	Expected  []CompetencyExpectation `json:"expected"`
}

// CompetencyLibrary is an organization's competencies and what each of its roles expects of them
type CompetencyLibrary struct {
	// CanManage is set for those who define the competencies
	CanManage    bool              `json:"canManage"`
	Competencies []*Competency     `json:"competencies"`
	Roles        []*CompetencyRole `json:"roles"`
	// Skills are those that can be related to a competency, for those who define them
	Skills []*SkillChoice `json:"skills"`
}

// CompetencyInput is a competency to add or change
type CompetencyInput struct {
	Name        string
	Description string
	Levels      []string
	// Skills are left as they are when nil
	Skills *[]CompetencySkillInput
}

// Normalize trims the input and checks its lengths
func (c *CompetencyInput) Normalize() error {
	clean := func(s string) string {
		return strings.TrimSpace(strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), ""))
	}
	c.Name, c.Description = clean(c.Name), clean(c.Description)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > CompetencyNameMaxLength ||
		utf8.RuneCountInString(c.Description) > CompetencyTextMaxLength ||
		len(c.Levels) == 0 || len(c.Levels) > CompetencyMaxLevels {
		return ErrCompetencyInvalid
	}
	if err := normalizeCompetencySkills(c.Skills); err != nil {
		return err
	}
	for i := range c.Levels {
		c.Levels[i] = clean(c.Levels[i])
		if c.Levels[i] == "" || utf8.RuneCountInString(c.Levels[i]) > CompetencyTextMaxLength {
			return ErrCompetencyInvalid
		}
	}

	return nil
}
