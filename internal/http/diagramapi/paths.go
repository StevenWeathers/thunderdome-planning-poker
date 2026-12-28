package diagramapi

import (
	"net/http"
	"strings"
)

// ownerRest is what of a POST's path follows the owner it names
func ownerRest(r *http.Request, prefix string) ([]string, bool) {
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/api/")
	if !ok || r.Method != http.MethodPost {
		return nil, false
	}
	parts := strings.Split(rest, "/")
	// past an owner's kind and ID
	past := func(kind string) bool {
		if len(parts) < 2 || parts[0] != kind || parts[1] == "" {
			return false
		}
		parts = parts[2:]

		return true
	}
	switch {
	case past("projects"), past("teams"):
	case past("organizations"):
		past("departments")
		past("teams")
	default:
		return nil, false
	}

	return parts, len(parts) > 0
}

// IsDiagramImport reports whether the request imports a diagram file, which may be larger than other requests
func IsDiagramImport(r *http.Request, prefix string) bool {
	parts, ok := ownerRest(r, prefix)

	return ok && len(parts) == 1 && (parts[0] == "diagram-import" || parts[0] == "diagram-drawio")
}

// IsDiagramSpec matches the route that makes a diagram from a description, which applies its own limit
func IsDiagramSpec(r *http.Request, prefix string) bool {
	parts, ok := ownerRest(r, prefix)

	return ok && len(parts) == 1 && parts[0] == "diagram-spec"
}

// IsDiagramSQL reports whether a request sends a script to make a diagram of, which has its own limit
func IsDiagramSQL(r *http.Request, prefix string) bool {
	parts, ok := ownerRest(r, prefix)

	return ok && (len(parts) == 1 && parts[0] == "diagram-sql" ||
		len(parts) == 3 && parts[0] == "diagrams" && parts[2] == "sql" ||
		len(parts) == 2 && parts[0] == "diagram-sql" && parts[1] == "tables")
}

// IsImageUpload reports whether a request uploads a diagram's picture, which is larger than other requests
func IsImageUpload(r *http.Request, prefix string) bool {
	parts, ok := ownerRest(r, prefix)

	return ok && len(parts) == 2 && parts[0] == "diagram-files" && parts[1] == "images"
}
