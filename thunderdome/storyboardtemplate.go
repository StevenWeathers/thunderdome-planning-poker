package thunderdome

import (
	"errors"
	"time"
)

// Limits of what a storyboard template holds
const (
	StoryboardTemplateMaxGoals          = 50
	StoryboardTemplateMaxColumnsPerGoal = 50
	StoryboardTemplateMaxPersonas       = 32
)

// ErrStoryboardTemplateNotFound is returned when a storyboard template doesn't exist or isn't available to the
// requester
var ErrStoryboardTemplateNotFound = errors.New("STORYBOARD_TEMPLATE_NOT_FOUND")

// ErrStoryboardTemplateTooLarge is returned when a storyboard has more goals, columns or personas than a template holds
var ErrStoryboardTemplateTooLarge = errors.New("STORYBOARD_TEMPLATE_TOO_LARGE")

// StoryboardTemplateColumn is a column a template adds to a goal
type StoryboardTemplateColumn struct {
	Name              string  `json:"name"`
	DefaultStoryColor *string `json:"defaultStoryColor"`
	// Activity is which of the goal's activities the column is in, counting from 1, zero when it is in none
	Activity int `json:"activity,omitempty"`
}

// StoryboardTemplateGoal is a goal a template adds to a storyboard
type StoryboardTemplateGoal struct {
	Name              string                      `json:"name"`
	Description       string                      `json:"description,omitempty"`
	DefaultStoryColor *string                     `json:"defaultStoryColor"`
	Columns           []*StoryboardTemplateColumn `json:"columns"`
	// Activities are the names of the goal's activities, which its columns refer to
	Activities []string `json:"activities,omitempty"`
}

// StoryboardTemplateData is the structure of a storyboard a template starts new ones with, which is everything but
// the stories
type StoryboardTemplateData struct {
	JourneyEnabled bool                      `json:"journeyEnabled"`
	ColorLegend    []*Color                  `json:"colorLegend"`
	Personas       []*PersonaTemplatePersona `json:"personas"`
	Goals          []*StoryboardTemplateGoal `json:"goals"`
}

// StoryboardTemplate is a reusable storyboard structure
type StoryboardTemplate struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Data           StoryboardTemplateData `json:"data"`
	IsPublic       bool                   `json:"isPublic"`
	CreatedBy      string                 `json:"createdBy"`
	OrganizationID *string                `json:"organizationId"`
	TeamID         *string                `json:"teamId"`
	CreatedAt      time.Time              `json:"createdAt"`
	UpdatedAt      time.Time              `json:"updatedAt"`
}
