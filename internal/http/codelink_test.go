package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type codeLinkStub struct {
	WorkItemDataSvc
	secret      string
	secretErr   error
	recordErr   error
	recorded    []thunderdome.CodeEvent
	rotated     bool
	deleted     bool
	linkedKeys  []string
	movedKeys   []string
	skippedKeys []string
	rules       thunderdome.CodeStatusRules
	rulesErr    error
}

func (s *codeLinkStub) GetCodeWebhookSecret(context.Context, string) (string, error) {
	if s.secretErr != nil {
		return "", s.secretErr
	}
	return s.secret, nil
}

func (s *codeLinkStub) RecordCodeEvent(_ context.Context, _ string, event thunderdome.CodeEvent,
) (thunderdome.CodeEventResult, error) {
	s.recorded = append(s.recorded, event)
	return thunderdome.CodeEventResult{Linked: s.linkedKeys, Moved: s.movedKeys, Skipped: s.skippedKeys}, s.recordErr
}

func (s *codeLinkStub) GetCodeStatusRules(context.Context, string) (thunderdome.CodeStatusRules, error) {
	return s.rules, nil
}

func (s *codeLinkStub) SetCodeStatusRules(_ context.Context, _ string, rules thunderdome.CodeStatusRules) error {
	s.rules = rules
	return s.rulesErr
}

func (s *codeLinkStub) ListItemCodeLinks(context.Context, string, string) ([]*thunderdome.ItemCodeLink, error) {
	return []*thunderdome.ItemCodeLink{{ID: "l1", Kind: "commit"}}, nil
}

func (s *codeLinkStub) GetCodeWebhook(context.Context, string) (*thunderdome.CodeWebhook, error) {
	return &thunderdome.CodeWebhook{}, nil
}

func (s *codeLinkStub) RotateCodeWebhook(context.Context, string) (*thunderdome.CodeWebhook, error) {
	s.rotated = true
	return &thunderdome.CodeWebhook{Secret: "new"}, nil
}

func (s *codeLinkStub) DeleteCodeWebhook(context.Context, string) error {
	s.deleted = true
	return nil
}

type codeLinkProjectStub struct {
	ProjectDataSvc
	role string
}

func (s codeLinkProjectStub) IsUserProjectMember(context.Context, string, string) (bool, string, error) {
	return s.role != "", s.role, nil
}

func codeLinkHandler(role string, stub *codeLinkStub) http.Handler {
	return New(Service{
		Config: &Config{FeatureProject: true},
		Logger: otelzap.New(zap.NewNop()),
		Cookie: routeCookieStub{},
		AccountServices: AccountServices{
			AuthDataSvc:  routeAuthStub{},
			AlertDataSvc: routeAlertStub{},
		},
		SessionServices: SessionServices{
			PokerDataSvc:      routePokerStub{},
			RetroDataSvc:      routeRetroStub{},
			StoryboardDataSvc: routeStoryboardStub{},
		},
		ProjectServices: ProjectServices{
			ProjectDataSvc:  codeLinkProjectStub{role: role},
			WorkItemDataSvc: stub,
		},
	}, fstest.MapFS{"index.html": &fstest.MapFile{}}, http.FS(fstest.MapFS{})).Handler
}

const codeWebhookPath = "/api/projects/" + scopeProjectID + "/webhooks/code"

func TestCodeWebhook(t *testing.T) {
	generic := `{"kind":"commit","repository":"r","reference":"abc","url":"https://h.example/c/abc","title":"TD-1 fix"}`
	mac := hmac.New(sha256.New, []byte("s3cret"))
	mac.Write([]byte(generic))
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name      string
		path      string
		body      string
		header    map[string]string
		secretErr error
		recordErr error
		status    int
		recorded  int
	}{
		{"token in the address", codeWebhookPath + "?token=s3cret", generic, nil, nil, nil, http.StatusOK, 1},
		{"github signature", codeWebhookPath, generic, map[string]string{"X-Hub-Signature-256": signature}, nil, nil, http.StatusOK, 1},
		{"wrong token", codeWebhookPath + "?token=nope", generic, nil, nil, nil, http.StatusUnauthorized, 0},
		{"no secret given", codeWebhookPath, generic, nil, nil, nil, http.StatusUnauthorized, 0},
		{"project without a webhook looks like a wrong secret", codeWebhookPath + "?token=s3cret", generic, nil,
			thunderdome.ErrCodeWebhookNotFound, nil, http.StatusUnauthorized, 0},
		{"not an ID", "/api/projects/nope/webhooks/code?token=s3cret", generic, nil, nil, nil, http.StatusBadRequest, 0},
		{"not json", codeWebhookPath + "?token=s3cret", "nope", nil, nil, nil, http.StatusBadRequest, 0},
		{"an event that carries no code is accepted", codeWebhookPath + "?token=s3cret", `{}`,
			map[string]string{"X-GitHub-Event": "ping"}, nil, nil, http.StatusOK, 0},
		{"a bad event doesn't stop the rest", codeWebhookPath + "?token=s3cret", "[" + generic + "," + generic + "]", nil, nil,
			thunderdome.ErrCodeEventInvalid, http.StatusOK, 2},
		{"failure", codeWebhookPath + "?token=s3cret", generic, nil, nil, thunderdome.ErrProjectNotFound, http.StatusNotFound, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &codeLinkStub{secret: "s3cret", secretErr: tt.secretErr, recordErr: tt.recordErr, linkedKeys: []string{"TD-1"}}
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			for name, value := range tt.header {
				req.Header.Set(name, value)
			}
			rec := httptest.NewRecorder()

			codeLinkHandler("", stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Len(t, stub.recorded, tt.recorded)
		})
	}

	t.Run("a push larger than other requests is accepted", func(t *testing.T) {
		stub := &codeLinkStub{secret: "s3cret"}
		body := `{"kind":"commit","reference":"a","url":"https://h.example/a","text":"` + strings.Repeat("x", 200000) + `"}`
		req := httptest.NewRequest(http.MethodPost, codeWebhookPath+"?token=s3cret", strings.NewReader(body))
		rec := httptest.NewRecorder()

		codeLinkHandler("", stub).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Len(t, stub.recorded, 1)
	})

	t.Run("one over the limit is refused", func(t *testing.T) {
		stub := &codeLinkStub{secret: "s3cret"}
		req := httptest.NewRequest(http.MethodPost, codeWebhookPath+"?token=s3cret",
			strings.NewReader(strings.Repeat("x", int(workitems.MaxCodeWebhookBodyBytes)+1)))
		rec := httptest.NewRecorder()

		codeLinkHandler("", stub).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})
}

