package thunderdome

// Sizes of a page of the skills matrix, and how many wanting to learn a skill make it much wanted
const (
	SkillMatrixMaxPeople    = 50
	SkillMatrixMaxSkills    = 20
	SkillMatrixManyLearners = 3
)

// The skills a matrix can be narrowed to
const (
	// SkillMatrixSingle are those only one person has
	SkillMatrixSingle = "single"
	// SkillMatrixWanted are those many want to learn
	SkillMatrixWanted = "wanted"
)

// SkillMatrixFilter narrows the skills of a matrix and pages it
type SkillMatrixFilter struct {
	// Category is a catalog category, nil for any
	Category *string
	// Focus is SkillMatrixSingle, SkillMatrixWanted or empty for any
	Focus        string
	PeopleLimit  int
	PeopleOffset int
	SkillLimit   int
	SkillOffset  int
}

// SkillMatrixSkill is a column of the matrix, counted over everyone in the scope
type SkillMatrixSkill struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// Holders have the skill, those who want to learn it are never among them
	Holders  int `json:"holders"`
	Learners int `json:"learners"`
}

// SkillMatrixCell is what a person shares about a skill
type SkillMatrixCell struct {
	SkillID  string `json:"skillId"`
	Learning bool   `json:"learning"`
	Level    string `json:"level"`
	Mentor   bool   `json:"mentor"`
}

// SkillMatrixPerson is a row of the matrix
type SkillMatrixPerson struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Email string            `json:"-"`
	Cells []SkillMatrixCell `json:"cells"`
}

// SkillMatrix is a page of the people of a scope against the skills they share
type SkillMatrix struct {
	Skills      []*SkillMatrixSkill  `json:"skills"`
	People      []*SkillMatrixPerson `json:"people"`
	SkillTotal  int                  `json:"skillTotal"`
	PeopleTotal int                  `json:"peopleTotal"`
	// Categories are those of the skills shared in the scope, whatever the filter
	Categories []string `json:"categories"`
	// ManyLearners is how many wanting to learn a skill make it much wanted
	ManyLearners int `json:"manyLearners"`
	// CanExport is whether the viewer may export the matrix
	CanExport bool `json:"canExport"`
}
