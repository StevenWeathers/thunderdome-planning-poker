package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// SketchboardLabelNameMaxLength is the longest name of a sketchboard label, in characters
	SketchboardLabelNameMaxLength = 50
	// SketchboardLabelsMax is the most labels an owner has
	SketchboardLabelsMax = 100
	// SketchboardLabelsPerBoard is the most labels one sketchboard carries
	SketchboardLabelsPerBoard = 20
	// SketchboardTemplatesMax is the most templates an owner has
	SketchboardTemplatesMax = 50
	// SketchboardTargetsMax is the most places a sketchboard is offered to be cloned or moved to
	SketchboardTargetsMax = 300
)

var (
	// ErrSketchboardLabelNotFound is returned when the owner has no such label
	ErrSketchboardLabelNotFound = errors.New("SKETCHBOARD_LABEL_NOT_FOUND")
	// ErrSketchboardLabelExists is returned when the owner already has a label of that name
	ErrSketchboardLabelExists = errors.New("SKETCHBOARD_LABEL_EXISTS")
	// ErrSketchboardLabelLimitReached is returned when the owner, or a board, has as many labels as it can
	ErrSketchboardLabelLimitReached = errors.New("SKETCHBOARD_LABEL_LIMIT_REACHED")
	// ErrSketchboardTemplateNotFound is returned when there is no such template to be seen
	ErrSketchboardTemplateNotFound = errors.New("SKETCHBOARD_TEMPLATE_NOT_FOUND")
	// ErrSketchboardTemplateExists is returned when the owner already has a template of that name
	ErrSketchboardTemplateExists = errors.New("SKETCHBOARD_TEMPLATE_EXISTS")
	// ErrSketchboardTemplateLimitReached is returned when the owner has as many templates as it can
	ErrSketchboardTemplateLimitReached = errors.New("SKETCHBOARD_TEMPLATE_LIMIT_REACHED")
	// ErrSketchboardTargetInvalid is returned when a sketchboard can't be put where it was asked to go
	ErrSketchboardTargetInvalid = errors.New("SKETCHBOARD_TARGET_INVALID")
)

// SketchboardLabel is a label that sketchboards can carry
type SketchboardLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	// Inherited labels belong to an owner above, where they are changed
	Inherited bool `json:"inherited,omitempty"`
}

// SketchboardTemplate is a saved drawing that new sketchboards can start from
type SketchboardTemplate struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Inherited bool      `json:"inherited,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// SketchboardContent is what is drawn on a sketchboard
type SketchboardContent struct {
	Background string           `json:"background,omitempty"`
	Elements   []*SketchElement `json:"elements"`
}

// SketchboardTarget is an owner that a sketchboard can be cloned or moved to
type SketchboardTarget struct {
	// Kind is project, team, department or organization
	Kind           string `json:"kind"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	DepartmentID   string `json:"departmentId,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
}

// Scope is the target as the owner of a sketchboard
func (t SketchboardTarget) Scope() SketchboardScope {
	switch t.Kind {
	case WikiOwnerProject:
		return SketchboardScope{ProjectID: t.ID}
	case WikiOwnerTeam:
		return SketchboardScope{TeamID: t.ID}
	case WikiOwnerDepartment:
		return SketchboardScope{DepartmentID: t.ID}
	}

	return SketchboardScope{OrganizationID: t.ID}
}

// NormalizeSketchboardLabel tidies and validates a label's name and color, gray when none is given
func NormalizeSketchboardLabel(name string, color string) (string, string, error) {
	name = strings.Join(strings.Fields(strings.ToValidUTF8(name, "")), " ")
	if color == "" {
		color = ProjectLabelDefaultColor
	}
	if name == "" || utf8.RuneCountInString(name) > SketchboardLabelNameMaxLength ||
		!slices.Contains(ProjectLabelColors, color) {
		return "", "", ErrSketchboardInvalid
	}

	return name, color, nil
}
