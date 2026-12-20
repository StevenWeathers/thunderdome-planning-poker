package orgapi

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type peopleExportStub struct {
	DirectoryDataSvc
	export func(organizationID string) (*thunderdome.OrganizationPeople, error)
}

func (s peopleExportStub) OrganizationPeopleExport(_ context.Context, organizationID string) (*thunderdome.OrganizationPeople, error) {
	return s.export(organizationID)
}

type orgRoleGuardStub struct {
	access.Organizations
	role string
}

func (s orgRoleGuardStub) OrganizationUserRole(context.Context, string, string) (string, error) {
	if s.role == "" {
		return "", errors.New("not a member")
	}

	return s.role, nil
}

func TestHandleExportOrganizationPeople(t *testing.T) {
	const userID = "22222222-2222-4222-8222-222222222222"
	people := func(string) (*thunderdome.OrganizationPeople, error) {
		return &thunderdome.OrganizationPeople{}, nil
	}
	core, logs := observer.New(zap.InfoLevel)
	// serve runs a request through the route, as the user with the role in the organization
	serve := func(s *Service, orgID string, userType string) *httptest.ResponseRecorder {
		mux := http.NewServeMux()
		s.RegisterRoutes(mux, "")
		req := httptest.NewRequest(http.MethodGet, "/api/organizations/"+orgID+"/people/export", nil)
		req = req.WithContext(context.WithValue(req.Context(), web.ContextKeyDelegatedUser,
			&thunderdome.User{ID: userID, Type: userType}))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	service := func(role string, export func(string) (*thunderdome.OrganizationPeople, error)) *Service {
		logger := otelzap.New(zap.New(core))
		return &Service{
			Config: &Config{OrganizationsEnabled: true}, Logger: logger,
			Guard:            &access.Guard{Logger: logger, Organizations: orgRoleGuardStub{role: role}},
			DirectoryDataSvc: peopleExportStub{export: export},
		}
	}

	t.Run("is for organization admins and global admins alone", func(t *testing.T) {
		tests := []struct {
			name, role, userType string
			status               int
		}{
			{"organization admin", "ADMIN", thunderdome.RegisteredUserType, http.StatusOK},
			{"global admin", "", thunderdome.AdminUserType, http.StatusOK},
			{"member", "MEMBER", thunderdome.RegisteredUserType, http.StatusForbidden},
			{"not a member", "", thunderdome.RegisteredUserType, http.StatusForbidden},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				w := serve(service(tt.role, people), scopeOrgID, tt.userType)

				assert.Equal(t, tt.status, w.Code)
			})
		}
	})

	t.Run("downloads a zip and logs who ran it", func(t *testing.T) {
		logs.TakeAll()

		w := serve(service("ADMIN", people), scopeOrgID, thunderdome.RegisteredUserType)

		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/zip", w.Header().Get("Content-Type"))
		assert.Equal(t, `attachment; filename="organization-people.zip"`, w.Header().Get("Content-Disposition"))
		archive, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
		require.NoError(t, err)
		assert.Len(t, archive.File, 2)
		entries := logs.FilterMessage("organization people exported").All()
		require.Len(t, entries, 1)
		assert.Equal(t, map[string]any{"organizationId": scopeOrgID, "userId": userID}, entries[0].ContextMap())
	})

	t.Run("runs one export of an organization at a time", func(t *testing.T) {
		started, release, done := make(chan struct{}), make(chan struct{}), make(chan int)
		first := true
		s := service("ADMIN", func(orgID string) (*thunderdome.OrganizationPeople, error) {
			if orgID == scopeOrgID && first {
				first = false
				close(started)
				<-release
			}
			return people(orgID)
		})
		go func() { done <- serve(s, scopeOrgID, thunderdome.RegisteredUserType).Code }()
		<-started

		busy := serve(s, scopeOrgID, thunderdome.RegisteredUserType)
		assert.Equal(t, http.StatusTooManyRequests, busy.Code)
		assert.Contains(t, busy.Body.String(), "ORGANIZATION_EXPORT_BUSY")
		assert.Equal(t, http.StatusOK, serve(s, scopeDeptID, thunderdome.RegisteredUserType).Code)

		close(release)
		assert.Equal(t, http.StatusOK, <-done)
		assert.Equal(t, http.StatusOK, serve(s, scopeOrgID, thunderdome.RegisteredUserType).Code)
	})

	t.Run("reports failures", func(t *testing.T) {
		tests := []struct {
			name   string
			err    error
			status int
		}{
			{"no such organization", thunderdome.ErrOrganizationNotFound, http.StatusNotFound},
			{"anything else", errors.New("database is down"), http.StatusInternalServerError},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				logs.TakeAll()
				w := serve(service("ADMIN", func(string) (*thunderdome.OrganizationPeople, error) { return nil, tt.err }),
					scopeOrgID, thunderdome.RegisteredUserType)

				assert.Equal(t, tt.status, w.Code)
				assert.NotContains(t, w.Body.String(), "database is down")
				assert.Empty(t, logs.FilterMessage("organization people exported").All())
			})
		}
	})
}
