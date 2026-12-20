package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// DecodeBody reads the JSON request body into the value, responding with the failure if it can't
func DecodeBody(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(r.Body)
	if err == nil {
		err = json.Unmarshal(body, into)
	}
	if err != nil {
		Failure(w, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return false
	}

	return true
}

// DecodeValid is DecodeBody followed by validating the struct's tags
func DecodeValid(w http.ResponseWriter, r *http.Request, into any) bool {
	if !DecodeBody(w, r, into) {
		return false
	}
	if err := validate.Struct(into); err != nil {
		Failure(w, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return false
	}

	return true
}

// PathIDs returns the named path values once they are all confirmed to be IDs, responding with the failure if not
func PathIDs(w http.ResponseWriter, r *http.Request, names ...string) ([]string, bool) {
	ids := make([]string, 0, len(names))
	for _, name := range names {
		id := r.PathValue(name)
		if err := validate.Var(id, "required,uuid"); err != nil {
			Failure(w, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return nil, false
		}
		ids = append(ids, id)
	}

	return ids, true
}

// LimitOffset gets the limit and offset query parameters, defaulting to 20 and 0
func LimitOffset(r *http.Request) (limit int, offset int) {
	query := r.URL.Query()

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit <= 0 {
		limit = 20
	}

	offset, err = strconv.Atoi(query.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	return limit, offset
}
