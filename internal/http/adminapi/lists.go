package adminapi

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
	if utf8.RuneCountInString(search) < thunderdome.AdminSearchMinLength {
		return "", web.Errorf(web.EINVALID,
			fmt.Sprintf("search must be at least %d characters", thunderdome.AdminSearchMinLength))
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
			return filter, web.Errorf(web.EINVALID,
				fmt.Sprintf("inactive must be one of %v", thunderdome.AdminUserInactiveDays))
		}
		filter.InactiveDays = days
	}

	return filter, nil
}
