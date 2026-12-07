package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ProjectLabelsMax is the most managed labels one project has
	ProjectLabelsMax = 500
	// ProjectLabelDefaultColor is what a label made by typing it on an item looks like
	ProjectLabelDefaultColor = "gray"
)

var (
	// ErrProjectLabelNotFound is returned when the project has no such managed label
	ErrProjectLabelNotFound = errors.New("PROJECT_LABEL_NOT_FOUND")
	// ErrProjectLabelInvalid is returned when a label has a bad name or color, or a merge has nothing to merge
	ErrProjectLabelInvalid = errors.New("PROJECT_LABEL_INVALID")
	// ErrProjectLabelExists is returned when the project has a label of the name, whatever its case
	ErrProjectLabelExists = errors.New("PROJECT_LABEL_EXISTS")
	// ErrProjectLabelLimitReached is returned when a project is at the most labels it may have
	ErrProjectLabelLimitReached = errors.New("PROJECT_LABEL_LIMIT_REACHED")
)

// ProjectLabelColors are the colors a managed label can have
var ProjectLabelColors = slices.Concat([]string{ProjectLabelDefaultColor}, ItemColors)

// ProjectLabel is a label a project offers its work items. Items hold the name, so renaming one renames it on them.
type ProjectLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	// ItemCount is how many of the project's work items, archived ones too, have the label
	ItemCount int       `json:"itemCount"`
	CreatedAt time.Time `json:"createdAt"`
}

// ProjectLabelInput is the name and color a managed label is created or changed with
type ProjectLabelInput struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Normalize tidies the name the way item labels are, an empty color becoming the default
func (i *ProjectLabelInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	if i.Name == "" || utf8.RuneCountInString(i.Name) > ItemLabelMaxLength {
		return ErrProjectLabelInvalid
	}
	i.Color = strings.TrimSpace(i.Color)
	if i.Color == "" {
		i.Color = ProjectLabelDefaultColor
	}
	if !slices.Contains(ProjectLabelColors, i.Color) {
		return ErrProjectLabelInvalid
	}

	return nil
}
