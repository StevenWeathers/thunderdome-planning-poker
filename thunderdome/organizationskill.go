package thunderdome

import "errors"

const (
	// OrganizationSkillNameMaxLength is the longest name of a skill
	OrganizationSkillNameMaxLength = 64
	// OrganizationSkillCategoryMaxLength is the longest name of a category of skills
	OrganizationSkillCategoryMaxLength = 64
	// OrganizationSkillMaxPerOrganization is the most skills an organization's catalog holds
	OrganizationSkillMaxPerOrganization = 1000
	// OrganizationSkillMaxPendingPerMember is the most skills a member has waiting for approval at once
	OrganizationSkillMaxPendingPerMember = 20
)

// Where a skill stands in the catalog
const (
	OrganizationSkillActive = "active"
	// OrganizationSkillPending waits for an admin, seen only by them and whoever suggested it
	OrganizationSkillPending = "pending"
	// OrganizationSkillRetired takes no new use, those who have it keep it
	OrganizationSkillRetired = "retired"
)

var (
	ErrOrganizationSkillNotFound  = errors.New("ORGANIZATION_SKILL_NOT_FOUND")
	ErrDuplicateOrganizationSkill = errors.New("DUPLICATE_ORGANIZATION_SKILL")
	ErrOrganizationSkillRetired   = errors.New("ORGANIZATION_SKILL_RETIRED")
	ErrOrganizationSkillLimit     = errors.New("ORGANIZATION_SKILL_LIMIT")
	ErrOrganizationSkillInvalid   = errors.New("ORGANIZATION_SKILL_INVALID")
)

// OrganizationSkill is a skill in an organization's catalog
type OrganizationSkill struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Status   string `json:"status"`
	// SuggestedByName names who suggested a pending skill, for admins
	SuggestedByName string `json:"suggestedByName,omitempty"`
}

// OrganizationSkillCatalog is the catalog as one person may see it
type OrganizationSkillCatalog struct {
	// OpenCatalog lets members' new skills be used without approval
	OpenCatalog bool                 `json:"openCatalog"`
	IsAdmin     bool                 `json:"isAdmin"`
	Skills      []*OrganizationSkill `json:"skills"`
}

// StarterOrganizationSkills is the catalog offered to organizations that ask for one
var StarterOrganizationSkills = []OrganizationSkill{
	{Category: "Languages", Name: "Go"},
	{Category: "Languages", Name: "Java"},
	{Category: "Languages", Name: "JavaScript"},
	{Category: "Languages", Name: "Python"},
	{Category: "Languages", Name: "SQL"},
	{Category: "Languages", Name: "TypeScript"},
	{Category: "Cloud and operations", Name: "AWS"},
	{Category: "Cloud and operations", Name: "Azure"},
	{Category: "Cloud and operations", Name: "Docker"},
	{Category: "Cloud and operations", Name: "Google Cloud"},
	{Category: "Cloud and operations", Name: "Kubernetes"},
	{Category: "Design", Name: "Accessibility"},
	{Category: "Design", Name: "Interaction design"},
	{Category: "Design", Name: "User research"},
	{Category: "Delivery", Name: "Product discovery"},
	{Category: "Delivery", Name: "Test automation"},
	{Category: "Facilitation", Name: "Coaching"},
	{Category: "Facilitation", Name: "Mentoring"},
	{Category: "Facilitation", Name: "Workshop facilitation"},
}
