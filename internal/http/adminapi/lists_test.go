package adminapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type userListStub struct {
	UserDataSvc
	filter thunderdome.AdminUserFilter
	err    error
}

func (s *userListStub) GetRegisteredUsers(_ context.Context, filter thunderdome.AdminUserFilter, _ int, _ int) ([]*thunderdome.User, int, error) {
	s.filter = filter
	return []*thunderdome.User{}, 7, s.err
}

type organizationListStub struct {
	OrganizationDataSvc
	search string
	err    error
}

func (s *organizationListStub) OrganizationList(_ context.Context, search string, _ int, _ int) ([]*thunderdome.Organization, int, error) {
	s.search = search
	return []*thunderdome.Organization{}, 7, s.err
}

type teamListStub struct {
	TeamDataSvc
	search    string
	allScopes bool
	err       error
}

func (s *teamListStub) TeamList(_ context.Context, search string, allScopes bool, _ int, _ int) ([]*thunderdome.AdminTeam, int, error) {
	s.search, s.allScopes = search, allScopes
	return []*thunderdome.AdminTeam{}, 7, s.err
}

func listRequest(t *testing.T, handler http.HandlerFunc, target string) (int, int) {
	t.Helper()

	r := httptest.NewRequest(http.MethodGet, target, nil)
	r = r.WithContext(context.WithValue(r.Context(), web.ContextKeyUserID, "admin-id"))
	w := httptest.NewRecorder()
	handler(w, r)

	var body struct {
		Meta web.Pagination `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

	return w.Code, body.Meta.Count
}

func TestHandleGetRegisteredUsers(t *testing.T) {
	yes, no := true, false
	tests := []struct {
		name   string
		query  string
		status int
		want   thunderdome.AdminUserFilter
	}{
		{"no filters", "", http.StatusOK, thunderdome.AdminUserFilter{}},
		{"empty filters", "?search=&disabled=&unverified=&inactive=", http.StatusOK, thunderdome.AdminUserFilter{}},
		{"every filter", "?search=%20ada%20&disabled=true&unverified=false&inactive=90", http.StatusOK,
			thunderdome.AdminUserFilter{Search: "ada", Disabled: &yes, Unverified: &no, InactiveDays: 90}},
		{"search too short", "?search=ad", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
		{"search of spaces", "?search=%20%20%20", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
		{"disabled that is not a boolean", "?disabled=maybe", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
		{"unverified that is not a boolean", "?unverified=maybe", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
		{"unsupported inactive period", "?inactive=45", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
		{"inactive that is not a number", "?inactive=ages", http.StatusBadRequest, thunderdome.AdminUserFilter{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &userListStub{}
			s := &Service{UserDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			status, count := listRequest(t, s.handleGetRegisteredUsers(), "/api/admin/users"+tt.query)

			require.Equal(t, tt.status, status)
			assert.Equal(t, tt.want, stub.filter)
			if status == http.StatusOK {
				assert.Equal(t, 7, count)
			}
		})
	}
}

func TestHandleGetOrganizations(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		err    error
		status int
		search string
	}{
		{"all", "", nil, http.StatusOK, ""},
		{"searched", "?search=acme", nil, http.StatusOK, "acme"},
		{"search too short", "?search=ac", nil, http.StatusBadRequest, ""},
		{"database failure", "", assert.AnError, http.StatusInternalServerError, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &organizationListStub{err: tt.err}
			s := &Service{
				OrganizationDataSvc: stub,
				Config:              &Config{OrganizationsEnabled: true},
				Logger:              otelzap.New(zap.NewNop()),
			}

			status, count := listRequest(t, s.handleGetOrganizations(), "/api/admin/organizations"+tt.query)

			require.Equal(t, tt.status, status)
			assert.Equal(t, tt.search, stub.search)
			if status == http.StatusOK {
				assert.Equal(t, 7, count)
			}
		})
	}
}

func TestHandleGetTeams(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		err       error
		status    int
		search    string
		allScopes bool
	}{
		{"teams outside organizations", "", nil, http.StatusOK, "", false},
		{"every scope, searched", "?search=rocket&scope=all", nil, http.StatusOK, "rocket", true},
		{"unknown scope", "?scope=mine", nil, http.StatusBadRequest, "", false},
		{"search too short", "?search=ro", nil, http.StatusBadRequest, "", false},
		{"database failure", "", assert.AnError, http.StatusInternalServerError, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &teamListStub{err: tt.err}
			s := &Service{TeamDataSvc: stub, Logger: otelzap.New(zap.NewNop())}

			status, count := listRequest(t, s.handleGetTeams(), "/api/admin/teams"+tt.query)

			require.Equal(t, tt.status, status)
			assert.Equal(t, tt.search, stub.search)
			assert.Equal(t, tt.allScopes, stub.allScopes)
			if status == http.StatusOK {
				assert.Equal(t, 7, count)
			}
		})
	}
}
