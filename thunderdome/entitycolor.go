package thunderdome

import (
	"errors"
	"slices"
	"strings"
)

// EntityDefaultColor is the color of everything that hasn't been given one
const EntityDefaultColor = "gray"

// ErrEntityColorInvalid is returned when a project, team, organization or department is given a color that isn't
// one of the label colors
var ErrEntityColorInvalid = errors.New("ENTITY_COLOR_INVALID")

// NormalizeEntityColor trims a color given to a project, team, organization or department and checks it is one of the
// label colors. An empty color is returned as it is, as it means the request left it out.
func NormalizeEntityColor(color string) (string, error) {
	color = strings.TrimSpace(color)
	if color != "" && !slices.Contains(ProjectLabelColors, color) {
		return "", ErrEntityColorInvalid
	}

	return color, nil
}

// EntityColorOrDefault is the color to store for a new project, team, organization or department
func EntityColorOrDefault(color string) string {
	if color == "" {
		return EntityDefaultColor
	}

	return color
}
