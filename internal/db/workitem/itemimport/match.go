package itemimport

import (
	"slices"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Names are the names of a project's sprints or releases, which an import joins by, ignoring case
type Names struct {
	ids  map[string]string
	made map[string]bool
}

// NewNames starts from the ID of what the project has under each lower case name
func NewNames(existing map[string]string) *Names {
	return &Names{ids: existing, made: map[string]bool{}}
}

// Find is what has the name
func (n *Names) Find(name string) (string, bool) {
	id, ok := n.ids[strings.ToLower(name)]

	return id, ok
}

// Made adds what the import made
func (n *Names) Made(name string, id string) {
	n.ids[strings.ToLower(name)] = id
	n.made[strings.ToLower(name)] = true
}

// Sprint is the project's sprint that one of the other tool joins, or the name to make it with when it joins none. A
// sprint the import made isn't joined by another of the other tool.
func (n *Names) Sprint(name string, sourceID string) (joinID string, newName string) {
	clipped := SprintName(name, sourceID, false)
	taken := n.made[strings.ToLower(clipped)]
	if id, ok := n.Find(clipped); ok && !taken {
		return id, ""
	}

	return "", SprintName(name, sourceID, taken)
}

// FieldValues are the values an issue had for the other tool's fields, by the custom field the mapping chose for each.
// A value that doesn't suit its field, or a field that doesn't apply to the item's type, is left out.
func FieldValues(fields []*thunderdome.CustomField, typeID string, mapping thunderdome.ImportMapping,
	given []thunderdome.ImportField,
) map[string]any {
	values := map[string]any{}
	for _, value := range given {
		i := slices.IndexFunc(fields, func(f *thunderdome.CustomField) bool { return f.ID == mapping.Fields[value.Name] })
		if i < 0 || !fields[i].AppliesTo(typeID) {
			continue
		}
		if normal, ok := fields[i].ImportValue(value.Value); ok {
			values[fields[i].ID] = normal
		}
	}

	return values
}
