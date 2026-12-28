package thunderdome

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// RiskLabelNameMaxLength is the longest name of a risk label, in characters
	RiskLabelNameMaxLength = 30
	// RiskLabelsMax is the most labels one project, team, department or organization defines
	RiskLabelsMax = 100
	// RiskLabelsPerRiskMax is the most labels a risk has
	RiskLabelsPerRiskMax = 10
)

var (
	// ErrRiskLabelNotFound is a label that isn't defined where it is looked for
	ErrRiskLabelNotFound = errors.New("RISK_LABEL_NOT_FOUND")
	// ErrRiskLabelInvalid is a label with a bad name or color, or one a risk can't have
	ErrRiskLabelInvalid = errors.New("RISK_LABEL_INVALID")
	// ErrRiskLabelExists is a label named as another defined there is, whatever the case
	ErrRiskLabelExists = errors.New("RISK_LABEL_EXISTS")
	// ErrRiskLabelLimitReached is a label more than one scope defines
	ErrRiskLabelLimitReached = errors.New("RISK_LABEL_LIMIT_REACHED")
)

// RiskLabel is a theme risks are grouped by
type RiskLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	// Kind is what defines it: organization, department, team or project
	Kind string `json:"kind"`
	// Own is whether the register listing it defines it, rather than what is above
	Own bool `json:"own"`
} //	@name	thunderdome.RiskLabel

// RiskLabelList is the labels a register offers, its own and those from above, by name
type RiskLabelList struct {
	Labels []*RiskLabel `json:"labels"`
	// CanManage is whether the person asking may add, change and delete the register's own
	CanManage bool `json:"canManage"`
} //	@name	thunderdome.RiskLabelList

// RiskLabelInput is the name and color a label is created or changed with
type RiskLabelInput struct {
	Name string `json:"name"`
	// Color is one of the work item label colors, gray when empty
	Color string `json:"color"`
} //	@name	thunderdome.RiskLabelInput

// Normalize tidies the name and color and checks them
func (i *RiskLabelInput) Normalize() error {
	i.Name = strings.Join(strings.Fields(strings.ToValidUTF8(i.Name, "")), " ")
	i.Color = strings.TrimSpace(i.Color)
	if i.Color == "" {
		i.Color = ProjectLabelDefaultColor
	}
	// a semicolon parts the labels sharing a cell of an exported file
	if i.Name == "" || strings.Contains(i.Name, ";") || utf8.RuneCountInString(i.Name) > RiskLabelNameMaxLength ||
		!slices.Contains(ProjectLabelColors, i.Color) {
		return ErrRiskLabelInvalid
	}

	return nil
}
