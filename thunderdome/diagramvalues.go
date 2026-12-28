package thunderdome

import (
	"regexp"
	"slices"
)

// DiagramHexPattern is what a custom color must be. It is written into SVG, so nothing but six hex digits is let through.
const DiagramHexPattern = "#[0-9a-fA-F]{6}"

var diagramHexColor = regexp.MustCompile("^" + DiagramHexPattern + "$")

// IsDiagramHexColor reports whether the value is a custom color
func IsDiagramHexColor(value string) bool { return diagramHexColor.MatchString(value) }

// The values a description of a diagram takes, for those who must say which there are

// DiagramSpecShapes are the types of shape a description can have. An image shape shows an uploaded file, which a
// description has no way to name.
func DiagramSpecShapes() []string {
	return slices.DeleteFunc(slices.Clone(diagramNodeTypes), func(t string) bool { return t == "image" })
}

// DiagramColors are the colors of shapes and connectors
func DiagramColors() []string { return slices.Clone(diagramColors) }

// DiagramRoutes are how a connector runs
func DiagramRoutes() []string { return slices.Clone(diagramRoutes) }

// DiagramArrows are which ends of a connector have arrows
func DiagramArrows() []string { return slices.Clone(diagramArrows) }

// DiagramHeads are the arrowheads of a connector's ends, leaving out the empty one that follows its arrows
func DiagramHeads() []string {
	return slices.DeleteFunc(slices.Clone(diagramHeads), func(h string) bool { return h == "" })
}
