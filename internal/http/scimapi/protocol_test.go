package scimapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type stubData struct {
	DataSvc
	ready   bool
	created *thunderdome.OrgSCIMUser
	user    *thunderdome.OrgSCIMUser
}

func (s *stubData) Authenticate(_ context.Context, token string) (string, error) {
	if token != "tdscim_good" {
		return "", thunderdome.ErrSCIMNotOn
	}

	return "org", nil
}

func (s *stubData) Ready(context.Context, string) (bool, error) { return s.ready, nil }

func (s *stubData) UserCreate(_ context.Context, _ string, u *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error) {
	if s.created != nil {
		return nil, thunderdome.ErrSCIMUserExists
	}
	u.ID = "11111111-1111-1111-1111-111111111111"
	s.created = u

	return u, nil
}

func (s *stubData) UserGet(context.Context, string, string) (*thunderdome.OrgSCIMUser, error) {
	if s.user == nil {
		return nil, thunderdome.ErrSCIMUserNotFound
	}
	u := *s.user

	return &u, nil
}

func (s *stubData) UserUpdate(_ context.Context, _ string, u *thunderdome.OrgSCIMUser) (*thunderdome.OrgSCIMUser, error) {
	s.user = u

	return u, nil
}

type stubReconciler struct {
	Reconciler
	ids []string
}

func (s *stubReconciler) Reconcile(_ context.Context, _ string, ids ...string) error {
	s.ids = append(s.ids, ids...)

	return nil
}

func TestProtocol(t *testing.T) {
	user := `{"userName": "ann@example.org"}`
	tests := []struct {
		name         string
		method, path string
		token, body  string
		data         stubData
		subscribed   bool
		status       int
		contains     string
		reconciled   []string
	}{
		{"needs a token", "GET", "/Users/11111111-1111-1111-1111-111111111111", "", "", stubData{ready: true}, true, 401, "bearer token is required", nil},
		{"refuses another token", "GET", "/Users/11111111-1111-1111-1111-111111111111", "tdscim_bad", "", stubData{ready: true}, true, 401, "not valid", nil},
		{"needs SSO and a verified domain", "GET", "/Users/11111111-1111-1111-1111-111111111111", "tdscim_good", "", stubData{}, true, 403, "verified domain", nil},
		{"needs a subscription", "GET", "/Users/11111111-1111-1111-1111-111111111111", "tdscim_good", "", stubData{ready: true}, false, 403, "subscription", nil},
		{"answers in SCIM errors", "GET", "/Users/11111111-1111-1111-1111-111111111111", "tdscim_good", "", stubData{ready: true}, true, 404,
			`"urn:ietf:params:scim:api:messages:2.0:Error"`, nil},
		{"creates and applies", "POST", "/Users", "tdscim_good", user, stubData{ready: true}, true, 201,
			`"location":"https://td.example/api/scim/v2/Users/11111111-1111-1111-1111-111111111111"`, []string{"11111111-1111-1111-1111-111111111111"}},
		{"reports a taken user name", "POST", "/Users", "tdscim_good", user,
			stubData{ready: true, created: &thunderdome.OrgSCIMUser{}}, true, 409, `"scimType":"uniqueness"`, nil},
		{"patches", "PATCH", "/Users/11111111-1111-1111-1111-111111111111", "tdscim_good", `{"Operations": [{"op": "Replace", "path": "active", "value": "False"}]}`,
			stubData{ready: true, user: &thunderdome.OrgSCIMUser{ID: "11111111-1111-1111-1111-111111111111", UserName: "ann", Active: true}}, true, 200,
			`"active":false`, []string{"11111111-1111-1111-1111-111111111111"}},
		{"refuses an unknown filter", "GET", "/Users?filter=title+eq+%22x%22", "tdscim_good", "", stubData{ready: true}, true,
			400, `"scimType":"invalidFilter"`, nil},
		{"has no groups", "GET", "/Groups", "tdscim_good", "", stubData{ready: true}, true, 200, `"totalResults":0`, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reconciler := &stubReconciler{}
			data := tc.data
			s := &Service{
				Config:     Config{BaseURL: "https://td.example", SubscriptionsEnabled: true},
				Logger:     otelzap.New(zap.NewNop()),
				DataSvc:    &data,
				Reconciler: reconciler,
				IsSubscribed: func(context.Context, string) (bool, error) {
					return tc.subscribed, nil
				},
			}
			router := http.NewServeMux()
			router.Handle("GET /Users", s.provider(s.handleUserList()))
			router.Handle("POST /Users", s.provider(s.handleUserCreate()))
			router.Handle("GET /Users/{id}", s.provider(s.handleUserGet()))
			router.Handle("PATCH /Users/{id}", s.provider(s.handleUserPatch()))
			router.Handle("GET /Groups", s.provider(s.handleGroupList()))

			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			assert.Equal(t, tc.status, res.Code)
			assert.Equal(t, contentType, res.Header().Get("Content-Type"))
			assert.Contains(t, res.Body.String(), tc.contains)
			assert.Equal(t, tc.reconciled, reconciler.ids)
		})
	}
}
