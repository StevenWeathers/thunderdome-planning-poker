package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResponses(t *testing.T) {
	tests := []struct {
		name  string
		write func(w http.ResponseWriter)
		code  int
		body  string
	}{
		{"success", func(w http.ResponseWriter) { Success(w, http.StatusOK, []int{1}, Pagination{Count: 1, Limit: 20}) },
			http.StatusOK, `{"success":true,"error":"","data":[1],"meta":{"count":1,"limit":20,"offset":0}}`},
		{"empty success", func(w http.ResponseWriter) { Success(w, http.StatusCreated, nil, nil) },
			http.StatusCreated, `{"success":true,"error":"","data":{},"meta":{}}`},
		{"application error", func(w http.ResponseWriter) { Failure(w, http.StatusNotFound, Errorf(ENOTFOUND, "GONE")) },
			http.StatusNotFound, `{"success":false,"error":"GONE","data":{},"meta":{}}`},
		{"other errors are hidden", func(w http.ResponseWriter) { Failure(w, http.StatusInternalServerError, errors.New("disk")) },
			http.StatusInternalServerError, `{"success":false,"error":"Internal error.","data":{},"meta":{}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			tc.write(rr)

			assert.Equal(t, tc.code, rr.Code)
			assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.body, rr.Body.String())
		})
	}
}

func TestDecodeValid(t *testing.T) {
	tests := []struct {
		name string
		body string
		ok   bool
	}{
		{"valid", `{"name":"a"}`, true},
		{"not JSON", `{`, false},
		{"fails validation", `{}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var into struct {
				Name string `json:"name" validate:"required"`
			}
			rr := httptest.NewRecorder()

			ok := DecodeValid(rr, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body)), &into)

			assert.Equal(t, tc.ok, ok)
			if !tc.ok {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestPathIDs(t *testing.T) {
	const id = "e1d9b6c2-8a2b-4a57-9d3e-2a5b1c4d6f70"
	tests := []struct {
		name  string
		value string
		ok    bool
	}{
		{"ID", id, true},
		{"not an ID", "nope", false},
		{"missing", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.SetPathValue("teamId", tc.value)
			rr := httptest.NewRecorder()

			ids, ok := PathIDs(rr, r, "teamId")

			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, []string{id}, ids)
			} else {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestLimitOffset(t *testing.T) {
	tests := []struct {
		query         string
		limit, offset int
	}{
		{"", 20, 0},
		{"limit=5&offset=10", 5, 10},
		{"limit=0&offset=-1", 20, 0},
		{"limit=a&offset=b", 20, 0},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			limit, offset := LimitOffset(httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil))

			assert.Equal(t, tc.limit, limit)
			assert.Equal(t, tc.offset, offset)
		})
	}
}

func TestSessionUserID(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	assert.Empty(t, SessionUserID(r))

	r = r.WithContext(context.WithValue(r.Context(), ContextKeyUserID, "user"))
	assert.Equal(t, "user", SessionUserID(r))
}