func TestCodeWebhookManagement(t *testing.T) {
	base := "/api/projects/" + scopeProjectID
	tests := []struct {
		name   string
		method string
		path   string
		role   string
		status int
	}{
		{"admin reads", http.MethodGet, base + "/code-webhook", "ADMIN", http.StatusOK},
		{"admin rotates", http.MethodPost, base + "/code-webhook", "ADMIN", http.StatusOK},
		{"admin deletes", http.MethodDelete, base + "/code-webhook", "ADMIN", http.StatusOK},
		{"member can't read", http.MethodGet, base + "/code-webhook", "MEMBER", http.StatusForbidden},
		{"member can't rotate", http.MethodPost, base + "/code-webhook", "MEMBER", http.StatusForbidden},
		{"member can't delete", http.MethodDelete, base + "/code-webhook", "MEMBER", http.StatusForbidden},
		{"outsider can't rotate", http.MethodPost, base + "/code-webhook", "", http.StatusForbidden},
		{"member lists code links", http.MethodGet, base + "/items/" + scopeItemID + "/code-links", "MEMBER", http.StatusOK},
		{"outsider can't list code links", http.MethodGet, base + "/items/" + scopeItemID + "/code-links", "", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &codeLinkStub{}
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			codeLinkHandler(tt.role, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.status == http.StatusOK && tt.method == http.MethodPost {
				assert.True(t, stub.rotated)
			}
			if tt.status == http.StatusOK && tt.method == http.MethodDelete {
				assert.True(t, stub.deleted)
			}
		})
	}
}

func TestCodeWebhookReportsMoves(t *testing.T) {
	stub := &codeLinkStub{secret: "s3cret", linkedKeys: []string{"TD-1", "TD-2"}, movedKeys: []string{"TD-1"},
		skippedKeys: []string{"TD-2"}}
	handler := codeLinkHandler("", stub)
	body := `{"kind":"pullRequest","reference":"1","url":"https://h.example/p/1","title":"Fixes TD-1","status":"merged"}`
	req := httptest.NewRequest(http.MethodPost, codeWebhookPath+"?token=s3cret", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), `"moved":["TD-1"]`)
	assert.Contains(t, rec.Body.String(), `"skipped":["TD-2"]`)
}

func TestCodeStatusRules(t *testing.T) {
	const status = "6f1c7e0a-0000-4000-8000-000000000001"
	path := "/api/projects/" + scopeProjectID + "/code-webhook/status-rules"
	tests := []struct {
		name     string
		method   string
		role     string
		body     string
		rulesErr error
		status   int
		want     thunderdome.CodeStatusRules
	}{
		{"an admin reads the rules", http.MethodGet, "ADMIN", "", nil, http.StatusOK, nil},
		{"a member can't read them", http.MethodGet, "MEMBER", "", nil, http.StatusForbidden, nil},
		{"an admin sets them", http.MethodPut, "ADMIN", `{"merged":"` + status + `","opened":""}`, nil, http.StatusOK,
			thunderdome.CodeStatusRules{"merged": status}},
		{"a member can't set them", http.MethodPut, "MEMBER", `{"merged":"` + status + `"}`, nil, http.StatusForbidden, nil},
		{"an event that doesn't exist", http.MethodPut, "ADMIN", `{"reviewed":"` + status + `"}`, nil,
			http.StatusBadRequest, nil},
		{"a status that is not an ID", http.MethodPut, "ADMIN", `{"merged":"done"}`, nil, http.StatusBadRequest, nil},
		{"a status the project doesn't offer", http.MethodPut, "ADMIN", `{"merged":"` + status + `"}`,
			thunderdome.ErrCodeStatusRuleInvalid, http.StatusBadRequest, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &codeLinkStub{rulesErr: tt.rulesErr}
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			codeLinkHandler(tt.role, stub).ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			if tt.want != nil {
				assert.Equal(t, tt.want, stub.rules)
			}
		})
	}
}

func (s codeLinkProjectStub) IsProjectArchived(context.Context, string) (bool, error) {
	return false, nil
}
