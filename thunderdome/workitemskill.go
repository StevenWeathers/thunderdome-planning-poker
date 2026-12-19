package thunderdome

import (
	"errors"
	"slices"
)

// ItemMaxSkills is the most catalog skills a work item can need
const ItemMaxSkills = 10

// ErrItemSkillInvalid is returned for too many skills, or one the project's organization doesn't offer
var ErrItemSkillInvalid = errors.New("ITEM_SKILL_INVALID")

// ItemSkill is a skill from the organization's catalog that a work item needs
type ItemSkill struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// Retired skills take no new use, items that have one keep it
	Retired bool `json:"retired"`
}

// ItemSkillCatalog is what a project's items can be said to need
type ItemSkillCatalog struct {
	// Enabled is false for projects without an organization, or whose organization has profiles off
	Enabled bool         `json:"enabled"`
	Skills  []*ItemSkill `json:"skills"`
}

// ItemSkillHolder is what someone shares about one of the skills an item needs
type ItemSkillHolder struct {
	UserID   string `json:"userId"`
	SkillID  string `json:"skillId"`
	Learning bool   `json:"learning"`
	// Level is empty when not given, and for those learning
	Level string `json:"level"`
}

// normalizeItemSkills drops repeats, refusing more than an item can need
func normalizeItemSkills(ids *[]string) error {
	if ids == nil {
		return nil
	}
	slices.Sort(*ids)
	*ids = slices.Compact(*ids)
	if len(*ids) > ItemMaxSkills {
		return ErrItemSkillInvalid
	}

	return nil
}
