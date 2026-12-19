package thunderdome

// How a skill that unfinished work needs is thinly held
const (
	// SkillGapNobody has no one who shares the skill, learning it or not
	SkillGapNobody = "none"
	// SkillGapLearners has only people learning it
	SkillGapLearners = "learners"
	// SkillGapOne has a single person who holds it
	SkillGapOne = "one"
)

// SkillGapCoverage names the gap a skill with these many holders and learners leaves, empty when it leaves none
func SkillGapCoverage(holders int, learners int) string {
	switch {
	case holders > 1:
		return ""
	case holders == 1:
		return SkillGapOne
	case learners > 0:
		return SkillGapLearners
	default:
		return SkillGapNobody
	}
}

// SkillGaps is what the people behind a sprint or release lack for its unfinished work items
type SkillGaps struct {
	// Enabled is false for projects without an organization or whose organization has profiles off, and for those
	// outside the organization
	Enabled bool `json:"enabled"`
	// Needed is how many different skills the unfinished items need
	Needed int         `json:"needed"`
	Gaps   []*SkillGap `json:"gaps"`
}

// SkillGap is a needed skill held by nobody, by learners only or by one person
type SkillGap struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Retired  bool   `json:"retired"`
	// Coverage is none, learners or one
	Coverage string `json:"coverage"`
	// Items are the unfinished ones that need the skill
	Items []*SkillGapItem `json:"items"`
}

// SkillGapItem is an unfinished work item that needs a skill
type SkillGapItem struct {
	ID      string `json:"id"`
	ItemKey string `json:"itemKey"`
	Title   string `json:"title"`
}
