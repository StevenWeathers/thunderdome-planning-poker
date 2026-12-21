package adminapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// optionalSearch reads the search query parameter, empty when there is none
func optionalSearch(r *http.Request) (string, error) {
	search := r.URL.Query().Get("search")
	if search == "" {
		return "", nil
	}
	search = strings.TrimSpace(search)
	if err := validate.Var(search, "required,min=3"); err != nil {
		return "", web.Errorf(web.EINVALID, "search must be at least 3 characters")
	}

	return search, nil
}

// optionalBool reads a query parameter that is true, false or left out
func optionalBool(r *http.Request, name string) (*bool, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, web.Errorf(web.EINVALID, name+" must be true or false")
	}

	return &parsed, nil
}

// userFilter reads the filters of the list of registered users
func userFilter(r *http.Request) (thunderdome.AdminUserFilter, error) {
	var filter thunderdome.AdminUserFilter
	var err error

	if filter.Search, err = optionalSearch(r); err != nil {
		return filter, err
	}
	if filter.Disabled, err = optionalBool(r, "disabled"); err != nil {
		return filter, err
	}
	if filter.Unverified, err = optionalBool(r, "unverified"); err != nil {
		return filter, err
	}
	if value := r.URL.Query().Get("inactive"); value != "" {
		days, convErr := strconv.Atoi(value)
		if convErr != nil || !slices.Contains(thunderdome.AdminUserInactiveDays, days) {
			return filter, web.Errorf(web.EINVALID, "inactive must be 30, 90, 180 or 365")
		}
		filter.InactiveDays = days
	}

	return filter, nil
}
