package web

import (
	"net/http"

	"github.com/go-playground/validator/v10"
)

// TemplateScope reads the owning organization or team of a template from the route,
// team routes nested under an organization belong to the team
func TemplateScope(r *http.Request, pathParam string) (organizationID string, teamID string, err error) {
	if pathParam == "" {
		return "", "", nil
	}

	id := r.PathValue(pathParam)
	if err := validator.New().Var(id, "required,uuid"); err != nil {
		return "", "", err
	}

	if pathParam == "teamId" {
		return "", id, nil
	}

	return id, "", nil
}
