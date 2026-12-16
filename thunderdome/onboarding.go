package thunderdome

import (
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// limits of an onboarding checklist, whose text is all plain
const (
	OnboardingMaxTemplates      = 50
	OnboardingMaxSteps          = 50
	OnboardingNameMaxLength     = 100
	OnboardingDescriptionMax    = 1000
	OnboardingStepTextMaxLength = 255
	OnboardingStepLinkMaxLength = 2048
	OnboardingMaxDueOffsetDays  = 365
)

// the owners of a template
const (
	OnboardingScopeTeam         = "team"
	OnboardingScopeDepartment   = "department"
	OnboardingScopeOrganization = "organization"
)

var (
	// ErrOnboardingInvalid is returned for a template or checklist that isn't allowed
	ErrOnboardingInvalid = errors.New("ONBOARDING_INVALID")
	// ErrOnboardingNotFound is returned when the template, checklist or step doesn't exist in the place asked
	ErrOnboardingNotFound = errors.New("ONBOARDING_NOT_FOUND")
	// ErrOnboardingLimitReached is returned when an owner has as many templates as it may
	ErrOnboardingLimitReached = errors.New("ONBOARDING_LIMIT_REACHED")
	// ErrOnboardingAlreadyStarted is returned when the template is already in progress for the member
	ErrOnboardingAlreadyStarted = errors.New("ONBOARDING_ALREADY_STARTED")
	// ErrOnboardingNotTeamMember is returned when the member or buddy named isn't on the team
	ErrOnboardingNotTeamMember = errors.New("ONBOARDING_NOT_TEAM_MEMBER")
)

// OnboardingOwner names what owns a template, one of its IDs is set
type OnboardingOwner struct {
	OrganizationID string
	DepartmentID   string
	TeamID         string
}

// OnboardingTemplateStep is one step of a template
type OnboardingTemplateStep struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Link is a web address or a path of the app, such as a wiki page, left empty for none
	Link string `json:"link"`
	// DueOffsetDays is how many days after the checklist starts the step is due, 0 for no due date
	DueOffsetDays int `json:"dueOffsetDays"`
}

// OnboardingTemplate is a reusable list of the steps of someone's onboarding
type OnboardingTemplate struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Steps       []*OnboardingTemplateStep `json:"steps"`
	// AutoStart starts a checklist for each member who joins a team the template applies to
	AutoStart bool `json:"autoStart"`
	// Scope is whether a team, department or organization owns it
	Scope     string    `json:"scope"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// OnboardingTemplateInput is what a template is made or changed to
type OnboardingTemplateInput struct {
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Steps       []*OnboardingTemplateStep `json:"steps"`
	AutoStart   bool                      `json:"autoStart"`
}

// Normalize tidies and validates the template, giving the steps that have none an ID
func (t *OnboardingTemplateInput) Normalize() error {
	t.Name = strings.Join(strings.Fields(strings.ToValidUTF8(t.Name, "")), " ")
	t.Description = strings.TrimSpace(strings.ToValidUTF8(t.Description, ""))
	if t.Name == "" || utf8.RuneCountInString(t.Name) > OnboardingNameMaxLength ||
		utf8.RuneCountInString(t.Description) > OnboardingDescriptionMax ||
		len(t.Steps) > OnboardingMaxSteps {
		return ErrOnboardingInvalid
	}

	if t.Steps == nil {
		t.Steps = make([]*OnboardingTemplateStep, 0)
	}
	seen := map[string]bool{}
	for _, step := range t.Steps {
		if step == nil {
			return ErrOnboardingInvalid
		}
		step.Text = strings.Join(strings.Fields(strings.ToValidUTF8(step.Text, "")), " ")
		step.Link = strings.TrimSpace(step.Link)
		if step.Text == "" || utf8.RuneCountInString(step.Text) > OnboardingStepTextMaxLength ||
			step.DueOffsetDays < 0 || step.DueOffsetDays > OnboardingMaxDueOffsetDays ||
			!OnboardingLinkAllowed(step.Link) {
			return ErrOnboardingInvalid
		}
		if _, err := uuid.Parse(step.ID); err != nil || seen[step.ID] {
			step.ID = uuid.NewString()
		}
		seen[step.ID] = true
	}

	return nil
}

// OnboardingLinkAllowed is whether a step may link to the address: none, a web address, or a path of the app. Anything
// else, such as a javascript: address, is refused.
func OnboardingLinkAllowed(link string) bool {
	if link == "" {
		return true
	}
	if len(link) > OnboardingStepLinkMaxLength {
		return false
	}
	if strings.HasPrefix(link, "/") {
		// a path of the app, not a protocol relative address or one with a backslash that browsers read as a host
		return !strings.HasPrefix(link, "//") && !strings.Contains(link, `\`)
	}
	parsed, err := url.Parse(link)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// OnboardingPerson is someone named by a checklist
type OnboardingPerson struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	GravatarHash string `json:"gravatarHash"`
	PictureURL   string `json:"pictureUrl"`
}

// OnboardingStep is a step of a checklist that was started
type OnboardingStep struct {
	ID       string `json:"id"`
	Position int    `json:"position"`
	Text     string `json:"text"`
	Link     string `json:"link"`
	// DueOn is the day it is due, YYYY-MM-DD, empty for none
	DueOn  string            `json:"dueOn"`
	Done   bool              `json:"done"`
	DoneAt *time.Time        `json:"doneAt"`
	DoneBy *OnboardingPerson `json:"doneBy"`
	// Overdue is whether it is not done and its day has passed
	Overdue bool `json:"overdue"`
	// WorkItemID and ProjectID are those of the work item made for the step, empty when there is none
	WorkItemID string `json:"workItemId"`
	ProjectID  string `json:"projectId"`
}

// Onboarding is a checklist started for a member of a team
type Onboarding struct {
	ID       string `json:"id"`
	TeamID   string `json:"teamId"`
	TeamName string `json:"teamName"`
	// OrganizationID and DepartmentID are the team's, empty for a team of neither
	OrganizationID string            `json:"organizationId"`
	DepartmentID   string            `json:"departmentId"`
	Title          string            `json:"title"`
	TemplateID     string            `json:"templateId"`
	Member         *OnboardingPerson `json:"member"`
	Buddy          *OnboardingPerson `json:"buddy"`
	StartedBy      *OnboardingPerson `json:"startedBy"`
	StartedAt      time.Time         `json:"startedAt"`
	CompletedAt    *time.Time        `json:"completedAt"`
	// Steps are in order. The lists of checklists leave them out and give the counts.
	Steps        []*OnboardingStep `json:"steps"`
	StepsTotal   int               `json:"stepsTotal"`
	StepsDone    int               `json:"stepsDone"`
	StepsOverdue int               `json:"stepsOverdue"`
}

// OnboardingStartInput is who a checklist is started for, and from what
type OnboardingStartInput struct {
	TemplateID string `json:"templateId"`
	UserID     string `json:"userId"`
	// BuddyID is who follows along, empty for no one
	BuddyID string `json:"buddyId"`
	// ProjectID is the project to make a work item in for each step, empty to make none
	ProjectID string `json:"projectId"`
}
